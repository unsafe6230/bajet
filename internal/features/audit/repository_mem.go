package audit

import (
	"context"
	"sort"
	"sync"
)

// MemoryRepository is the in-memory stand-in used by service tests.
type MemoryRepository struct {
	mu     sync.Mutex
	events []Event
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{}
}

func (r *MemoryRepository) Insert(_ context.Context, event Event, detail string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	event.DetailText = detail
	r.events = append(r.events, event)
	return nil
}

func (r *MemoryRepository) List(
	_ context.Context,
	budgetID int64,
	action string,
	limit, offset int,
) ([]Event, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	matched := make([]Event, 0, len(r.events))
	for _, event := range r.events {
		if event.BudgetID == nil || *event.BudgetID != budgetID {
			continue
		}
		if action != "" && event.Action != action {
			continue
		}
		matched = append(matched, event)
	}
	sort.SliceStable(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	if offset >= len(matched) {
		return nil, nil
	}
	end := offset + limit
	if end > len(matched) {
		end = len(matched)
	}
	return matched[offset:end], nil
}

func (r *MemoryRepository) Count(_ context.Context, budgetID int64, action string) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var total int64
	for _, event := range r.events {
		if event.BudgetID == nil || *event.BudgetID != budgetID {
			continue
		}
		if action != "" && event.Action != action {
			continue
		}
		total++
	}
	return total, nil
}

func (r *MemoryRepository) DefaultBudget(_ context.Context, _ int64) (int64, error) {
	return 0, nil
}
