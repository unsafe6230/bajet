package reminders

import "bajet/internal/platform/money"

type Reminder struct {
	ID               int64
	PublicID         string
	BudgetID         int64
	Title            string
	Notes            string
	DueOn            string
	Recurrence       string
	RepeatEvery      int
	LeadDays         int
	Amount           money.Amount
	CategoryID       int64
	CategoryPublicID *string
	CategoryName     *string
	IsActive         bool
	LastDoneOn       *string
	CompletedAt      *string
}

type CalendarSchedule struct {
	PublicID         string
	Name             string
	Amount           money.Amount
	Memo             string
	Frequency        string
	DueOn            string
	LastPostedOn     *string
	AccountPublicID  string
	CategoryPublicID *string
	CategoryName     *string
}

type ReminderResponse struct {
	PublicID         string  `json:"public_id"`
	Title            string  `json:"title"`
	Notes            string  `json:"notes"`
	DueOn            string  `json:"due_on"`
	Recurrence       string  `json:"recurrence"`
	RepeatEvery      int     `json:"repeat_every"`
	LeadDays         int     `json:"lead_days"`
	Amount           string  `json:"amount"`
	CategoryPublicID *string `json:"category_public_id"`
	CategoryName     *string `json:"category_name"`
	IsActive         bool    `json:"is_active"`
	LastDoneOn       *string `json:"last_done_on"`
	CompletedAt      *string `json:"completed_at"`
}

type CreateRequest struct {
	Title            string `json:"title"`
	Notes            string `json:"notes,omitempty"`
	DueOn            string `json:"due_on"`
	Recurrence       string `json:"recurrence,omitempty"`
	RepeatEvery      *int   `json:"repeat_every,omitempty"`
	LeadDays         *int   `json:"lead_days,omitempty"`
	Amount           string `json:"amount,omitempty"`
	CategoryPublicID string `json:"category_public_id,omitempty"`
	IsActive         *bool  `json:"is_active,omitempty"`
}

type UpdateRequest struct {
	Title            *string `json:"title,omitempty"`
	Notes            *string `json:"notes,omitempty"`
	DueOn            *string `json:"due_on,omitempty"`
	Recurrence       *string `json:"recurrence,omitempty"`
	RepeatEvery      *int    `json:"repeat_every,omitempty"`
	LeadDays         *int    `json:"lead_days,omitempty"`
	Amount           *string `json:"amount,omitempty"`
	CategoryPublicID *string `json:"category_public_id,omitempty"`
	IsActive         *bool   `json:"is_active,omitempty"`
}

type CalendarReminderResponse struct {
	PublicID         string  `json:"public_id"`
	Title            string  `json:"title"`
	Notes            string  `json:"notes"`
	Date             string  `json:"date"`
	DueOn            string  `json:"due_on"`
	Recurrence       string  `json:"recurrence"`
	RepeatEvery      int     `json:"repeat_every"`
	LeadDays         int     `json:"lead_days"`
	Amount           string  `json:"amount"`
	CategoryPublicID *string `json:"category_public_id"`
	CategoryName     *string `json:"category_name"`
	IsActive         bool    `json:"is_active"`
	LastDoneOn       *string `json:"last_done_on"`
	CompletedAt      *string `json:"completed_at"`
}

type CalendarScheduleResponse struct {
	PublicID         string  `json:"public_id"`
	Name             string  `json:"name"`
	Date             string  `json:"date"`
	DueOn            string  `json:"due_on"`
	Frequency        string  `json:"frequency"`
	Amount           string  `json:"amount"`
	Memo             string  `json:"memo"`
	AccountPublicID  string  `json:"account_public_id"`
	CategoryPublicID *string `json:"category_public_id"`
	CategoryName     *string `json:"category_name"`
}

type CalendarResponse struct {
	From      string                     `json:"from"`
	To        string                     `json:"to"`
	Reminders []CalendarReminderResponse `json:"reminders"`
	Schedules []CalendarScheduleResponse `json:"schedules"`
}

func (r Reminder) Response() ReminderResponse {
	return ReminderResponse{
		PublicID: r.PublicID, Title: r.Title, Notes: r.Notes, DueOn: r.DueOn,
		Recurrence: r.Recurrence, RepeatEvery: r.RepeatEvery, LeadDays: r.LeadDays,
		Amount: r.Amount.String(), CategoryPublicID: r.CategoryPublicID,
		CategoryName: r.CategoryName, IsActive: r.IsActive,
		LastDoneOn: r.LastDoneOn, CompletedAt: r.CompletedAt,
	}
}
