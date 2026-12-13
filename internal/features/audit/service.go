package audit

import (
	"context"
	"encoding/json"
	"time"

	"bajet/internal/pkg/log"
	"bajet/internal/pkg/publicid"
	"bajet/internal/platform/clock"
)

const (
	defaultPerPage = 25
	maxPerPage     = 100
)

type requestInfo struct {
	ip        string
	userAgent string
}

type requestKey struct{}

// WithRequest carries the caller's address and user agent to services that
// record audit events without knowing about HTTP.
func WithRequest(ctx context.Context, ip, userAgent string) context.Context {
	return context.WithValue(ctx, requestKey{}, requestInfo{ip: ip, userAgent: userAgent})
}

func requestFrom(ctx context.Context) requestInfo {
	info, _ := ctx.Value(requestKey{}).(requestInfo)
	return info
}

type Service struct {
	repo    Repository
	budgets BudgetLookup
	log     *log.Logger
	now     func() time.Time
}

func NewService(repo Repository, logger *log.Logger, now func() time.Time) *Service {
	if now == nil {
		now = clock.System
	}
	if logger == nil {
		logger = log.NewWriter(nil, "error")
	}
	return &Service{repo: repo, log: logger.Scope("audit"), now: now}
}

func (s *Service) WithBudgets(budgets BudgetLookup) *Service {
	s.budgets = budgets
	return s
}

// Record writes one event. A failure is logged and swallowed: auditing must
// never decide whether the business operation it describes succeeds.
func (s *Service) Record(ctx context.Context, event Event) {
	if s == nil || s.repo == nil || event.Action == "" {
		return
	}
	prepared, detail, err := s.prepare(ctx, event)
	if err != nil {
		s.log.Errorw("prepare audit event failed", "action", event.Action, "error", err)
		return
	}
	if err := s.repo.Insert(ctx, prepared, detail); err != nil {
		s.log.Errorw("record audit event failed", "action", prepared.Action, "error", err)
	}
}

func (s *Service) prepare(ctx context.Context, event Event) (Event, string, error) {
	info := requestFrom(ctx)
	if event.IP == "" {
		event.IP = info.ip
	}
	if event.UserAgent == "" {
		event.UserAgent = info.userAgent
	}
	s.fillBudget(ctx, &event)
	detail := "{}"
	if len(event.Detail) > 0 {
		encoded, err := json.Marshal(event.Detail)
		if err != nil {
			return event, "", err
		}
		detail = string(encoded)
	}
	if event.PublicID == "" {
		id, err := publicid.New()
		if err != nil {
			return event, "", err
		}
		event.PublicID = id
	}
	if event.CreatedAt.IsZero() {
		event.CreatedAt = s.now().UTC()
	}
	return event, detail, nil
}

func (s *Service) fillBudget(ctx context.Context, event *Event) {
	if event.BudgetID != nil || event.ActorUserID == nil || s.budgets == nil {
		return
	}
	id, err := s.budgets.DefaultScopeID(ctx, *event.ActorUserID)
	if err == nil && id > 0 {
		event.BudgetID = &id
	}
}

func (s *Service) List(
	ctx context.Context,
	budgetID int64,
	query ListQuery,
) ([]Event, Page, error) {
	page := query.Page
	if page < 1 {
		page = 1
	}
	perPage := query.PerPage
	if perPage < 1 {
		perPage = defaultPerPage
	}
	if perPage > maxPerPage {
		perPage = maxPerPage
	}
	total, err := s.repo.Count(ctx, budgetID, query.Action)
	if err != nil {
		return nil, Page{}, err
	}
	events, err := s.repo.List(ctx, budgetID, query.Action, perPage, (page-1)*perPage)
	if err != nil {
		return nil, Page{}, err
	}
	return events, Page{
		Page: page, PerPage: perPage, Total: total,
		HasNext: int64(page*perPage) < total,
	}, nil
}
