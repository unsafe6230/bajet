package transactions

import (
	"context"
	"database/sql"
	"errors"
	"time"

	transactionssqlc "bajet/internal/features/transactions/sqlc"
	"bajet/internal/pkg/sqltime"
	"bajet/internal/platform/money"
)

type SQLRepository struct {
	db      *sql.DB
	tx      *sql.Tx
	queries *transactionssqlc.Queries
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db, queries: transactionssqlc.New(db)}
}

// NewSQLRepositoryWithTx binds a repository to a caller-owned transaction so a
// batch (import commit) is atomic while still going through the service.
func NewSQLRepositoryWithTx(db *sql.DB, tx *sql.Tx) *SQLRepository {
	return &SQLRepository{db: db, tx: tx, queries: transactionssqlc.New(tx)}
}

func (r *SQLRepository) unit(ctx context.Context) (
	*transactionssqlc.Queries,
	func() error,
	func(),
	error,
) {
	if r.tx != nil {
		return r.queries, func() error { return nil }, func() {}, nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, nil, err
	}
	return r.queries.WithTx(tx), tx.Commit, func() { _ = tx.Rollback() }, nil
}

func (r *SQLRepository) List(
	ctx context.Context,
	budgetID int64,
	query ListQuery,
) ([]Transaction, int64, error) {
	rows, err := r.queries.ListTransactions(ctx, transactionssqlc.ListTransactionsParams{
		AccountID: nullableInt(query.AccountID), CategoryID: nullableInt(query.CategoryID),
		Month: nullableText(query.Month), State: nullableText(query.State),
		Q: nullableText(query.Q), Offset: int64((query.Page - 1) * query.PerPage),
		Limit: int64(query.PerPage), BudgetID: budgetID,
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.queries.CountTransactions(ctx, transactionssqlc.CountTransactionsParams{
		BudgetID: budgetID, AccountID: nullableInt(query.AccountID),
		CategoryID: nullableInt(query.CategoryID), Month: nullableText(query.Month),
		State: nullableText(query.State), Q: nullableText(query.Q),
	})
	if err != nil {
		return nil, 0, err
	}
	result := make([]Transaction, 0, len(rows))
	for _, row := range rows {
		result = append(result, Transaction{
			ID: row.ID, PublicID: row.PublicID, AccountID: row.AccountID,
			AccountPublicID: row.AccountPublicID, PayeeID: row.PayeeID.Int64,
			PayeePublicID: nullString(row.PayeePublicID), CategoryID: row.CategoryID.Int64,
			CategoryPublicID: nullString(row.CategoryPublicID), OccurredOn: row.OccurredOn,
			Amount: row.AmountMinor, Memo: row.Memo, State: row.State, Source: row.Source,
			TransferGroupID: nullString(row.TransferGroupID),
			BalanceAfter:    money.FromMinor(row.BalanceAfter),
		})
	}
	return result, total, nil
}

func (r *SQLRepository) Get(
	ctx context.Context,
	budgetID int64,
	publicID string,
) (Transaction, error) {
	row, err := r.queries.GetTransaction(ctx, transactionssqlc.GetTransactionParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Transaction{}, ErrNotFound
	}
	if err != nil {
		return Transaction{}, err
	}
	result := Transaction{
		ID: row.ID, PublicID: row.PublicID, AccountID: row.AccountID,
		AccountPublicID: row.AccountPublicID, PayeeID: row.PayeeID.Int64,
		PayeePublicID: nullString(row.PayeePublicID), CategoryID: row.CategoryID.Int64,
		CategoryPublicID: nullString(row.CategoryPublicID), OccurredOn: row.OccurredOn,
		Amount: row.AmountMinor, Memo: row.Memo, State: row.State, Source: row.Source,
		TransferGroupID: nullString(row.TransferGroupID),
	}
	splits, err := r.splits(ctx, row.ID)
	if err != nil {
		return Transaction{}, err
	}
	result.Splits = splits
	return result, nil
}

func (r *SQLRepository) Create(
	ctx context.Context,
	input NewTransaction,
	at time.Time,
) (Transaction, error) {
	queries, commit, rollback, err := r.unit(ctx)
	if err != nil {
		return Transaction{}, err
	}
	defer rollback()
	row, err := queries.CreateTransaction(ctx, transactionssqlc.CreateTransactionParams{
		PublicID: input.PublicID, BudgetID: input.BudgetID, AccountID: input.AccountID,
		PayeeID: nullInt(input.PayeeID), CategoryID: nullInt(input.CategoryID),
		OccurredOn: input.OccurredOn, AmountMinor: input.Amount, Memo: input.Memo,
		State: input.State, Source: input.Source,
		TransferGroupID: nullText(input.TransferGroupID),
		CreatedBy:       nullInt(input.CreatedBy), CreatedAt: sqltime.Format(at),
		UpdatedAt: sqltime.Format(at),
	})
	if err != nil {
		return Transaction{}, err
	}
	if err := insertSplits(ctx, queries, input.BudgetID, row.ID, input.Splits, at); err != nil {
		return Transaction{}, err
	}
	if err := commit(); err != nil {
		return Transaction{}, err
	}
	return Transaction{ID: row.ID, PublicID: row.PublicID}, nil
}

func (r *SQLRepository) Update(
	ctx context.Context,
	budgetID int64,
	input UpdateInput,
	at time.Time,
) (Transaction, error) {
	existing, err := r.Get(ctx, budgetID, input.PublicID)
	if err != nil {
		return Transaction{}, err
	}
	queries, commit, rollback, err := r.unit(ctx)
	if err != nil {
		return Transaction{}, err
	}
	defer rollback()
	affected, err := queries.UpdateTransaction(ctx, transactionssqlc.UpdateTransactionParams{
		AccountID: input.AccountID, PayeeID: nullInt(input.PayeeID),
		CategoryID: nullInt(input.CategoryID), OccurredOn: input.OccurredOn,
		AmountMinor: input.Amount, Memo: input.Memo, State: input.State,
		UpdatedAt: sqltime.Format(at), BudgetID: budgetID, PublicID: input.PublicID,
	})
	if err != nil {
		return Transaction{}, err
	}
	if affected == 0 {
		return Transaction{}, ErrNotFound
	}
	if input.ReplaceSplits {
		if err := queries.DeleteChildren(ctx, existing.ID); err != nil {
			return Transaction{}, err
		}
		if err := insertSplits(ctx, queries, budgetID, existing.ID, input.Splits, at); err != nil {
			return Transaction{}, err
		}
	}
	if err := commit(); err != nil {
		return Transaction{}, err
	}
	return Transaction{ID: existing.ID, PublicID: existing.PublicID}, nil
}

func (r *SQLRepository) Delete(
	ctx context.Context,
	budgetID int64,
	publicID string,
	at time.Time,
) error {
	affected, err := r.queries.SoftDeleteTransaction(
		ctx,
		transactionssqlc.SoftDeleteTransactionParams{
			DeletedAt: sql.NullString{String: sqltime.Format(at), Valid: true},
			BudgetID:  budgetID, PublicID: publicID,
		},
	)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SQLRepository) TransferCreate(
	ctx context.Context,
	input TransferInput,
	at time.Time,
) ([]Transaction, error) {
	queries, commit, rollback, err := r.unit(ctx)
	if err != nil {
		return nil, err
	}
	defer rollback()
	amounts := []money.Amount{input.Amount.Neg(), input.Amount}
	accounts := []int64{input.FromAccountID, input.ToAccountID}
	for index, publicID := range input.PublicIDs {
		categoryID := int64(0)
		if index == 0 {
			categoryID = input.CategoryID
		}
		if _, err := queries.CreateTransaction(ctx, transactionssqlc.CreateTransactionParams{
			PublicID: publicID, BudgetID: input.BudgetID, AccountID: accounts[index],
			CategoryID: nullInt(categoryID),
			OccurredOn: input.OccurredOn, AmountMinor: amounts[index], Memo: input.Memo,
			State: "uncleared", Source: "manual",
			TransferGroupID: nullText(input.GroupID), CreatedBy: nullInt(input.CreatedBy),
			CreatedAt: sqltime.Format(at), UpdatedAt: sqltime.Format(at),
		}); err != nil {
			return nil, err
		}
	}
	if err := commit(); err != nil {
		return nil, err
	}
	return r.TransferRows(ctx, input.BudgetID, input.GroupID)
}

func (r *SQLRepository) TransferRows(
	ctx context.Context,
	budgetID int64,
	groupID string,
) ([]Transaction, error) {
	rows, err := r.queries.TransferRows(ctx, transactionssqlc.TransferRowsParams{
		BudgetID: budgetID, TransferGroupID: sql.NullString{String: groupID, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	result := make([]Transaction, 0, len(rows))
	for _, row := range rows {
		group := groupID
		result = append(result, Transaction{
			ID: row.ID, PublicID: row.PublicID, AccountID: row.AccountID,
			CategoryID:       row.CategoryID.Int64,
			CategoryPublicID: nullString(row.CategoryPublicID),
			OccurredOn:       row.OccurredOn, Amount: row.AmountMinor, Memo: row.Memo,
			State: row.State, Source: "manual", TransferGroupID: &group,
		})
	}
	return result, nil
}

func (r *SQLRepository) TransferUpdate(
	ctx context.Context,
	budgetID int64,
	groupID, occurredOn, memo, state string,
	magnitude money.Amount,
	at time.Time,
) error {
	affected, err := r.queries.UpdateTransferGroup(
		ctx,
		transactionssqlc.UpdateTransferGroupParams{
			OccurredOn: occurredOn, Memo: memo, State: state, Magnitude: magnitude,
			UpdatedAt: sqltime.Format(at), BudgetID: budgetID,
			TransferGroupID: sql.NullString{String: groupID, Valid: true},
		},
	)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SQLRepository) TransferDelete(
	ctx context.Context,
	budgetID int64,
	groupID string,
	at time.Time,
) error {
	affected, err := r.queries.SoftDeleteTransferGroup(
		ctx,
		transactionssqlc.SoftDeleteTransferGroupParams{
			DeletedAt: sql.NullString{String: sqltime.Format(at), Valid: true},
			BudgetID:  budgetID, TransferGroupID: sql.NullString{String: groupID, Valid: true},
		},
	)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SQLRepository) Account(
	ctx context.Context,
	budgetID int64,
	publicID string,
) (AccountRef, error) {
	row, err := r.queries.AccountRef(ctx, transactionssqlc.AccountRefParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return AccountRef{}, ErrAccountNotFound
	}
	if err != nil {
		return AccountRef{}, err
	}
	return AccountRef{ID: row.ID, PublicID: row.PublicID, Kind: row.Kind}, nil
}

func (r *SQLRepository) PayeeID(
	ctx context.Context,
	budgetID int64,
	publicID string,
) (int64, error) {
	id, err := r.queries.PayeeRef(ctx, transactionssqlc.PayeeRefParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrPayeeNotFound
	}
	return id, err
}

func (r *SQLRepository) CategoryID(
	ctx context.Context,
	budgetID int64,
	publicID string,
) (int64, error) {
	id, err := r.queries.CategoryRef(ctx, transactionssqlc.CategoryRefParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrCategoryNotFound
	}
	return id, err
}

func (r *SQLRepository) SetPayeeLastCategory(
	ctx context.Context,
	budgetID, payeeID, categoryID int64,
	at time.Time,
) error {
	return r.queries.SetPayeeLastCategory(ctx, transactionssqlc.SetPayeeLastCategoryParams{
		CategoryID: sql.NullInt64{Int64: categoryID, Valid: true},
		UpdatedAt:  sqltime.Format(at), PayeeID: payeeID, BudgetID: budgetID,
	})
}

func (r *SQLRepository) splits(ctx context.Context, transactionID int64) ([]Split, error) {
	rows, err := r.queries.ListSplits(ctx, transactionID)
	if err != nil {
		return nil, err
	}
	result := make([]Split, 0, len(rows))
	for _, row := range rows {
		result = append(result, Split{
			ID: row.ID, CategoryID: row.CategoryID, CategoryPublicID: row.CategoryPublicID,
			Amount: row.AmountMinor, Memo: row.Memo,
		})
	}
	return result, nil
}

func insertSplits(
	ctx context.Context,
	queries *transactionssqlc.Queries,
	budgetID, transactionID int64,
	splits []NewSplit,
	at time.Time,
) error {
	for _, split := range splits {
		if _, err := queries.CreateSplit(ctx, transactionssqlc.CreateSplitParams{
			BudgetID: budgetID, TransactionID: transactionID, CategoryID: split.CategoryID,
			AmountMinor: split.Amount, Memo: split.Memo, CreatedAt: sqltime.Format(at),
		}); err != nil {
			return err
		}
	}
	return nil
}

func nullInt(value int64) sql.NullInt64 {
	return sql.NullInt64{Int64: value, Valid: value > 0}
}

func nullString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

func nullText(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}

func nullableInt(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableText(value string) any {
	if value == "" {
		return nil
	}
	return value
}
