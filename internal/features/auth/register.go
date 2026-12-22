package auth

import (
	"context"
	"regexp"
	"strings"

	"bajet/internal/features/audit"
	"bajet/internal/pkg/publicid"
	"bajet/internal/platform/password"
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9._-]{3,32}$`)

func (s *Service) Register(
	ctx context.Context,
	request RegisterRequest,
	client string,
) (Session, error) {
	allowed, err := s.registrationAllowed(ctx)
	if err != nil {
		return Session{}, err
	}
	if !allowed {
		return Session{}, ErrRegistrationClosed
	}
	input, err := normalizeRegistration(request)
	if err != nil {
		return Session{}, err
	}
	hash, err := password.Hash(input.Password)
	if err != nil {
		return Session{}, err
	}
	publicID, err := publicid.New()
	if err != nil {
		return Session{}, err
	}
	user, err := s.repo.CreateUser(ctx, CreateUserInput{
		PublicID:     publicID,
		Username:     input.Username,
		DisplayName:  input.DisplayName,
		PasswordHash: hash,
		Locale:       "id",
		At:           s.now().UTC(),
	})
	if err != nil {
		return Session{}, err
	}
	s.recordRegister(ctx, client, user)
	return sessionFromUser(user), nil
}

func normalizeRegistration(request RegisterRequest) (RegisterRequest, error) {
	username := strings.ToLower(strings.TrimSpace(request.Username))
	if !usernamePattern.MatchString(username) {
		return RegisterRequest{}, ErrInvalidInput
	}
	displayName := strings.TrimSpace(request.DisplayName)
	if displayName == "" || len(displayName) > 80 {
		return RegisterRequest{}, ErrInvalidInput
	}
	if err := password.Validate(request.Password); err != nil {
		return RegisterRequest{}, err
	}
	return RegisterRequest{
		Username:    username,
		DisplayName: displayName,
		Password:    request.Password,
	}, nil
}

func (s *Service) registrationAllowed(ctx context.Context) (bool, error) {
	if s.settings == nil {
		return false, nil
	}
	return s.settings.PublicRegistration(ctx)
}

func (s *Service) recordRegister(ctx context.Context, client string, user LoginUser) {
	if s.audit == nil {
		return
	}
	actor := user.ID
	s.audit.Record(ctx, audit.Event{
		ActorUserID: &actor,
		Action:      audit.ActionRegister,
		Target:      user.Username,
		IP:          client,
	})
}

func sessionFromUser(user LoginUser) Session {
	return Session{
		UserID:      user.ID,
		PublicID:    user.PublicID,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		Locale:      user.Locale,
		IsAdmin:     user.IsAdmin,
	}
}
