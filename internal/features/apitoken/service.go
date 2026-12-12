package apitoken

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"bajet/internal/pkg/publicid"
	"bajet/internal/platform/clock"
)

var allowedScopes = map[string]struct{}{
	"budget:read":  {},
	"budget:write": {},
	"import:write": {},
}

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return NewServiceWithClock(repo, clock.System)
}

func NewServiceWithClock(repo Repository, now func() time.Time) *Service {
	return &Service{repo: repo, now: now}
}

func (s *Service) List(ctx context.Context, userID int64) ([]DeviceToken, error) {
	return s.repo.List(ctx, userID)
}

func (s *Service) Create(
	ctx context.Context,
	userID int64,
	request CreateRequest,
) (Created, error) {
	name := strings.TrimSpace(request.Name)
	if name == "" || len(name) > 80 {
		return Created{}, ErrInvalidName
	}
	if _, ok := platforms[request.Platform]; !ok {
		return Created{}, ErrInvalidClient
	}
	scopes, err := normalizeScopes(request.Scopes)
	if err != nil {
		return Created{}, err
	}
	secret, hash, err := newToken()
	if err != nil {
		return Created{}, err
	}
	id, err := publicid.New()
	if err != nil {
		return Created{}, err
	}
	token, err := s.repo.Create(ctx, DeviceToken{
		PublicID:  id,
		UserID:    userID,
		Name:      name,
		Platform:  request.Platform,
		Scopes:    scopes,
		CreatedAt: s.now().UTC(),
	}, hash)
	if err != nil {
		return Created{}, fmt.Errorf("create device token: %w", err)
	}
	return Created{Token: secret, Device: token}, nil
}

func (s *Service) Revoke(ctx context.Context, userID int64, publicID string) error {
	if publicID == "" {
		return ErrNotFound
	}
	return s.repo.Revoke(ctx, userID, publicID, s.now().UTC())
}

// Authenticate resolves a plaintext bearer token to its owner and records use.
func (s *Service) Authenticate(ctx context.Context, secret string) (Found, error) {
	if !strings.HasPrefix(secret, tokenPrefix) {
		return Found{}, ErrTokenMalformed
	}
	found, err := s.repo.FindByHash(ctx, hashToken(secret))
	if err != nil {
		return Found{}, err
	}
	if found.RevokedAt != nil {
		return Found{}, ErrTokenRevoked
	}
	if err := s.repo.Touch(ctx, found.ID, s.now().UTC()); err != nil {
		return Found{}, fmt.Errorf("touch device token: %w", err)
	}
	return found, nil
}

func normalizeScopes(scopes []string) ([]string, error) {
	if len(scopes) == 0 {
		return []string{"budget:read"}, nil
	}
	result := make([]string, 0, len(scopes))
	for _, scope := range scopes {
		trimmed := strings.TrimSpace(scope)
		if _, ok := allowedScopes[trimmed]; !ok {
			return nil, ErrInvalidScope
		}
		result = append(result, trimmed)
	}
	return result, nil
}

func newToken() (string, string, error) {
	raw := make([]byte, tokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", "", fmt.Errorf("generate device token: %w", err)
	}
	secret := tokenPrefix + base64.RawURLEncoding.EncodeToString(raw)
	return secret, hashToken(secret), nil
}

func hashToken(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return fmt.Sprintf("%x", sum)
}
