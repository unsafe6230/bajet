package payees

import (
	"context"
	"database/sql"
	"errors"
	"time"

	payeessqlc "bajet/internal/features/payees/sqlc"
	"bajet/internal/pkg/sqltime"
)

type SQLRepository struct {
	db      *sql.DB
	queries *payeessqlc.Queries
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db, queries: payeessqlc.New(db)}
}

func (r *SQLRepository) List(ctx context.Context, budgetID int64) ([]Payee, error) {
	rows, err := r.queries.ListPayees(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	result := make([]Payee, 0, len(rows))
	for _, row := range rows {
		result = append(result, Payee{
			ID: row.ID, PublicID: row.PublicID, BudgetID: row.BudgetID, Name: row.Name,
			LastCategoryID:     row.LastCategoryID.Int64,
			LastCategoryPublic: nullString(row.LastCategoryPublicID),
			Ignored:            row.Ignored == 1,
		})
	}
	return result, nil
}

func (r *SQLRepository) Get(ctx context.Context, budgetID int64, publicID string) (Payee, error) {
	row, err := r.queries.GetPayee(ctx, payeessqlc.GetPayeeParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Payee{}, ErrNotFound
	}
	if err != nil {
		return Payee{}, err
	}
	return Payee{
		ID: row.ID, PublicID: row.PublicID, BudgetID: row.BudgetID, Name: row.Name,
		LastCategoryID:     row.LastCategoryID.Int64,
		LastCategoryPublic: nullString(row.LastCategoryPublicID),
		Ignored:            row.Ignored == 1,
	}, nil
}

func (r *SQLRepository) FindByName(
	ctx context.Context,
	budgetID int64,
	name string,
) (Payee, error) {
	row, err := r.queries.FindPayeeByName(ctx, payeessqlc.FindPayeeByNameParams{
		BudgetID: budgetID, Name: name,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Payee{}, ErrNotFound
	}
	if err != nil {
		return Payee{}, err
	}
	return Payee{
		ID: row.ID, PublicID: row.PublicID, BudgetID: row.BudgetID, Name: row.Name,
		LastCategoryID: row.LastCategoryID.Int64, Ignored: row.Ignored == 1,
	}, nil
}

func (r *SQLRepository) Create(ctx context.Context, payee Payee, at time.Time) (Payee, error) {
	row, err := r.queries.CreatePayee(ctx, payeessqlc.CreatePayeeParams{
		PublicID: payee.PublicID, BudgetID: payee.BudgetID, Name: payee.Name,
		LastCategoryID: nullInt(payee.LastCategoryID), Ignored: boolInt(payee.Ignored),
		CreatedAt: sqltime.Format(at), UpdatedAt: sqltime.Format(at),
	})
	if err != nil {
		return Payee{}, err
	}
	payee.ID = row.ID
	return payee, nil
}

func (r *SQLRepository) Update(ctx context.Context, payee Payee, at time.Time) error {
	affected, err := r.queries.UpdatePayee(ctx, payeessqlc.UpdatePayeeParams{
		Name: payee.Name, LastCategoryID: nullInt(payee.LastCategoryID),
		Ignored: boolInt(payee.Ignored), UpdatedAt: sqltime.Format(at),
		BudgetID: payee.BudgetID, PublicID: payee.PublicID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SQLRepository) Delete(ctx context.Context, budgetID int64, publicID string) error {
	affected, err := r.queries.DeletePayee(ctx, payeessqlc.DeletePayeeParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SQLRepository) CategoryID(
	ctx context.Context,
	budgetID int64,
	publicID string,
) (int64, error) {
	id, err := r.queries.CategoryRef(ctx, payeessqlc.CategoryRefParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrCategory
	}
	return id, err
}

func nullString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

func nullInt(value int64) sql.NullInt64 {
	return sql.NullInt64{Int64: value, Valid: value > 0}
}

func boolInt(value bool) int64 {
	if value {
		return 1
	}
	return 0
}
