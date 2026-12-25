package discovery

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDotEnv(t *testing.T) {
	// Setenv first so the original values are restored after the test.
	for _, key := range []string{"PGHOST", "PGDATABASE", "NOT_PG"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PGDATABASE", "from-shell")

	path := filepath.Join(t.TempDir(), ".env")
	content := "PGHOST=db.example.com\nPGDATABASE=from-file\nNOT_PG=ignored\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := LoadDotEnv(path); err != nil {
		t.Fatal(err)
	}

	if got := os.Getenv("PGHOST"); got != "db.example.com" {
		t.Errorf("expected PGHOST from file, got %q", got)
	}
	if got := os.Getenv("PGDATABASE"); got != "from-shell" {
		t.Errorf("expected shell PGDATABASE to win, got %q", got)
	}
	if _, exists := os.LookupEnv("NOT_PG"); exists {
		t.Error("expected non-PG variable to be ignored")
	}
}

func TestLoadDotEnvMissingFile(t *testing.T) {
	if err := LoadDotEnv(filepath.Join(t.TempDir(), ".env")); err != nil {
		t.Fatalf("expected no error for missing file, got %v", err)
	}
}
