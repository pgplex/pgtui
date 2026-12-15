package delegates

import (
	"github.com/pgplex/pgtui/internal/models"
	"testing"
)

func TestTableSchemaNamePreservesSpacesAndQuotes(t *testing.T) {
	schema := models.NewTreeNode("schema", models.TreeNodeTypeSchema, `Case "Schema`)
	group := models.NewTreeNode("group", models.TreeNodeTypeTableGroup, "Tables")
	table := models.NewTreeNode("table", models.TreeNodeTypeTable, `Flux"Member`)
	schema.AddChild(group)
	group.Parent = schema
	group.AddChild(table)
	table.Parent = group
	if got := NewTreeDelegate().findSchemaName(table); got != `Case "Schema` {
		t.Fatalf("schema = %q, want %q", got, `Case "Schema`)
	}
}
