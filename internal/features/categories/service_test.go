package categories

import (
	"context"
	"errors"
	"testing"
	"time"
)

func newService() (*Service, *MemoryRepository) {
	repo := NewMemoryRepository()
	return NewService(
		repo,
		func() time.Time { return time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC) },
	), repo
}

func TestGroupAndCategoryLifecycle(t *testing.T) {
	service, _ := newService()
	ctx := context.Background()
	group, err := service.CreateGroup(ctx, 1, GroupRequest{Name: "Rumah"})
	if err != nil {
		t.Fatalf("group: %v", err)
	}
	category, err := service.Create(ctx, 1, CategoryRequest{
		GroupPublicID: group.PublicID, Name: "Listrik",
	})
	if err != nil {
		t.Fatalf("category: %v", err)
	}
	if category.GroupPublicID != group.PublicID {
		t.Fatalf("group=%q, want %q", category.GroupPublicID, group.PublicID)
	}
	if err := service.DeleteGroup(ctx, 1, group.PublicID); !errors.Is(err, ErrGroupInUse) {
		t.Fatalf("delete used group: %v", err)
	}
}

func TestDeletingUsedCategoryHidesItAndAnswersConflict(t *testing.T) {
	service, repo := newService()
	ctx := context.Background()
	group, _ := service.CreateGroup(ctx, 1, GroupRequest{Name: "Rumah"})
	category, _ := service.Create(ctx, 1, CategoryRequest{
		GroupPublicID: group.PublicID, Name: "Listrik",
	})
	repo.Use(category.ID)
	if err := service.Delete(ctx, 1, category.PublicID); !errors.Is(err, ErrCategoryInUse) {
		t.Fatalf("delete used: %v", err)
	}
	items, _, err := service.List(ctx, 1)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("hidden category must not be listed: %d", len(items))
	}
}
