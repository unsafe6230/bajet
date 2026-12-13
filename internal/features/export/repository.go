package export

import "context"

// Repository is the read surface export needs. Every page is bounded so a large
// ledger is streamed instead of loaded in one slice.
type Repository interface {
	BudgetByRef(ctx context.Context, ref string) (int64, Budget, error)
	Accounts(ctx context.Context, budgetID, limit, offset int64) ([]Account, error)
	Categories(ctx context.Context, budgetID, limit, offset int64) ([]Category, error)
	Payees(ctx context.Context, budgetID, limit, offset int64) ([]Payee, error)
	Transactions(ctx context.Context, budgetID, limit, offset int64) ([]Transaction, error)
	Splits(ctx context.Context, budgetID, limit, offset int64) ([]Split, error)
	Assignments(ctx context.Context, budgetID, limit, offset int64) ([]Assignment, error)
	Targets(ctx context.Context, budgetID, limit, offset int64) ([]Target, error)
	Imports(ctx context.Context, budgetID, limit, offset int64) ([]Import, error)
	ImportRows(ctx context.Context, budgetID, limit, offset int64) ([]ImportRow, error)
}
