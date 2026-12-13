package audit

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestRecordNeverFailsTheCallerAndKeepsDetailJSON(t *testing.T) {
	repo := NewMemoryRepository()
	service := NewService(repo, nil, func() time.Time {
		return time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	})
	ctx := WithRequest(context.Background(), "10.0.0.7", "uji/1.0")
	service.Record(ctx, Event{
		Action:   ActionImportCommitted,
		BudgetID: ptr(1),
		Detail:   map[string]any{"imported": 4, "skipped": 1},
	})
	events, page, err := service.List(context.Background(), 1, ListQuery{Page: 1, PerPage: 10})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if page.Total != 1 || len(events) != 1 {
		t.Fatalf("events=%v page=%+v", events, page)
	}
	if events[0].IP != "10.0.0.7" || events[0].UserAgent != "uji/1.0" {
		t.Fatalf("request info=%+v", events[0])
	}
	var detail map[string]any
	if err := json.Unmarshal([]byte(events[0].DetailText), &detail); err != nil {
		t.Fatalf("detail is not JSON: %v (%q)", err, events[0].DetailText)
	}
	if detail["imported"] != float64(4) {
		t.Fatalf("detail=%v", detail)
	}
	if got := events[0].Response().CreatedAt; got != "2026-02-03T04:05:06Z" {
		t.Fatalf("created_at=%q, want injected clock", got)
	}
}

func TestRecordSwallowsRepositoryFailure(t *testing.T) {
	service := NewService(failingRepository{}, nil, time.Now)
	service.Record(context.Background(), Event{Action: ActionLogin})
}

func TestListFiltersByActionAndPaginates(t *testing.T) {
	repo := NewMemoryRepository()
	moment := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	service := NewService(repo, nil, func() time.Time { return moment })
	ctx := context.Background()
	service.Record(ctx, Event{Action: ActionLogin, BudgetID: ptr(1)})
	service.Record(ctx, Event{Action: ActionLoginFailed, BudgetID: ptr(1)})
	service.Record(ctx, Event{Action: ActionPaired, BudgetID: ptr(1)})

	events, page, err := service.List(ctx, 1, ListQuery{Page: 1, PerPage: 2, Action: ""})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(events) != 2 || !page.HasNext || page.Total != 3 {
		t.Fatalf("events=%v page=%+v", events, page)
	}
	filtered, filteredPage, err := service.List(ctx, 1, ListQuery{Action: ActionPaired})
	if err != nil {
		t.Fatalf("filtered list: %v", err)
	}
	if len(filtered) != 1 || filteredPage.Total != 1 || filtered[0].Action != ActionPaired {
		t.Fatalf("filtered=%v page=%+v", filtered, filteredPage)
	}
}

func ptr(value int64) *int64 { return &value }

type failingRepository struct{}

func (failingRepository) Insert(context.Context, Event, string) error { return errTest }

func (failingRepository) List(context.Context, int64, string, int, int) ([]Event, error) {
	return nil, errTest
}

func (failingRepository) Count(context.Context, int64, string) (int64, error) {
	return 0, errTest
}

func (failingRepository) DefaultBudget(context.Context, int64) (int64, error) {
	return 0, errTest
}

var errTest = &testError{}

type testError struct{}

func (*testError) Error() string { return "gagal" }
