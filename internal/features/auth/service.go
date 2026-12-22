package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"bajet/internal/features/audit"
	"bajet/internal/platform/clock"
	"bajet/internal/platform/password"
)

type Service struct {
	repo     Repository
	lockout  *Lockout
	audit    Recorder
	now      func() time.Time
	settings Settings
	baseURL  string
}

// Recorder is the audit sink; login never fails because recording failed.
type Recorder interface {
	Record(ctx context.Context, event audit.Event)
}

func NewService(repo Repository, lockout *Lockout, now func() time.Time) *Service {
	if now == nil {
		now = clock.System
	}
	if lockout == nil {
		lockout = NewLockout(now, MaxFailures, Window)
	}
	return &Service{repo: repo, lockout: lockout, now: now}
}

func (s *Service) WithAudit(recorder Recorder) *Service {
	s.audit = recorder
	return s
}

func (s *Service) WithOAuth(settings Settings, baseURL string) *Service {
	s.settings = settings
	s.baseURL = strings.TrimRight(baseURL, "/")
	return s
}

// LoginFrom verifies credentials for one (username, client) pair. Every failure
// path counts the same and returns the same generic error for a bad credential.
func (s *Service) LoginFrom(
	ctx context.Context,
	username, rawPassword, client string,
) (Session, error) {
	username = strings.TrimSpace(username)
	if username == "" || rawPassword == "" {
		s.record(ctx, client, "", "invalid_input", nil)
		return Session{}, ErrInvalidInput
	}
	if !s.lockout.Allowed(username, client) {
		s.record(ctx, client, username, "account_locked", nil)
		return Session{}, ErrAccountLocked
	}
	user, err := s.repo.FindForLogin(ctx, username)
	if errors.Is(err, ErrInvalidCredentials) {
		_ = password.Compare(password.DummyHash(), rawPassword)
		s.record(ctx, client, username, "invalid_credentials", nil)
		return Session{}, s.reject(username, client, ErrInvalidCredentials)
	}
	if err != nil {
		return Session{}, err
	}
	if err := password.Compare(user.PasswordHash, rawPassword); err != nil {
		s.record(ctx, client, username, "invalid_credentials", &user.ID)
		return Session{}, s.reject(username, client, ErrInvalidCredentials)
	}
	if !user.IsActive || user.Deleted {
		s.record(ctx, client, username, "account_inactive", &user.ID)
		return Session{}, s.reject(username, client, ErrAccountInactive)
	}
	s.lockout.Success(username, client)
	if err := s.repo.TouchLastLogin(ctx, user.ID, s.now().UTC()); err != nil {
		return Session{}, err
	}
	if s.audit != nil {
		actor := user.ID
		s.audit.Record(ctx, audit.Event{
			ActorUserID: &actor,
			Action:      audit.ActionLogin,
			Target:      username,
			IP:          client,
		})
	}
	return Session{
		UserID:      user.ID,
		PublicID:    user.PublicID,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		Locale:      user.Locale,
		IsAdmin:     user.IsAdmin,
	}, nil
}

func (s *Service) record(
	ctx context.Context,
	ip, username, reason string,
	actor *int64,
) {
	if s.audit == nil {
		return
	}
	s.audit.Record(ctx, audit.Event{
		ActorUserID: actor,
		Action:      audit.ActionLoginFailed,
		Target:      username,
		IP:          ip,
		Detail:      map[string]any{"reason": reason},
	})
}

func (s *Service) reject(username, client string, reason error) error {
	s.lockout.Failure(username, client)
	return reason
}
