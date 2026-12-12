package budget

import (
	"context"
	"strings"
	"time"

	"bajet/internal/pkg/publicid"
	"bajet/internal/platform/clock"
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

func (s *Service) List(ctx context.Context, userID int64) ([]Budget, error) {
	return s.repo.ListForMember(ctx, userID)
}

// Scope resolves the caller's membership; everything scoped by :id goes through
// it so a non-member gets ErrNotFound, never "forbidden".
func (s *Service) Scope(
	ctx context.Context,
	budgetPublicID string,
	userID int64,
) (Membership, error) {
	return s.repo.Membership(ctx, budgetPublicID, userID)
}

func (s *Service) Get(ctx context.Context, publicID string) (Budget, error) {
	return s.repo.Get(ctx, publicID)
}

func (s *Service) Create(ctx context.Context, userID int64, request CreateRequest) (Budget, error) {
	name := strings.TrimSpace(request.Name)
	if name == "" || len(name) > nameLengthMax {
		return Budget{}, ErrInvalid
	}
	currency := strings.ToUpper(strings.TrimSpace(request.Currency))
	if currency == "" {
		currency = currencyDefault
	}
	if !currencyPattern.MatchString(currency) {
		return Budget{}, ErrInvalid
	}
	timezone := strings.TrimSpace(request.Timezone)
	if timezone == "" {
		timezone = timezoneDefault
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		return Budget{}, ErrInvalid
	}
	firstMonth := strings.TrimSpace(request.FirstMonth)
	if !monthPattern.MatchString(firstMonth) {
		return Budget{}, ErrInvalid
	}
	id, err := publicid.New()
	if err != nil {
		return Budget{}, err
	}
	return s.repo.Create(ctx, Budget{
		PublicID:   id,
		Name:       name,
		Currency:   currency,
		Timezone:   timezone,
		FirstMonth: firstMonth,
	}, userID, s.now().UTC())
}

func (s *Service) Update(
	ctx context.Context,
	actorRole string,
	budgetPublicID string,
	request UpdateRequest,
) (Budget, error) {
	if actorRole != roleOwner {
		return Budget{}, ErrForbidden
	}
	budget, err := s.repo.Get(ctx, budgetPublicID)
	if err != nil {
		return Budget{}, err
	}
	name := strings.TrimSpace(request.Name)
	if name == "" || len(name) > nameLengthMax {
		return Budget{}, ErrInvalid
	}
	timezone := strings.TrimSpace(request.Timezone)
	if timezone == "" {
		timezone = budget.Timezone
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		return Budget{}, ErrInvalid
	}
	if err := s.repo.Update(ctx, budgetPublicID, name, timezone, s.now().UTC()); err != nil {
		return Budget{}, err
	}
	budget.Name = name
	budget.Timezone = timezone
	return budget, nil
}

func (s *Service) Members(
	ctx context.Context,
	membership Membership,
) ([]Member, error) {
	return s.repo.ListMembers(ctx, membership.ID)
}

func (s *Service) AddMember(
	ctx context.Context,
	actorRole string,
	membership Membership,
	request AddMemberRequest,
) ([]Member, error) {
	if actorRole != roleOwner {
		return nil, ErrForbidden
	}
	role := strings.TrimSpace(request.Role)
	if role == "" {
		role = roleMember
	}
	if _, ok := roles[role]; !ok {
		return nil, ErrInvalid
	}
	userPublicID := strings.TrimSpace(request.UserPublicID)
	if userPublicID == "" {
		return nil, ErrInvalid
	}
	if err := s.repo.AddMember(ctx, membership.ID, userPublicID, role, s.now().UTC()); err != nil {
		return nil, err
	}
	return s.repo.ListMembers(ctx, membership.ID)
}

func (s *Service) RemoveMember(
	ctx context.Context,
	actorRole string,
	membership Membership,
	userPublicID string,
) ([]Member, error) {
	if actorRole != roleOwner {
		return nil, ErrForbidden
	}
	trimmed := strings.TrimSpace(userPublicID)
	if trimmed == "" {
		return nil, ErrInvalid
	}
	remaining := false
	members, err := s.repo.ListMembers(ctx, membership.ID)
	if err != nil {
		return nil, err
	}
	for _, member := range members {
		if member.UserPublicID != trimmed {
			if member.Role == roleOwner {
				remaining = true
			}
		}
	}
	if !remaining {
		return nil, ErrLastOwner
	}
	if err := s.repo.RemoveMember(ctx, membership.ID, trimmed); err != nil {
		return nil, err
	}
	return s.repo.ListMembers(ctx, membership.ID)
}
