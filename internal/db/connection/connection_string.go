package connection

import (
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
	return parseConnectionString(value, true)
}

// ParseArgumentConnectionString accepts only URIs without credentials in argv.
func ParseArgumentConnectionString(value string) (models.ConnectionConfig, error) {
	return parseConnectionString(value, false)
}

func parseConnectionString(value string, allowPassword bool) (models.ConnectionConfig, error) {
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
	if !allowPassword && (hasPassword || query.Has("sslpassword")) {
		return models.ConnectionConfig{}, errors.New("use a URI without a password, paste it inside pgtui, or use --uri-stdin")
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
		Password: password, SSLMode: query.Get("sslmode"), AllowStoredPassword: !query.Has("service") && singlePasswordEndpoint(c.Host, c.Port, c.Fallbacks),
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
