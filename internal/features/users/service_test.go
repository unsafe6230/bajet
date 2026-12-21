package users

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"bajet/internal/platform/password"
)

func testClock() func() time.Time {
	moment := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	return func() time.Time { return moment }
}

func newTestService() *Service {
	return NewService(NewMemoryRepository(), testClock())
}

func TestCreateNormalizesAndHashesPassword(t *testing.T) {
	service := newTestService()
	user, err := service.Create(context.Background(), CreateInput{
		Username:    " Budi.Santoso ",
		DisplayName: "Budi",
		Password:    "kata-sandi-panjang",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if user.Username != "budi.santoso" || user.Locale != "id" || !user.IsActive {
		t.Fatalf("user=%+v", user)
	}
	stored, err := service.Credentials(context.Background(), "BUDI.SANTOSO")
	if err != nil {
		t.Fatalf("credentials: %v", err)
	}
	if stored.PasswordHash == "kata-sandi-panjang" {
		t.Fatal("password must be hashed")
	}
	if err := password.Compare(stored.PasswordHash, "kata-sandi-panjang"); err != nil {
		t.Fatalf("stored hash does not verify: %v", err)
	}
}

func TestCreateRejectsDuplicateUsernameAndShortPassword(t *testing.T) {
	service := newTestService()
	input := CreateInput{Username: "budi", DisplayName: "Budi", Password: "kata-sandi-panjang"}
	if _, err := service.Create(context.Background(), input); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := service.Create(context.Background(), input); !errors.Is(err, ErrUsernameTaken) {
		t.Fatalf("duplicate error=%v", err)
	}
	short := CreateInput{Username: "siti", DisplayName: "Siti", Password: "pendek"}
	if _, err := service.Create(
		context.Background(),
		short,
	); !errors.Is(
		err,
		password.ErrPasswordTooShort,
	) {
		t.Fatalf("short password error=%v", err)
	}
	if _, err := service.Create(context.Background(), CreateInput{
		Username: "in valid", DisplayName: "X", Password: "kata-sandi-panjang",
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("username error=%v", err)
	}
}

func TestProfileAndPasswordUpdates(t *testing.T) {
	ctx := context.Background()
	service := newTestService()
	user, err := service.Create(ctx, CreateInput{
		Username: "budi", DisplayName: "Budi", Password: "kata-sandi-panjang",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	updated, err := service.UpdateProfile(ctx, user.PublicID, UpdateProfileRequest{
		DisplayName: "Budi Santoso", Locale: "en",
	})
	if err != nil {
		t.Fatalf("profile: %v", err)
	}
	if updated.DisplayName != "Budi Santoso" || updated.Locale != "en" {
		t.Fatalf("updated=%+v", updated)
	}
	if _, err := service.UpdateProfile(ctx, user.PublicID, UpdateProfileRequest{
		DisplayName: "Budi", Locale: "fr",
	}); !errors.Is(err, ErrInvalidLocale) {
		t.Fatalf("locale error=%v", err)
	}
	if err := service.ChangeOwnPassword(
		ctx, user.PublicID, "salah-sekali-panjang", "kata-sandi-baru-panjang",
	); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("wrong current password error=%v", err)
	}
	if err := service.ChangeOwnPassword(
		ctx, user.PublicID, "kata-sandi-panjang", "kata-sandi-baru-panjang",
	); err != nil {
		t.Fatalf("change password: %v", err)
	}
	stored, err := service.Credentials(ctx, "budi")
	if err != nil {
		t.Fatalf("credentials: %v", err)
	}
	if err := password.Compare(stored.PasswordHash, "kata-sandi-baru-panjang"); err != nil {
		t.Fatalf("new password does not verify: %v", err)
	}
}

func TestDeactivatingTheLastAdminIsRefused(t *testing.T) {
	ctx := context.Background()
	service := newTestService()
	admin, err := service.Create(ctx, CreateInput{
		Username: "admin", DisplayName: "Admin", Password: "kata-sandi-panjang", IsAdmin: true,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := service.SetActive(ctx, admin.PublicID, false); !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("last admin error=%v", err)
	}
	member, err := service.Create(ctx, CreateInput{
		Username: "siti", DisplayName: "Siti", Password: "kata-sandi-panjang",
	})
	if err != nil {
		t.Fatalf("create member: %v", err)
	}
	if err := service.SetActive(ctx, member.PublicID, false); err != nil {
		t.Fatalf("deactivate member: %v", err)
	}
	if got := strings.TrimSpace(FormatLastLogin(member)); got != "-" {
		t.Fatalf("last login=%q", got)
	}
}

func TestSetAdminKeepsOneActiveAdmin(t *testing.T) {
	ctx := context.Background()
	service := newTestService()
	admin, err := service.Create(ctx, CreateInput{
		Username: "admin", DisplayName: "Admin", Password: "kata-sandi-panjang", IsAdmin: true,
	})
	if err != nil {
		t.Fatalf("create admin: %v", err)
	}
	if err := service.SetAdmin(ctx, admin.PublicID, false); !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("demote last admin error=%v", err)
	}
	member, err := service.Create(ctx, CreateInput{
		Username: "siti", DisplayName: "Siti", Password: "kata-sandi-panjang",
	})
	if err != nil {
		t.Fatalf("create member: %v", err)
	}
	if err := service.SetAdmin(ctx, member.PublicID, true); err != nil {
		t.Fatalf("promote member: %v", err)
	}
	updated, err := service.Get(ctx, member.PublicID)
	if err != nil || !updated.IsAdmin {
		t.Fatalf("promoted user=%+v err=%v", updated, err)
	}
}
