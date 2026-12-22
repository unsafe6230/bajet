package reminders

import (
	"context"
	"time"
)

type MemoryRepository struct {
	reminders    []Reminder
	categories   map[string]int64
	categoryByID map[int64]string
	timezone     string
	schedules    []CalendarSchedule
	nextID       int64
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		categories:   make(map[string]int64),
		categoryByID: make(map[int64]string),
		timezone:     "Asia/Jakarta",
	}
}

func (r *MemoryRepository) SeedCategory(publicID string) int64 {
	r.nextID++
	r.categories[publicID] = r.nextID
	r.categoryByID[r.nextID] = publicID
	return r.nextID
}

func (r *MemoryRepository) SeedSchedules(items ...CalendarSchedule) {
	r.schedules = append(r.schedules, items...)
}

func (r *MemoryRepository) List(_ context.Context, budgetID int64) ([]Reminder, error) {
	result := make([]Reminder, 0, len(r.reminders))
	for _, reminder := range r.reminders {
		if reminder.BudgetID == budgetID {
			result = append(result, r.enrich(reminder))
		}
	}
	return result, nil
}

func (r *MemoryRepository) Get(
	_ context.Context,
	budgetID int64,
	publicID string,
) (Reminder, error) {
	for _, reminder := range r.reminders {
		if reminder.BudgetID == budgetID && reminder.PublicID == publicID {
			return r.enrich(reminder), nil
		}
	}
	return Reminder{}, ErrNotFound
}

func (r *MemoryRepository) Create(
	_ context.Context,
	reminder Reminder,
	_ time.Time,
) (Reminder, error) {
	r.nextID++
	reminder.ID = r.nextID
	r.reminders = append(r.reminders, reminder)
	return r.enrich(reminder), nil
}

func (r *MemoryRepository) Update(_ context.Context, reminder Reminder, _ time.Time) error {
	for index := range r.reminders {
		if r.reminders[index].ID == reminder.ID {
			r.reminders[index] = r.enrich(reminder)
			return nil
		}
	}
	return ErrNotFound
}

func (r *MemoryRepository) Delete(_ context.Context, budgetID int64, publicID string) error {
	for index, reminder := range r.reminders {
		if reminder.BudgetID == budgetID && reminder.PublicID == publicID {
			r.reminders = append(r.reminders[:index], r.reminders[index+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

func (r *MemoryRepository) CategoryID(_ context.Context, _ int64, publicID string) (int64, error) {
	id, ok := r.categories[publicID]
	if !ok {
		return 0, ErrCategoryNotFound
	}
	return id, nil
}

func (r *MemoryRepository) BudgetTimezone(_ context.Context, _ int64) (string, error) {
	return r.timezone, nil
}

func (r *MemoryRepository) ListSchedules(_ context.Context, _ int64) ([]CalendarSchedule, error) {
	return append([]CalendarSchedule(nil), r.schedules...), nil
}

func (r *MemoryRepository) enrich(reminder Reminder) Reminder {
	if reminder.CategoryID <= 0 {
		reminder.CategoryPublicID = nil
		reminder.CategoryName = nil
		return reminder
	}
	if publicID, ok := r.categoryByID[reminder.CategoryID]; ok {
		name := publicID
		reminder.CategoryPublicID = &publicID
		reminder.CategoryName = &name
	}
	return reminder
}
