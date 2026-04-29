package repository

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

var requiredTables = []string{
	"users",
	"sessions",
	"role_assignments",
	"services",
	"environments",
	"sources",
	"fragments",
	"requests",
	"request_decisions",
	"request_steps",
	"source_versions",
	"snapshots",
	"restore_jobs",
	"secret_views",
	"audit_events",
}

func TestInitialMigrationContainsRequiredTables(t *testing.T) {
	migration := readInitialMigration(t)

	for _, marker := range []string{"-- +goose Up", "-- +goose Down"} {
		if !strings.Contains(migration, marker) {
			t.Fatalf("migration missing marker %q", marker)
		}
	}

	for _, table := range requiredTables {
		if !strings.Contains(migration, "CREATE TABLE "+table) {
			t.Fatalf("migration missing table %q", table)
		}
	}

	for _, forbidden := range []string{
		"plaintext",
		"plain_text",
		"secret_value",
		"secret_plain",
		"decrypted",
	} {
		if strings.Contains(strings.ToLower(migration), forbidden) {
			t.Fatalf("migration contains forbidden plaintext-oriented token %q", forbidden)
		}
	}
}

func TestInitialMigrationAppliesToPostgres(t *testing.T) {
	dsn := os.Getenv("CONFIG_CENTER_TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("CONFIG_CENTER_TEST_DATABASE_DSN is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to postgres: %v", err)
	}
	defer pool.Close()

	if _, err := pool.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"); err != nil {
		t.Fatalf("reset public schema: %v", err)
	}

	db := stdlibOpen(t, dsn)

	upSQL, downSQL := splitGooseMigration(t, readInitialMigration(t))
	if _, err := db.ExecContext(ctx, upSQL); err != nil {
		t.Fatalf("apply migration: %v", err)
	}

	rows, err := pool.Query(ctx, `
SELECT table_name
FROM information_schema.tables
WHERE table_schema = 'public'
`)
	if err != nil {
		t.Fatalf("query tables: %v", err)
	}
	defer rows.Close()

	found := map[string]bool{}
	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			t.Fatalf("scan table: %v", err)
		}
		found[tableName] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read tables: %v", err)
	}

	for _, table := range requiredTables {
		if !found[table] {
			t.Fatalf("table %q not found after migration", table)
		}
	}

	if _, err := db.ExecContext(ctx, downSQL); err != nil {
		t.Fatalf("rollback migration: %v", err)
	}
}

func readInitialMigration(t *testing.T) string {
	t.Helper()

	content, err := os.ReadFile(filepath.Join("..", "..", "migrations", "000001_create_config_center_core.sql"))
	if err != nil {
		t.Fatalf("read initial migration: %v", err)
	}
	return string(content)
}

func stdlibOpen(t *testing.T, dsn string) *sql.DB {
	t.Helper()

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse postgres dsn: %v", err)
	}

	db := stdlib.OpenDB(*config.ConnConfig)
	t.Cleanup(func() {
		_ = db.Close()
	})
	return db
}

func splitGooseMigration(t *testing.T, migration string) (string, string) {
	t.Helper()

	upMarker := "-- +goose Up"
	downMarker := "-- +goose Down"
	upStart := strings.Index(migration, upMarker)
	downStart := strings.Index(migration, downMarker)
	if upStart == -1 || downStart == -1 || downStart <= upStart {
		t.Fatalf("invalid goose migration markers")
	}

	upSQL := strings.TrimSpace(migration[upStart+len(upMarker) : downStart])
	downSQL := strings.TrimSpace(migration[downStart+len(downMarker):])
	if upSQL == "" || downSQL == "" {
		t.Fatalf("migration up and down SQL must both be non-empty")
	}
	return upSQL, downSQL
}
