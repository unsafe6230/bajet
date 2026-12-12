package accounts

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	accountssqlc "bajet/internal/features/accounts/sqlc"
	"bajet/internal/pkg/publicid"
	"bajet/internal/pkg/sqltime"
	"bajet/internal/platform/money"
)

const (
	adjustmentName   = "Penyesuaian"
	paymentGroupName = "Pembayaran Kartu"
)

type SQLRepository struct {
	db      *sql.DB
	queries *accountssqlc.Queries
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db, queries: accountssqlc.New(db)}
}

func (r *SQLRepository) List(ctx context.Context, budgetID int64) ([]Account, error) {
	rows, err := r.queries.ListAccounts(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	result := make([]Account, 0, len(rows))
	for _, row := range rows {
		result = append(result, accountFromRow(row))
	}
	return result, nil
}

func (r *SQLRepository) Get(ctx context.Context, budgetID int64, publicID string) (Account, error) {
	row, err := r.queries.GetAccount(ctx, accountssqlc.GetAccountParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Account{}, ErrNotFound
	}
	if err != nil {
		return Account{}, err
	}
	return accountFromGetRow(row), nil
}

func (r *SQLRepository) Create(
	ctx context.Context,
	account Account,
	at time.Time,
) (Account, error) {
	row, err := r.queries.CreateAccount(ctx, accountssqlc.CreateAccountParams{
		PublicID:            account.PublicID,
		BudgetID:            account.BudgetID,
		Name:                account.Name,
		Kind:                account.Kind,
		OpeningBalanceMinor: account.OpeningBalance,
		IsOnBudget:          boolInt(account.IsOnBudget),
		IsClosed:            boolInt(account.IsClosed),
		SortOrder:           int64(account.SortOrder),
		CreatedAt:           sqltime.Format(at),
		UpdatedAt:           sqltime.Format(at),
	})
	if err != nil {
		return Account{}, err
	}
	return Account{
		ID:             row.ID,
		PublicID:       row.PublicID,
		BudgetID:       row.BudgetID,
		Name:           row.Name,
		Kind:           row.Kind,
		OpeningBalance: row.OpeningBalanceMinor,
		IsOnBudget:     row.IsOnBudget == 1,
		IsClosed:       row.IsClosed == 1,
		SortOrder:      int(row.SortOrder),
		Balance:        row.OpeningBalanceMinor,
	}, nil
}

func (r *SQLRepository) Update(ctx context.Context, account Account, at time.Time) error {
	affected, err := r.queries.UpdateAccount(ctx, accountssqlc.UpdateAccountParams{
		Name:                account.Name,
		Kind:                account.Kind,
		OpeningBalanceMinor: account.OpeningBalance,
		IsOnBudget:          boolInt(account.IsOnBudget),
		IsClosed:            boolInt(account.IsClosed),
		SortOrder:           int64(account.SortOrder),
		UpdatedAt:           sqltime.Format(at),
		BudgetID:            account.BudgetID,
		PublicID:            account.PublicID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SQLRepository) Delete(ctx context.Context, budgetID int64, publicID string) error {
	affected, err := r.queries.DeleteAccount(ctx, accountssqlc.DeleteAccountParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if err != nil {
		if strings.Contains(err.Error(), "FOREIGN KEY") {
			return ErrAccountInUse
		}
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SQLRepository) BalanceAt(
	ctx context.Context,
	accountID int64,
	on string,
) (money.Amount, error) {
	balance, err := r.queries.AccountBalanceAt(ctx, accountssqlc.AccountBalanceAtParams{
		ReconciledOn: on, AccountID: accountID,
	})
	if err != nil {
		return 0, err
	}
	return money.FromMinor(balance), nil
}

func (r *SQLRepository) MarkReconciled(
	ctx context.Context,
	accountID int64,
	on string,
	at time.Time,
) error {
	return r.queries.MarkAccountReconciled(ctx, accountssqlc.MarkAccountReconciledParams{
		UpdatedAt: sqltime.Format(at), AccountID: accountID, ReconciledOn: on,
	})
}

func (r *SQLRepository) FindReconciliation(
	ctx context.Context,
	accountID int64,
	on string,
	balance money.Amount,
) (Reconciliation, bool, error) {
	row, err := r.queries.FindReconciliation(ctx, accountssqlc.FindReconciliationParams{
		AccountID: accountID, ReconciledOn: on, StatementBalanceMinor: balance,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Reconciliation{}, false, nil
	}
	if err != nil {
		return Reconciliation{}, false, err
	}
	found := Reconciliation{
		ID:               row.ID,
		PublicID:         row.PublicID,
		ReconciledOn:     row.ReconciledOn,
		StatementBalance: row.StatementBalanceMinor,
		CreatedAt:        row.CreatedAt,
	}
	if row.AdjustmentPublicID.Valid {
		found.AdjustmentID = &row.AdjustmentPublicID.String
	}
	return found, true, nil
}

func (r *SQLRepository) CreateReconciliation(
	ctx context.Context,
	budgetID, accountID int64,
	on string,
	balance money.Amount,
	at time.Time,
) (Reconciliation, error) {
	id, err := publicid.New()
	if err != nil {
		return Reconciliation{}, err
	}
	row, err := r.queries.CreateReconciliation(ctx, accountssqlc.CreateReconciliationParams{
		PublicID:              id,
		BudgetID:              budgetID,
		AccountID:             accountID,
		ReconciledOn:          on,
		StatementBalanceMinor: balance,
		CreatedAt:             sqltime.Format(at),
	})
	if err != nil {
		return Reconciliation{}, err
	}
	return Reconciliation{
		ID:               row.ID,
		PublicID:         row.PublicID,
		ReconciledOn:     row.ReconciledOn,
		StatementBalance: row.StatementBalanceMinor,
		CreatedAt:        row.CreatedAt,
	}, nil
}

func (r *SQLRepository) SetAdjustment(
	ctx context.Context,
	reconciliationID int64,
	transactionPublicID string,
) error {
	return r.queries.SetReconciliationAdjustment(
		ctx,
		accountssqlc.SetReconciliationAdjustmentParams{
			TransactionPublicID: transactionPublicID,
			ID:                  reconciliationID,
		},
	)
}

func (r *SQLRepository) AdjustmentCategory(
	ctx context.Context,
	budgetID int64,
	at time.Time,
) (int64, error) {
	found, err := r.queries.FindCategoryByName(ctx, accountssqlc.FindCategoryByNameParams{
		BudgetID: budgetID, Name: adjustmentName,
	})
	if err == nil {
		return found.ID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	groupID, err := r.adjustmentGroup(ctx, budgetID, at)
	if err != nil {
		return 0, err
	}
	categoryPublicID, err := publicid.New()
	if err != nil {
		return 0, err
	}
	created, err := r.queries.CreateAdjustmentCategory(
		ctx,
		accountssqlc.CreateAdjustmentCategoryParams{
			PublicID:  categoryPublicID,
			BudgetID:  budgetID,
			GroupID:   groupID,
			Name:      adjustmentName,
			SortOrder: 0,
			CreatedAt: sqltime.Format(at),
			UpdatedAt: sqltime.Format(at),
		},
	)
	if err != nil {
		return 0, err
	}
	return created.ID, nil
}

func (r *SQLRepository) EnsurePaymentCategory(
	ctx context.Context,
	budgetID, accountID int64,
	name string,
	at time.Time,
) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	queries := r.queries.WithTx(tx)
	groupID, err := findOrCreateGroup(ctx, queries, budgetID, paymentGroupName, at)
	if err != nil {
		return 0, err
	}
	categoryID, err := findOrCreateCategory(ctx, queries, budgetID, groupID, name, at)
	if err != nil {
		return 0, err
	}
	if err := queries.SetAccountPaymentCategory(
		ctx,
		accountssqlc.SetAccountPaymentCategoryParams{
			PaymentCategoryID: sql.NullInt64{Int64: categoryID, Valid: true},
			UpdatedAt:         sqltime.Format(at),
			ID:                accountID,
			BudgetID:          budgetID,
		},
	); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return categoryID, nil
}

func findOrCreateGroup(
	ctx context.Context,
	queries *accountssqlc.Queries,
	budgetID int64,
	name string,
	at time.Time,
) (int64, error) {
	groupID, err := queries.FindCategoryGroupByName(
		ctx,
		accountssqlc.FindCategoryGroupByNameParams{BudgetID: budgetID, Name: name},
	)
	if err == nil {
		return groupID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	groupPublicID, err := publicid.New()
	if err != nil {
		return 0, err
	}
	return queries.CreateCategoryGroup(ctx, accountssqlc.CreateCategoryGroupParams{
		PublicID: groupPublicID, BudgetID: budgetID, Name: name, SortOrder: 0,
		IsHidden: 0, CreatedAt: sqltime.Format(at), UpdatedAt: sqltime.Format(at),
	})
}

func findOrCreateCategory(
	ctx context.Context,
	queries *accountssqlc.Queries,
	budgetID, groupID int64,
	name string,
	at time.Time,
) (int64, error) {
	found, err := queries.FindCategoryByNameAndGroup(
		ctx,
		accountssqlc.FindCategoryByNameAndGroupParams{
			BudgetID: budgetID, GroupID: groupID, Name: name,
		},
	)
	if err == nil {
		return found.ID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	categoryPublicID, err := publicid.New()
	if err != nil {
		return 0, err
	}
	created, err := queries.CreateAdjustmentCategory(
		ctx,
		accountssqlc.CreateAdjustmentCategoryParams{
			PublicID: categoryPublicID, BudgetID: budgetID, GroupID: groupID,
			Name: name, SortOrder: 0, CreatedAt: sqltime.Format(at),
			UpdatedAt: sqltime.Format(at),
		},
	)
	if err != nil {
		return 0, err
	}
	return created.ID, nil
}

func (r *SQLRepository) adjustmentGroup(
	ctx context.Context,
	budgetID int64,
	at time.Time,
) (int64, error) {
	groupID, err := r.queries.FindCategoryGroupByName(
		ctx,
		accountssqlc.FindCategoryGroupByNameParams{BudgetID: budgetID, Name: adjustmentName},
	)
	if err == nil {
		return groupID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	groupPublicID, err := publicid.New()
	if err != nil {
		return 0, err
	}
	return r.queries.CreateCategoryGroup(ctx, accountssqlc.CreateCategoryGroupParams{
		PublicID:  groupPublicID,
		BudgetID:  budgetID,
		Name:      adjustmentName,
		SortOrder: 0,
		IsHidden:  0,
		CreatedAt: sqltime.Format(at),
		UpdatedAt: sqltime.Format(at),
	})
}

func (r *SQLRepository) CreateAdjustment(
	ctx context.Context,
	budgetID, accountID, categoryID, userID int64,
	on string,
	amount money.Amount,
	at time.Time,
) (string, error) {
	transactionPublicID, err := publicid.New()
	if err != nil {
		return "", err
	}
	row, err := r.queries.CreateAdjustmentTransaction(
		ctx,
		accountssqlc.CreateAdjustmentTransactionParams{
			PublicID:    transactionPublicID,
			BudgetID:    budgetID,
			AccountID:   accountID,
			CategoryID:  sql.NullInt64{Int64: categoryID, Valid: true},
			OccurredOn:  on,
			AmountMinor: amount,
			Memo:        "Penyesuaian rekonsiliasi",
			CreatedBy:   sql.NullInt64{Int64: userID, Valid: userID > 0},
			CreatedAt:   sqltime.Format(at),
			UpdatedAt:   sqltime.Format(at),
		},
	)
	if err != nil {
		return "", err
	}
	return row.PublicID, nil
}

func accountFromRow(row accountssqlc.ListAccountsRow) Account {
	return Account{
		ID:             row.ID,
		PublicID:       row.PublicID,
		BudgetID:       row.BudgetID,
		Name:           row.Name,
		Kind:           row.Kind,
		OpeningBalance: row.OpeningBalanceMinor,
		IsOnBudget:     row.IsOnBudget == 1,
		IsClosed:       row.IsClosed == 1,
		SortOrder:      int(row.SortOrder),
		Balance:        money.FromMinor(row.Balance),
	}
}

func accountFromGetRow(row accountssqlc.GetAccountRow) Account {
	return Account{
		ID:             row.ID,
		PublicID:       row.PublicID,
		BudgetID:       row.BudgetID,
		Name:           row.Name,
		Kind:           row.Kind,
		OpeningBalance: row.OpeningBalanceMinor,
		IsOnBudget:     row.IsOnBudget == 1,
		IsClosed:       row.IsClosed == 1,
		SortOrder:      int(row.SortOrder),
		Balance:        money.FromMinor(row.Balance),
	}
}

func boolInt(value bool) int64 {
	if value {
		return 1
	}
	return 0
}
