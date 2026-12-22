package reminders

import (
	"context"
	"errors"
	"testing"
	"time"
)

func fixedClock(value time.Time) func() time.Time {
	return func() time.Time { return value }
}

func TestCreateValidationAndCategory(t *testing.T) {
	repo := NewMemoryRepository()
	repo.SeedCategory("cat_1")
	service := NewService(repo, fixedClock(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)))
	ctx := context.Background()

	created, err := service.Create(ctx, 1, CreateRequest{
		Title: "Ganti oli", DueOn: "2026-06-01", Recurrence: "monthly",
		RepeatEvery: intPtr(6), LeadDays: intPtr(14), Amount: "250000.00",
		CategoryPublicID: "cat_1",
	})
	if err != nil {
		t.Fatalf("create reminder: %v", err)
	}
	if created.Title != "Ganti oli" || created.Recurrence != "monthly" || created.RepeatEvery != 6 {
		t.Fatalf("unexpected reminder: %+v", created)
	}
	if created.CategoryPublicID == nil || *created.CategoryPublicID != "cat_1" {
		t.Fatalf("category not linked: %+v", created)
	}
	if created.Amount.String() != "250000.00" {
		t.Fatalf("amount = %s", created.Amount.String())
	}

	if _, err := service.Create(
		ctx,
		1,
		CreateRequest{Title: "", DueOn: "2026-06-01"},
	); !errors.Is(
		err,
		ErrInvalid,
	) {
		t.Fatalf("empty title err = %v", err)
	}
	if _, err := service.Create(
		ctx,
		1,
		CreateRequest{Title: "X", DueOn: "2026-02-30"},
	); !errors.Is(
		err,
		ErrInvalid,
	) {
		t.Fatalf("invalid date err = %v", err)
	}
	if _, err := service.Create(ctx, 1, CreateRequest{
		Title: "X", DueOn: "2026-06-01", CategoryPublicID: "missing",
	}); !errors.Is(err, ErrCategoryNotFound) {
		t.Fatalf("missing category err = %v", err)
	}
}

func TestCompleteRecurringAdvancesFromDueDate(t *testing.T) {
	repo := NewMemoryRepository()
	now := time.Date(2026, 3, 1, 2, 0, 0, 0, time.UTC) // 2026-03-01 09:00 Asia/Jakarta
	service := NewService(repo, fixedClock(now))
	ctx := context.Background()

	created, err := service.Create(ctx, 1, CreateRequest{
		Title: "STNK", DueOn: "2026-01-31", Recurrence: "monthly",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	completed, err := service.Complete(ctx, 1, created.PublicID)
	if err != nil {
		t.Fatalf("complete: %v", err)
	}
	if completed.DueOn != "2026-03-28" {
		t.Fatalf("due_on = %s, want 2026-03-28", completed.DueOn)
	}
	if completed.LastDoneOn == nil || *completed.LastDoneOn != "2026-01-31" {
		t.Fatalf("last_done_on = %v", completed.LastDoneOn)
	}
	if !completed.IsActive {
		t.Fatal("recurring reminder became inactive")
	}
}

func TestCompleteOneTimeMarksDone(t *testing.T) {
	repo := NewMemoryRepository()
	now := time.Date(2026, 3, 1, 2, 0, 0, 0, time.UTC)
	service := NewService(repo, fixedClock(now))
	ctx := context.Background()

	created, err := service.Create(ctx, 1, CreateRequest{Title: "Servis", DueOn: "2026-02-20"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	completed, err := service.Complete(ctx, 1, created.PublicID)
	if err != nil {
		t.Fatalf("complete: %v", err)
	}
	if completed.IsActive || completed.CompletedAt == nil {
		t.Fatalf("one-time reminder still active: %+v", completed)
	}
	if _, err := service.Complete(ctx, 1, created.PublicID); !errors.Is(err, ErrAlreadyDone) {
		t.Fatalf("second complete err = %v", err)
	}
}

func TestCalendarExpandsRemindersAndSchedules(t *testing.T) {
	repo := NewMemoryRepository()
	repo.SeedSchedules(CalendarSchedule{
		PublicID: "sch_1", Name: "Listrik", Amount: 30000000,
		Frequency: "weekly", DueOn: "2026-01-05", AccountPublicID: "acc_1",
	})
	service := NewService(repo, fixedClock(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)))
	ctx := context.Background()

	if _, err := service.Create(ctx, 1, CreateRequest{
		Title: "Ganti oli", DueOn: "2026-01-31", Recurrence: "monthly", RepeatEvery: intPtr(1),
	}); err != nil {
		t.Fatalf("create: %v", err)
	}
	result, err := service.Calendar(ctx, 1, "2026-01-01", "2026-03-31")
	if err != nil {
		t.Fatalf("calendar: %v", err)
	}
	wantReminderDates := []string{"2026-01-31", "2026-02-28", "2026-03-28"}
	if len(result.Reminders) != len(wantReminderDates) {
		t.Fatalf(
			"reminder occurrences = %d, want %d: %+v",
			len(result.Reminders),
			len(wantReminderDates),
			result.Reminders,
		)
	}
	for index, want := range wantReminderDates {
		if result.Reminders[index].Date != want {
			t.Fatalf("reminder[%d] = %s, want %s", index, result.Reminders[index].Date, want)
		}
	}
	if len(result.Schedules) != 13 {
		t.Fatalf("schedule occurrences = %d, want 13", len(result.Schedules))
	}
	if result.Schedules[0].Date != "2026-01-05" || result.Schedules[0].Amount != "300000.00" {
		t.Fatalf("unexpected first schedule: %+v", result.Schedules[0])
	}
	if _, err := service.Calendar(ctx, 1, "2026-01-01", "2027-03-01"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("oversized range err = %v", err)
	}
	if _, err := service.Calendar(ctx, 1, "2026-03-01", "2026-01-01"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("reversed range err = %v", err)
	}
}

func TestUpdateClearsCategoryAndLeadDays(t *testing.T) {
	repo := NewMemoryRepository()
	repo.SeedCategory("cat_1")
	service := NewService(repo, fixedClock(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)))
	ctx := context.Background()

	created, err := service.Create(ctx, 1, CreateRequest{
		Title: "Pajak", DueOn: "2026-04-01", CategoryPublicID: "cat_1",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	empty := ""
	lead := 0
	updated, err := service.Update(ctx, 1, created.PublicID, UpdateRequest{
		CategoryPublicID: &empty, LeadDays: &lead,
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.CategoryID != 0 || updated.CategoryPublicID != nil {
		t.Fatalf("category not cleared: %+v", updated)
	}
	if updated.LeadDays != 0 {
		t.Fatalf("lead_days = %d", updated.LeadDays)
	}
}

func intPtr(value int) *int {
	return &value
}
