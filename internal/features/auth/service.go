package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"bajet/internal/platform/clock"
	"bajet/internal/platform/password"
)

type Service struct {
	repo    Repository
	lockout *Lockout
	now     func() time.Time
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

// LoginFrom verifies credentials for one (username, client) pair. Every failure
// path counts the same and returns the same generic error for a bad credential.
func (s *Service) LoginFrom(
	ctx context.Context,
	username, rawPassword, client string,
) (Session, error) {
	username = strings.TrimSpace(username)
	if username == "" || rawPassword == "" {
		return Session{}, ErrInvalidInput
	}
	if !s.lockout.Allowed(username, client) {
		return Session{}, ErrAccountLocked
	}
	user, err := s.repo.FindForLogin(ctx, username)
	if errors.Is(err, ErrInvalidCredentials) {
		_ = password.Compare(password.DummyHash(), rawPassword)
		return Session{}, s.reject(username, client, ErrInvalidCredentials)
	}
	if err != nil {
		return Session{}, err
	}
	if err := password.Compare(user.PasswordHash, rawPassword); err != nil {
		return Session{}, s.reject(username, client, ErrInvalidCredentials)
	}
	if !user.IsActive || user.Deleted {
		return Session{}, s.reject(username, client, ErrAccountInactive)
	}
	s.lockout.Success(username, client)
	if err := s.repo.TouchLastLogin(ctx, user.ID, s.now().UTC()); err != nil {
		return Session{}, err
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

func (s *Service) reject(username, client string, reason error) error {
	s.lockout.Failure(username, client)
	return reason
}
