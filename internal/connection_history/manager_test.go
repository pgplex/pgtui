package connection_history

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pgplex/pgtui/internal/models"
)

func TestHistoryOnlyPersistsConnectionMetadata(t *testing.T) {
	manager := &Manager{path: filepath.Join(t.TempDir(), "connection_history.yaml")}
	cfg := models.ConnectionConfig{
		Host: "localhost", Port: 5432, Database: "example", User: "alice",
		ConnectionString: "postgres://alice:example-password@localhost:5432/example",
		Password:         "example-password", SSLMode: "require",
	}
	if err := manager.Add(cfg); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(manager.path)
	if err != nil {
		t.Fatal(err)
	}
	history := string(b)
	if !strings.Contains(history, "localhost") || !strings.Contains(history, "require") {
		t.Fatal("connection metadata missing")
	}
	if strings.Contains(history, "example-password") || strings.Contains(history, "postgres://") {
		t.Fatal("connection history contains credentials or a raw URI")
	}
}
