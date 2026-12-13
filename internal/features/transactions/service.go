package transactions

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

func (s *Service) List(
	ctx context.Context,
	budgetID int64,
	query ListQuery,
) ([]Transaction, Page, error) {
	normalizePage(&query)
	if query.AccountPublicID != "" {
		ref, err := s.repo.Account(ctx, budgetID, query.AccountPublicID)
		if err != nil {
			return nil, Page{}, ErrAccountNotFound
		}
		query.AccountID = &ref.ID
	}
	if query.CategoryPublicID != "" {
		id, err := s.repo.CategoryID(ctx, budgetID, query.CategoryPublicID)
		if err != nil {
			return nil, Page{}, ErrCategoryNotFound
		}
		query.CategoryID = &id
	}
	items, total, err := s.repo.List(ctx, budgetID, query)
	if err != nil {
		return nil, Page{}, err
	}
	return items, Page{
		Page: query.Page, PerPage: query.PerPage, Total: total,
		HasNext: int64(query.Page*query.PerPage) < total,
	}, nil
}

func (s *Service) Get(ctx context.Context, budgetID int64, publicID string) (Transaction, error) {
	return s.repo.Get(ctx, budgetID, strings.TrimSpace(publicID))
}

func (s *Service) Create(
	ctx context.Context,
	budgetID, userID int64,
	request CreateRequest,
) (Transaction, error) {
	return s.create(ctx, s.repo, budgetID, userID, request, "manual")
}

// CreateFromImport is Create with the import source. The import slice owns the
// unit of work, so it passes a repository bound to its transaction instead of
// letting each row begin its own.
func (s *Service) CreateFromImport(
	ctx context.Context,
	budgetID, userID int64,
	request CreateRequest,
) (Transaction, error) {
	return s.create(ctx, s.repo, budgetID, userID, request, "import")
}

func (s *Service) WithRepository(repo Repository) *Service {
	return &Service{repo: repo, now: s.now}
}

func (s *Service) create(
	ctx context.Context,
	repo Repository,
	budgetID, userID int64,
	request CreateRequest,
	source string,
) (Transaction, error) {
	if !datePattern.MatchString(request.OccurredOn) {
		return Transaction{}, ErrInvalidDate
	}
	account, err := repo.Account(ctx, budgetID, request.AccountPublicID)
	if err != nil {
		return Transaction{}, ErrAccountNotFound
	}
	state := request.State
	if state == "" {
		state = "uncleared"
	}
	if !validState(state) {
		return Transaction{}, ErrInvalidState
	}
	splits, amount, err := s.buildSplits(ctx, budgetID, request.Amount, request.Splits)
	if err != nil {
		return Transaction{}, err
	}
	categoryID, err := s.category(ctx, budgetID, request.CategoryPublicID)
	if err != nil {
		return Transaction{}, err
	}
	if len(splits) > 0 && categoryID > 0 {
		return Transaction{}, ErrInvalid
	}
	payeeID, err := s.payee(ctx, budgetID, request.PayeePublicID)
	if err != nil {
		return Transaction{}, err
	}
	id, err := publicid.New()
	if err != nil {
		return Transaction{}, err
	}
	created, err := repo.Create(ctx, NewTransaction{
		PublicID: id, BudgetID: budgetID, AccountID: account.ID, PayeeID: payeeID,
		CategoryID: categoryID, OccurredOn: request.OccurredOn, Amount: amount,
		Memo: request.Memo, State: state, Source: source, CreatedBy: userID,
		Splits: splits,
	}, s.now().UTC())
	if err != nil {
		return Transaction{}, err
	}
	if payeeID > 0 && categoryID > 0 {
		if err := repo.SetPayeeLastCategory(
			ctx, budgetID, payeeID, categoryID, s.now().UTC(),
		); err != nil {
			return Transaction{}, err
		}
	}
	return repo.Get(ctx, budgetID, created.PublicID)
}

func (s *Service) Update(
	ctx context.Context,
	budgetID int64,
	publicID string,
	request UpdateRequest,
) (Transaction, error) {
	existing, err := s.repo.Get(ctx, budgetID, strings.TrimSpace(publicID))
	if err != nil {
		return Transaction{}, err
	}
	if existing.TransferGroupID != nil {
		return s.updateTransfer(ctx, budgetID, existing, request)
	}
	merged, err := mergeUpdate(existing, request)
	if err != nil {
		return Transaction{}, err
	}
	if err := s.resolveRefs(ctx, budgetID, &merged, request); err != nil {
		return Transaction{}, err
	}
	input, err := s.updateInput(ctx, budgetID, existing, merged, request)
	if err != nil {
		return Transaction{}, err
	}
	if _, err := s.repo.Update(ctx, budgetID, input, s.now().UTC()); err != nil {
		return Transaction{}, err
	}
	if merged.PayeeID > 0 && merged.CategoryID > 0 {
		if err := s.repo.SetPayeeLastCategory(
			ctx, budgetID, merged.PayeeID, merged.CategoryID, s.now().UTC(),
		); err != nil {
			return Transaction{}, err
		}
	}
	return s.repo.Get(ctx, budgetID, existing.PublicID)
}

func (s *Service) resolveRefs(
	ctx context.Context,
	budgetID int64,
	merged *Transaction,
	request UpdateRequest,
) error {
	if request.AccountPublicID != nil {
		account, err := s.repo.Account(ctx, budgetID, *request.AccountPublicID)
		if err != nil {
			return ErrAccountNotFound
		}
		merged.AccountID = account.ID
	}
	if request.CategoryPublicID != nil {
		categoryID, err := s.category(ctx, budgetID, *request.CategoryPublicID)
		if err != nil {
			return err
		}
		merged.CategoryID = categoryID
	}
	if request.PayeePublicID == nil {
		return nil
	}
	payeeID, err := s.payee(ctx, budgetID, *request.PayeePublicID)
	if err != nil {
		return err
	}
	merged.PayeeID = payeeID
	return nil
}

func (s *Service) Delete(ctx context.Context, budgetID int64, publicID string) error {
	existing, err := s.repo.Get(ctx, budgetID, strings.TrimSpace(publicID))
	if err != nil {
		return err
	}
	if existing.TransferGroupID != nil {
		return s.repo.TransferDelete(ctx, budgetID, *existing.TransferGroupID, s.now().UTC())
	}
	return s.repo.Delete(ctx, budgetID, existing.PublicID, s.now().UTC())
}

func (s *Service) Transfer(
	ctx context.Context,
	budgetID, userID int64,
	request TransferRequest,
) ([]Transaction, error) {
	if !datePattern.MatchString(request.OccurredOn) {
		return nil, ErrInvalidDate
	}
	if request.FromAccountPublicID == request.ToAccountPublicID {
		return nil, ErrSameAccount
	}
	amount, err := parseAmount(request.Amount)
	if err != nil {
		return nil, ErrInvalid
	}
	if amount <= 0 {
		return nil, ErrAmountZero
	}
	from, err := s.repo.Account(ctx, budgetID, request.FromAccountPublicID)
	if err != nil {
		return nil, ErrForeignAccount
	}
	to, err := s.repo.Account(ctx, budgetID, request.ToAccountPublicID)
	if err != nil {
		return nil, ErrForeignAccount
	}
	categoryID := int64(0)
	if strings.TrimSpace(request.CategoryPublicID) != "" {
		if to.Kind != "credit_card" {
			return nil, ErrCategoryOnlyForCardPayment
		}
		categoryID, err = s.repo.CategoryID(ctx, budgetID, request.CategoryPublicID)
		if err != nil {
			return nil, ErrCategoryNotFound
		}
	}
	group, err := publicid.New()
	if err != nil {
		return nil, err
	}
	outID, err := publicid.New()
	if err != nil {
		return nil, err
	}
	inID, err := publicid.New()
	if err != nil {
		return nil, err
	}
	return s.repo.TransferCreate(ctx, TransferInput{
		PublicIDs: [2]string{outID, inID}, BudgetID: budgetID,
		FromAccountID: from.ID, ToAccountID: to.ID, CategoryID: categoryID,
		Amount: amount, OccurredOn: request.OccurredOn, Memo: request.Memo,
		GroupID: group, CreatedBy: userID,
	}, s.now().UTC())
}

func (s *Service) updateTransfer(
	ctx context.Context,
	budgetID int64,
	existing Transaction,
	request UpdateRequest,
) (Transaction, error) {
	occurredOn := existing.OccurredOn
	if request.OccurredOn != nil {
		if !datePattern.MatchString(*request.OccurredOn) {
			return Transaction{}, ErrInvalidDate
		}
		occurredOn = *request.OccurredOn
	}
	memo := existing.Memo
	if request.Memo != nil {
		memo = *request.Memo
	}
	state := existing.State
	if request.State != nil {
		if !validState(*request.State) {
			return Transaction{}, ErrInvalidState
		}
		state = *request.State
	}
	magnitude := existing.Amount.Abs()
	if request.Amount != nil {
		parsed, err := parseAmount(*request.Amount)
		if err != nil {
			return Transaction{}, ErrInvalid
		}
		magnitude = parsed.Abs()
	}
	if magnitude == 0 {
		return Transaction{}, ErrAmountZero
	}
	if err := s.repo.TransferUpdate(
		ctx, budgetID, *existing.TransferGroupID, occurredOn, memo, state, magnitude,
		s.now().UTC(),
	); err != nil {
		return Transaction{}, err
	}
	return s.repo.Get(ctx, budgetID, existing.PublicID)
}

func mergeUpdate(existing Transaction, request UpdateRequest) (Transaction, error) {
	merged := existing
	if request.OccurredOn != nil {
		if !datePattern.MatchString(*request.OccurredOn) {
			return Transaction{}, ErrInvalidDate
		}
		merged.OccurredOn = *request.OccurredOn
	}
	if request.Memo != nil {
		merged.Memo = *request.Memo
	}
	if request.State != nil {
		if !validState(*request.State) {
			return Transaction{}, ErrInvalidState
		}
		merged.State = *request.State
	}
	if request.Amount != nil {
		amount, err := parseAmount(*request.Amount)
		if err != nil {
			return Transaction{}, ErrInvalid
		}
		if amount == 0 {
			return Transaction{}, ErrAmountZero
		}
		merged.Amount = amount
	}
	return merged, nil
}

func (s *Service) updateInput(
	ctx context.Context,
	budgetID int64,
	existing, merged Transaction,
	request UpdateRequest,
) (UpdateInput, error) {
	input := UpdateInput{
		PublicID: existing.PublicID, AccountID: merged.AccountID,
		PayeeID: merged.PayeeID, CategoryID: merged.CategoryID,
		OccurredOn: merged.OccurredOn, Amount: merged.Amount, Memo: merged.Memo,
		State: merged.State,
	}
	if request.Splits == nil {
		return keepSplits(input, existing, merged)
	}
	splits, amount, err := s.buildSplits(ctx, budgetID, merged.Amount.String(), *request.Splits)
	if err != nil {
		return UpdateInput{}, err
	}
	if len(splits) > 0 && merged.CategoryID > 0 {
		return UpdateInput{}, ErrInvalid
	}
	if len(splits) == 0 && merged.CategoryID == 0 {
		return UpdateInput{}, ErrSplitNeedsCategory
	}
	input.ReplaceSplits = true
	input.Splits = splits
	input.Amount = amount
	return input, nil
}

func keepSplits(input UpdateInput, existing, merged Transaction) (UpdateInput, error) {
	if len(existing.Splits) == 0 {
		return input, nil
	}
	sum, err := splitSum(existing.Splits)
	if err != nil {
		return UpdateInput{}, err
	}
	if sum != merged.Amount {
		return UpdateInput{}, ErrSplitMismatch
	}
	if merged.CategoryID > 0 {
		return UpdateInput{}, ErrInvalid
	}
	return input, nil
}

func (s *Service) buildSplits(
	ctx context.Context,
	budgetID int64,
	rawAmount string,
	requests []SplitRequest,
) ([]NewSplit, money.Amount, error) {
	if len(requests) == 0 {
		amount, err := parseAmount(rawAmount)
		if err != nil || amount == 0 {
			return nil, 0, ErrAmountZero
		}
		return nil, amount, nil
	}
	splits := make([]NewSplit, 0, len(requests))
	var total money.Amount
	for _, request := range requests {
		split, err := s.buildSplit(ctx, budgetID, request)
		if err != nil {
			return nil, 0, err
		}
		next, err := total.Add(split.Amount)
		if err != nil {
			return nil, 0, ErrInvalid
		}
		total = next
		splits = append(splits, split)
	}
	amount, err := parseAmount(rawAmount)
	if err != nil {
		return nil, 0, ErrInvalid
	}
	if amount != total {
		return nil, 0, ErrSplitMismatch
	}
	return splits, total, nil
}

func (s *Service) buildSplit(
	ctx context.Context,
	budgetID int64,
	request SplitRequest,
) (NewSplit, error) {
	if strings.TrimSpace(request.CategoryPublicID) == "" {
		return NewSplit{}, ErrSplitNeedsCategory
	}
	categoryID, err := s.category(ctx, budgetID, request.CategoryPublicID)
	if err != nil {
		return NewSplit{}, err
	}
	amount, err := parseAmount(request.Amount)
	if err != nil {
		return NewSplit{}, ErrInvalid
	}
	if amount == 0 {
		return NewSplit{}, ErrAmountZero
	}
	return NewSplit{CategoryID: categoryID, Amount: amount, Memo: request.Memo}, nil
}

func splitSum(splits []Split) (money.Amount, error) {
	var total money.Amount
	for _, split := range splits {
		next, err := total.Add(split.Amount)
		if err != nil {
			return 0, err
		}
		total = next
	}
	return total, nil
}

func (s *Service) category(ctx context.Context, budgetID int64, publicID string) (int64, error) {
	if strings.TrimSpace(publicID) == "" {
		return 0, nil
	}
	id, err := s.repo.CategoryID(ctx, budgetID, publicID)
	if err != nil {
		return 0, ErrCategoryNotFound
	}
	return id, nil
}

func (s *Service) payee(ctx context.Context, budgetID int64, publicID string) (int64, error) {
	if strings.TrimSpace(publicID) == "" {
		return 0, nil
	}
	id, err := s.repo.PayeeID(ctx, budgetID, publicID)
	if err != nil {
		return 0, ErrPayeeNotFound
	}
	return id, nil
}

func normalizePage(query *ListQuery) {
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PerPage < 1 {
		query.PerPage = defaultPerPage
	}
	if query.PerPage > maxPerPage {
		query.PerPage = maxPerPage
	}
}
