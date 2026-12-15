package connection

import (
	"crypto/tls"
	"errors"
	"net/url"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgplex/pgtui/internal/models"
)

var errInvalidURI = errors.New("invalid PostgreSQL connection string")

// ParseConnectionString separates the database password from the options used to connect.
func ParseConnectionString(value string) (models.ConnectionConfig, error) {
	u, err := url.Parse(strings.TrimSpace(value))
	if err != nil || u == nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Opaque != "" {
		return models.ConnectionConfig{}, errInvalidURI
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return models.ConnectionConfig{}, errInvalidURI
	}
	password, hasPassword := u.User.Password()
	if query.Has("password") {
		password, hasPassword = query.Get("password"), true
	}

	if u.User != nil {
		u.User = url.User(u.User.Username())
	}
	query.Del("password")
	u.RawQuery = query.Encode()
	sanitized := u.String()
	parsed, err := pgxpool.ParseConfig(sanitized)
	if err != nil {
		return models.ConnectionConfig{}, errInvalidURI
	}
	c := parsed.ConnConfig
	if !hasPassword {
		password = c.Password
	}
	if strings.IndexFunc(c.Host+c.User+c.Database, unicode.IsControl) >= 0 {
		return models.ConnectionConfig{}, errInvalidURI
	}
	return models.ConnectionConfig{
		ConnectionString: sanitized, Host: c.Host, Port: int(c.Port), Database: c.Database, User: c.User,
		Password: password, PasswordProvided: hasPassword, SSLMode: query.Get("sslmode"), AllowStoredPassword: !query.Has("service") && singlePasswordEndpoint(c.Host, c.Port, c.Fallbacks),
	}, nil
}

// TLS fallbacks may refer to the same endpoint, but must not widen the scope of a stored password.
func singlePasswordEndpoint(host string, port uint16, fallbacks []*pgconn.FallbackConfig) bool {
	if host == "" {
		return false
	}
	for _, fallback := range fallbacks {
		if fallback.Host != host || fallback.Port != port {
			return false
		}
	}
	return true
}

// CanReuseSavedPassword checks the saved endpoint and its effective trust policy.
func CanReuseSavedPassword(cfg models.ConnectionConfig, profile models.ConnectionHistoryEntry) bool {
	if !cfg.AllowStoredPassword || cfg.Host != profile.Host || cfg.Port != profile.Port ||
		cfg.Database != profile.Database || cfg.User != profile.User {
		return false
	}
	if !cfg.UsesUnixSocket() && profile.SSLMode != "verify-full" {
		return false
	}
	current, err := pgxpool.ParseConfig(cfg.ConnectionString)
	return err == nil && matchesSavedTransport(current.ConnConfig.Config, profile.ToConnectionConfig())
}

// TCP reuse requires hostname verification, matching roots, and no fallback.
func matchesSavedTransport(current pgconn.Config, saved models.ConnectionConfig) bool {
	if current.Host != saved.Host || int(current.Port) != saved.Port ||
		current.Database != saved.Database || current.User != saved.User {
		return false
	}
	if saved.UsesUnixSocket() {
		return singlePasswordEndpoint(current.Host, current.Port, current.Fallbacks)
	}

	if len(current.Fallbacks) != 0 || !isVerifiedTLS(current.TLSConfig, saved.Host) {
		return false
	}
	profile, err := pgxpool.ParseConfig(buildConnectionString(saved))
	if err != nil {
		return false
	}
	previousTLS := profile.ConnConfig.TLSConfig
	return isVerifiedTLS(previousTLS, saved.Host) && current.TLSConfig.RootCAs.Equal(previousTLS.RootCAs)
}

func isVerifiedTLS(config *tls.Config, host string) bool {
	return config != nil && !config.InsecureSkipVerify && config.ServerName == host
}
