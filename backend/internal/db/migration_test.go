package db_test

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	_ "github.com/lib/pq"
	"github.com/way-station/Trabelle/internal/db"
	"github.com/way-station/Trabelle/internal/testutil"
)

const migrationsDir = "../../migrations"

func TestMigrations_EveryUpHasDown(t *testing.T) {
	t.Parallel()

	ups, err := filepath.Glob(filepath.Join(migrationsDir, "*.up.sql"))
	if err != nil {
		t.Fatalf("glob up migrations: %v", err)
	}
	if len(ups) == 0 {
		t.Fatal("no up migrations found")
	}

	seen := make(map[string]string)
	for _, up := range ups {
		base := strings.TrimSuffix(filepath.Base(up), ".up.sql")
		version := strings.SplitN(base, "_", 2)[0]
		if other, ok := seen[version]; ok {
			t.Errorf("duplicate migration version %s: %s and %s", version, other, base)
		}
		seen[version] = base

		down := filepath.Join(migrationsDir, base+".down.sql")
		if _, err := os.Stat(down); err != nil {
			t.Errorf("missing down migration for %s", base)
		}
	}
}

// TestMigrations_UpDownUp applies every migration, rolls all of them back
// in reverse order, and applies them again inside an isolated schema, so it
// never touches the tables other test packages use.
func TestMigrations_UpDownUp(t *testing.T) {
	t.Parallel()

	shared := testutil.NewTestDB(t)
	schema := fmt.Sprintf("migration_test_%d", os.Getpid())
	if _, err := shared.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() { _, _ = shared.Exec("DROP SCHEMA " + schema + " CASCADE") })

	conn := testutil.OpenTestDB(t, "search_path="+schema)

	if err := db.RunMigrations(conn, migrationsDir); err != nil {
		t.Fatalf("first up: %v", err)
	}

	downs, err := filepath.Glob(filepath.Join(migrationsDir, "*.down.sql"))
	if err != nil {
		t.Fatalf("glob down migrations: %v", err)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(downs)))
	for _, down := range downs {
		execFile(t, conn, down)
	}
	if _, err := conn.Exec("DELETE FROM schema_migrations"); err != nil {
		t.Fatalf("reset schema_migrations: %v", err)
	}

	var remaining int
	if err := conn.QueryRow(
		"SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = $1 AND table_name <> 'schema_migrations'",
		schema,
	).Scan(&remaining); err != nil {
		t.Fatalf("count tables: %v", err)
	}
	if remaining != 0 {
		t.Errorf("tables remaining after down migrations = %d, want 0", remaining)
	}

	if err := db.RunMigrations(conn, migrationsDir); err != nil {
		t.Fatalf("second up: %v", err)
	}
}

func execFile(t *testing.T, conn *sql.DB, path string) {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if _, err := conn.Exec(string(content)); err != nil {
		t.Fatalf("exec %s: %v", filepath.Base(path), err)
	}
}
