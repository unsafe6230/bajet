package passkeys

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
)

// fixtureCredentialJSON is a stored authenticator: a real credential's shape,
// without needing an authenticator to produce it.
const fixtureCredentialJSON = `{
  "id": "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=",
  "publicKey": "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8gISIjJCUmJygpKissLS4vMDEyMzQ1Njc4OTo7PD0+P0BBQkNERQ==",
  "attestationType": "none",
  "transport": ["internal", "hybrid"],
  "flags": {"userPresent": true, "userVerified": true, "backupEligible": true, "backupState": true},
  "authenticator": {"aaguid": "AAAAAAAAAAAAAAAAAAAAAA==", "signCount": 7, "cloneWarning": false, "attachment": "platform"}
}`

func fixtureCredential(t *testing.T) *webauthn.Credential {
	t.Helper()
	var credential webauthn.Credential
	if err := json.Unmarshal([]byte(fixtureCredentialJSON), &credential); err != nil {
		t.Fatalf("fixture: %v", err)
	}
	return &credential
}

func fixtureTime() time.Time {
	return time.Date(2026, 5, 6, 7, 8, 9, 0, time.UTC)
}

func newTestService() *Service {
	repo := NewMemoryRepository(User{PublicID: "usr_budi", Username: "budi", DisplayName: "Budi"})
	return NewService(repo, fixtureTime)
}

func TestSaveListsAndDeletesACredential(t *testing.T) {
	ctx := context.Background()
	service := newTestService()
	credential := fixtureCredential(t)
	if err := service.Save(ctx, "usr_budi", "Laptop", credential); err != nil {
		t.Fatalf("save: %v", err)
	}
	if err := service.Save(ctx, "usr_budi", "Laptop", credential); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate error=%v", err)
	}
	items, err := service.List(ctx, "usr_budi")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(items) != 1 || items[0].Name != "Laptop" {
		t.Fatalf("items=%+v", items)
	}
	if items[0].ID != base64.RawURLEncoding.EncodeToString(credential.ID) {
		t.Fatalf("id=%q", items[0].ID)
	}
	records, err := service.Records(ctx, "usr_budi")
	if err != nil || len(records) != 1 {
		t.Fatalf("records=%v error=%v", records, err)
	}
	if err := service.Delete(ctx, "usr_budi", items[0].ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if err := service.Delete(ctx, "usr_budi", items[0].ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete error=%v", err)
	}
}

func TestFindLoginUserMapsCredentialToAccount(t *testing.T) {
	ctx := context.Background()
	service := newTestService()
	credential := fixtureCredential(t)
	if err := service.Save(ctx, "usr_budi", "Ponsel", credential); err != nil {
		t.Fatalf("save: %v", err)
	}
	user, err := service.FindLoginUser(ctx, credential.ID)
	if err != nil {
		t.Fatalf("find login user: %v", err)
	}
	if user.PublicID != "usr_budi" {
		t.Fatalf("user=%+v", user)
	}
	if _, err := service.FindLoginUser(ctx, []byte("unknown")); !errors.Is(err, ErrUserAbsent) {
		t.Fatalf("unknown credential error=%v", err)
	}
}

func TestTouchRecordsLastUseFromTheInjectedClock(t *testing.T) {
	ctx := context.Background()
	service := newTestService()
	credential := fixtureCredential(t)
	if err := service.Save(ctx, "usr_budi", "Ponsel", credential); err != nil {
		t.Fatalf("save: %v", err)
	}
	if err := service.Touch(ctx, "usr_budi", credential.ID); err != nil {
		t.Fatalf("touch: %v", err)
	}
	items, err := service.List(ctx, "usr_budi")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if items[0].LastUsedAt == nil || *items[0].LastUsedAt != fixtureTime().Unix() {
		t.Fatalf("last used=%v", items[0].LastUsedAt)
	}
}

func TestSaveRejectsBlankNameAndEmptyCredential(t *testing.T) {
	service := newTestService()
	credential := fixtureCredential(t)
	if err := service.Save(
		context.Background(),
		"usr_budi",
		"  ",
		credential,
	); !errors.Is(
		err,
		ErrInvalid,
	) {
		t.Fatalf("blank name error=%v", err)
	}
	if err := service.Save(
		context.Background(), "usr_budi", "X", &webauthn.Credential{},
	); !errors.Is(err, ErrInvalid) {
		t.Fatalf("empty credential error=%v", err)
	}
}
