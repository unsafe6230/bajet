package export

import (
	"context"
	"database/sql"
	"errors"

	exportsqlc "bajet/internal/features/export/sqlc"
	"bajet/internal/platform/money"
)

type sqlRepository struct {
	queries *exportsqlc.Queries
}

func NewSQLRepository(db *sql.DB) Repository {
	return sqlRepository{queries: exportsqlc.New(db)}
}

func (r sqlRepository) BudgetByRef(ctx context.Context, ref string) (int64, Budget, error) {
	row, err := r.queries.GetBudgetByRef(ctx, ref)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, Budget{}, ErrBudgetNotFound
		}
		return 0, Budget{}, err
	}
	return row.ID, Budget{
		PublicID: row.PublicID, Name: row.Name, Currency: row.Currency,
		Timezone: row.Timezone, FirstMonth: row.FirstMonth,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}, nil
}

func (r sqlRepository) Accounts(
	ctx context.Context,
	budgetID, limit, offset int64,
) ([]Account, error) {
	rows, err := r.queries.ListExportAccounts(ctx, exportsqlc.ListExportAccountsParams{
		BudgetID: budgetID, Limit: limit, Offset: offset,
	})
	if err != nil {
		return nil, err
	}
	items := make([]Account, 0, len(rows))
	for _, row := range rows {
		items = append(items, Account{
			PublicID: row.PublicID, Name: row.Name, Kind: row.Kind,
			OpeningBalance: row.OpeningBalanceMinor.String(), IsOnBudget: row.IsOnBudget != 0,
			IsClosed: row.IsClosed != 0, SortOrder: row.SortOrder,
			PaymentCategoryPublic: nullString(row.PaymentCategoryPublicID),
			CreatedAt:             row.CreatedAt, UpdatedAt: row.UpdatedAt,
		})
	}
	return items, nil
}

func (r sqlRepository) Categories(
	ctx context.Context,
	budgetID, limit, offset int64,
) ([]Category, error) {
	rows, err := r.queries.ListExportCategories(ctx, exportsqlc.ListExportCategoriesParams{
		BudgetID: budgetID, Limit: limit, Offset: offset,
	})
	if err != nil {
		return nil, err
	}
	items := make([]Category, 0, len(rows))
	for _, row := range rows {
		items = append(items, Category{
			PublicID: row.PublicID, GroupPublicID: row.GroupPublicID, GroupName: row.GroupName,
			Name: row.Name, SortOrder: row.SortOrder, IsHidden: row.IsHidden != 0,
			IsDeleted: row.IsDeleted != 0, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		})
	}
	return items, nil
}

func (r sqlRepository) Payees(ctx context.Context, budgetID, limit, offset int64) ([]Payee, error) {
	rows, err := r.queries.ListExportPayees(ctx, exportsqlc.ListExportPayeesParams{
		BudgetID: budgetID, Limit: limit, Offset: offset,
	})
	if err != nil {
		return nil, err
	}
	items := make([]Payee, 0, len(rows))
	for _, row := range rows {
		items = append(items, Payee{
			PublicID: row.PublicID, Name: row.Name,
			LastCategoryPublicID: nullString(row.LastCategoryPublicID),
			Ignored:              row.Ignored != 0,
			CreatedAt:            row.CreatedAt, UpdatedAt: row.UpdatedAt,
		})
	}
	return items, nil
}

func (r sqlRepository) Transactions(
	ctx context.Context,
	budgetID, limit, offset int64,
) ([]Transaction, error) {
	rows, err := r.queries.ListExportTransactions(ctx, exportsqlc.ListExportTransactionsParams{
		BudgetID: budgetID, Limit: limit, Offset: offset,
	})
	if err != nil {
		return nil, err
	}
	items := make([]Transaction, 0, len(rows))
	for _, row := range rows {
		items = append(items, Transaction{
			PublicID:        row.PublicID,
			AccountPublicID: row.AccountPublicID,
			PayeePublicID: nullString(
				row.PayeePublicID,
			),
			CategoryPublicID: nullString(row.CategoryPublicID),
			OccurredOn:       row.OccurredOn,
			Amount:           row.AmountMinor.String(),
			Memo:             row.Memo,
			State:            row.State,
			Source:           row.Source,
			TransferGroupID:  nullString(row.TransferGroupID),
			ParentPublicID:   nullString(row.ParentPublicID),
			ImportRowID:      nullInt(row.ImportRowID),
			CreatedAt:        row.CreatedAt,
			UpdatedAt:        row.UpdatedAt,
			DeletedAt:        nullString(row.DeletedAt),
		})
	}
	return items, nil
}

func (r sqlRepository) Splits(ctx context.Context, budgetID, limit, offset int64) ([]Split, error) {
	rows, err := r.queries.ListExportSplits(ctx, exportsqlc.ListExportSplitsParams{
		BudgetID: budgetID, Limit: limit, Offset: offset,
	})
	if err != nil {
		return nil, err
	}
	items := make([]Split, 0, len(rows))
	for _, row := range rows {
		items = append(items, Split{
			TransactionPublicID: row.TransactionPublicID, CategoryPublicID: row.CategoryPublicID,
			Amount: row.AmountMinor.String(), Memo: row.Memo, CreatedAt: row.CreatedAt,
		})
	}
	return items, nil
}

func (r sqlRepository) Assignments(
	ctx context.Context,
	budgetID, limit, offset int64,
) ([]Assignment, error) {
	rows, err := r.queries.ListExportAssignments(ctx, exportsqlc.ListExportAssignmentsParams{
		BudgetID: budgetID, Limit: limit, Offset: offset,
	})
	if err != nil {
		return nil, err
	}
	items := make([]Assignment, 0, len(rows))
	for _, row := range rows {
		items = append(items, Assignment{
			Month: row.Month, CategoryPublicID: row.CategoryPublicID,
			Amount: row.AmountMinor.String(), UpdatedAt: row.UpdatedAt,
		})
	}
	return items, nil
}

func (r sqlRepository) Targets(
	ctx context.Context,
	budgetID, limit, offset int64,
) ([]Target, error) {
	rows, err := r.queries.ListExportTargets(ctx, exportsqlc.ListExportTargetsParams{
		BudgetID: budgetID, Limit: limit, Offset: offset,
	})
	if err != nil {
		return nil, err
	}
	items := make([]Target, 0, len(rows))
	for _, row := range rows {
		items = append(items, Target{
			CategoryPublicID: row.CategoryPublicID,
			Cadence:          row.Cadence,
			Behavior:         row.Behavior,
			Amount:           row.AmountMinor.String(),
			DueDay:           nullInt(row.DueDay),
			DueMonth:         nullInt(row.DueMonth),
			DueDate:          nullString(row.DueDate),
			RepeatMonths:     nullInt(row.RepeatMonths),
			StartMonth:       nullString(row.StartMonth),
			EndMonth:         nullString(row.EndMonth),
			CreatedAt:        row.CreatedAt,
			UpdatedAt:        row.UpdatedAt,
		})
	}
	return items, nil
}

func (r sqlRepository) Imports(
	ctx context.Context,
	budgetID, limit, offset int64,
) ([]Import, error) {
	rows, err := r.queries.ListExportImports(ctx, exportsqlc.ListExportImportsParams{
		BudgetID: budgetID, Limit: limit, Offset: offset,
	})
	if err != nil {
		return nil, err
	}
	items := make([]Import, 0, len(rows))
	for _, row := range rows {
		items = append(items, Import{
			PublicID: row.PublicID, AccountPublicID: nullString(row.AccountPublicID),
			Bank: nullString(row.Bank), AccountNumber: nullString(row.AccountNumber),
			Status: row.Status, ErrorCode: nullString(row.ErrorCode),
			ErrorDetail: nullString(row.ErrorDetail), PasswordUsed: row.PasswordUsed != 0,
			PeriodStart: nullString(row.PeriodStart), PeriodEnd: nullString(row.PeriodEnd),
			Opening: amountString(row.OpeningMinor), Closing: amountString(row.ClosingMinor),
			ComputedClosing: amountString(row.ComputedClosingMinor), RowCount: row.RowCount,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		})
	}
	return items, nil
}

func (r sqlRepository) ImportRows(
	ctx context.Context,
	budgetID, limit, offset int64,
) ([]ImportRow, error) {
	rows, err := r.queries.ListExportImportRows(ctx, exportsqlc.ListExportImportRowsParams{
		BudgetID: budgetID, Limit: limit, Offset: offset,
	})
	if err != nil {
		return nil, err
	}
	items := make([]ImportRow, 0, len(rows))
	for _, row := range rows {
		items = append(items, ImportRow{
			ImportPublicID: row.ImportPublicID, LineNo: row.LineNo, PostedAt: row.PostedAt,
			PayeeText: row.PayeeText, Description: row.Description,
			Amount: row.AmountMinor.String(), BalanceAfter: amountString(row.BalanceAfterMinor),
			Status: row.Status, TransactionPublicID: nullString(row.TransactionPublicID),
			CategoryPublicID:          nullString(row.CategoryPublicID),
			SuggestedCategoryPublicID: nullString(row.SuggestedCategoryPublicID),
			DuplicateOfPublicID:       nullString(row.DuplicateOfPublicID),
		})
	}
	return items, nil
}

func nullString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	text := value.String
	return &text
}

func nullInt(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	number := value.Int64
	return &number
}

func amountString(value *money.Amount) *string {
	if value == nil {
		return nil
	}
	text := value.String()
	return &text
}
