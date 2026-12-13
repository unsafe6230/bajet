package audit

import "time"

// Event is one audit row. Detail may hold small, non-secret context such as an
// import's row counts; it must never hold a password, token, PDF body, or
// transaction amount.
type Event struct {
	PublicID      string         `json:"public_id"`
	BudgetID      *int64         `json:"-"`
	ActorUserID   *int64         `json:"-"`
	DeviceTokenID *int64         `json:"-"`
	Action        string         `json:"action"`
	Target        string         `json:"target"`
	IP            string         `json:"ip"`
	UserAgent     string         `json:"user_agent"`
	Detail        map[string]any `json:"-"`
	DetailText    string         `json:"detail"`
	Actor         string         `json:"actor"`
	Device        string         `json:"device"`
	CreatedAt     time.Time      `json:"-"`
}

type EventResponse struct {
	PublicID  string `json:"public_id"`
	Action    string `json:"action"`
	Target    string `json:"target"`
	Actor     string `json:"actor"`
	Device    string `json:"device"`
	IP        string `json:"ip"`
	UserAgent string `json:"user_agent"`
	Detail    string `json:"detail"`
	CreatedAt string `json:"created_at"`
}

func (e Event) Response() EventResponse {
	created := ""
	if !e.CreatedAt.IsZero() {
		created = e.CreatedAt.UTC().Format(time.RFC3339)
	}
	return EventResponse{
		PublicID: e.PublicID, Action: e.Action, Target: e.Target, Actor: e.Actor,
		Device: e.Device, IP: e.IP, UserAgent: e.UserAgent, Detail: e.DetailText,
		CreatedAt: created,
	}
}

type Page struct {
	Page    int   `json:"page"`
	PerPage int   `json:"per_page"`
	Total   int64 `json:"total"`
	HasNext bool  `json:"has_next"`
}

type ListResponse struct {
	Items []EventResponse `json:"items"`
	Page  Page            `json:"page"`
}
