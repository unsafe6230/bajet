// Package database owns the SQLite connection and Goose migrations.
package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"bajet/db/migrations"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

const (
	driverName = "sqlite"
	dialect    = "sqlite3"

	dsnPragmas = "_pragma=busy_timeout(5000)" +
		"&_pragma=journal_mode(WAL)" +
		"&_pragma=foreign_keys(on)" +
		"&_pragma=synchronous(NORMAL)"

	pingTimeout = 5 * time.Second
)

type DB struct {
	*sql.DB
}

// Options tunes the shared pool. SQLite accepts one writer, so the defaults are
// deliberately one connection; zero values keep them.
type Options struct {
	OpenConnsMax int
	IdleConnsMax int
}

// DSN builds the default SQLite DSN for a database file.
func DSN(path string) string {
	return "file:" + path + "?" + dsnPragmas
}

// Open connects with the default pool settings.
func Open(dsn string) (*DB, error) {
	return OpenWithOptions(dsn, Options{})
}

func OpenWithOptions(dsn string, opts Options) (*DB, error) {
	if dsn == "" {
		return nil, fmt.Errorf("database DSN is required")
	}
	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(poolSize(opts.OpenConnsMax, 1))
	db.SetMaxIdleConns(poolSize(opts.IdleConnsMax, 1))

	pingCtx, cancel := context.WithTimeout(context.Background(), pingTimeout)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	return &DB{DB: db}, nil
}

// OpenFile creates the data directory, opens the database file, and applies
// migrations when autoMigrate is set.
func OpenFile(path string, autoMigrate bool) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}
	db, err := Open(DSN(path))
	if err != nil {
		return nil, err
	}
	if !autoMigrate {
		return db, nil
	}
	if err := db.Migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func poolSize(value, fallback int) int {
	if value > 0 {
		return value
	}
	return fallback
}

func (db *DB) Close() error {
	if db == nil || db.DB == nil {
		return nil
	}
	return db.DB.Close()
}

func (db *DB) Migrate(ctx context.Context) error {
	return db.withGoose(func() error { return goose.UpContext(ctx, db.DB, ".") })
}

func (db *DB) Down(ctx context.Context) error {
	return db.withGoose(func() error { return goose.DownContext(ctx, db.DB, ".") })
}

func (db *DB) Status(ctx context.Context) error {
	return db.withGoose(func() error { return goose.StatusContext(ctx, db.DB, ".") })
}

func (db *DB) Version(ctx context.Context) (int64, error) {
	var version int64
	err := db.withGoose(func() error {
		var err error
		version, err = goose.GetDBVersionContext(ctx, db.DB)
		return err
	})
	return version, err
}

func (db *DB) withGoose(run func() error) error {
	if err := migrations.Validate(); err != nil {
		return fmt.Errorf("validate migrations: %w", err)
	}
	if err := goose.SetDialect(dialect); err != nil {
		return fmt.Errorf("set goose dialect: %w", err)
	}
	goose.SetBaseFS(migrations.Files)
	return run()
}
