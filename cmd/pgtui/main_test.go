package main

import (
	"strings"
	"testing"

	"github.com/pgplex/pgtui/internal/models"
)

func TestURIStartupCredentialSources(t *testing.T) {
	for _, tc := range []struct {
		name  string
		args  []string
		input string
		check func(*models.ConnectionConfig, error) bool
	}{
		{"passwordless URI", []string{"postgres://alice@localhost:5432/db"}, "", func(c *models.ConnectionConfig, e error) bool { return e == nil && c != nil && c.Host == "localhost" }},
		{"URI with password in argv", []string{"postgres://alice:example@localhost:5432/db"}, "", func(c *models.ConnectionConfig, e error) bool {
			return e == nil && c != nil && c.Password == "example" && !strings.Contains(c.ConnectionString, "example")
		}},
		{"URI with password parameter in argv", []string{"postgres://alice@localhost:5432/db?password=example"}, "", func(c *models.ConnectionConfig, e error) bool {
			return e == nil && c != nil && c.Password == "example" && !strings.Contains(c.ConnectionString, "example")
		}},
		{"password from stdin", []string{"--uri-stdin"}, "postgres://alice:example@localhost:5432/db\n", func(c *models.ConnectionConfig, e error) bool { return e == nil && c != nil && c.Password == "example" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := startupConnection(tc.args, strings.NewReader(tc.input))
			if !tc.check(cfg, err) {
				t.Fatal("unexpected connection arguments result")
			}
		})
	}
}
