package accounts

import (
	"bajet/internal/platform/money"
)

type Account struct {
	ID             int64
	PublicID       string
	BudgetID       int64
	Name           string
	Kind           string
	OpeningBalance money.Amount
	IsOnBudget     bool
	IsClosed       bool
	SortOrder      int
	Balance        money.Amount
}

type Reconciliation struct {
	ID               int64
	PublicID         string
	ReconciledOn     string
	StatementBalance money.Amount
	AdjustmentID     *string
	CreatedAt        string
}

type AccountResponse struct {
	PublicID       string `json:"public_id"`
	Name           string `json:"name"`
	Kind           string `json:"kind"`
	OpeningBalance string `json:"opening_balance"`
	Balance        string `json:"balance"`
	IsOnBudget     bool   `json:"is_on_budget"`
	IsClosed       bool   `json:"is_closed"`
	SortOrder      int    `json:"sort_order"`
}

type CreateRequest struct {
	Name           string `json:"name"`
	Kind           string `json:"kind"`
	OpeningBalance string `json:"opening_balance"`
	IsOnBudget     *bool  `json:"is_on_budget,omitempty"`
	SortOrder      int    `json:"sort_order,omitempty"`
}

type UpdateRequest struct {
	Name           *string `json:"name,omitempty"`
	Kind           *string `json:"kind,omitempty"`
	OpeningBalance *string `json:"opening_balance,omitempty"`
	IsOnBudget     *bool   `json:"is_on_budget,omitempty"`
	IsClosed       *bool   `json:"is_closed,omitempty"`
	SortOrder      *int    `json:"sort_order,omitempty"`
}

type ReconcileRequest struct {
	StatementBalance string `json:"statement_balance"`
	ReconciledOn     string `json:"reconciled_on"`
}

type ReconciliationResponse struct {
	PublicID         string  `json:"public_id"`
	ReconciledOn     string  `json:"reconciled_on"`
	StatementBalance string  `json:"statement_balance"`
	AdjustmentID     *string `json:"adjustment_transaction_id"`
	CreatedAt        string  `json:"created_at"`
}

func (a Account) Response() AccountResponse {
	return AccountResponse{
		PublicID:       a.PublicID,
		Name:           a.Name,
		Kind:           a.Kind,
		OpeningBalance: a.OpeningBalance.String(),
		Balance:        a.Balance.String(),
		IsOnBudget:     a.IsOnBudget,
		IsClosed:       a.IsClosed,
		SortOrder:      a.SortOrder,
	}
}

func (r Reconciliation) Response() ReconciliationResponse {
	return ReconciliationResponse{
		PublicID:         r.PublicID,
		ReconciledOn:     r.ReconciledOn,
		StatementBalance: r.StatementBalance.String(),
		AdjustmentID:     r.AdjustmentID,
		CreatedAt:        r.CreatedAt,
	}
}
