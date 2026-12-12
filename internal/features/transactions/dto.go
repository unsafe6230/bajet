package transactions

import "bajet/internal/platform/money"

type Split struct {
	ID               int64
	CategoryID       int64
	CategoryPublicID string
	Amount           money.Amount
	Memo             string
}

type Transaction struct {
	ID               int64
	PublicID         string
	AccountID        int64
	AccountPublicID  string
	PayeeID          int64
	PayeePublicID    *string
	CategoryID       int64
	CategoryPublicID *string
	OccurredOn       string
	Amount           money.Amount
	Memo             string
	State            string
	Source           string
	TransferGroupID  *string
	BalanceAfter     money.Amount
	Splits           []Split
}

type SplitResponse struct {
	CategoryPublicID string `json:"category_public_id"`
	Amount           string `json:"amount"`
	Memo             string `json:"memo,omitempty"`
}

type Response struct {
	PublicID         string          `json:"public_id"`
	AccountPublicID  string          `json:"account_public_id"`
	PayeePublicID    *string         `json:"payee_public_id"`
	CategoryPublicID *string         `json:"category_public_id"`
	OccurredOn       string          `json:"occurred_on"`
	Amount           string          `json:"amount"`
	Memo             string          `json:"memo"`
	State            string          `json:"state"`
	Source           string          `json:"source"`
	TransferGroupID  *string         `json:"transfer_group_id"`
	BalanceAfter     string          `json:"balance_after"`
	Splits           []SplitResponse `json:"splits,omitempty"`
}

type SplitRequest struct {
	CategoryPublicID string `json:"category_public_id"`
	Amount           string `json:"amount"`
	Memo             string `json:"memo,omitempty"`
}

type CreateRequest struct {
	AccountPublicID  string         `json:"account_public_id"`
	PayeePublicID    string         `json:"payee_public_id,omitempty"`
	CategoryPublicID string         `json:"category_public_id,omitempty"`
	OccurredOn       string         `json:"occurred_on"`
	Amount           string         `json:"amount"`
	Memo             string         `json:"memo,omitempty"`
	State            string         `json:"state,omitempty"`
	Splits           []SplitRequest `json:"splits,omitempty"`
}

type UpdateRequest struct {
	AccountPublicID  *string         `json:"account_public_id,omitempty"`
	PayeePublicID    *string         `json:"payee_public_id,omitempty"`
	CategoryPublicID *string         `json:"category_public_id,omitempty"`
	OccurredOn       *string         `json:"occurred_on,omitempty"`
	Amount           *string         `json:"amount,omitempty"`
	Memo             *string         `json:"memo,omitempty"`
	State            *string         `json:"state,omitempty"`
	Splits           *[]SplitRequest `json:"splits,omitempty"`
}

type TransferRequest struct {
	FromAccountPublicID string `json:"from_account_public_id"`
	ToAccountPublicID   string `json:"to_account_public_id"`
	Amount              string `json:"amount"`
	OccurredOn          string `json:"occurred_on"`
	Memo                string `json:"memo,omitempty"`
	CategoryPublicID    string `json:"category_public_id,omitempty"`
}

type Page struct {
	Page    int   `json:"page"`
	PerPage int   `json:"per_page"`
	Total   int64 `json:"total"`
	HasNext bool  `json:"has_next"`
}

type ListResponse struct {
	Items []Response `json:"items"`
	Page  Page       `json:"page"`
}

type ListQuery struct {
	AccountPublicID  string
	CategoryPublicID string
	AccountID        *int64
	CategoryID       *int64
	Month            string
	State            string
	Q                string
	Page             int
	PerPage          int
}

type NewSplit struct {
	CategoryID int64
	Amount     money.Amount
	Memo       string
}

type NewTransaction struct {
	PublicID        string
	BudgetID        int64
	AccountID       int64
	PayeeID         int64
	CategoryID      int64
	OccurredOn      string
	Amount          money.Amount
	Memo            string
	State           string
	Source          string
	TransferGroupID string
	CreatedBy       int64
	Splits          []NewSplit
}

type UpdateInput struct {
	PublicID      string
	AccountID     int64
	PayeeID       int64
	CategoryID    int64
	OccurredOn    string
	Amount        money.Amount
	Memo          string
	State         string
	ReplaceSplits bool
	Splits        []NewSplit
}

type TransferInput struct {
	PublicIDs     [2]string
	BudgetID      int64
	FromAccountID int64
	ToAccountID   int64
	CategoryID    int64
	Amount        money.Amount
	OccurredOn    string
	Memo          string
	GroupID       string
	CreatedBy     int64
}

func (t Transaction) Response() Response {
	response := Response{
		PublicID:         t.PublicID,
		AccountPublicID:  t.AccountPublicID,
		PayeePublicID:    t.PayeePublicID,
		CategoryPublicID: t.CategoryPublicID,
		OccurredOn:       t.OccurredOn,
		Amount:           t.Amount.String(),
		Memo:             t.Memo,
		State:            t.State,
		Source:           t.Source,
		TransferGroupID:  t.TransferGroupID,
		BalanceAfter:     t.BalanceAfter.String(),
	}
	if len(t.Splits) > 0 {
		response.Splits = make([]SplitResponse, 0, len(t.Splits))
		for _, split := range t.Splits {
			response.Splits = append(response.Splits, SplitResponse{
				CategoryPublicID: split.CategoryPublicID,
				Amount:           split.Amount.String(),
				Memo:             split.Memo,
			})
		}
	}
	return response
}
