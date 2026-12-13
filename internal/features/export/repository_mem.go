package export

import "context"

// MemoryData is a whole budget already projected into export DTOs. Tests use it
// when the SQL round trip is not what is under test.
type MemoryData struct {
	ID           int64
	Budget       Budget
	Accounts     []Account
	Categories   []Category
	Payees       []Payee
	Transactions []Transaction
	Splits       []Split
	Assignments  []Assignment
	Targets      []Target
	Imports      []Import
	ImportRows   []ImportRow
}

type memoryRepository struct {
	data MemoryData
}

func NewMemoryRepository(data MemoryData) Repository { return memoryRepository{data: data} }

func (r memoryRepository) BudgetByRef(context.Context, string) (int64, Budget, error) {
	return r.data.ID, r.data.Budget, nil
}

func (r memoryRepository) Accounts(_ context.Context, _, limit, offset int64) ([]Account, error) {
	return page(r.data.Accounts, limit, offset), nil
}

func (r memoryRepository) Categories(
	_ context.Context,
	_, limit, offset int64,
) ([]Category, error) {
	return page(r.data.Categories, limit, offset), nil
}

func (r memoryRepository) Payees(_ context.Context, _, limit, offset int64) ([]Payee, error) {
	return page(r.data.Payees, limit, offset), nil
}

func (r memoryRepository) Transactions(
	_ context.Context,
	_, limit, offset int64,
) ([]Transaction, error) {
	return page(r.data.Transactions, limit, offset), nil
}

func (r memoryRepository) Splits(_ context.Context, _, limit, offset int64) ([]Split, error) {
	return page(r.data.Splits, limit, offset), nil
}

func (r memoryRepository) Assignments(
	_ context.Context,
	_, limit, offset int64,
) ([]Assignment, error) {
	return page(r.data.Assignments, limit, offset), nil
}

func (r memoryRepository) Targets(_ context.Context, _, limit, offset int64) ([]Target, error) {
	return page(r.data.Targets, limit, offset), nil
}

func (r memoryRepository) Imports(_ context.Context, _, limit, offset int64) ([]Import, error) {
	return page(r.data.Imports, limit, offset), nil
}

func (r memoryRepository) ImportRows(
	_ context.Context,
	_, limit, offset int64,
) ([]ImportRow, error) {
	return page(r.data.ImportRows, limit, offset), nil
}

func page[T any](items []T, limit, offset int64) []T {
	if offset >= int64(len(items)) {
		return nil
	}
	end := offset + limit
	if end > int64(len(items)) {
		end = int64(len(items))
	}
	return items[offset:end]
}
