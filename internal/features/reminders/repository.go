package reminders

import (
	"context"
	"time"
)

type Repository interface {
	List(ctx context.Context, budgetID int64) ([]Reminder, error)
	Get(ctx context.Context, budgetID int64, publicID string) (Reminder, error)
	Create(ctx context.Context, reminder Reminder, at time.Time) (Reminder, error)
	Update(ctx context.Context, reminder Reminder, at time.Time) error
	Delete(ctx context.Context, budgetID int64, publicID string) error
	CategoryID(ctx context.Context, budgetID int64, publicID string) (int64, error)
	BudgetTimezone(ctx context.Context, budgetID int64) (string, error)
	ListSchedules(ctx context.Context, budgetID int64) ([]CalendarSchedule, error)
}
