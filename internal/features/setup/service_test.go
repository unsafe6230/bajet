package setup

import (
	"context"
	"errors"
	"testing"
	"time"

	"bajet/internal/platform/password"
)

func newTestService() *Service {
	moment := time.Date(2026, 7, 15, 10, 0, 0, 0, time.UTC)
	return NewService(NewMemoryRepository(), func() time.Time { return moment })
}

func validRequest() Request {
	return Request{
		Username:    "Budi",
		DisplayName: "Budi",
		Password:    "kata-sandi-panjang",
		BudgetName:  "Rumah",
	}
}

func TestInitializeCreatesUserBudgetAndMembership(t *testing.T) {
	ctx := context.Background()
	service := newTestService()
	required, err := service.Required(ctx)
	if err != nil || !required {
		t.Fatalf("required=%v error=%v", required, err)
	}
	initialized, err := service.Initialize(ctx, validRequest())
	if err != nil {
		t.Fatalf("initialize: %v", err)
	}
	if initialized.Username != "budi" || initialized.BudgetPublic == "" ||
		initialized.FirstMonth != "2026-07" {
		t.Fatalf("initialized=%+v", initialized)
	}
	required, err = service.Required(ctx)
	if err != nil || required {
		t.Fatalf("after setup required=%v error=%v", required, err)
	}
	if _, err := service.Initialize(ctx, validRequest()); !errors.Is(
		err, ErrAlreadyInitialized,
	) {
		t.Fatalf("second setup error=%v", err)
	}
}

func TestInitializeRejectsInvalidInput(t *testing.T) {
	service := newTestService()
	short := validRequest()
	short.Password = "pendek"
	if _, err := service.Initialize(
		context.Background(), short,
	); !errors.Is(err, password.ErrPasswordTooShort) {
		t.Fatalf("short password error=%v", err)
	}
	for name, mutate := range map[string]func(*Request){
		"blank username": func(r *Request) { r.Username = "  " },
		"blank budget":   func(r *Request) { r.BudgetName = "" },
		"bad month":      func(r *Request) { r.FirstMonth = "2026-99" },
		"bad currency":   func(r *Request) { r.Currency = "rp" },
		"bad timezone":   func(r *Request) { r.Timezone = "Mars/Olympus" },
		"blank display":  func(r *Request) { r.DisplayName = "" },
	} {
		request := validRequest()
		mutate(&request)
		if _, err := service.Initialize(context.Background(), request); !errors.Is(
			err, ErrInvalid,
		) {
			t.Fatalf("%s error=%v", name, err)
		}
	}
}
