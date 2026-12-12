package database

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestDSNUsesSQLitePragmas(t *testing.T) {
	dsn := DSN("/tmp/bajet.db")
	for _, want := range []string{"journal_mode(WAL)", "busy_timeout(5000)", "foreign_keys(on)"} {
		if !strings.Contains(dsn, want) {
			t.Fatalf("DSN %q is missing %s", dsn, want)
		}
	}
}

func TestOpenFileMigratesAndStaysWAL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bajet.db")
	db, err := OpenFile(path, true)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = db.Close() }()

	ctx := context.Background()
	version, err := db.Version(ctx)
	if err != nil {
		t.Fatalf("version: %v", err)
	}
	if version == 0 {
		t.Fatal("expected a migrated database")
	}

	var journal string
	if err := db.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journal); err != nil {
		t.Fatalf("journal_mode: %v", err)
	}
	if !strings.EqualFold(journal, "wal") {
		t.Fatalf("journal_mode=%q, want wal", journal)
	}

	var tables int
	err = db.QueryRowContext(
		ctx,
		"SELECT count(*) FROM sqlite_master WHERE type='table' AND name IN ('users','device_tokens','sessions')",
	).Scan(&tables)
	if err != nil {
		t.Fatalf("count tables: %v", err)
	}
	if tables != 3 {
		t.Fatalf("tables=%d, want 3", tables)
	}
}
