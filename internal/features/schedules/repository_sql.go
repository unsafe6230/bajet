package schedules

import (
	"context"
	"database/sql"
	"errors"
	"time"

	schedulessqlc "bajet/internal/features/schedules/sqlc"
	"bajet/internal/pkg/publicid"
	"bajet/internal/pkg/sqltime"
)

type SQLRepository struct {
	db      *sql.DB
	queries *schedulessqlc.Queries
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db, queries: schedulessqlc.New(db)}
}

func (r *SQLRepository) List(ctx context.Context, budgetID int64) ([]Schedule, error) {
	rows, err := r.queries.ListSchedules(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	result := make([]Schedule, 0, len(rows))
	for _, row := range rows {
		result = append(result, Schedule{
			ID: row.ID, PublicID: row.PublicID, BudgetID: row.BudgetID,
			AccountID: row.AccountID, AccountPublicID: row.AccountPublicID,
			PayeeID: row.PayeeID.Int64, PayeePublicID: nullString(row.PayeePublicID),
			CategoryID:       row.CategoryID.Int64,
			CategoryPublicID: nullString(row.CategoryPublicID), Name: row.Name,
			Amount: row.AmountMinor, Memo: row.Memo, Frequency: row.Frequency,
			DueOn: row.DueOn, IsActive: row.IsActive == 1,
			LastPostedOn: nullString(row.LastPostedOn),
			PostedMonth:  nullString(row.PostedMonth),
		})
	}
	return result, nil
}

func (r *SQLRepository) Get(
	ctx context.Context,
	budgetID int64,
	publicID string,
) (Schedule, error) {
	row, err := r.queries.GetSchedule(ctx, schedulessqlc.GetScheduleParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Schedule{}, ErrNotFound
	}
	if err != nil {
		return Schedule{}, err
	}
	return Schedule{
		ID: row.ID, PublicID: row.PublicID, BudgetID: row.BudgetID,
		AccountID: row.AccountID, AccountPublicID: row.AccountPublicID,
		PayeeID: row.PayeeID.Int64, PayeePublicID: nullString(row.PayeePublicID),
		CategoryID:       row.CategoryID.Int64,
		CategoryPublicID: nullString(row.CategoryPublicID), Name: row.Name,
		Amount: row.AmountMinor, Memo: row.Memo, Frequency: row.Frequency,
		DueOn: row.DueOn, IsActive: row.IsActive == 1,
		LastPostedOn: nullString(row.LastPostedOn), PostedMonth: nullString(row.PostedMonth),
	}, nil
}

func (r *SQLRepository) Create(
	ctx context.Context,
	schedule Schedule,
	at time.Time,
) (Schedule, error) {
	row, err := r.queries.CreateSchedule(ctx, schedulessqlc.CreateScheduleParams{
		PublicID: schedule.PublicID, BudgetID: schedule.BudgetID,
		AccountID: schedule.AccountID, PayeeID: nullInt(schedule.PayeeID),
		CategoryID: nullInt(schedule.CategoryID), Name: schedule.Name,
		AmountMinor: schedule.Amount, Memo: schedule.Memo, Frequency: schedule.Frequency,
		DueOn: schedule.DueOn, IsActive: boolInt(schedule.IsActive),
		CreatedAt: sqltime.Format(at), UpdatedAt: sqltime.Format(at),
	})
	if err != nil {
		return Schedule{}, err
	}
	schedule.ID = row.ID
	return schedule, nil
}

func (r *SQLRepository) Update(ctx context.Context, schedule Schedule, at time.Time) error {
	affected, err := r.queries.UpdateSchedule(ctx, schedulessqlc.UpdateScheduleParams{
		AccountID: schedule.AccountID, PayeeID: nullInt(schedule.PayeeID),
		CategoryID: nullInt(schedule.CategoryID), Name: schedule.Name,
		AmountMinor: schedule.Amount, Memo: schedule.Memo, Frequency: schedule.Frequency,
		DueOn: schedule.DueOn, IsActive: boolInt(schedule.IsActive),
		UpdatedAt: sqltime.Format(at), BudgetID: schedule.BudgetID,
		PublicID: schedule.PublicID,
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
	affected, err := r.queries.DeleteSchedule(ctx, schedulessqlc.DeleteScheduleParams{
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

func (r *SQLRepository) AccountID(
	ctx context.Context,
	budgetID int64,
	publicID string,
) (int64, error) {
	id, err := r.queries.AccountRef(ctx, schedulessqlc.AccountRefParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrAccountNotFound
	}
	return id, err
}

func (r *SQLRepository) PayeeID(
	ctx context.Context,
	budgetID int64,
	publicID string,
) (int64, error) {
	id, err := r.queries.PayeeRef(ctx, schedulessqlc.PayeeRefParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrPayeeNotFound
	}
	return id, err
}

func (r *SQLRepository) CategoryID(
	ctx context.Context,
	budgetID int64,
	publicID string,
) (int64, error) {
	id, err := r.queries.CategoryRef(ctx, schedulessqlc.CategoryRefParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrCategoryNotFound
	}
	return id, err
}

func (r *SQLRepository) Post(
	ctx context.Context,
	schedule Schedule,
	occurredOn string,
	at time.Time,
) (string, error) {
	transactionID, err := publicid.New()
	if err != nil {
		return "", err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()
	queries := r.queries.WithTx(tx)
	created, err := queries.CreateScheduledTransaction(
		ctx,
		schedulessqlc.CreateScheduledTransactionParams{
			PublicID: transactionID, BudgetID: schedule.BudgetID,
			AccountID: schedule.AccountID, PayeeID: nullInt(schedule.PayeeID),
			CategoryID: nullInt(schedule.CategoryID), OccurredOn: occurredOn,
			AmountMinor: schedule.Amount, Memo: schedule.Memo,
			CreatedAt: sqltime.Format(at), UpdatedAt: sqltime.Format(at),
		},
	)
	if err != nil {
		return "", err
	}
	month := occurredOn[:7]
	affected, err := queries.MarkSchedulePosted(ctx, schedulessqlc.MarkSchedulePostedParams{
		LastPostedOn: sql.NullString{String: occurredOn, Valid: true},
		PostedMonth:  sql.NullString{String: month, Valid: true},
		UpdatedAt:    sqltime.Format(at), ID: schedule.ID,
	})
	if err != nil {
		return "", err
	}
	if affected == 0 {
		return "", ErrNotFound
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return created.PublicID, nil
}

func nullInt(value int64) sql.NullInt64 {
	return sql.NullInt64{Int64: value, Valid: value > 0}
}

func nullString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

func boolInt(value bool) int64 {
	if value {
		return 1
	}
	return 0
}
