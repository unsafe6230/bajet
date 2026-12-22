package reminders

import (
	"context"
	"database/sql"
	"errors"
	"time"

	reminderssqlc "bajet/internal/features/reminders/sqlc"
	"bajet/internal/pkg/sqltime"
)

type SQLRepository struct {
	db      *sql.DB
	queries *reminderssqlc.Queries
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db, queries: reminderssqlc.New(db)}
}

func (r *SQLRepository) List(ctx context.Context, budgetID int64) ([]Reminder, error) {
	rows, err := r.queries.ListReminders(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	result := make([]Reminder, 0, len(rows))
	for _, row := range rows {
		result = append(result, reminderFromListRow(row))
	}
	return result, nil
}

func (r *SQLRepository) Get(
	ctx context.Context,
	budgetID int64,
	publicID string,
) (Reminder, error) {
	row, err := r.queries.GetReminder(ctx, reminderssqlc.GetReminderParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Reminder{}, ErrNotFound
	}
	if err != nil {
		return Reminder{}, err
	}
	return reminderFromGetRow(row), nil
}

func (r *SQLRepository) Create(
	ctx context.Context,
	reminder Reminder,
	at time.Time,
) (Reminder, error) {
	row, err := r.queries.CreateReminder(ctx, reminderssqlc.CreateReminderParams{
		PublicID: reminder.PublicID, BudgetID: reminder.BudgetID,
		Title: reminder.Title, Notes: reminder.Notes, DueOn: reminder.DueOn,
		Recurrence: reminder.Recurrence, RepeatEvery: int64(reminder.RepeatEvery),
		LeadDays: int64(reminder.LeadDays), AmountMinor: reminder.Amount,
		CategoryID: nullInt(reminder.CategoryID), IsActive: boolInt(reminder.IsActive),
		CreatedAt: sqltime.Format(at), UpdatedAt: sqltime.Format(at),
	})
	if err != nil {
		return Reminder{}, err
	}
	reminder.ID = row.ID
	return reminder, nil
}

func (r *SQLRepository) Update(ctx context.Context, reminder Reminder, at time.Time) error {
	affected, err := r.queries.UpdateReminder(ctx, reminderssqlc.UpdateReminderParams{
		Title:       reminder.Title,
		Notes:       reminder.Notes,
		DueOn:       reminder.DueOn,
		Recurrence:  reminder.Recurrence,
		RepeatEvery: int64(reminder.RepeatEvery),
		LeadDays:    int64(reminder.LeadDays),
		AmountMinor: reminder.Amount,
		CategoryID:  nullInt(reminder.CategoryID),
		IsActive:    boolInt(reminder.IsActive),
		LastDoneOn: nullableString(
			reminder.LastDoneOn,
		),
		CompletedAt: nullableString(reminder.CompletedAt),
		UpdatedAt:   sqltime.Format(at),
		BudgetID:    reminder.BudgetID,
		PublicID:    reminder.PublicID,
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
	affected, err := r.queries.DeleteReminder(ctx, reminderssqlc.DeleteReminderParams{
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
	id, err := r.queries.CategoryRef(ctx, reminderssqlc.CategoryRefParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrCategoryNotFound
	}
	return id, err
}

func (r *SQLRepository) BudgetTimezone(ctx context.Context, budgetID int64) (string, error) {
	timezone, err := r.queries.BudgetTimezone(ctx, budgetID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return timezone, err
}

func (r *SQLRepository) ListSchedules(
	ctx context.Context,
	budgetID int64,
) ([]CalendarSchedule, error) {
	rows, err := r.queries.ListCalendarSchedules(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	result := make([]CalendarSchedule, 0, len(rows))
	for _, row := range rows {
		result = append(result, CalendarSchedule{
			PublicID: row.PublicID, Name: row.Name, Amount: row.AmountMinor,
			Memo: row.Memo, Frequency: row.Frequency, DueOn: row.DueOn,
			LastPostedOn:     nullString(row.LastPostedOn),
			AccountPublicID:  row.AccountPublicID,
			CategoryPublicID: nullString(row.CategoryPublicID),
			CategoryName:     nullString(row.CategoryName),
		})
	}
	return result, nil
}

func reminderFromListRow(row reminderssqlc.ListRemindersRow) Reminder {
	return Reminder{
		ID: row.ID, PublicID: row.PublicID, BudgetID: row.BudgetID,
		Title: row.Title, Notes: row.Notes, DueOn: row.DueOn,
		Recurrence: row.Recurrence, RepeatEvery: int(row.RepeatEvery),
		LeadDays: int(row.LeadDays), Amount: row.AmountMinor,
		CategoryID:       row.CategoryID.Int64,
		CategoryPublicID: nullString(row.CategoryPublicID),
		CategoryName:     nullString(row.CategoryName),
		IsActive:         row.IsActive == 1,
		LastDoneOn:       nullString(row.LastDoneOn), CompletedAt: nullString(row.CompletedAt),
	}
}

func reminderFromGetRow(row reminderssqlc.GetReminderRow) Reminder {
	return Reminder{
		ID: row.ID, PublicID: row.PublicID, BudgetID: row.BudgetID,
		Title: row.Title, Notes: row.Notes, DueOn: row.DueOn,
		Recurrence: row.Recurrence, RepeatEvery: int(row.RepeatEvery),
		LeadDays: int(row.LeadDays), Amount: row.AmountMinor,
		CategoryID:       row.CategoryID.Int64,
		CategoryPublicID: nullString(row.CategoryPublicID),
		CategoryName:     nullString(row.CategoryName),
		IsActive:         row.IsActive == 1,
		LastDoneOn:       nullString(row.LastDoneOn), CompletedAt: nullString(row.CompletedAt),
	}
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

func nullableString(value *string) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *value, Valid: true}
}

func boolInt(value bool) int64 {
	if value {
		return 1
	}
	return 0
}
