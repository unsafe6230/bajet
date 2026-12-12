package setup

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

var (
	usernamePattern = regexp.MustCompile(`^[a-z0-9._-]{3,32}$`)
	monthPattern    = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)
	currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)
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

func (s *Service) Required(ctx context.Context) (bool, error) {
	total, err := s.repo.CountUsers(ctx)
	if err != nil {
		return false, err
	}
	return total == 0, nil
}

func (s *Service) Initialize(ctx context.Context, request Request) (Initialized, error) {
	required, err := s.Required(ctx)
	if err != nil {
		return Initialized{}, err
	}
	if !required {
		return Initialized{}, ErrAlreadyInitialized
	}
	now := s.now().UTC()
	input, err := normalize(request, now)
	if err != nil {
		return Initialized{}, err
	}
	hash, err := password.Hash(input.PasswordHash)
	if err != nil {
		return Initialized{}, err
	}
	input.PasswordHash = hash
	input.UserPublicID, err = publicid.New()
	if err != nil {
		return Initialized{}, err
	}
	input.BudgetPublicID, err = publicid.New()
	if err != nil {
		return Initialized{}, err
	}
	return s.repo.Initialize(ctx, input)
}

func normalize(request Request, at time.Time) (Input, error) {
	username := strings.ToLower(strings.TrimSpace(request.Username))
	if !usernamePattern.MatchString(username) {
		return Input{}, ErrInvalid
	}
	displayName := strings.TrimSpace(request.DisplayName)
	if displayName == "" || len(displayName) > nameLengthMax {
		return Input{}, ErrInvalid
	}
	if err := password.Validate(request.Password); err != nil {
		return Input{}, err
	}
	budgetName := strings.TrimSpace(request.BudgetName)
	if budgetName == "" || len(budgetName) > nameLengthMax {
		return Input{}, ErrInvalid
	}
	firstMonth := strings.TrimSpace(request.FirstMonth)
	if firstMonth == "" {
		firstMonth = sqltime.Format(at)[:7]
	}
	if !monthPattern.MatchString(firstMonth) {
		return Input{}, ErrInvalid
	}
	timezone := strings.TrimSpace(request.Timezone)
	if timezone == "" {
		timezone = timezoneDefault
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		return Input{}, ErrInvalid
	}
	currency := strings.ToUpper(strings.TrimSpace(request.Currency))
	if currency == "" {
		currency = currencyDefault
	}
	if !currencyPattern.MatchString(currency) {
		return Input{}, ErrInvalid
	}
	return Input{
		Username:     username,
		DisplayName:  displayName,
		PasswordHash: request.Password,
		Locale:       localeDefault,
		BudgetName:   budgetName,
		Currency:     currency,
		Timezone:     timezone,
		FirstMonth:   firstMonth,
		At:           at,
	}, nil
}
