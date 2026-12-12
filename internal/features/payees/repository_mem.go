package payees

import (
	"context"
	"strings"
	"time"
)

type MemoryRepository struct {
	payees []Payee
	nextID int64
}

func NewMemoryRepository() *MemoryRepository { return &MemoryRepository{} }

func (r *MemoryRepository) List(_ context.Context, budgetID int64) ([]Payee, error) {
	result := make([]Payee, 0, len(r.payees))
	for _, payee := range r.payees {
		if payee.BudgetID == budgetID {
			result = append(result, payee)
		}
	}
	return result, nil
}

func (r *MemoryRepository) Get(_ context.Context, budgetID int64, publicID string) (Payee, error) {
	for _, payee := range r.payees {
		if payee.BudgetID == budgetID && payee.PublicID == publicID {
			return payee, nil
		}
	}
	return Payee{}, ErrNotFound
}

func (r *MemoryRepository) FindByName(
	_ context.Context,
	budgetID int64,
	name string,
) (Payee, error) {
	for _, payee := range r.payees {
		if payee.BudgetID == budgetID && strings.EqualFold(payee.Name, name) {
			return payee, nil
		}
	}
	return Payee{}, ErrNotFound
}

func (r *MemoryRepository) Create(_ context.Context, payee Payee, _ time.Time) (Payee, error) {
	r.nextID++
	payee.ID = r.nextID
	r.payees = append(r.payees, payee)
	return payee, nil
}

func (r *MemoryRepository) Update(_ context.Context, payee Payee, _ time.Time) error {
	for index := range r.payees {
		if r.payees[index].ID == payee.ID {
			r.payees[index] = payee
			return nil
		}
	}
	return ErrNotFound
}

func (r *MemoryRepository) Delete(_ context.Context, budgetID int64, publicID string) error {
	for index, payee := range r.payees {
		if payee.BudgetID == budgetID && payee.PublicID == publicID {
			r.payees = append(r.payees[:index], r.payees[index+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

func (r *MemoryRepository) CategoryID(_ context.Context, _ int64, publicID string) (int64, error) {
	if publicID == "" {
		return 0, nil
	}
	return 1, nil
}
