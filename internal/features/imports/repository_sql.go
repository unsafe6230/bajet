package imports

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	importssqlc "bajet/internal/features/imports/sqlc"
	"bajet/internal/pkg/publicid"
	"bajet/internal/pkg/sqltime"
	"bajet/internal/platform/money"
)

type SQLRepository struct {
	db      *sql.DB
	tx      *sql.Tx
	queries *importssqlc.Queries
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db, queries: importssqlc.New(db)}
}

func (r *SQLRepository) WithTx(tx *sql.Tx) Repository {
	return &SQLRepository{db: r.db, tx: tx, queries: importssqlc.New(tx)}
}

func (r *SQLRepository) ListAttachments(
	ctx context.Context,
	budgetID int64,
	limit, offset int,
) ([]Attachment, int64, error) {
	rows, err := r.queries.ListAttachments(ctx, importssqlc.ListAttachmentsParams{
		BudgetID: budgetID, Limit: int64(limit), Offset: int64(offset),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.queries.CountAttachments(ctx, budgetID)
	if err != nil {
		return nil, 0, err
	}
	items := make([]Attachment, 0, len(rows))
	for _, row := range rows {
		items = append(items, attachmentFromModel(row))
	}
	return items, total, nil
}

func (r *SQLRepository) GetAttachment(
	ctx context.Context,
	budgetID int64,
	publicID string,
) (Attachment, error) {
	row, err := r.queries.GetAttachment(ctx, importssqlc.GetAttachmentParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Attachment{}, ErrAttachmentGone
	}
	if err != nil {
		return Attachment{}, err
	}
	return attachmentFromModel(row), nil
}

func (r *SQLRepository) GetAttachmentByID(ctx context.Context, id int64) (Attachment, error) {
	row, err := r.queries.GetAttachmentByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return Attachment{}, ErrAttachmentGone
	}
	if err != nil {
		return Attachment{}, err
	}
	return attachmentFromModel(row), nil
}

func (r *SQLRepository) GetAttachmentByHash(
	ctx context.Context,
	budgetID int64,
	digest string,
) (Attachment, error) {
	row, err := r.queries.GetAttachmentByHash(ctx, importssqlc.GetAttachmentByHashParams{
		BudgetID: budgetID, Sha256: digest,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Attachment{}, ErrAttachmentGone
	}
	if err != nil {
		return Attachment{}, err
	}
	return attachmentFromModel(row), nil
}

func (r *SQLRepository) CreateAttachment(
	ctx context.Context,
	attachment Attachment,
) (Attachment, error) {
	row, err := r.queries.CreateAttachment(ctx, importssqlc.CreateAttachmentParams{
		PublicID: attachment.PublicID, BudgetID: attachment.BudgetID,
		Sha256: attachment.SHA256, ByteSize: attachment.ByteSize,
		Filename: attachment.Filename, ContentType: attachment.ContentType,
		StoredPath: attachment.StoredPath, CreatedAt: attachment.CreatedAt,
	})
	if err != nil {
		return Attachment{}, err
	}
	return attachmentFromModel(row), nil
}

func (r *SQLRepository) DeleteAttachment(
	ctx context.Context,
	budgetID int64,
	publicID string,
) (Attachment, error) {
	item, err := r.GetAttachment(ctx, budgetID, publicID)
	if err != nil {
		return Attachment{}, err
	}
	affected, err := r.queries.DeleteAttachment(ctx, importssqlc.DeleteAttachmentParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if err != nil {
		return Attachment{}, err
	}
	if affected == 0 {
		return Attachment{}, ErrAttachmentGone
	}
	return item, nil
}

func (r *SQLRepository) ListImports(
	ctx context.Context,
	budgetID int64,
	status string,
	limit, offset int,
) ([]Import, int64, error) {
	rows, err := r.queries.ListImports(ctx, importssqlc.ListImportsParams{
		BudgetID: budgetID, Status: nullableText(status),
		Limit: int64(limit), Offset: int64(offset),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.queries.CountImports(ctx, importssqlc.CountImportsParams{
		BudgetID: budgetID, Status: nullableText(status),
	})
	if err != nil {
		return nil, 0, err
	}
	items := make([]Import, 0, len(rows))
	for _, row := range rows {
		items = append(items, importFromList(row))
	}
	return items, total, nil
}

func (r *SQLRepository) GetImport(
	ctx context.Context,
	budgetID int64,
	publicID string,
) (Import, error) {
	row, err := r.queries.GetImport(ctx, importssqlc.GetImportParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Import{}, ErrNotFound
	}
	if err != nil {
		return Import{}, err
	}
	return importFromGet(row), nil
}

func (r *SQLRepository) GetImportByID(ctx context.Context, id int64) (Import, error) {
	row, err := r.queries.GetImportByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return Import{}, ErrNotFound
	}
	if err != nil {
		return Import{}, err
	}
	return importFromGetByID(row), nil
}

func (r *SQLRepository) CreateImport(ctx context.Context, value Import) (Import, error) {
	row, err := r.queries.CreateImport(ctx, importssqlc.CreateImportParams{
		PublicID:             value.PublicID,
		BudgetID:             value.BudgetID,
		AccountID:            nullInt(value.AccountID),
		AttachmentID:         nullInt(value.AttachmentID),
		Bank:                 nullTextPtr(value.Bank),
		Status:               value.Status,
		ErrorCode:            nullTextPtr(value.ErrorCode),
		ErrorDetail:          nullTextPtr(value.ErrorDetail),
		PasswordUsed:         boolInt(value.PasswordUsed),
		PeriodStart:          nullTextPtr(value.PeriodStart),
		PeriodEnd:            nullTextPtr(value.PeriodEnd),
		OpeningMinor:         nullMoney(value.OpeningMinor),
		ClosingMinor:         nullMoney(value.ClosingMinor),
		ComputedClosingMinor: nullMoney(value.ComputedClosing),
		RowCount:             value.RowCount,
		CreatedAt:            value.CreatedAt,
		UpdatedAt:            value.UpdatedAt,
	})
	if err != nil {
		return Import{}, err
	}
	return Import{
		ID: row.ID, PublicID: row.PublicID, BudgetID: row.BudgetID,
		AccountID: row.AccountID.Int64, AttachmentID: row.AttachmentID.Int64,
		Bank: nullStringPtr(row.Bank), AccountNumber: nullStringPtr(row.AccountNumber),
		Status:       row.Status,
		PasswordUsed: row.PasswordUsed != 0, RowCount: row.RowCount,
		PeriodStart: nullStringPtr(row.PeriodStart), PeriodEnd: nullStringPtr(row.PeriodEnd),
		OpeningMinor: row.OpeningMinor, ClosingMinor: row.ClosingMinor,
		ComputedClosing: row.ComputedClosingMinor,
		CreatedAt:       row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}, nil
}

func (r *SQLRepository) MarkImportParsed(
	ctx context.Context,
	id int64,
	parsed ParsedImport,
	at time.Time,
) error {
	affected, err := r.queries.MarkImportParsed(ctx, importssqlc.MarkImportParsedParams{
		Bank: nullText(parsed.Bank), AccountNumber: nullTextPtr(parsed.AccountNumber),
		PeriodStart: nullTextPtr(parsed.PeriodStart),
		PeriodEnd:   nullTextPtr(parsed.PeriodEnd), OpeningMinor: nullMoney(parsed.Opening),
		ClosingMinor:         nullMoney(parsed.Closing),
		ComputedClosingMinor: nullMoney(parsed.ComputedClosing),
		RowCount:             parsed.RowCount, UpdatedAt: sqltime.Format(at), ID: id,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SQLRepository) MarkImportFailed(
	ctx context.Context,
	id int64,
	code, detail string,
	rows int64,
	at time.Time,
) error {
	affected, err := r.queries.MarkImportFailed(ctx, importssqlc.MarkImportFailedParams{
		ErrorCode: nullText(code), ErrorDetail: nullableString(detail),
		RowCount: rows, UpdatedAt: sqltime.Format(at), ID: id,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SQLRepository) MarkImportParsing(
	ctx context.Context,
	id int64,
	bank string,
	passwordUsed bool,
	at time.Time,
) (bool, error) {
	affected, err := r.queries.MarkImportParsing(ctx, importssqlc.MarkImportParsingParams{
		Bank: nullText(bank), PasswordUsed: boolInt(passwordUsed),
		UpdatedAt: sqltime.Format(at), ID: id,
	})
	return affected > 0, err
}

func (r *SQLRepository) MarkImportCommitted(ctx context.Context, id int64, at time.Time) error {
	affected, err := r.queries.MarkImportCommitted(ctx, importssqlc.MarkImportCommittedParams{
		UpdatedAt: sqltime.Format(at), ID: id,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrAlreadyCommitted
	}
	return nil
}

func (r *SQLRepository) RecoverParsing(ctx context.Context, at time.Time) (int64, error) {
	return r.queries.RecoverParsingImports(ctx, sqltime.Format(at))
}

func (r *SQLRepository) DeleteImport(
	ctx context.Context,
	budgetID int64,
	publicID string,
) error {
	affected, err := r.queries.DeleteImport(ctx, importssqlc.DeleteImportParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SQLRepository) ListRows(
	ctx context.Context,
	importID int64,
	query RowQuery,
	limit, offset int,
) ([]Row, int64, error) {
	rows, err := r.queries.ListStatementRows(ctx, importssqlc.ListStatementRowsParams{
		ImportID: importID, Status: nullableText(query.Status),
		Duplicate: duplicateArg(query.Duplicate), Limit: int64(limit), Offset: int64(offset),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.queries.CountStatementRows(ctx, importssqlc.CountStatementRowsParams{
		ImportID: importID, Status: nullableText(query.Status),
		Duplicate: duplicateArg(query.Duplicate),
	})
	if err != nil {
		return nil, 0, err
	}
	items := make([]Row, 0, len(rows))
	for _, row := range rows {
		items = append(items, rowFromList(row))
	}
	return items, total, nil
}

func (r *SQLRepository) RowCounts(ctx context.Context, importID int64) (RowCounts, error) {
	row, err := r.queries.RowStatusCounts(ctx, importID)
	if err != nil {
		return RowCounts{}, err
	}
	return RowCounts{
		Pending: row.Pending, Accepted: row.Accepted, Skipped: row.Skipped,
		Duplicates: row.Duplicates, NullBalance: row.NullBalance, Total: row.Total,
	}, nil
}

func (r *SQLRepository) RowsForCommit(
	ctx context.Context,
	importID int64,
	includePending bool,
) ([]CommitRow, error) {
	rows, err := r.queries.ListRowsForCommit(ctx, importssqlc.ListRowsForCommitParams{
		ImportID: importID, IncludePending: boolInt(includePending),
	})
	if err != nil {
		return nil, err
	}
	items := make([]CommitRow, 0, len(rows))
	for _, row := range rows {
		items = append(items, CommitRow{
			ID: row.ID, LineNo: row.LineNo, PostedAt: row.PostedAt,
			PayeeText: row.PayeeText, Description: row.Description,
			Amount: row.AmountMinor.Minor(), CategoryID: row.CategoryID.Int64,
			CategoryPublic: row.CategoryPublicID.String,
		})
	}
	return items, nil
}

func (r *SQLRepository) AllRows(ctx context.Context, importID int64) ([]DedupeRow, error) {
	rows, err := r.queries.ListAllRowsForDedupe(ctx, importID)
	if err != nil {
		return nil, err
	}
	items := make([]DedupeRow, 0, len(rows))
	for _, row := range rows {
		items = append(items, DedupeRow{
			ID: row.ID, LineNo: row.LineNo, PostedAt: row.PostedAt,
			PayeeText: row.PayeeText, Description: row.Description,
			Amount: row.AmountMinor.Minor(), BalanceAfter: row.BalanceAfterMinor,
		})
	}
	return items, nil
}

func (r *SQLRepository) ReplaceRows(ctx context.Context, importID int64, rows []NewRow) error {
	if err := r.queries.DeleteStatementRows(ctx, importID); err != nil {
		return err
	}
	for _, row := range rows {
		if _, err := r.queries.InsertStatementRow(ctx, importssqlc.InsertStatementRowParams{
			ImportID: importID, LineNo: row.LineNo, PostedAt: row.PostedAt,
			PayeeText: row.PayeeText, Description: row.Description,
			AmountMinor: row.Amount, BalanceAfterMinor: nullMoney(row.BalanceAfter),
			SuggestedCategoryID: nullInt(row.SuggestedCategory),
			CategoryID:          nullInt(row.Category), Status: row.Status,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (r *SQLRepository) UpdateRowReview(
	ctx context.Context,
	importID int64,
	update RowUpdate,
	categoryID int64,
) (bool, error) {
	affected, err := r.queries.UpdateStatementRowReview(
		ctx,
		importssqlc.UpdateStatementRowReviewParams{
			Status: update.Status, CategoryID: nullableCategory(update.CategoryID, categoryID),
			ImportID: importID, LineNo: update.LineNo,
		},
	)
	return affected > 0, err
}

func (r *SQLRepository) SetRowTransaction(ctx context.Context, rowID, transactionID int64) error {
	return r.queries.SetStatementRowTransaction(ctx, importssqlc.SetStatementRowTransactionParams{
		TransactionID: nullInt(transactionID), ID: rowID,
	})
}

func (r *SQLRepository) SetRowDuplicate(ctx context.Context, rowID, transactionID int64) error {
	return r.queries.SetStatementRowDuplicate(ctx, importssqlc.SetStatementRowDuplicateParams{
		DuplicateOfTransactionID: nullInt(transactionID), ID: rowID,
	})
}

func (r *SQLRepository) ExistingCandidates(
	ctx context.Context,
	budgetID, accountID int64,
	amount int64,
	from, to string,
) ([]Candidate, error) {
	rows, err := r.queries.ExistingTransactionCandidates(
		ctx,
		importssqlc.ExistingTransactionCandidatesParams{
			BudgetID: budgetID, AccountID: accountID, AbsAmount: money.FromMinor(amount),
			DateFrom: from, DateTo: to,
		},
	)
	if err != nil {
		return nil, err
	}
	items := make([]Candidate, 0, len(rows))
	for _, row := range rows {
		items = append(items, Candidate{
			ID: row.ID, PublicID: row.PublicID, OccurredOn: row.OccurredOn,
			Amount: row.AmountMinor, Memo: row.Memo, Payee: row.PayeeName,
		})
	}
	return items, nil
}

func (r *SQLRepository) PreviousCandidates(
	ctx context.Context,
	budgetID, importID, accountID int64,
	amount int64,
	from, to string,
) ([]Candidate, error) {
	rows, err := r.queries.PreviousImportCandidates(
		ctx,
		importssqlc.PreviousImportCandidatesParams{
			BudgetID: budgetID, ImportID: importID, AccountID: nullInt(accountID),
			AbsAmount: money.FromMinor(amount), DateFrom: from, DateTo: to,
		},
	)
	if err != nil {
		return nil, err
	}
	items := make([]Candidate, 0, len(rows))
	for _, row := range rows {
		items = append(items, Candidate{
			ID: row.ID, PublicID: row.PublicID, OccurredOn: row.OccurredOn,
			Amount: row.AmountMinor, Memo: row.Memo, Payee: row.PayeeName,
		})
	}
	return items, nil
}

func (r *SQLRepository) Payees(ctx context.Context, budgetID int64) ([]PayeeRef, error) {
	rows, err := r.queries.ListPayeeCategories(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	items := make([]PayeeRef, 0, len(rows))
	for _, row := range rows {
		items = append(items, PayeeRef{
			ID: row.ID, Name: row.Name, LastCategoryID: row.LastCategoryID.Int64,
		})
	}
	return items, nil
}

func (r *SQLRepository) FindOrCreatePayee(
	ctx context.Context,
	budgetID int64,
	name string,
	categoryID int64,
	at time.Time,
) (PayeeRef, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return PayeeRef{}, nil
	}
	found, err := r.queries.FindPayeeByName(ctx, importssqlc.FindPayeeByNameParams{
		BudgetID: budgetID, Name: trimmed,
	})
	if err == nil {
		return PayeeRef{
			ID: found.ID, PublicID: found.PublicID,
			Name: trimmed, LastCategoryID: found.LastCategoryID.Int64,
		}, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return PayeeRef{}, err
	}
	id, err := publicid.New()
	if err != nil {
		return PayeeRef{}, err
	}
	stamp := sqltime.Format(at)
	created, err := r.queries.CreatePayee(ctx, importssqlc.CreatePayeeParams{
		PublicID: id, BudgetID: budgetID, Name: truncated(trimmed, maxPayeeLength),
		LastCategoryID: nullInt(categoryID), CreatedAt: stamp, UpdatedAt: stamp,
	})
	if err != nil {
		return PayeeRef{}, err
	}
	return PayeeRef{ID: created.ID, PublicID: created.PublicID, Name: trimmed}, nil
}

func (r *SQLRepository) AccountRef(
	ctx context.Context,
	budgetID int64,
	publicID string,
) (AccountRef, error) {
	row, err := r.queries.AccountRef(ctx, importssqlc.AccountRefParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return AccountRef{}, ErrAccountNotFound
	}
	if err != nil {
		return AccountRef{}, err
	}
	return AccountRef{
		ID: row.ID, PublicID: row.PublicID, Name: row.Name, Kind: row.Kind,
		OpeningBalance: row.OpeningBalanceMinor,
	}, nil
}

func (r *SQLRepository) AccountBalance(
	ctx context.Context,
	accountID int64,
) (int64, int64, error) {
	row, err := r.queries.AccountBalance(ctx, accountID)
	if err != nil {
		return 0, 0, err
	}
	return row.Balance, row.TransactionCount, nil
}

func (r *SQLRepository) SetAccountOpening(
	ctx context.Context,
	accountID int64,
	opening int64,
	at time.Time,
) error {
	return r.queries.SetAccountOpening(ctx, importssqlc.SetAccountOpeningParams{
		OpeningBalanceMinor: money.FromMinor(opening), UpdatedAt: sqltime.Format(at), ID: accountID,
	})
}

func (r *SQLRepository) Categories(ctx context.Context, budgetID int64) ([]CategoryRef, error) {
	rows, err := r.queries.ListCategoryRefs(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	items := make([]CategoryRef, 0, len(rows))
	for _, row := range rows {
		items = append(items, CategoryRef{ID: row.ID, PublicID: row.PublicID, Name: row.Name})
	}
	return items, nil
}

func attachmentFromModel(row importssqlc.Attachment) Attachment {
	return Attachment{
		ID: row.ID, PublicID: row.PublicID, BudgetID: row.BudgetID, SHA256: row.Sha256,
		ByteSize: row.ByteSize, Filename: row.Filename, ContentType: row.ContentType,
		StoredPath: row.StoredPath, CreatedAt: row.CreatedAt,
	}
}

func importFromGet(row importssqlc.GetImportRow) Import {
	return Import{
		ID: row.ID, PublicID: row.PublicID, BudgetID: row.BudgetID,
		AccountID: row.AccountID.Int64, AccountPublicID: nullStringPtr(row.AccountPublicID),
		AccountName: nullStringPtr(row.AccountName), AttachmentID: row.AttachmentID.Int64,
		Bank: nullStringPtr(row.Bank), AccountNumber: nullStringPtr(row.AccountNumber),
		Status:    row.Status,
		ErrorCode: nullStringPtr(row.ErrorCode), ErrorDetail: nullStringPtr(row.ErrorDetail),
		PasswordUsed: row.PasswordUsed != 0,
		PeriodStart:  nullStringPtr(row.PeriodStart), PeriodEnd: nullStringPtr(row.PeriodEnd),
		OpeningMinor: row.OpeningMinor, ClosingMinor: row.ClosingMinor,
		ComputedClosing: row.ComputedClosingMinor, RowCount: row.RowCount,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func importFromGetByID(row importssqlc.GetImportByIDRow) Import {
	return Import{
		ID: row.ID, PublicID: row.PublicID, BudgetID: row.BudgetID,
		AccountID: row.AccountID.Int64, AccountPublicID: nullStringPtr(row.AccountPublicID),
		AccountName: nullStringPtr(row.AccountName), AttachmentID: row.AttachmentID.Int64,
		Bank: nullStringPtr(row.Bank), AccountNumber: nullStringPtr(row.AccountNumber),
		Status:    row.Status,
		ErrorCode: nullStringPtr(row.ErrorCode), ErrorDetail: nullStringPtr(row.ErrorDetail),
		PasswordUsed: row.PasswordUsed != 0,
		PeriodStart:  nullStringPtr(row.PeriodStart), PeriodEnd: nullStringPtr(row.PeriodEnd),
		OpeningMinor: row.OpeningMinor, ClosingMinor: row.ClosingMinor,
		ComputedClosing: row.ComputedClosingMinor, RowCount: row.RowCount,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func importFromList(row importssqlc.ListImportsRow) Import {
	return importFromGet(importssqlc.GetImportRow(row))
}

func rowFromList(row importssqlc.ListStatementRowsRow) Row {
	return Row{
		ID: row.ID, ImportID: row.ImportID, LineNo: row.LineNo, PostedAt: row.PostedAt,
		PayeeText: row.PayeeText, Description: row.Description,
		Amount: row.AmountMinor, BalanceAfter: row.BalanceAfterMinor,
		SuggestedCategory: nullStringPtr(row.SuggestedCategoryPublicID),
		Category:          nullStringPtr(row.CategoryPublicID), Status: row.Status,
		DuplicateOf:       nullStringPtr(row.DuplicateOfPublicID),
		DuplicatePostedAt: nullStringPtr(row.DuplicatePostedAt),
		DuplicateAmount:   duplicateAmount(row.DuplicateAmountMinor, row.DuplicateOfTransactionID),
		Transaction:       nullStringPtr(row.TransactionPublicID),
	}
}

func duplicateAmount(amount money.Amount, duplicate sql.NullInt64) *money.Amount {
	if !duplicate.Valid {
		return nil
	}
	return &amount
}

func nullInt(value int64) sql.NullInt64 {
	return sql.NullInt64{Int64: value, Valid: value > 0}
}

func nullText(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}

func nullableText(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func nullableString(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}

func nullTextPtr(value *string) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *value, Valid: true}
}

func nullStringPtr(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

func nullMoney(value *money.Amount) *money.Amount {
	return value
}

func boolInt(value bool) int64 {
	if value {
		return 1
	}
	return 0
}

func duplicateArg(value *bool) any {
	if value == nil {
		return nil
	}
	return boolInt(*value)
}

func nullableCategory(publicID *string, categoryID int64) any {
	if publicID == nil {
		return nil
	}
	return categoryID
}

func truncated(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return strings.TrimSpace(value[:max])
}
