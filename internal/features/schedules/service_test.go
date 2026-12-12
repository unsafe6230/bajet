package schedules

import (
	"context"
	"errors"
	"testing"
	"time"
)

func newService() (*Service, *MemoryRepository) {
	repo := NewMemoryRepository()
	repo.Seed("acc_checking", "pay_rent", "cat_home")
	return NewService(repo, func() time.Time {
		return time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	}), repo
}

func TestDueAndPostAreIdempotentPerMonth(t *testing.T) {
	service, repo := newService()
	ctx := context.Background()
	created, err := service.Create(ctx, 1, CreateRequest{
		AccountPublicID: "acc_checking", PayeePublicID: "pay_rent",
		CategoryPublicID: "cat_home", Name: "Sewa", Amount: "-1200.00",
		Frequency: "monthly", DueOn: "2026-08-05",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	due, err := service.Due(ctx, 1, "2026-08-31")
	if err != nil || len(due) != 1 {
		t.Fatalf("due=%d err=%v", len(due), err)
	}
	if _, err := service.Post(ctx, 1, created.PublicID, PostRequest{}); err != nil {
		t.Fatalf("post: %v", err)
	}
	if len(repo.Posted()) != 1 {
		t.Fatalf("posted=%v", repo.Posted())
	}
	if _, err := service.Post(ctx, 1, created.PublicID, PostRequest{
		OccurredOn: "2026-08-05",
	}); !errors.Is(err, ErrAlreadyPosted) {
		t.Fatalf("second post: %v", err)
	}
}

func TestUpdateMovesNextDueForward(t *testing.T) {
	service, _ := newService()
	ctx := context.Background()
	created, _ := service.Create(ctx, 1, CreateRequest{
		AccountPublicID: "acc_checking", Name: "Listrik", Amount: "-100.00",
		Frequency: "monthly", DueOn: "2026-08-05",
	})
	if _, err := service.Post(ctx, 1, created.PublicID, PostRequest{}); err != nil {
		t.Fatalf("post: %v", err)
	}
	items, err := service.List(ctx, 1)
	if err != nil || len(items) != 1 {
		t.Fatalf("list: %v", err)
	}
	if items[0].NextDueOn != "2026-09-05" {
		t.Fatalf("next=%s", items[0].NextDueOn)
	}
}
