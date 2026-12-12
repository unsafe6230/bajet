package budget

import (
	"context"
	"errors"
	"testing"
	"time"
)

func newTestService() (*Service, *MemoryRepository) {
	repo := NewMemoryRepository()
	repo.RegisterUser(1, "usr_budi")
	repo.RegisterUser(2, "usr_siti")
	repo.RegisterUser(3, "usr_tamu")
	moment := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	return NewService(repo, func() time.Time { return moment }), repo
}

func mustCreate(t *testing.T, service *Service, userID int64, name string) Budget {
	t.Helper()
	created, err := service.Create(context.Background(), userID, CreateRequest{
		Name: name, FirstMonth: "2026-06",
	})
	if err != nil {
		t.Fatalf("create budget: %v", err)
	}
	return created
}

func TestCreateValidatesAndAssignsTheOwner(t *testing.T) {
	service, _ := newTestService()
	created := mustCreate(t, service, 1, "Rumah")
	if created.Role != roleOwner || created.Currency != "IDR" ||
		created.Timezone != "Asia/Jakarta" {
		t.Fatalf("budget=%+v", created)
	}
	for name, request := range map[string]CreateRequest{
		"blank name":   {Name: "  ", FirstMonth: "2026-06"},
		"bad month":    {Name: "Rumah", FirstMonth: "2026-13"},
		"bad currency": {Name: "Rumah", FirstMonth: "2026-06", Currency: "rupiah"},
		"bad timezone": {Name: "Rumah", FirstMonth: "2026-06", Timezone: "Mars/Olympus"},
	} {
		if _, err := service.Create(context.Background(), 1, request); !errors.Is(err, ErrInvalid) {
			t.Fatalf("%s error=%v", name, err)
		}
	}
}

func TestNonMemberSeesNothing(t *testing.T) {
	ctx := context.Background()
	service, _ := newTestService()
	created := mustCreate(t, service, 1, "Rumah")
	if _, err := service.Scope(ctx, created.PublicID, 3); !errors.Is(err, ErrNotFound) {
		t.Fatalf("stranger scope error=%v", err)
	}
	list, err := service.List(ctx, 3)
	if err != nil {
		t.Fatalf("list for stranger: %v", err)
	}
	if len(list) != 0 {
		t.Fatalf("stranger sees %d budgets", len(list))
	}
	visible, err := service.List(ctx, 1)
	if err != nil || len(visible) != 1 {
		t.Fatalf("owner list=%v error=%v", visible, err)
	}
}

func TestMemberIsReadOnlyUntilPromoted(t *testing.T) {
	ctx := context.Background()
	service, _ := newTestService()
	created := mustCreate(t, service, 1, "Rumah")
	if _, err := service.AddMember(ctx, roleOwner, Membership{
		ID: created.ID, PublicID: created.PublicID, Role: roleOwner,
	}, AddMemberRequest{UserPublicID: "usr_siti"}); err != nil {
		t.Fatalf("add member: %v", err)
	}
	scope, err := service.Scope(ctx, created.PublicID, 2)
	if err != nil {
		t.Fatalf("member scope: %v", err)
	}
	if scope.Role != roleMember {
		t.Fatalf("role=%q", scope.Role)
	}
	if _, err := service.Update(ctx, scope.Role, created.PublicID, UpdateRequest{
		Name: "Rumah Baru",
	}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("member update error=%v", err)
	}
	if _, err := service.AddMember(ctx, scope.Role, scope, AddMemberRequest{
		UserPublicID: "usr_tamu",
	}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("member add error=%v", err)
	}
	updated, err := service.Update(
		ctx,
		roleOwner,
		created.PublicID,
		UpdateRequest{Name: "Rumah Baru"},
	)
	if err != nil {
		t.Fatalf("owner update: %v", err)
	}
	if updated.Name != "Rumah Baru" || updated.Timezone != "Asia/Jakarta" {
		t.Fatalf("updated=%+v", updated)
	}
}

func TestRemovingTheLastOwnerIsRefused(t *testing.T) {
	ctx := context.Background()
	service, _ := newTestService()
	created := mustCreate(t, service, 1, "Rumah")
	scope := Membership{ID: created.ID, PublicID: created.PublicID, Role: roleOwner}
	if _, err := service.RemoveMember(ctx, roleOwner, scope, "usr_budi"); !errors.Is(
		err, ErrLastOwner,
	) {
		t.Fatalf("last owner error=%v", err)
	}
	if _, err := service.AddMember(ctx, roleOwner, scope, AddMemberRequest{
		UserPublicID: "usr_siti", Role: roleOwner,
	}); err != nil {
		t.Fatalf("add owner: %v", err)
	}
	members, err := service.RemoveMember(ctx, roleOwner, scope, "usr_budi")
	if err != nil {
		t.Fatalf("remove owner: %v", err)
	}
	if len(members) != 1 || members[0].UserPublicID != "usr_siti" {
		t.Fatalf("members=%+v", members)
	}
	if _, err := service.AddMember(ctx, roleOwner, scope, AddMemberRequest{
		UserPublicID: "usr_hantu",
	}); !errors.Is(err, ErrMemberTaken) {
		t.Fatalf("unknown user error=%v", err)
	}
}
