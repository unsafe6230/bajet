package backup

import (
	"context"
	"database/sql"
	"fmt"

	backupsqlc "bajet/internal/features/backup/sqlc"
)

type sqlRepository struct {
	db *sql.DB
}

func NewSQLRepository(db *sql.DB) Repository { return sqlRepository{db: db} }

func (r sqlRepository) Counts(ctx context.Context) (Counts, error) {
	row, err := backupsqlc.New(r.db).CountBackupRows(ctx)
	if err != nil {
		return Counts{}, fmt.Errorf("backup: hitung snapshot: %w", err)
	}
	return Counts{
		Transactions: row.Transactions,
		Accounts:     row.Accounts,
		Categories:   row.Categories,
		Imports:      row.Imports,
	}, nil
}
