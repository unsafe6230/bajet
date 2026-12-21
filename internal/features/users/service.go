package users

import (
	"context"
	"regexp"
	"strings"
	"time"

	"bajet/internal/pkg/publicid"
	"bajet/internal/pkg/sqltime"
	"bajet/internal/platform/clock"
	"bajet/internal/platform/password"
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9._-]{3,32}$`)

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

func (s *Service) List(ctx context.Context) ([]User, error) {
	return s.repo.List(ctx)
}

func (s *Service) Count(ctx context.Context) (int64, error) {
	return s.repo.Count(ctx)
}

func (s *Service) Get(ctx context.Context, publicID string) (User, error) {
	return s.repo.FindByPublicID(ctx, strings.TrimSpace(publicID))
}

func (s *Service) Create(ctx context.Context, input CreateInput) (User, error) {
	normalized, err := normalizeCreate(input)
	if err != nil {
		return User{}, err
	}
	hash, err := password.Hash(normalized.Password)
	if err != nil {
		return User{}, err
	}
	id, err := publicid.New()
	if err != nil {
		return User{}, err
	}
	now := s.now().UTC()
	user, err := s.repo.Create(ctx, User{
		PublicID:    id,
		Username:    normalized.Username,
		DisplayName: normalized.DisplayName,
		Locale:      normalized.Locale,
		IsAdmin:     normalized.IsAdmin,
		IsActive:    true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, hash)
	if err != nil {
		return User{}, err
	}
	return user, nil
}

func (s *Service) UpdateProfile(
	ctx context.Context,
	publicID string,
	request UpdateProfileRequest,
) (User, error) {
	displayName := strings.TrimSpace(request.DisplayName)
	if displayName == "" || len(displayName) > displayNameMax {
		return User{}, ErrInvalidInput
	}
	locale := normalizeLocale(request.Locale)
	if locale == "" {
		return User{}, ErrInvalidLocale
	}
	at := s.now().UTC()
	if err := s.repo.UpdateProfile(ctx, publicID, displayName, locale, at); err != nil {
		return User{}, err
	}
	return s.repo.FindByPublicID(ctx, publicID)
}

func (s *Service) SetPassword(
	ctx context.Context,
	publicID, rawPassword string,
) error {
	if err := password.Validate(rawPassword); err != nil {
		return err
	}
	hash, err := password.Hash(rawPassword)
	if err != nil {
		return err
	}
	return s.repo.UpdatePassword(ctx, publicID, hash, s.now().UTC())
}

func (s *Service) SetActive(ctx context.Context, publicID string, active bool) error {
	if !active {
		user, err := s.repo.FindByPublicID(ctx, publicID)
		if err != nil {
			return err
		}
		if user.IsAdmin {
			if err := s.guardLastAdmin(ctx, publicID); err != nil {
				return err
			}
		}
	}
	return s.repo.SetActive(ctx, publicID, active, s.now().UTC())
}

func (s *Service) SetAdmin(ctx context.Context, publicID string, isAdmin bool) error {
	if !isAdmin {
		user, err := s.repo.FindByPublicID(ctx, publicID)
		if err != nil {
			return err
		}
		if user.IsAdmin && user.IsActive {
			if err := s.guardLastAdmin(ctx, publicID); err != nil {
				return err
			}
		}
	}
	return s.repo.SetAdmin(ctx, publicID, isAdmin, s.now().UTC())
}

func (s *Service) guardLastAdmin(ctx context.Context, publicID string) error {
	all, err := s.repo.List(ctx)
	if err != nil {
		return err
	}
	activeAdmins := 0
	for _, user := range all {
		if user.IsAdmin && user.IsActive && user.PublicID != publicID {
			activeAdmins++
		}
	}
	if activeAdmins == 0 {
		return ErrLastAdmin
	}
	return nil
}

// Credentials returns the stored hash for callers that verify old passwords.
func (s *Service) Credentials(ctx context.Context, username string) (Credentials, error) {
	return s.repo.FindByUsername(ctx, username)
}

func (s *Service) ChangeOwnPassword(
	ctx context.Context,
	publicID, currentPassword, newPassword string,
) error {
	user, err := s.repo.FindByPublicID(ctx, publicID)
	if err != nil {
		return err
	}
	stored, err := s.repo.FindByUsername(ctx, user.Username)
	if err != nil {
		return err
	}
	if err := password.Compare(stored.PasswordHash, currentPassword); err != nil {
		return ErrInvalidInput
	}
	if currentPassword == newPassword {
		return ErrPasswordReused
	}
	return s.SetPassword(ctx, publicID, newPassword)
}

func normalizeCreate(input CreateInput) (CreateInput, error) {
	username := strings.ToLower(strings.TrimSpace(input.Username))
	if !usernamePattern.MatchString(username) {
		return CreateInput{}, ErrInvalidInput
	}
	displayName := strings.TrimSpace(input.DisplayName)
	if displayName == "" || len(displayName) > displayNameMax {
		return CreateInput{}, ErrInvalidInput
	}
	if err := password.Validate(input.Password); err != nil {
		return CreateInput{}, err
	}
	locale := normalizeLocale(input.Locale)
	if locale == "" {
		return CreateInput{}, ErrInvalidLocale
	}
	return CreateInput{
		Username:    username,
		DisplayName: displayName,
		Password:    input.Password,
		Locale:      locale,
		IsAdmin:     input.IsAdmin,
	}, nil
}

func normalizeLocale(raw string) string {
	locale := strings.ToLower(strings.TrimSpace(raw))
	if locale == "" {
		return localeDefault
	}
	if _, ok := supportedLocales[locale]; !ok {
		return ""
	}
	return locale
}

// FormatLastLogin is a small helper for the CLI table.
func FormatLastLogin(user User) string {
	if user.LastLoginAt == nil {
		return "-"
	}
	return sqltime.Format(*user.LastLoginAt)
}
