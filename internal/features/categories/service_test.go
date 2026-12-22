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

func TestReorderGroupsKeepsLockedGroupSlot(t *testing.T) {
	service, repo := newService()
	ctx := context.Background()
	first, _ := service.CreateGroup(ctx, 1, GroupRequest{Name: "Satu", SortOrder: 0})
	locked, _ := service.CreateGroup(ctx, 1, GroupRequest{Name: "Pembayaran Kartu", SortOrder: 1})
	third, _ := service.CreateGroup(ctx, 1, GroupRequest{Name: "Tiga", SortOrder: 2})
	for index := range repo.groups {
		if repo.groups[index].PublicID == locked.PublicID {
			repo.groups[index].IsLocked = true
		}
	}
	groups, err := service.ReorderGroups(ctx, 1, OrderRequest{IDs: []string{
		third.PublicID, locked.PublicID, first.PublicID,
	}})
	if err != nil {
		t.Fatalf("reorder: %v", err)
	}
	got := []string{groups[0].PublicID, groups[1].PublicID, groups[2].PublicID}
	want := []string{third.PublicID, locked.PublicID, first.PublicID}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("order=%v, want %v", got, want)
		}
	}
	_, err = service.ReorderGroups(ctx, 1, OrderRequest{IDs: []string{
		locked.PublicID, first.PublicID, third.PublicID,
	}})
	if !errors.Is(err, ErrLocked) {
		t.Fatalf("move locked: %v", err)
	}
	if err := service.DeleteGroup(ctx, 1, locked.PublicID); !errors.Is(err, ErrLocked) {
		t.Fatalf("delete locked: %v", err)
	}
}

func TestReorderCategoriesAndLockedGroup(t *testing.T) {
	service, repo := newService()
	ctx := context.Background()
	group, _ := service.CreateGroup(ctx, 1, GroupRequest{Name: "Rumah", SortOrder: 1})
	first, _ := service.Create(
		ctx,
		1,
		CategoryRequest{GroupPublicID: group.PublicID, Name: "Satu", SortOrder: 0},
	)
	second, _ := service.Create(
		ctx,
		1,
		CategoryRequest{GroupPublicID: group.PublicID, Name: "Dua", SortOrder: 1},
	)
	third, _ := service.Create(
		ctx,
		1,
		CategoryRequest{GroupPublicID: group.PublicID, Name: "Tiga", SortOrder: 2},
	)
	items, _, err := service.ReorderCategories(ctx, 1, OrderRequest{IDs: []string{
		third.PublicID, first.PublicID, second.PublicID,
	}})
	if err != nil {
		t.Fatalf("reorder categories: %v", err)
	}
	if items[0].PublicID != third.PublicID || items[1].PublicID != first.PublicID ||
		items[2].PublicID != second.PublicID {
		t.Fatalf("items=%+v", items)
	}

	lockedGroup, _ := service.CreateGroup(ctx, 1, GroupRequest{Name: "Kartu", SortOrder: 2})
	lockedFirst, _ := service.Create(
		ctx,
		1,
		CategoryRequest{GroupPublicID: lockedGroup.PublicID, Name: "A", SortOrder: 0},
	)
	lockedSecond, _ := service.Create(
		ctx,
		1,
		CategoryRequest{GroupPublicID: lockedGroup.PublicID, Name: "B", SortOrder: 1},
	)
	for index := range repo.groups {
		if repo.groups[index].PublicID == lockedGroup.PublicID {
			repo.groups[index].IsLocked = true
		}
	}
	ids := []string{
		third.PublicID,
		first.PublicID,
		second.PublicID,
		lockedSecond.PublicID,
		lockedFirst.PublicID,
	}
	if _, _, err := service.ReorderCategories(
		ctx,
		1,
		OrderRequest{IDs: ids},
	); !errors.Is(
		err,
		ErrLocked,
	) {
		t.Fatalf("reorder locked categories: %v", err)
	}
	_, err = service.Update(ctx, 1, lockedFirst.PublicID, CategoryRequest{
		GroupPublicID: lockedGroup.PublicID, Name: "A", SortOrder: 5,
	})
	if !errors.Is(err, ErrLocked) {
		t.Fatalf("update locked category order: %v", err)
	}
}
