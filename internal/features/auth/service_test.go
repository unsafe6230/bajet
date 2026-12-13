package auth

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"bajet/internal/features/audit"
	"bajet/internal/platform/password"
)

type fakeClock struct {
	moment time.Time
}

func (f *fakeClock) now() time.Time           { return f.moment }
func (f *fakeClock) advance(by time.Duration) { f.moment = f.moment.Add(by) }

func newService(t *testing.T) (*Service, *fakeClock) {
	t.Helper()
	hash, err := password.HashWithCost("kata-sandi-panjang", password.OneTimeCost)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	clock := &fakeClock{moment: time.Date(2026, 4, 1, 8, 0, 0, 0, time.UTC)}
	repo := NewMemoryRepository(
		LoginUser{
			ID: 1, PublicID: "usr_budi", Username: "budi", DisplayName: "Budi",
			Locale: "id", PasswordHash: hash, IsActive: true,
		},
		LoginUser{
			ID: 2, PublicID: "usr_nonaktif", Username: "nonaktif", DisplayName: "Nonaktif",
			PasswordHash: hash, IsActive: false,
		},
	)
	return NewService(repo, NewLockout(clock.now, MaxFailures, Window), clock.now), clock
}

func TestLoginSucceedsWithCorrectPassword(t *testing.T) {
	service, _ := newService(t)
	session, err := service.LoginFrom(
		context.Background(),
		"Budi",
		"kata-sandi-panjang",
		"10.0.0.1",
	)
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if session.PublicID != "usr_budi" || session.Locale != "id" {
		t.Fatalf("session=%+v", session)
	}
}

func TestLoginHidesWhetherTheAccountExists(t *testing.T) {
	service, _ := newService(t)
	ctx := context.Background()
	_, unknown := service.LoginFrom(ctx, "tidak-ada", "kata-sandi-panjang", "10.0.0.1")
	_, wrong := service.LoginFrom(ctx, "budi", "kata-sandi-salah-panjang", "10.0.0.1")
	if !errors.Is(unknown, ErrInvalidCredentials) || !errors.Is(wrong, ErrInvalidCredentials) {
		t.Fatalf("unknown=%v wrong=%v", unknown, wrong)
	}
	if unknown.Error() != wrong.Error() {
		t.Fatalf("messages differ: %q vs %q", unknown, wrong)
	}
}

func TestLoginRejectsInactiveAccount(t *testing.T) {
	service, _ := newService(t)
	_, err := service.LoginFrom(context.Background(), "nonaktif", "kata-sandi-panjang", "10.0.0.1")
	if !errors.Is(err, ErrAccountInactive) {
		t.Fatalf("error=%v", err)
	}
}

func TestTenFailuresLockThePairForFifteenMinutes(t *testing.T) {
	service, clock := newService(t)
	ctx := context.Background()
	for attempt := 1; attempt <= MaxFailures; attempt++ {
		_, err := service.LoginFrom(ctx, "budi", "kata-sandi-salah-panjang", "10.0.0.1")
		if !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("attempt %d error=%v", attempt, err)
		}
	}
	if _, err := service.LoginFrom(
		ctx, "budi", "kata-sandi-panjang", "10.0.0.1",
	); !errors.Is(err, ErrAccountLocked) {
		t.Fatalf("locked pair accepted a correct password: %v", err)
	}
	// A different client is unaffected: one address cannot lock the household out.
	if _, err := service.LoginFrom(
		ctx, "budi", "kata-sandi-panjang", "10.0.0.2",
	); err != nil {
		t.Fatalf("other client: %v", err)
	}
	clock.advance(Window - time.Minute)
	if _, err := service.LoginFrom(
		ctx, "budi", "kata-sandi-panjang", "10.0.0.1",
	); !errors.Is(err, ErrAccountLocked) {
		t.Fatalf("still inside the window: %v", err)
	}
	clock.advance(2 * time.Minute)
	if _, err := service.LoginFrom(
		ctx, "budi", "kata-sandi-panjang", "10.0.0.1",
	); err != nil {
		t.Fatalf("lock did not expire: %v", err)
	}
}

func TestSuccessClearsTheCounter(t *testing.T) {
	service, _ := newService(t)
	ctx := context.Background()
	for attempt := 0; attempt < MaxFailures-1; attempt++ {
		_, _ = service.LoginFrom(ctx, "budi", "kata-sandi-salah-panjang", "10.0.0.1")
	}
	if _, err := service.LoginFrom(
		ctx, "budi", "kata-sandi-panjang", "10.0.0.1",
	); err != nil {
		t.Fatalf("login after few failures: %v", err)
	}
	if !service.lockout.Allowed("budi", "10.0.0.1") {
		t.Fatal("a successful login must reset the pair")
	}
}

func TestEmptyInputIsRejectedBeforeCounting(t *testing.T) {
	service, _ := newService(t)
	if _, err := service.LoginFrom(
		context.Background(), "  ", "kata-sandi-panjang", "10.0.0.1",
	); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("error=%v", err)
	}
}

type captureRecorder struct {
	events []audit.Event
}

func (c *captureRecorder) Record(_ context.Context, event audit.Event) {
	c.events = append(c.events, event)
}

func TestLoginRecordsSuccessAndFailureWithoutSecrets(t *testing.T) {
	service, _ := newService(t)
	recorder := &captureRecorder{}
	service.WithAudit(recorder)
	ctx := context.Background()
	if _, err := service.LoginFrom(ctx, "budi", "kata-sandi-panjang", "10.0.0.1"); err != nil {
		t.Fatalf("login: %v", err)
	}
	if _, err := service.LoginFrom(ctx, "budi", "kata-sandi-salah-panjang", "10.0.0.1"); !errors.Is(
		err, ErrInvalidCredentials,
	) {
		t.Fatalf("wrong password error=%v", err)
	}
	if len(recorder.events) != 2 {
		t.Fatalf("events=%+v", recorder.events)
	}
	if recorder.events[0].Action != audit.ActionLogin ||
		recorder.events[0].ActorUserID == nil || *recorder.events[0].ActorUserID != 1 {
		t.Fatalf("success event=%+v", recorder.events[0])
	}
	if recorder.events[1].Action != audit.ActionLoginFailed {
		t.Fatalf("failure event=%+v", recorder.events[1])
	}
	for _, event := range recorder.events {
		encoded, err := json.Marshal(event)
		if err != nil {
			t.Fatalf("encode event: %v", err)
		}
		for _, secret := range []string{"kata-sandi-panjang", "kata-sandi-salah-panjang"} {
			if strings.Contains(string(encoded), secret) {
				t.Fatalf("event leaks a password: %s", encoded)
			}
		}
	}
}
