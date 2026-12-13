package export

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"bajet/internal/platform/clock"
)

type Service struct {
	repo    Repository
	now     func() time.Time
	version string
}

func NewService(db *sql.DB, version string, now func() time.Time) *Service {
	return NewServiceWithRepository(NewSQLRepository(db), version, now)
}

func NewServiceWithRepository(repo Repository, version string, now func() time.Time) *Service {
	if now == nil {
		now = clock.System
	}
	return &Service{repo: repo, now: now, version: version}
}

func (s *Service) budgetID(ctx context.Context, ref string) (int64, Budget, error) {
	id, budget, err := s.repo.BudgetByRef(ctx, ref)
	if err != nil {
		return 0, Budget{}, err
	}
	return id, budget, nil
}

func eachPage[T any](
	ctx context.Context,
	fetch func(context.Context, int64, int64) ([]T, error),
	emit func(T) error,
) error {
	for offset := int64(0); ; offset += pageSize {
		items, err := fetch(ctx, pageSize, offset)
		if err != nil {
			return err
		}
		for _, item := range items {
			if err := emit(item); err != nil {
				return err
			}
		}
		if int64(len(items)) < pageSize {
			return nil
		}
	}
}

func writeJSONArray[T any](writer io.Writer, ctx context.Context,
	fetch func(context.Context, int64, int64) ([]T, error),
) error {
	if _, err := io.WriteString(writer, "["); err != nil {
		return err
	}
	first := true
	err := eachPage(ctx, fetch, func(item T) error {
		if !first {
			if _, err := io.WriteString(writer, ","); err != nil {
				return err
			}
		}
		first = false
		encoded, err := json.Marshal(item)
		if err != nil {
			return err
		}
		_, err = writer.Write(encoded)
		return err
	})
	if err != nil {
		return err
	}
	_, err = io.WriteString(writer, "]")
	return err
}

// WriteJSON streams the document table by table. Transactions are fetched in
// pages so the whole ledger never sits in memory at once.
func (s *Service) WriteJSON(ctx context.Context, ref string, writer io.Writer) error {
	budgetID, budget, err := s.budgetID(ctx, ref)
	if err != nil {
		return err
	}
	header := map[string]any{
		"version":     Version,
		"exported_at": s.now().UTC().Format(time.RFC3339),
		"app_version": s.version,
		"budget":      budget,
	}
	encoded, err := json.Marshal(header)
	if err != nil {
		return err
	}
	body := string(encoded[:len(encoded)-1])
	if _, err := io.WriteString(writer, body); err != nil {
		return err
	}
	if err := s.writeJSONTables(ctx, budgetID, writer); err != nil {
		return err
	}
	_, err = io.WriteString(writer, "}")
	return err
}

func (s *Service) writeJSONTables(ctx context.Context, budgetID int64, writer io.Writer) error {
	tables := []struct {
		name  string
		write func() error
	}{
		{"accounts", func() error {
			return writeJSONArray(
				writer,
				ctx,
				func(ctx context.Context, limit, offset int64) ([]Account, error) {
					return s.repo.Accounts(ctx, budgetID, limit, offset)
				},
			)
		}},
		{"categories", func() error {
			return writeJSONArray(
				writer,
				ctx,
				func(ctx context.Context, limit, offset int64) ([]Category, error) {
					return s.repo.Categories(ctx, budgetID, limit, offset)
				},
			)
		}},
		{"payees", func() error {
			return writeJSONArray(
				writer,
				ctx,
				func(ctx context.Context, limit, offset int64) ([]Payee, error) {
					return s.repo.Payees(ctx, budgetID, limit, offset)
				},
			)
		}},
		{"transactions", func() error {
			return writeJSONArray(
				writer,
				ctx,
				func(ctx context.Context, limit, offset int64) ([]Transaction, error) {
					return s.repo.Transactions(ctx, budgetID, limit, offset)
				},
			)
		}},
		{"splits", func() error {
			return writeJSONArray(
				writer,
				ctx,
				func(ctx context.Context, limit, offset int64) ([]Split, error) {
					return s.repo.Splits(ctx, budgetID, limit, offset)
				},
			)
		}},
		{"assignments", func() error {
			return writeJSONArray(
				writer,
				ctx,
				func(ctx context.Context, limit, offset int64) ([]Assignment, error) {
					return s.repo.Assignments(ctx, budgetID, limit, offset)
				},
			)
		}},
		{"targets", func() error {
			return writeJSONArray(
				writer,
				ctx,
				func(ctx context.Context, limit, offset int64) ([]Target, error) {
					return s.repo.Targets(ctx, budgetID, limit, offset)
				},
			)
		}},
		{"imports", func() error {
			return writeJSONArray(
				writer,
				ctx,
				func(ctx context.Context, limit, offset int64) ([]Import, error) {
					return s.repo.Imports(ctx, budgetID, limit, offset)
				},
			)
		}},
		{"import_rows", func() error {
			return writeJSONArray(
				writer,
				ctx,
				func(ctx context.Context, limit, offset int64) ([]ImportRow, error) {
					return s.repo.ImportRows(ctx, budgetID, limit, offset)
				},
			)
		}},
	}
	for _, table := range tables {
		if _, err := fmt.Fprintf(writer, `,"%s":`, table.name); err != nil {
			return err
		}
		if err := table.write(); err != nil {
			return err
		}
	}
	return nil
}
