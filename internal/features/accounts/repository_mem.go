package accounts

import (
	"context"
	"fmt"
	"time"

	"bajet/internal/pkg/publicid"
	"bajet/internal/platform/money"
)

// MemoryRepository is the substrate for service tests and simulations.
type MemoryRepository struct {
	accounts        []Account
	balances        map[int64]money.Amount
	reconciliations []Reconciliation
	adjustments     map[int64]money.Amount
	nextID          int64
	nextAdjustment  int64
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		balances:    make(map[int64]money.Amount),
		adjustments: make(map[int64]money.Amount),
	}
}

// PutTransaction adjusts an account balance the way a posted transaction
// would. Tests use it to create a non-zero balance before reconciling.
func (r *MemoryRepository) PutTransaction(accountID int64, amount money.Amount, _ string) {
	next, err := r.balances[accountID].Add(amount)
	if err != nil {
		panic(err)
	}
	r.balances[accountID] = next
}

func (r *MemoryRepository) List(_ context.Context, budgetID int64) ([]Account, error) {
	result := make([]Account, 0, len(r.accounts))
	for _, account := range r.accounts {
		if account.BudgetID == budgetID {
			account.Balance = r.balances[account.ID]
			result = append(result, account)
		}
	}
	return result, nil
}

func (r *MemoryRepository) Get(
	_ context.Context,
	budgetID int64,
	publicID string,
) (Account, error) {
	for _, account := range r.accounts {
		if account.BudgetID == budgetID && account.PublicID == publicID {
			account.Balance = r.balances[account.ID]
			return account, nil
		}
	}
	return Account{}, ErrNotFound
}

func (r *MemoryRepository) Create(
	_ context.Context,
	account Account,
	_ time.Time,
) (Account, error) {
	r.nextID++
	account.ID = r.nextID
	r.accounts = append(r.accounts, account)
	r.balances[account.ID] = account.OpeningBalance
	account.Balance = account.OpeningBalance
	return account, nil
}

func (r *MemoryRepository) Update(_ context.Context, account Account, _ time.Time) error {
	for index := range r.accounts {
		if r.accounts[index].ID == account.ID {
			r.accounts[index] = account
			return nil
		}
	}
	return ErrNotFound
}

func (r *MemoryRepository) Delete(_ context.Context, budgetID int64, publicID string) error {
	for index, account := range r.accounts {
		if account.BudgetID == budgetID && account.PublicID == publicID {
			r.accounts = append(r.accounts[:index], r.accounts[index+1:]...)
			delete(r.balances, account.ID)
			return nil
		}
	}
	return ErrNotFound
}

func (r *MemoryRepository) BalanceAt(
	_ context.Context,
	accountID int64,
	_ string,
) (money.Amount, error) {
	return r.balances[accountID], nil
}

func (r *MemoryRepository) MarkReconciled(_ context.Context, _ int64, _ string, _ time.Time) error {
	return nil
}

func (r *MemoryRepository) FindReconciliation(
	_ context.Context,
	accountID int64,
	on string,
	balance money.Amount,
) (Reconciliation, bool, error) {
	for _, entry := range r.reconciliations {
		if entry.ReconciledOn == on && entry.StatementBalance == balance {
			_ = accountID
			return entry, true, nil
		}
	}
	return Reconciliation{}, false, nil
}

func (r *MemoryRepository) CreateReconciliation(
	_ context.Context,
	_ int64,
	_ int64,
	on string,
	balance money.Amount,
	at time.Time,
) (Reconciliation, error) {
	id, err := publicid.New()
	if err != nil {
		return Reconciliation{}, err
	}
	r.nextID++
	entry := Reconciliation{
		ID: r.nextID, PublicID: id, ReconciledOn: on, StatementBalance: balance,
		CreatedAt: at.UTC().Format(time.RFC3339),
	}
	r.reconciliations = append(r.reconciliations, entry)
	return entry, nil
}

func (r *MemoryRepository) SetAdjustment(
	_ context.Context,
	reconciliationID int64,
	transactionPublicID string,
) error {
	for index := range r.reconciliations {
		if r.reconciliations[index].ID == reconciliationID {
			r.reconciliations[index].AdjustmentID = &transactionPublicID
			return nil
		}
	}
	return ErrNotFound
}

func (r *MemoryRepository) AdjustmentCategory(
	_ context.Context,
	_ int64,
	_ time.Time,
) (int64, error) {
	return 1, nil
}

func (r *MemoryRepository) CreateAdjustment(
	_ context.Context,
	_ int64,
	accountID, _ int64,
	_ int64,
	_ string,
	amount money.Amount,
	_ time.Time,
) (string, error) {
	r.nextAdjustment++
	r.adjustments[r.nextAdjustment] = amount
	next, err := r.balances[accountID].Add(amount)
	if err != nil {
		return "", err
	}
	r.balances[accountID] = next
	return fmt.Sprintf("adjustment-%d", r.nextAdjustment), nil
}

func (r *MemoryRepository) EnsurePaymentCategory(
	_ context.Context,
	_, _ int64,
	_ string,
	_ time.Time,
) (int64, error) {
	return 0, nil
}
