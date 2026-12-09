package metadata

import (
	"context"
	"os"
	"reflect"
	"strconv"
	"testing"

	"github.com/pgplex/pgtui/internal/db/connection"
	"github.com/pgplex/pgtui/internal/models"
)

// Set PGTUI_TEST_DATABASE_PORT to a disposable PostgreSQL instance to run.
func TestQuotedTableIdentifiers(t *testing.T) {
	portString := os.Getenv("PGTUI_TEST_DATABASE_PORT")
	if portString == "" {
		t.Skip("set PGTUI_TEST_DATABASE_PORT to a disposable PostgreSQL server")
	}
	port, err := strconv.Atoi(portString)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	pool, err := connection.NewPool(ctx, models.ConnectionConfig{Host: "127.0.0.1", Port: port, User: "postgres", Password: "pgtui-test", Database: "postgres", SSLMode: "disable"})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	_, err = pool.Execute(ctx, `CREATE SCHEMA "Case""Schema"`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := pool.Execute(ctx, `DROP SCHEMA "Case""Schema" CASCADE`); err != nil {
			t.Errorf("drop test schema: %v", err)
		}
	}()
	_, err = pool.Execute(ctx, `CREATE TABLE "Case""Schema"."Flux""Member" ("Sort""Name" text); INSERT INTO "Case""Schema"."Flux""Member" VALUES ('zeta'), ('Alpha'), ('100%_ok'); CREATE TABLE "Case""Schema".ordinary (name text); INSERT INTO "Case""Schema".ordinary VALUES ('hello')`)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("list", func(t *testing.T) {
		tables, err := ListTables(ctx, pool, `Case"Schema`)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := GetTableRowCount(ctx, pool, `Case"Schema`, `Flux"Member`); err != nil {
			t.Fatal(err)
		}
		if len(tables) != 2 || tables[0].Name != `Flux"Member` || tables[0].Schema != `Case"Schema` {
			t.Fatalf("unexpected tables: %#v", tables)
		}
	})
	t.Run("read sort and paginate", func(t *testing.T) {
		data, err := QueryTableData(ctx, pool, `Case"Schema`, `Flux"Member`, 1, 1, &SortOptions{Column: `Sort"Name`, Direction: "ASC"})
		if err != nil {
			t.Fatal(err)
		}
		if data.TotalRows != 3 || !reflect.DeepEqual(data.Columns, []string{`Sort"Name`}) || !reflect.DeepEqual(data.Rows, [][]string{{"Alpha"}}) {
			t.Fatalf("unexpected data: %#v", data)
		}
	})
	t.Run("search literal wildcards", func(t *testing.T) {
		data, err := SearchTableData(ctx, pool, `Case"Schema`, `Flux"Member`, []string{`Sort"Name`}, "%_", 100)
		if err != nil {
			t.Fatal(err)
		}
		if data.TotalRows != 1 || !reflect.DeepEqual(data.Rows, [][]string{{"100%_ok"}}) {
			t.Fatalf("unexpected search: %#v", data)
		}
	})
	t.Run("ordinary table", func(t *testing.T) {
		data, err := QueryTableData(ctx, pool, `Case"Schema`, "ordinary", 0, 100, nil)
		if err != nil {
			t.Fatal(err)
		}
		if data.TotalRows != 1 || !reflect.DeepEqual(data.Rows, [][]string{{"hello"}}) {
			t.Fatalf("unexpected data: %#v", data)
		}
		data, err = SearchTableData(ctx, pool, `Case"Schema`, "ordinary", []string{"name"}, "ell", 100)
		if err != nil || data.TotalRows != 1 {
			t.Fatalf("unexpected search: %#v, %v", data, err)
		}
	})
	t.Run("public FluxMember", func(t *testing.T) {
		if _, err := pool.Execute(ctx, `CREATE TABLE public."FluxMember" (id integer); INSERT INTO public."FluxMember" VALUES (7)`); err != nil {
			t.Fatal(err)
		}
		defer func() {
			if _, err := pool.Execute(ctx, `DROP TABLE public."FluxMember"`); err != nil {
				t.Errorf("drop test table: %v", err)
			}
		}()
		tables, err := ListTables(ctx, pool, "public")
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, table := range tables {
			if table.Name == "FluxMember" {
				found = true
			}
		}
		if !found {
			t.Fatalf("FluxMember missing from tables: %#v", tables)
		}
		data, err := QueryTableData(ctx, pool, "public", "FluxMember", 0, 100, nil)
		if err != nil || data == nil {
			t.Fatalf("query failed: %v", err)
		}
		if data.TotalRows != 1 || !reflect.DeepEqual(data.Rows, [][]string{{"7"}}) {
			t.Fatalf("unexpected data: %#v", data)
		}
	})
}
