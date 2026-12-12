package schedules

import (
	"context"
	"time"
)

type MemoryRepository struct {
	schedules  []Schedule
	accounts   map[string]int64
	payees     map[string]int64
	categories map[string]int64
	posted     []string
	nextID     int64
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		accounts: make(map[string]int64), payees: make(map[string]int64),
		categories: make(map[string]int64),
	}
}

func (r *MemoryRepository) Seed(account, payee, category string) {
	r.nextID++
	r.accounts[account] = r.nextID
	r.payees[payee] = r.nextID
	r.categories[category] = r.nextID
}

func (r *MemoryRepository) Posted() []string { return r.posted }

func (r *MemoryRepository) List(_ context.Context, budgetID int64) ([]Schedule, error) {
	result := make([]Schedule, 0, len(r.schedules))
	for _, schedule := range r.schedules {
		if schedule.BudgetID == budgetID {
			result = append(result, schedule)
		}
	}
	return result, nil
}

func (r *MemoryRepository) Get(
	_ context.Context,
	budgetID int64,
	publicID string,
) (Schedule, error) {
	for _, schedule := range r.schedules {
		if schedule.BudgetID == budgetID && schedule.PublicID == publicID {
			return schedule, nil
		}
	}
	return Schedule{}, ErrNotFound
}

func (r *MemoryRepository) Create(
	_ context.Context,
	schedule Schedule,
	_ time.Time,
) (Schedule, error) {
	r.nextID++
	schedule.ID = r.nextID
	r.schedules = append(r.schedules, schedule)
	return schedule, nil
}

func (r *MemoryRepository) Update(_ context.Context, schedule Schedule, _ time.Time) error {
	for index := range r.schedules {
		if r.schedules[index].ID == schedule.ID {
			r.schedules[index] = schedule
			return nil
		}
	}
	return ErrNotFound
}

func (r *MemoryRepository) Delete(_ context.Context, budgetID int64, publicID string) error {
	for index, schedule := range r.schedules {
		if schedule.BudgetID == budgetID && schedule.PublicID == publicID {
			r.schedules = append(r.schedules[:index], r.schedules[index+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

func (r *MemoryRepository) AccountID(_ context.Context, _ int64, publicID string) (int64, error) {
	id, ok := r.accounts[publicID]
	if !ok {
		return 0, ErrAccountNotFound
	}
	return id, nil
}

func (r *MemoryRepository) PayeeID(_ context.Context, _ int64, publicID string) (int64, error) {
	id, ok := r.payees[publicID]
	if !ok {
		return 0, ErrPayeeNotFound
	}
	return id, nil
}

func (r *MemoryRepository) CategoryID(_ context.Context, _ int64, publicID string) (int64, error) {
	id, ok := r.categories[publicID]
	if !ok {
		return 0, ErrCategoryNotFound
	}
	return id, nil
}

func (r *MemoryRepository) Post(
	_ context.Context,
	schedule Schedule,
	occurredOn string,
	_ time.Time,
) (string, error) {
	for index := range r.schedules {
		if r.schedules[index].ID != schedule.ID {
			continue
		}
		month := occurredOn[:7]
		r.schedules[index].LastPostedOn = &occurredOn
		r.schedules[index].PostedMonth = &month
		r.posted = append(r.posted, occurredOn)
		return "posted-" + occurredOn, nil
	}
	return "", ErrNotFound
}
