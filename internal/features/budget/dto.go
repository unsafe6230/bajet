package budget

import "bajet/internal/platform/money"

// Budget is one budget plus the caller's role in it.
type Budget struct {
	ID         int64
	PublicID   string
	Name       string
	Currency   string
	Timezone   string
	FirstMonth string
	Role       string
}

// Membership is what a budget-scoped middleware needs to resolve.
type Membership struct {
	ID          int64
	PublicID    string
	Role        string
	ActorUserID int64
}

// Member is one row of the member list.
type Member struct {
	UserPublicID string
	Username     string
	DisplayName  string
	Role         string
}

type BudgetResponse struct {
	PublicID   string `json:"public_id"`
	Name       string `json:"name"`
	Currency   string `json:"currency"`
	Timezone   string `json:"timezone"`
	FirstMonth string `json:"first_month"`
	Role       string `json:"role"`
}

type CreateRequest struct {
	Name       string `json:"name"`
	Currency   string `json:"currency,omitempty"`
	Timezone   string `json:"timezone,omitempty"`
	FirstMonth string `json:"first_month"`
}

type UpdateRequest struct {
	Name     string `json:"name"`
	Timezone string `json:"timezone,omitempty"`
}

type AddMemberRequest struct {
	UserPublicID string `json:"user_public_id,omitempty"`
	Username     string `json:"username,omitempty"`
	Role         string `json:"role,omitempty"`
}

type MemberResponse struct {
	UserPublicID string `json:"user_public_id"`
	Username     string `json:"username"`
	DisplayName  string `json:"display_name"`
	Role         string `json:"role"`
}

func (b Budget) Response() BudgetResponse {
	return BudgetResponse{
		PublicID:   b.PublicID,
		Name:       b.Name,
		Currency:   b.Currency,
		Timezone:   b.Timezone,
		FirstMonth: b.FirstMonth,
		Role:       b.Role,
	}
}

func (m Member) Response() MemberResponse {
	return MemberResponse(m)
}

type MonthTargetResponse struct {
	Cadence      string  `json:"cadence"`
	Behavior     string  `json:"behavior"`
	Amount       string  `json:"amount_minor"`
	Underfunded  string  `json:"underfunded_minor"`
	DueDay       *int    `json:"due_day"`
	DueMonth     *int    `json:"due_month"`
	DueDate      *string `json:"due_date"`
	RepeatMonths *int    `json:"repeat_months"`
	StartMonth   *string `json:"start_month"`
	EndMonth     *string `json:"end_month"`
	Snoozed      bool    `json:"snoozed"`
}

type MonthCategoryResponse struct {
	ID        string               `json:"id"`
	Name      string               `json:"name"`
	Assigned  string               `json:"assigned_minor"`
	Activity  string               `json:"activity_minor"`
	Available string               `json:"available_minor"`
	Target    *MonthTargetResponse `json:"target"`
	IsHidden  bool                 `json:"is_hidden"`
}

type MonthGroupResponse struct {
	ID         string                  `json:"id"`
	Name       string                  `json:"name"`
	SortOrder  int                     `json:"sort_order"`
	IsHidden   bool                    `json:"is_hidden"`
	IsLocked   bool                    `json:"is_locked"`
	Categories []MonthCategoryResponse `json:"categories"`
}

type PaymentCategoryResponse struct {
	ID        string `json:"id"`
	Available string `json:"available_minor"`
	Assigned  string `json:"assigned_minor"`
	Activity  string `json:"activity_minor"`
}

type CreditAccountResponse struct {
	AccountID       string                   `json:"account_id"`
	Name            string                   `json:"name"`
	Balance         string                   `json:"balance_minor"`
	PaymentCategory *PaymentCategoryResponse `json:"payment_category"`
}

type MonthResponse struct {
	Month          string                  `json:"month"`
	RTA            string                  `json:"rta_minor"`
	Income         string                  `json:"income_minor"`
	Assigned       string                  `json:"assigned_minor"`
	Activity       string                  `json:"activity_minor"`
	Overspend      string                  `json:"overspend_minor"`
	Groups         []MonthGroupResponse    `json:"groups"`
	CreditAccounts []CreditAccountResponse `json:"credit_accounts"`
}

type AssignmentItem struct {
	CategoryID string `json:"category_id"`
	Amount     string `json:"amount_minor"`
}

type AssignmentsRequest struct {
	Items []AssignmentItem `json:"items"`
}

type MoveRequest struct {
	FromCategoryID string `json:"from_category_id"`
	ToCategoryID   string `json:"to_category_id"`
	Amount         string `json:"amount_minor"`
}

type TargetResponse struct {
	CategoryID   string  `json:"category_id"`
	Cadence      string  `json:"cadence"`
	Behavior     string  `json:"behavior"`
	Amount       string  `json:"amount_minor"`
	DueDay       *int    `json:"due_day"`
	DueMonth     *int    `json:"due_month"`
	DueDate      *string `json:"due_date"`
	RepeatMonths *int    `json:"repeat_months"`
	StartMonth   *string `json:"start_month"`
	EndMonth     *string `json:"end_month"`
}

type TargetListResponse struct {
	Items []TargetResponse `json:"items"`
}

type TargetRequest struct {
	Cadence      string  `json:"cadence"`
	Behavior     string  `json:"behavior"`
	Amount       string  `json:"amount_minor"`
	DueDay       *int    `json:"due_day"`
	DueMonth     *int    `json:"due_month"`
	DueDate      *string `json:"due_date"`
	RepeatMonths *int    `json:"repeat_months"`
	StartMonth   *string `json:"start_month"`
	EndMonth     *string `json:"end_month"`
}

type MonthListItem struct {
	Month string `json:"month"`
}

type MonthListResponse struct {
	FirstMonth string          `json:"first_month"`
	Items      []MonthListItem `json:"items"`
}

func monthResponse(result MonthResult) MonthResponse {
	groups := make([]MonthGroupResponse, 0, len(result.Groups))
	for _, group := range result.Groups {
		categories := make([]MonthCategoryResponse, 0, len(group.Categories))
		for _, category := range group.Categories {
			entry := MonthCategoryResponse{
				ID: category.PublicID, Name: category.Name,
				Assigned: category.Assigned.String(), Activity: category.Activity.String(),
				Available: category.Available.String(), IsHidden: category.IsHidden,
			}
			if category.Target != nil {
				entry.Target = &MonthTargetResponse{
					Cadence: category.Target.Cadence, Behavior: category.Target.Behavior,
					Amount:       category.Target.Amount.String(),
					Underfunded:  category.Target.Underfunded.String(),
					DueDay:       category.Target.DueDay,
					DueMonth:     category.Target.DueMonth,
					DueDate:      category.Target.DueDate,
					RepeatMonths: category.Target.RepeatMonths,
					StartMonth:   category.Target.StartMonth,
					EndMonth:     category.Target.EndMonth,
					Snoozed:      category.Target.Snoozed,
				}
			}
			categories = append(categories, entry)
		}
		groups = append(groups, MonthGroupResponse{
			ID:         group.PublicID,
			Name:       group.Name,
			SortOrder:  group.SortOrder,
			IsHidden:   group.IsHidden,
			IsLocked:   group.IsLocked,
			Categories: categories,
		})
	}
	credits := make([]CreditAccountResponse, 0, len(result.CreditAccounts))
	for _, account := range result.CreditAccounts {
		entry := CreditAccountResponse{
			AccountID: account.AccountPublicID, Name: account.Name,
			Balance: account.Balance.String(),
		}
		if account.PaymentCategory != nil {
			entry.PaymentCategory = &PaymentCategoryResponse{
				ID:        account.PaymentCategory.PublicID,
				Available: account.PaymentCategory.Available.String(),
				Assigned:  account.PaymentCategory.Assigned.String(),
				Activity:  account.PaymentCategory.Activity.String(),
			}
		}
		credits = append(credits, entry)
	}
	return MonthResponse{
		Month: result.Month, RTA: result.RTA.String(), Income: result.Income.String(),
		Assigned: result.Assigned.String(), Activity: result.Activity.String(),
		Overspend: result.Overspend.String(), Groups: groups, CreditAccounts: credits,
	}
}

type assignmentInput struct {
	CategoryID int64
	Amount     money.Amount
}
