package transactions

import (
	"context"
	"sort"
	"time"

	"bajet/internal/platform/money"
)

type memAccount struct {
	publicID string
	kind     string
	opening  money.Amount
}

// MemoryRepository is the ledger model used by service tests, property suites,
// and the dstsim run. It keeps the same invariants the SQL schema keeps.
type MemoryRepository struct {
	rows       []Transaction
	deleted    map[int64]bool
	splits     map[int64][]Split
	accounts   map[int64]memAccount
	accountIDs map[string]int64
	categories map[string]int64
	payees     map[string]int64
	nextID     int64
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		deleted:    make(map[int64]bool),
		splits:     make(map[int64][]Split),
		accounts:   make(map[int64]memAccount),
		accountIDs: make(map[string]int64),
		categories: make(map[string]int64),
		payees:     make(map[string]int64),
	}
}

func (r *MemoryRepository) AddAccount(publicID string, opening money.Amount) int64 {
	return r.AddAccountKind(publicID, "checking", opening)
}

func (r *MemoryRepository) AddAccountKind(
	publicID, kind string,
	opening money.Amount,
) int64 {
	r.nextID++
	r.accounts[r.nextID] = memAccount{publicID: publicID, kind: kind, opening: opening}
	r.accountIDs[publicID] = r.nextID
	return r.nextID
}

func (r *MemoryRepository) AddCategory(publicID string) int64 {
	r.nextID++
	r.categories[publicID] = r.nextID
	return r.nextID
}

func (r *MemoryRepository) AddPayee(publicID string) int64 {
	r.nextID++
	r.payees[publicID] = r.nextID
	return r.nextID
}

// Balance is the invariant the property suite asserts: opening plus every
// top-level, non-deleted row, transfers included.
func (r *MemoryRepository) Balance(accountID int64) money.Amount {
	total := r.accounts[accountID].opening
	for _, row := range r.rows {
		if row.AccountID != accountID || r.deleted[row.ID] || row.Source == "split-child" {
			continue
		}
		next, err := total.Add(row.Amount)
		if err != nil {
			panic(err)
		}
		total = next
	}
	return total
}

func (r *MemoryRepository) Opening(accountID int64) money.Amount {
	return r.accounts[accountID].opening
}

func (r *MemoryRepository) Rows() []Transaction {
	result := make([]Transaction, 0, len(r.rows))
	for _, row := range r.rows {
		if !r.deleted[row.ID] {
			result = append(result, row)
		}
	}
	return result
}

func (r *MemoryRepository) List(
	_ context.Context,
	_ int64,
	query ListQuery,
) ([]Transaction, int64, error) {
	matches := r.matching(query)
	total := int64(len(matches))
	start := (query.Page - 1) * query.PerPage
	if start >= len(matches) {
		return nil, total, nil
	}
	end := start + query.PerPage
	if end > len(matches) {
		end = len(matches)
	}
	result := make([]Transaction, 0, end-start)
	for _, row := range matches[start:end] {
		row.Splits = append([]Split(nil), r.splits[row.ID]...)
		result = append(result, row)
	}
	return result, total, nil
}

func (r *MemoryRepository) matching(query ListQuery) []Transaction {
	balances := r.balancesAfter()
	filtered := make([]Transaction, 0, len(r.rows))
	for _, row := range r.rows {
		if !r.matches(row, query) {
			continue
		}
		row.BalanceAfter = balances[row.ID]
		filtered = append(filtered, row)
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		if filtered[i].OccurredOn != filtered[j].OccurredOn {
			return filtered[i].OccurredOn > filtered[j].OccurredOn
		}
		return filtered[i].ID > filtered[j].ID
	})
	return filtered
}

func (r *MemoryRepository) matches(row Transaction, query ListQuery) bool {
	if r.deleted[row.ID] {
		return false
	}
	if query.AccountID != nil && row.AccountID != *query.AccountID {
		return false
	}
	if query.CategoryID != nil && row.CategoryID != *query.CategoryID {
		return false
	}
	if query.Month != "" && len(row.OccurredOn) >= 7 && row.OccurredOn[:7] != query.Month {
		return false
	}
	return query.State == "" || row.State == query.State
}

func (r *MemoryRepository) balancesAfter() map[int64]money.Amount {
	ordered := append([]Transaction(nil), r.rows...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].OccurredOn != ordered[j].OccurredOn {
			return ordered[i].OccurredOn < ordered[j].OccurredOn
		}
		return ordered[i].ID < ordered[j].ID
	})
	result := make(map[int64]money.Amount, len(r.rows))
	running := make(map[int64]money.Amount, len(r.accounts))
	for id, account := range r.accounts {
		running[id] = account.opening
	}
	for _, row := range ordered {
		next, err := running[row.AccountID].Add(row.Amount)
		if err != nil {
			panic(err)
		}
		running[row.AccountID] = next
		result[row.ID] = next
	}
	return result
}

func (r *MemoryRepository) Get(_ context.Context, _ int64, publicID string) (Transaction, error) {
	for _, row := range r.rows {
		if row.PublicID != publicID || r.deleted[row.ID] {
			continue
		}
		row.Splits = append([]Split(nil), r.splits[row.ID]...)
		return row, nil
	}
	return Transaction{}, ErrNotFound
}

func (r *MemoryRepository) Create(
	_ context.Context,
	input NewTransaction,
	_ time.Time,
) (Transaction, error) {
	r.nextID++
	row := Transaction{
		ID: r.nextID, PublicID: input.PublicID, AccountID: input.AccountID,
		AccountPublicID: r.accounts[input.AccountID].publicID,
		PayeeID:         input.PayeeID, CategoryID: input.CategoryID,
		OccurredOn: input.OccurredOn, Amount: input.Amount, Memo: input.Memo,
		State: input.State, Source: input.Source,
	}
	if input.TransferGroupID != "" {
		group := input.TransferGroupID
		row.TransferGroupID = &group
	}
	r.rows = append(r.rows, row)
	r.splits[row.ID] = splitsFrom(input.Splits, r)
	return row, nil
}

func (r *MemoryRepository) Update(
	_ context.Context,
	_ int64,
	input UpdateInput,
	_ time.Time,
) (Transaction, error) {
	for index := range r.rows {
		if r.rows[index].PublicID != input.PublicID || r.deleted[r.rows[index].ID] {
			continue
		}
		row := &r.rows[index]
		row.AccountID = input.AccountID
		row.PayeeID = input.PayeeID
		row.CategoryID = input.CategoryID
		row.OccurredOn = input.OccurredOn
		row.Amount = input.Amount
		row.Memo = input.Memo
		row.State = input.State
		if input.ReplaceSplits {
			r.splits[row.ID] = splitsFrom(input.Splits, r)
		}
		return *row, nil
	}
	return Transaction{}, ErrNotFound
}

func (r *MemoryRepository) Delete(
	_ context.Context,
	_ int64,
	publicID string,
	_ time.Time,
) error {
	for _, row := range r.rows {
		if row.PublicID == publicID && !r.deleted[row.ID] {
			r.deleted[row.ID] = true
			return nil
		}
	}
	return ErrNotFound
}

func (r *MemoryRepository) TransferCreate(
	ctx context.Context,
	input TransferInput,
	_ time.Time,
) ([]Transaction, error) {
	out := Transaction{
		PublicID: input.PublicIDs[0], AccountID: input.FromAccountID,
		CategoryID: input.CategoryID,
		OccurredOn: input.OccurredOn, Amount: input.Amount.Neg(), Memo: input.Memo,
		State: "uncleared", Source: "manual",
	}
	in := Transaction{
		PublicID: input.PublicIDs[1], AccountID: input.ToAccountID,
		OccurredOn: input.OccurredOn, Amount: input.Amount, Memo: input.Memo,
		State: "uncleared", Source: "manual",
	}
	for _, row := range []Transaction{out, in} {
		group := input.GroupID
		row.TransferGroupID = &group
		row.AccountPublicID = r.accounts[row.AccountID].publicID
		r.nextID++
		row.ID = r.nextID
		r.rows = append(r.rows, row)
	}
	return r.TransferRows(ctx, input.BudgetID, input.GroupID)
}

func (r *MemoryRepository) TransferRows(
	_ context.Context,
	_ int64,
	groupID string,
) ([]Transaction, error) {
	result := make([]Transaction, 0, 2)
	for _, row := range r.rows {
		if row.TransferGroupID != nil && *row.TransferGroupID == groupID && !r.deleted[row.ID] {
			result = append(result, row)
		}
	}
	return result, nil
}

func (r *MemoryRepository) TransferUpdate(
	_ context.Context,
	_ int64,
	groupID, occurredOn, memo, state string,
	magnitude money.Amount,
	_ time.Time,
) error {
	affected := 0
	for index := range r.rows {
		row := &r.rows[index]
		if row.TransferGroupID == nil || *row.TransferGroupID != groupID || r.deleted[row.ID] {
			continue
		}
		row.OccurredOn = occurredOn
		row.Memo = memo
		row.State = state
		if row.Amount > 0 {
			row.Amount = magnitude
		} else {
			row.Amount = magnitude.Neg()
		}
		affected++
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *MemoryRepository) TransferDelete(
	_ context.Context,
	_ int64,
	groupID string,
	_ time.Time,
) error {
	affected := 0
	for _, row := range r.rows {
		if row.TransferGroupID != nil && *row.TransferGroupID == groupID && !r.deleted[row.ID] {
			r.deleted[row.ID] = true
			affected++
		}
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *MemoryRepository) Account(
	_ context.Context,
	_ int64,
	publicID string,
) (AccountRef, error) {
	id, ok := r.accountIDs[publicID]
	if !ok {
		return AccountRef{}, ErrAccountNotFound
	}
	return AccountRef{ID: id, PublicID: publicID, Kind: r.accounts[id].kind}, nil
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

func (r *MemoryRepository) SetPayeeLastCategory(
	_ context.Context,
	_, _, _ int64,
	_ time.Time,
) error {
	return nil
}

func splitsFrom(inputs []NewSplit, r *MemoryRepository) []Split {
	result := make([]Split, 0, len(inputs))
	for _, input := range inputs {
		result = append(result, Split{
			CategoryID: input.CategoryID, CategoryPublicID: r.categoryPublicID(input.CategoryID),
			Amount: input.Amount, Memo: input.Memo,
		})
	}
	return result
}

func (r *MemoryRepository) categoryPublicID(id int64) string {
	for publicID, candidate := range r.categories {
		if candidate == id {
			return publicID
		}
	}
	return ""
}
