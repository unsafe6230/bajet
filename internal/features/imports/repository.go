package imports

import (
	"context"
	"database/sql"
	"time"

	"bajet/internal/platform/money"
)

type Repository interface {
	WithTx(tx *sql.Tx) Repository

	ListAttachments(
		ctx context.Context,
		budgetID int64,
		limit, offset int,
	) ([]Attachment, int64, error)
	GetAttachment(ctx context.Context, budgetID int64, publicID string) (Attachment, error)
	GetAttachmentByID(ctx context.Context, id int64) (Attachment, error)
	GetAttachmentByHash(ctx context.Context, budgetID int64, digest string) (Attachment, error)
	CreateAttachment(ctx context.Context, attachment Attachment) (Attachment, error)
	DeleteAttachment(ctx context.Context, budgetID int64, publicID string) (Attachment, error)

	ListImports(
		ctx context.Context,
		budgetID int64,
		status string,
		limit, offset int,
	) ([]Import, int64, error)
	GetImport(ctx context.Context, budgetID int64, publicID string) (Import, error)
	GetImportByID(ctx context.Context, id int64) (Import, error)
	CreateImport(ctx context.Context, value Import) (Import, error)
	MarkImportParsed(ctx context.Context, id int64, parsed ParsedImport, at time.Time) error
	MarkImportFailed(
		ctx context.Context,
		id int64,
		code, detail string,
		rows int64,
		at time.Time,
	) error
	MarkImportParsing(
		ctx context.Context,
		id int64,
		bank string,
		passwordUsed bool,
		at time.Time,
	) (bool, error)
	MarkImportCommitted(ctx context.Context, id int64, at time.Time) error
	RecoverParsing(ctx context.Context, at time.Time) (int64, error)
	DeleteImport(ctx context.Context, budgetID int64, publicID string) error

	ListRows(
		ctx context.Context,
		importID int64,
		query RowQuery,
		limit, offset int,
	) ([]Row, int64, error)
	RowCounts(ctx context.Context, importID int64) (RowCounts, error)
	RowsForCommit(ctx context.Context, importID int64, includePending bool) ([]CommitRow, error)
	AllRows(ctx context.Context, importID int64) ([]DedupeRow, error)
	ReplaceRows(ctx context.Context, importID int64, rows []NewRow) error
	UpdateRowReview(
		ctx context.Context,
		importID int64,
		update RowUpdate,
		categoryID int64,
	) (bool, error)
	SetRowTransaction(ctx context.Context, rowID, transactionID int64) error
	SetRowDuplicate(ctx context.Context, rowID, transactionID int64) error

	ExistingCandidates(
		ctx context.Context,
		budgetID, accountID int64,
		amount int64,
		from, to string,
	) ([]Candidate, error)
	PreviousCandidates(
		ctx context.Context,
		budgetID, importID, accountID int64,
		amount int64,
		from, to string,
	) ([]Candidate, error)

	Payees(ctx context.Context, budgetID int64) ([]PayeeRef, error)
	FindOrCreatePayee(
		ctx context.Context,
		budgetID int64,
		name string,
		categoryID int64,
		at time.Time,
	) (PayeeRef, error)
	AccountRef(ctx context.Context, budgetID int64, publicID string) (AccountRef, error)
	AccountBalance(
		ctx context.Context,
		accountID int64,
	) (balance int64, transactions int64, err error)
	SetAccountOpening(ctx context.Context, accountID int64, opening int64, at time.Time) error
	Categories(ctx context.Context, budgetID int64) ([]CategoryRef, error)
}

type RowQuery struct {
	Status    string
	Duplicate *bool
}

type CommitRow struct {
	ID             int64
	LineNo         int64
	PostedAt       string
	PayeeText      string
	Description    string
	Amount         int64
	CategoryID     int64
	CategoryPublic string
}

type DedupeRow struct {
	ID           int64
	LineNo       int64
	PostedAt     string
	PayeeText    string
	Description  string
	Amount       int64
	BalanceAfter *money.Amount
}
