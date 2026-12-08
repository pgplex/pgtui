package connection

import (
	"strings"
	"testing"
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
	if got := buildConnectionString(cfg); got != uri {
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
