package setup

import (
	"context"
	"sync"
)

// MemoryRepository keeps the installed flag in memory for tests.
type MemoryRepository struct {
	mu          sync.Mutex
	initialized bool
	last        Initialized
}

func NewMemoryRepository() *MemoryRepository { return &MemoryRepository{} }

func (r *MemoryRepository) CountUsers(_ context.Context) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.initialized {
		return 1, nil
	}
	return 0, nil
}

func (r *MemoryRepository) Initialize(_ context.Context, input Input) (Initialized, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.initialized {
		return Initialized{}, ErrAlreadyInitialized
	}
	r.initialized = true
	r.last = Initialized{
		UserID:       1,
		UserPublicID: input.UserPublicID,
		Username:     input.Username,
		DisplayName:  input.DisplayName,
		Locale:       input.Locale,
		BudgetID:     1,
		BudgetPublic: input.BudgetPublicID,
		BudgetName:   input.BudgetName,
		Currency:     input.Currency,
		Timezone:     input.Timezone,
		FirstMonth:   input.FirstMonth,
	}
	return r.last, nil
}
