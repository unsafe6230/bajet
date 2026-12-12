package apitoken

import (
	"context"
	"errors"
	"testing"
	"time"
)

func testClock(t *testing.T) func() time.Time {
	t.Helper()
	now := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	return func() time.Time { return now }
}

func TestCreateReturnsSecretOnceAndListsMetadata(t *testing.T) {
	repo := NewMemoryRepository()
	service := NewServiceWithClock(repo, testClock(t))

	created, err := service.Create(context.Background(), 7, CreateRequest{
		Name:     "Ponsel",
		Platform: PlatformAndroid,
		Scopes:   []string{"budget:read", "import:write"},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.Token == "" || created.Device.PublicID == "" {
		t.Fatal("token and public id are required")
	}
	if created.Device.Scopes[1] != "import:write" {
		t.Fatalf("scopes=%v", created.Device.Scopes)
	}

	tokens, err := service.List(context.Background(), 7)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(tokens) != 1 || tokens[0].PublicID != created.Device.PublicID {
		t.Fatalf("list=%v", tokens)
	}
}

func TestCreateRejectsUnknownPlatformAndScope(t *testing.T) {
	service := NewServiceWithClock(NewMemoryRepository(), testClock(t))
	if _, err := service.Create(context.Background(), 1, CreateRequest{
		Name: "x", Platform: "windows",
	}); !errors.Is(err, ErrInvalidClient) {
		t.Fatalf("platform error=%v", err)
	}
	if _, err := service.Create(context.Background(), 1, CreateRequest{
		Name: "x", Platform: PlatformCLI, Scopes: []string{"root"},
	}); !errors.Is(err, ErrInvalidScope) {
		t.Fatalf("scope error=%v", err)
	}
	if _, err := service.Create(context.Background(), 1, CreateRequest{
		Name: "  ", Platform: PlatformCLI,
	}); !errors.Is(err, ErrInvalidName) {
		t.Fatalf("name error=%v", err)
	}
}

func TestAuthenticateTouchesAndRevokeClosesToken(t *testing.T) {
	repo := NewMemoryRepository()
	service := NewServiceWithClock(repo, testClock(t))
	ctx := context.Background()

	created, err := service.Create(ctx, 3, CreateRequest{Name: "Laptop", Platform: PlatformDesktop})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	found, err := service.Authenticate(ctx, created.Token)
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	if found.UserID != 3 {
		t.Fatalf("user=%d", found.UserID)
	}
	if err := service.Revoke(ctx, 3, created.Device.PublicID); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if _, err := service.Authenticate(ctx, created.Token); !errors.Is(err, ErrTokenRevoked) {
		t.Fatalf("revoked token error=%v", err)
	}
}

func TestAuthenticateRejectsMalformedToken(t *testing.T) {
	service := NewServiceWithClock(NewMemoryRepository(), testClock(t))
	if _, err := service.Authenticate(
		context.Background(),
		"nope",
	); !errors.Is(
		err,
		ErrTokenMalformed,
	) {
		t.Fatalf("error=%v", err)
	}
}
