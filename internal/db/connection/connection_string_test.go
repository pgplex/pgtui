package connection

import (
	"strings"
	"testing"

	"github.com/pgplex/pgtui/internal/models"
)

func TestParseConnectionStringPreservesOptionsAndCredentials(t *testing.T) {
	const uri = "postgres://alice:p%40ss@localhost:5433/mydb?sslmode=require&application_name=pgtui-test"
	cfg, err := ParseConnectionString(uri)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Host != "localhost" || cfg.Port != 5433 || cfg.User != "alice" || cfg.Password != "p@ss" || cfg.Database != "mydb" {
		t.Fatalf("unexpected parsed configuration: %+v", cfg)
	}
	if got := buildConnectionString(cfg); got != "postgres://alice@localhost:5433/mydb?application_name=pgtui-test&sslmode=require" {
		t.Fatalf("connection options not preserved")
	}
}

func TestParseConnectionStringRejectsInvalidWithoutExposingPassword(t *testing.T) {
	_, err := ParseConnectionString("postgres://alice:secret@localhost:invalid/db")
	if err == nil {
		t.Fatal("expected invalid connection string error")
	}
	if strings.Contains(err.Error(), "secret") {
		t.Fatal("error exposes password")
	}
}

func TestParseURIDetachesPasswordFromURI(t *testing.T) {
	cfg, err := ParseConnectionString("postgres://alice:example@localhost:5432/db?sslmode=require")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(cfg.ConnectionString, "example") || cfg.Password != "example" {
		t.Fatal("expected password to be kept separately from the URI")
	}
}

func TestURIPasswordScopeRejectsUsingKeyringAcrossHosts(t *testing.T) {
	cfg, err := ParseConnectionString("postgres://alice@localhost:5432,other.local:5432/db")
	if err != nil || cfg.AllowStoredPassword {
		t.Fatal("expected a valid URI without permission to use a saved password across hosts")
	}
}

func TestSavedPasswordRequiresMatchingVerifiedProfile(t *testing.T) {
	t.Setenv("PGSERVICE", "")
	t.Setenv("PGSSLROOTCERT", "")
	t.Setenv("PGSSLCERT", "")
	t.Setenv("PGSSLKEY", "")
	profile := models.ConnectionHistoryEntry{Host: "localhost", Port: 5432, Database: "db", User: "alice", SSLMode: "verify-full"}
	for _, tc := range []struct {
		name string
		uri  string
		mode string
		want bool
	}{
		{"verified same profile", "postgres://alice@localhost:5432/db?sslmode=verify-full", "verify-full", true},
		{"unverified current URI", "postgres://alice@localhost:5432/db?sslmode=require", "verify-full", false},
		{"plaintext current URI", "postgres://alice@localhost:5432/db?sslmode=disable", "verify-full", false},
		{"incompatible saved profile", "postgres://alice@localhost:5432/db?sslmode=verify-full", "prefer", false},
		{"different user", "postgres://bob@localhost:5432/db?sslmode=verify-full", "verify-full", false},
		{"different port", "postgres://alice@localhost:5433/db?sslmode=verify-full", "verify-full", false},
		{"different host fallback", "postgres://alice@localhost:5432,other.local:5432/db?sslmode=verify-full", "verify-full", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := ParseConnectionString(tc.uri)
			if err != nil {
				t.Fatal(err)
			}
			profile.SSLMode = tc.mode
			if got := CanReuseSavedPassword(cfg, profile); got != tc.want {
				t.Errorf("reuse = %v, want %v", got, tc.want)
			}
		})
	}
}
