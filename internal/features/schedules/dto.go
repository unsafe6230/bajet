package schedules

import "bajet/internal/platform/money"

type Schedule struct {
	ID               int64
	PublicID         string
	BudgetID         int64
	AccountID        int64
	AccountPublicID  string
	PayeeID          int64
	PayeePublicID    *string
	CategoryID       int64
	CategoryPublicID *string
	Name             string
	Amount           money.Amount
	Memo             string
	Frequency        string
	DueOn            string
	IsActive         bool
	LastPostedOn     *string
	PostedMonth      *string
	NextDueOn        string
}

type Response struct {
	PublicID         string  `json:"public_id"`
	AccountPublicID  string  `json:"account_public_id"`
	PayeePublicID    *string `json:"payee_public_id"`
	CategoryPublicID *string `json:"category_public_id"`
	Name             string  `json:"name"`
	Amount           string  `json:"amount"`
	Memo             string  `json:"memo"`
	Frequency        string  `json:"frequency"`
	DueOn            string  `json:"due_on"`
	NextDueOn        string  `json:"next_due_on"`
	IsActive         bool    `json:"is_active"`
	LastPostedOn     *string `json:"last_posted_on"`
	PostedMonth      *string `json:"posted_month"`
}

type CreateRequest struct {
	AccountPublicID  string `json:"account_public_id"`
	PayeePublicID    string `json:"payee_public_id,omitempty"`
	CategoryPublicID string `json:"category_public_id,omitempty"`
	Name             string `json:"name"`
	Amount           string `json:"amount"`
	Memo             string `json:"memo,omitempty"`
	Frequency        string `json:"frequency"`
	DueOn            string `json:"due_on"`
	IsActive         *bool  `json:"is_active,omitempty"`
}

type UpdateRequest struct {
	AccountPublicID  *string `json:"account_public_id,omitempty"`
	PayeePublicID    *string `json:"payee_public_id,omitempty"`
	CategoryPublicID *string `json:"category_public_id,omitempty"`
	Name             *string `json:"name,omitempty"`
	Amount           *string `json:"amount,omitempty"`
	Memo             *string `json:"memo,omitempty"`
	Frequency        *string `json:"frequency,omitempty"`
	DueOn            *string `json:"due_on,omitempty"`
	IsActive         *bool   `json:"is_active,omitempty"`
}

type PostRequest struct {
	OccurredOn string `json:"occurred_on,omitempty"`
}

func (s Schedule) Response() Response {
	return Response{
		PublicID:         s.PublicID,
		AccountPublicID:  s.AccountPublicID,
		PayeePublicID:    s.PayeePublicID,
		CategoryPublicID: s.CategoryPublicID,
		Name:             s.Name,
		Amount:           s.Amount.String(),
		Memo:             s.Memo,
		Frequency:        s.Frequency,
		DueOn:            s.DueOn,
		NextDueOn:        s.NextDueOn,
		IsActive:         s.IsActive,
		LastPostedOn:     s.LastPostedOn,
		PostedMonth:      s.PostedMonth,
	}
}
