package payees

import (
	"context"
	"errors"
	"testing"
	"time"
)

func newService() *Service {
	return NewService(NewMemoryRepository(), func() time.Time {
		return time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	})
}

func TestDuplicateNameIsCaseInsensitive(t *testing.T) {
	service := newService()
	ctx := context.Background()
	if _, err := service.Create(ctx, 1, Request{Name: "Toko Budi"}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := service.Create(
		ctx,
		1,
		Request{Name: "toko budi"},
	); !errors.Is(
		err,
		ErrNameExists,
	) {
		t.Fatalf("duplicate: %v", err)
	}
}

func TestUpdateRenamesAndDeleteRemoves(t *testing.T) {
	service := newService()
	ctx := context.Background()
	created, _ := service.Create(ctx, 1, Request{Name: "Toko"})
	updated, err := service.Update(ctx, 1, created.PublicID, Request{Name: "Pasar"})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Name != "Pasar" {
		t.Fatalf("name=%q", updated.Name)
	}
	if err := service.Delete(ctx, 1, created.PublicID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := service.Get(ctx, 1, created.PublicID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("after delete: %v", err)
	}
}
