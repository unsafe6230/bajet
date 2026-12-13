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
		Platform: PlatformMobile,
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
	found, err := service.Authenticate(ctx, created.Token, "10.0.0.1")
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	if found.UserID != 3 {
		t.Fatalf("user=%d", found.UserID)
	}
	if err := service.Revoke(ctx, 3, created.Device.PublicID); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if _, err := service.Authenticate(
		ctx,
		created.Token,
		"10.0.0.1",
	); !errors.Is(
		err,
		ErrTokenRevoked,
	) {
		t.Fatalf("revoked token error=%v", err)
	}
}

func TestAuthenticateRejectsMalformedToken(t *testing.T) {
	service := NewServiceWithClock(NewMemoryRepository(), testClock(t))
	if _, err := service.Authenticate(
		context.Background(),
		"nope",
		"10.0.0.1",
	); !errors.Is(
		err,
		ErrTokenMalformed,
	) {
		t.Fatalf("error=%v", err)
	}
}

type fixedBudget struct{}

func (fixedBudget) ResolveBudget(context.Context, int64) (BudgetRef, error) {
	return BudgetRef{ID: 1, PublicID: "bud_1", Name: "Rumah"}, nil
}

func TestPairingClaimReturnsAWorkingTokenOnce(t *testing.T) {
	repo := NewMemoryRepository()
	service := NewServiceWithClock(repo, testClock(t)).WithBudgets(fixedBudget{})
	ctx := context.Background()

	created, err := service.CreatePairing(ctx, 7, PairingRequest{
		Platform: PlatformDesktop, Label: "Laptop",
	})
	if err != nil {
		t.Fatalf("create pairing: %v", err)
	}
	if len(created.Code) != 6 || created.Scopes[1] != "budget:write" {
		t.Fatalf("pairing=%+v", created)
	}
	step := pairingStep(t)
	clock := func() time.Time { return step.current }
	service = NewServiceWithClock(repo, clock).WithBudgets(fixedBudget{})
	created, err = service.CreatePairing(ctx, 7, PairingRequest{
		Platform: PlatformDesktop, Label: "Laptop",
	})
	if err != nil {
		t.Fatalf("create pairing: %v", err)
	}
	claimed, err := service.Claim(ctx, ClaimRequest{
		Code: created.Code, DeviceName: "Laptop uji",
	}, "10.0.0.2")
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	if claimed.Token == "" || claimed.Scopes[2] != "import:write" {
		t.Fatalf("claim=%+v", claimed)
	}
	if _, err := service.Authenticate(ctx, claimed.Token, "10.0.0.2"); err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	if _, err := service.Claim(ctx, ClaimRequest{Code: created.Code}, "10.0.0.2"); !errors.Is(
		err, ErrInvalidCode,
	) {
		t.Fatalf("second claim error=%v", err)
	}
}

type stepClock struct{ current time.Time }

func pairingStep(t *testing.T) *stepClock {
	t.Helper()
	return &stepClock{current: time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)}
}

func TestPairingExpiresAfterFiveMinutes(t *testing.T) {
	repo := NewMemoryRepository()
	step := pairingStep(t)
	service := NewServiceWithClock(repo, func() time.Time { return step.current }).
		WithBudgets(fixedBudget{})
	created, err := service.CreatePairing(context.Background(), 1, PairingRequest{
		Platform: PlatformMobile,
	})
	if err != nil {
		t.Fatalf("create pairing: %v", err)
	}
	step.current = step.current.Add(5*time.Minute + time.Second)
	if _, err := service.Claim(context.Background(), ClaimRequest{
		Code: created.Code,
	}, "10.0.0.3"); !errors.Is(err, ErrPairingExpired) {
		t.Fatalf("expired error=%v", err)
	}
}

func TestPairingLocksAfterFiveFailedAttempts(t *testing.T) {
	service := NewServiceWithClock(NewMemoryRepository(), testClock(t)).WithBudgets(fixedBudget{})
	ctx := context.Background()
	for attempt := 1; attempt <= 5; attempt++ {
		if _, err := service.Claim(ctx, ClaimRequest{Code: "000000"}, "10.0.0.9"); !errors.Is(
			err, ErrInvalidCode,
		) {
			t.Fatalf("attempt %d error=%v", attempt, err)
		}
	}
	if _, err := service.Claim(ctx, ClaimRequest{Code: "000000"}, "10.0.0.9"); !errors.Is(
		err, ErrPairingLocked,
	) {
		t.Fatalf("sixth attempt error=%v", err)
	}
}

func TestRotateAndRevoke(t *testing.T) {
	repo := NewMemoryRepository()
	service := NewServiceWithClock(repo, testClock(t))
	ctx := context.Background()
	created, err := service.Create(ctx, 3, CreateRequest{Name: "Laptop", Platform: PlatformDesktop})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	rotated, err := service.Rotate(ctx, 3, created.Device.PublicID)
	if err != nil {
		t.Fatalf("rotate: %v", err)
	}
	if _, err := service.Authenticate(ctx, created.Token, "10.0.0.4"); !errors.Is(
		err, ErrTokenRevoked,
	) {
		t.Fatalf("old token error=%v", err)
	}
	if _, err := service.Authenticate(ctx, rotated.Token, "10.0.0.4"); err != nil {
		t.Fatalf("new token: %v", err)
	}
	if _, err := service.Rotate(ctx, 3, created.Device.PublicID); !errors.Is(
		err, ErrAlreadyRevoked,
	) {
		t.Fatalf("double rotate error=%v", err)
	}
	if err := service.Revoke(ctx, 3, rotated.Device.PublicID); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if _, err := service.Authenticate(ctx, rotated.Token, "10.0.0.4"); !errors.Is(
		err, ErrTokenRevoked,
	) {
		t.Fatalf("revoked token error=%v", err)
	}
}
