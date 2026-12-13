package apitoken

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"

	"bajet/internal/features/audit"
	"bajet/internal/pkg/publicid"
	"bajet/internal/platform/clock"
)

const touchInterval = 60 * time.Second

var allowedScopes = map[string]struct{}{
	ScopeRead:   {},
	ScopeWrite:  {},
	ScopeImport: {},
}

type BudgetResolver interface {
	ResolveBudget(ctx context.Context, userID int64) (BudgetRef, error)
}

type Recorder interface {
	Record(ctx context.Context, event audit.Event)
}

type Service struct {
	repo    Repository
	budgets BudgetResolver
	audit   Recorder
	now     func() time.Time
	limiter *pairingLimiter
}

func NewService(repo Repository) *Service {
	return NewServiceWithClock(repo, clock.System)
}

func NewServiceWithClock(repo Repository, now func() time.Time) *Service {
	if now == nil {
		now = clock.System
	}
	return &Service{
		repo:    repo,
		now:     now,
		limiter: newPairingLimiter(now, pairingMaxTries, pairingWindow*time.Second),
	}
}

func (s *Service) WithBudgets(budgets BudgetResolver) *Service {
	s.budgets = budgets
	return s
}

func (s *Service) WithAudit(recorder Recorder) *Service {
	s.audit = recorder
	return s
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
	scopes, err := normalizeScopes(request.Platform, request.Scopes)
	if err != nil {
		return Created{}, err
	}
	label := strings.TrimSpace(request.Label)
	if label == "" {
		label = name
	}
	return s.issue(ctx, userID, name, label, request.Platform, scopes, nil)
}

func (s *Service) issue(
	ctx context.Context,
	userID int64,
	name, label, platform string,
	scopes []string,
	rotatedFrom *int64,
) (Created, error) {
	secret, hash, err := newToken()
	if err != nil {
		return Created{}, err
	}
	id, err := publicid.New()
	if err != nil {
		return Created{}, err
	}
	token, err := s.repo.Create(ctx, DeviceToken{
		PublicID:      id,
		UserID:        userID,
		Name:          name,
		Label:         label,
		Platform:      platform,
		Scopes:        scopes,
		CreatedAt:     s.now().UTC(),
		RotatedFromID: rotatedFrom,
	}, hash)
	if err != nil {
		return Created{}, fmt.Errorf("create device token: %w", err)
	}
	return Created{Token: secret, Device: token}, nil
}

// Rotate issues a replacement token and revokes the old one. A revoked token
// cannot be rotated twice.
func (s *Service) Rotate(ctx context.Context, userID int64, publicID string) (Created, error) {
	existing, err := s.repo.Get(ctx, userID, publicID)
	if err != nil {
		return Created{}, err
	}
	if existing.RevokedAt != nil {
		return Created{}, ErrAlreadyRevoked
	}
	created, err := s.issue(
		ctx, userID, existing.Name, existing.Label, existing.Platform,
		existing.Scopes, &existing.ID,
	)
	if err != nil {
		return Created{}, err
	}
	if err := s.repo.Revoke(ctx, userID, publicID, s.now().UTC()); err != nil {
		return Created{}, err
	}
	s.record(ctx, audit.Event{
		ActorUserID: &userID, Action: audit.ActionRotated, Target: publicID,
		DeviceTokenID: &created.Device.ID,
	})
	return created, nil
}

func (s *Service) Revoke(ctx context.Context, userID int64, publicID string) error {
	if publicID == "" {
		return ErrNotFound
	}
	existing, err := s.repo.Get(ctx, userID, publicID)
	if err != nil {
		return err
	}
	if err := s.repo.Revoke(ctx, userID, publicID, s.now().UTC()); err != nil {
		return err
	}
	s.record(ctx, audit.Event{
		ActorUserID: &userID, Action: audit.ActionRevoked, Target: publicID,
		DeviceTokenID: &existing.ID,
		Detail:        map[string]any{"platform": existing.Platform},
	})
	return nil
}

// Authenticate resolves a plaintext bearer token to its owner and records use
// at most once per touchInterval, so a busy client does not write every
// request.
func (s *Service) Authenticate(ctx context.Context, secret, ip string) (Found, error) {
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
	now := s.now().UTC()
	if err := s.repo.Touch(ctx, found.ID, now, ip, now.Add(-touchInterval)); err != nil {
		return Found{}, fmt.Errorf("touch device token: %w", err)
	}
	return found, nil
}

func (s *Service) record(ctx context.Context, event audit.Event) {
	if s.audit != nil {
		s.audit.Record(ctx, event)
	}
}

func normalizeScopes(platform string, scopes []string) ([]string, error) {
	if len(scopes) == 0 {
		return defaultScopes(platform), nil
	}
	seen := make(map[string]struct{}, len(scopes))
	result := make([]string, 0, len(scopes))
	for _, scope := range scopes {
		trimmed := strings.TrimSpace(scope)
		if _, ok := allowedScopes[trimmed]; !ok {
			return nil, ErrInvalidScope
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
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

func hashPairingCode(code string) string {
	sum := sha256.Sum256([]byte("pairing:" + code))
	return fmt.Sprintf("%x", sum)
}

func newPairingCode() (string, error) {
	limit := new(big.Int).Exp(big.NewInt(10), big.NewInt(pairingCodeDigits), nil)
	value, err := rand.Int(rand.Reader, limit)
	if err != nil {
		return "", fmt.Errorf("generate pairing code: %w", err)
	}
	return fmt.Sprintf("%0*d", pairingCodeDigits, value.Int64()), nil
}

type attemptWindow struct {
	count int
	reset time.Time
}

// pairingLimiter is the in-memory attempt counter for one server process. It
// uses the injected clock so tests can advance time.
type pairingLimiter struct {
	mu      sync.Mutex
	windows map[string]attemptWindow
	max     int
	window  time.Duration
	now     func() time.Time
}

func newPairingLimiter(now func() time.Time, max int, window time.Duration) *pairingLimiter {
	return &pairingLimiter{
		windows: make(map[string]attemptWindow),
		max:     max,
		window:  window,
		now:     now,
	}
}

func (l *pairingLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if len(l.windows) > 1024 {
		for entry, window := range l.windows {
			if !now.Before(window.reset) {
				delete(l.windows, entry)
			}
		}
	}
	window := l.windows[key]
	if window.reset.IsZero() || !now.Before(window.reset) {
		window = attemptWindow{reset: now.Add(l.window)}
	}
	window.count++
	l.windows[key] = window
	return window.count <= l.max
}
