package imports

import (
	"bajet/internal/platform/money"
)

type Attachment struct {
	ID          int64
	PublicID    string
	BudgetID    int64
	SHA256      string
	ByteSize    int64
	Filename    string
	ContentType string
	StoredPath  string
	CreatedAt   string
}

type AttachmentResponse struct {
	PublicID    string `json:"public_id"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	ByteSize    int64  `json:"byte_size"`
	SHA256      string `json:"sha256"`
	CreatedAt   string `json:"created_at"`
}

func (a Attachment) Response() AttachmentResponse {
	return AttachmentResponse{
		PublicID:    a.PublicID,
		Filename:    a.Filename,
		ContentType: a.ContentType,
		ByteSize:    a.ByteSize,
		SHA256:      a.SHA256,
		CreatedAt:   a.CreatedAt,
	}
}

type AttachmentListResponse struct {
	Items []AttachmentResponse `json:"items"`
	Page  Page                 `json:"page"`
}

type Page struct {
	Page    int   `json:"page"`
	PerPage int   `json:"per_page"`
	Total   int64 `json:"total"`
	HasNext bool  `json:"has_next"`
}

type RowCounts struct {
	Pending     int64 `json:"pending"`
	Accepted    int64 `json:"accepted"`
	Skipped     int64 `json:"skipped"`
	Duplicates  int64 `json:"duplicates"`
	NullBalance int64 `json:"null_balance"`
	Total       int64 `json:"total"`
}

type Import struct {
	ID              int64
	PublicID        string
	BudgetID        int64
	AccountID       int64
	AccountPublicID *string
	AccountName     *string
	AttachmentID    int64
	Bank            *string
	AccountNumber   *string
	Status          string
	ErrorCode       *string
	ErrorDetail     *string
	PasswordUsed    bool
	PeriodStart     *string
	PeriodEnd       *string
	OpeningMinor    *money.Amount
	ClosingMinor    *money.Amount
	ComputedClosing *money.Amount
	RowCount        int64
	CreatedAt       string
	UpdatedAt       string
	Counts          RowCounts
}

type ImportResponse struct {
	PublicID        string    `json:"public_id"`
	AccountPublicID *string   `json:"account_public_id"`
	AccountName     *string   `json:"account_name"`
	Bank            *string   `json:"bank"`
	AccountNumber   *string   `json:"account_number"`
	Status          string    `json:"status"`
	ErrorCode       *string   `json:"error_code"`
	ErrorDetail     *string   `json:"error_detail"`
	PasswordUsed    bool      `json:"password_used"`
	PeriodStart     *string   `json:"period_start"`
	PeriodEnd       *string   `json:"period_end"`
	OpeningAmount   *string   `json:"opening"`
	ClosingAmount   *string   `json:"closing"`
	ComputedClosing *string   `json:"computed_closing"`
	Difference      *string   `json:"difference"`
	RowCount        int64     `json:"row_count"`
	Counts          RowCounts `json:"counts"`
	CreatedAt       string    `json:"created_at"`
	UpdatedAt       string    `json:"updated_at"`
}

func (i Import) Response() ImportResponse {
	response := ImportResponse{
		PublicID:        i.PublicID,
		AccountPublicID: i.AccountPublicID,
		AccountName:     i.AccountName,
		Bank:            i.Bank,
		AccountNumber:   i.AccountNumber,
		Status:          i.Status,
		ErrorCode:       i.ErrorCode,
		ErrorDetail:     i.ErrorDetail,
		PasswordUsed:    i.PasswordUsed,
		PeriodStart:     i.PeriodStart,
		PeriodEnd:       i.PeriodEnd,
		OpeningAmount:   moneyText(i.OpeningMinor),
		ClosingAmount:   moneyText(i.ClosingMinor),
		ComputedClosing: moneyText(i.ComputedClosing),
		Difference:      differenceText(i.ClosingMinor, i.ComputedClosing),
		RowCount:        i.RowCount,
		Counts:          i.Counts,
		CreatedAt:       i.CreatedAt,
		UpdatedAt:       i.UpdatedAt,
	}
	return response
}

type ImportListResponse struct {
	Items []ImportResponse `json:"items"`
	Page  Page             `json:"page"`
}

type UploadResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

type Row struct {
	ID                int64
	ImportID          int64
	LineNo            int64
	PostedAt          string
	PayeeText         string
	Description       string
	Amount            money.Amount
	BalanceAfter      *money.Amount
	SuggestedCategory *string
	Category          *string
	Status            string
	DuplicateOf       *string
	DuplicatePostedAt *string
	DuplicateAmount   *money.Amount
	Transaction       *string
}

type RowResponse struct {
	LineNo            int64   `json:"line_no"`
	PostedAt          string  `json:"posted_at"`
	Payee             string  `json:"payee"`
	Description       string  `json:"description"`
	Amount            string  `json:"amount"`
	BalanceAfter      *string `json:"balance_after"`
	SuggestedCategory *string `json:"suggested_category_id"`
	Category          *string `json:"category_id"`
	Status            string  `json:"status"`
	DuplicateOf       *string `json:"duplicate_of_transaction_id"`
	DuplicatePostedAt *string `json:"duplicate_posted_at"`
	DuplicateAmount   *string `json:"duplicate_amount"`
	Transaction       *string `json:"transaction_id"`
}

func (r Row) Response() RowResponse {
	return RowResponse{
		LineNo:            r.LineNo,
		PostedAt:          r.PostedAt,
		Payee:             r.PayeeText,
		Description:       r.Description,
		Amount:            r.Amount.String(),
		BalanceAfter:      moneyText(r.BalanceAfter),
		SuggestedCategory: r.SuggestedCategory,
		Category:          r.Category,
		Status:            r.Status,
		DuplicateOf:       r.DuplicateOf,
		DuplicatePostedAt: r.DuplicatePostedAt,
		DuplicateAmount:   moneyText(r.DuplicateAmount),
		Transaction:       r.Transaction,
	}
}

type RowListResponse struct {
	Items []RowResponse `json:"items"`
	Page  Page          `json:"page"`
}

type RowUpdate struct {
	LineNo     int64   `json:"line_no"`
	Status     string  `json:"status"`
	CategoryID *string `json:"category_id"`
}

type RowUpdateRequest struct {
	Rows []RowUpdate `json:"rows"`
}

type CommitRequest struct {
	CommitPending bool `json:"commit_pending"`
}

type CommitResult struct {
	Imported   int `json:"imported"`
	Skipped    int `json:"skipped"`
	Duplicates int `json:"duplicates"`
}

type RetryRequest struct {
	Bank     string `json:"bank"`
	Password string `json:"password"`
}

type UploadInput struct {
	Reader    []byte
	Filename  string
	Size      int64
	AccountID string
	Password  string
}

type NewRow struct {
	LineNo            int64
	PostedAt          string
	PayeeText         string
	Description       string
	Amount            money.Amount
	BalanceAfter      *money.Amount
	SuggestedCategory int64
	Category          int64
	Status            string
}

type ParsedImport struct {
	Bank            string
	AccountNumber   *string
	PeriodStart     *string
	PeriodEnd       *string
	Opening         *money.Amount
	Closing         *money.Amount
	ComputedClosing *money.Amount
	RowCount        int64
}

type PayeeRef struct {
	ID             int64
	PublicID       string
	Name           string
	LastCategoryID int64
}

type AccountRef struct {
	ID             int64
	PublicID       string
	Name           string
	Kind           string
	OpeningBalance money.Amount
}

type CategoryRef struct {
	ID       int64
	PublicID string
	Name     string
}

type Candidate struct {
	ID         int64
	PublicID   string
	OccurredOn string
	Amount     money.Amount
	Memo       string
	Payee      string
}

func moneyText(value *money.Amount) *string {
	if value == nil {
		return nil
	}
	text := value.String()
	return &text
}

func differenceText(closing, computed *money.Amount) *string {
	if closing == nil || computed == nil {
		return nil
	}
	diff, err := computed.Sub(*closing)
	if err != nil {
		return nil
	}
	return moneyText(&diff)
}
