package connection

import (
	"errors"
	"net/url"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgplex/pgtui/internal/models"
)

// ParseConnectionString validates a PostgreSQL URI while keeping all connection options.
func ParseConnectionString(value string) (models.ConnectionConfig, error) {
	value = strings.TrimSpace(value)
	u, err := url.Parse(value)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		return models.ConnectionConfig{}, errors.New("enter a valid postgres:// or postgresql:// connection string")
	}
	parsed, err := pgxpool.ParseConfig(value)
	if err != nil {
		return models.ConnectionConfig{}, errors.New("invalid PostgreSQL connection string")
	}
	c := parsed.ConnConfig
	return models.ConnectionConfig{ConnectionString: value, Host: c.Host, Port: int(c.Port), Database: c.Database, User: c.User, Password: c.Password, SSLMode: u.Query().Get("sslmode")}, nil
}
