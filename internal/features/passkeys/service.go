package passkeys

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"bajet/internal/platform/clock"

	"github.com/go-webauthn/webauthn/webauthn"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository, now func() time.Time) *Service {
	if now == nil {
		now = clock.System
	}
	return &Service{repo: repo, now: now}
}

func (s *Service) User(ctx context.Context, publicID string) (webauthn.User, error) {
	user, err := s.repo.FindUser(ctx, strings.TrimSpace(publicID))
	if err != nil {
		return nil, err
	}
	records, err := s.Records(ctx, user.PublicID)
	if err != nil {
		return nil, err
	}
	return newWebAuthnUser(user, records), nil
}

func (s *Service) Records(ctx context.Context, publicID string) ([]webauthn.Credential, error) {
	stored, err := s.repo.List(ctx, strings.TrimSpace(publicID))
	if err != nil {
		return nil, err
	}
	records := make([]webauthn.Credential, 0, len(stored))
	for _, entry := range stored {
		var credential webauthn.Credential
		if err := json.Unmarshal(entry.Credential, &credential); err != nil {
			return nil, fmt.Errorf("decode passkey credential: %w", err)
		}
		records = append(records, credential)
	}
	return records, nil
}

func (s *Service) List(ctx context.Context, publicID string) ([]Summary, error) {
	stored, err := s.repo.List(ctx, strings.TrimSpace(publicID))
	if err != nil {
		return nil, err
	}
	items := make([]Summary, 0, len(stored))
	for _, entry := range stored {
		items = append(items, Summary{
			ID:         encodeID(entry.CredentialID),
			Name:       entry.Name,
			CreatedAt:  entry.CreatedAt.Unix(),
			LastUsedAt: unixPtr(entry.LastUsedAt),
		})
	}
	return items, nil
}

func (s *Service) Save(
	ctx context.Context,
	publicID, name string,
	credential *webauthn.Credential,
) error {
	trimmed := strings.TrimSpace(name)
	if len(credential.ID) == 0 || trimmed == "" || len(trimmed) > nameLengthMax {
		return ErrInvalid
	}
	payload, err := json.Marshal(credential)
	if err != nil {
		return fmt.Errorf("encode passkey credential: %w", err)
	}
	return s.repo.Save(ctx, strings.TrimSpace(publicID), Stored{
		CredentialID: credential.ID,
		Name:         trimmed,
		Credential:   payload,
		CreatedAt:    s.now().UTC(),
	})
}

func (s *Service) Touch(ctx context.Context, publicID string, credentialID []byte) error {
	return s.repo.Touch(ctx, strings.TrimSpace(publicID), credentialID, s.now().UTC())
}

func (s *Service) Delete(ctx context.Context, publicID, encodedID string) error {
	credentialID, err := decodeID(encodedID)
	if err != nil || len(credentialID) == 0 {
		return ErrInvalid
	}
	return s.repo.Delete(ctx, strings.TrimSpace(publicID), credentialID)
}

// FindLoginUser resolves the account behind an asserted credential.
func (s *Service) FindLoginUser(ctx context.Context, credentialID []byte) (User, error) {
	if len(credentialID) == 0 {
		return User{}, ErrInvalid
	}
	return s.repo.FindLoginUser(ctx, credentialID)
}

func (s *Service) Belongs(records []webauthn.Credential, id []byte) bool {
	for _, record := range records {
		if bytes.Equal(record.ID, id) {
			return true
		}
	}
	return false
}

func unixPtr(value *time.Time) *int64 {
	if value == nil {
		return nil
	}
	unix := value.Unix()
	return &unix
}
