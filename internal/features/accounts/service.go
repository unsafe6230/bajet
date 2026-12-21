package accounts

import (
	"context"
	"strings"
	"time"

	"bajet/internal/pkg/publicid"
	"bajet/internal/platform/clock"
	"bajet/internal/platform/money"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository, now func() time.Time) *Service {
	if now == nil {
		now = clock.System
	}
	return &Service{repo: repo, now: now}
}

func (s *Service) List(ctx context.Context, budgetID int64) ([]Account, error) {
	return s.repo.List(ctx, budgetID)
}

func (s *Service) Get(ctx context.Context, budgetID int64, publicID string) (Account, error) {
	return s.repo.Get(ctx, budgetID, strings.TrimSpace(publicID))
}

func (s *Service) Create(
	ctx context.Context,
	budgetID, userID int64,
	request CreateRequest,
) (Account, error) {
	name := strings.TrimSpace(request.Name)
	if name == "" || len(name) > nameLengthMax || !validKind(request.Kind) {
		return Account{}, ErrInvalid
	}
	opening, err := parseAmount(request.OpeningBalance)
	if err != nil {
		return Account{}, ErrInvalid
	}
	id, err := publicid.New()
	if err != nil {
		return Account{}, err
	}
	onBudget := defaultOnBudget(request.Kind)
	if request.IsOnBudget != nil {
		onBudget = *request.IsOnBudget
	}
	account := Account{
		PublicID:       id,
		BudgetID:       budgetID,
		Name:           name,
		Kind:           request.Kind,
		OpeningBalance: opening,
		IsOnBudget:     onBudget,
		SortOrder:      request.SortOrder,
	}
	created, err := s.repo.Create(ctx, account, s.now().UTC())
	if err != nil {
		return Account{}, err
	}
	created.Balance = opening
	if created.Kind == "credit_card" {
		if _, err := s.repo.EnsurePaymentCategory(
			ctx, budgetID, created.ID, created.Name, s.now().UTC(),
		); err != nil {
			return Account{}, err
		}
	}
	return created, nil
}

func (s *Service) Update(
	ctx context.Context,
	budgetID int64,
	publicID string,
	request UpdateRequest,
) (Account, error) {
	account, err := s.repo.Get(ctx, budgetID, strings.TrimSpace(publicID))
	if err != nil {
		return Account{}, err
	}
	if err := applyUpdate(&account, request); err != nil {
		return Account{}, err
	}
	closed := account.IsClosed
	if closed && account.Balance != 0 {
		return Account{}, ErrAccountHasBalance
	}
	if err := s.repo.Update(ctx, account, s.now().UTC()); err != nil {
		return Account{}, err
	}
	return s.repo.Get(ctx, budgetID, account.PublicID)
}

func applyUpdate(account *Account, request UpdateRequest) error {
	if err := applyIdentity(account, request); err != nil {
		return err
	}
	return applyOpening(account, request.OpeningBalance)
}

func applyIdentity(account *Account, request UpdateRequest) error {
	if request.Name != nil {
		name := strings.TrimSpace(*request.Name)
		if name == "" || len(name) > nameLengthMax {
			return ErrInvalid
		}
		account.Name = name
	}
	if request.Kind != nil {
		if !validKind(*request.Kind) {
			return ErrInvalid
		}
		account.Kind = *request.Kind
	}
	if request.IsOnBudget != nil {
		account.IsOnBudget = *request.IsOnBudget
	}
	if request.IsClosed != nil {
		account.IsClosed = *request.IsClosed
	}
	if request.SortOrder != nil {
		account.SortOrder = *request.SortOrder
	}
	return nil
}

func applyOpening(account *Account, raw *string) error {
	if raw == nil {
		return nil
	}
	opening, err := parseAmount(*raw)
	if err != nil {
		return ErrInvalid
	}
	delta, err := opening.Sub(account.OpeningBalance)
	if err != nil {
		return ErrInvalid
	}
	next, err := account.Balance.Add(delta)
	if err != nil {
		return ErrInvalid
	}
	account.Balance = next
	account.OpeningBalance = opening
	return nil
}

func (s *Service) Delete(ctx context.Context, budgetID int64, publicID string) error {
	return s.repo.Delete(ctx, budgetID, strings.TrimSpace(publicID))
}

func (s *Service) Reconcile(
	ctx context.Context,
	budgetID, userID int64,
	accountPublicID string,
	request ReconcileRequest,
) (Reconciliation, error) {
	account, err := s.repo.Get(ctx, budgetID, strings.TrimSpace(accountPublicID))
	if err != nil {
		return Reconciliation{}, err
	}
	on := strings.TrimSpace(request.ReconciledOn)
	if !datePattern.MatchString(on) {
		return Reconciliation{}, ErrInvalid
	}
	statement, err := money.ParsePlain(strings.TrimSpace(request.StatementBalance))
	if err != nil {
		return Reconciliation{}, ErrInvalid
	}
	existing, found, err := s.repo.FindReconciliation(ctx, account.ID, on, statement)
	if err != nil {
		return Reconciliation{}, err
	}
	if found {
		return existing, nil
	}
	at := s.now().UTC()
	current, err := s.repo.BalanceAt(ctx, account.ID, on)
	if err != nil {
		return Reconciliation{}, err
	}
	if err := s.repo.MarkReconciled(ctx, account.ID, on, at); err != nil {
		return Reconciliation{}, err
	}
	diff, err := statement.Sub(current)
	if err != nil {
		return Reconciliation{}, err
	}
	adjustment, err := s.adjustment(ctx, budgetID, account.ID, userID, on, diff, at)
	if err != nil {
		return Reconciliation{}, err
	}
	created, err := s.repo.CreateReconciliation(ctx, budgetID, account.ID, on, statement, at)
	if err != nil {
		return Reconciliation{}, err
	}
	if adjustment != nil {
		if err := s.repo.SetAdjustment(ctx, created.ID, *adjustment); err != nil {
			return Reconciliation{}, err
		}
		created.AdjustmentID = adjustment
	}
	return created, nil
}

func (s *Service) adjustment(
	ctx context.Context,
	budgetID, accountID, userID int64,
	on string,
	diff money.Amount,
	at time.Time,
) (*string, error) {
	if diff == 0 {
		return nil, nil
	}
	categoryID, err := s.repo.AdjustmentCategory(ctx, budgetID, at)
	if err != nil {
		return nil, err
	}
	id, err := s.repo.CreateAdjustment(ctx, budgetID, accountID, categoryID, userID, on, diff, at)
	if err != nil {
		return nil, err
	}
	return &id, nil
}
