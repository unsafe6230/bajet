package payees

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

func (s *Service) List(ctx context.Context, budgetID int64) ([]Payee, error) {
	return s.repo.List(ctx, budgetID)
}

func (s *Service) Get(ctx context.Context, budgetID int64, publicID string) (Payee, error) {
	return s.repo.Get(ctx, budgetID, strings.TrimSpace(publicID))
}

func (s *Service) Create(ctx context.Context, budgetID int64, request Request) (Payee, error) {
	name := strings.TrimSpace(request.Name)
	if name == "" || len(name) > nameLengthMax {
		return Payee{}, ErrInvalid
	}
	if _, err := s.repo.FindByName(ctx, budgetID, name); err == nil {
		return Payee{}, ErrNameExists
	}
	categoryID, err := s.category(ctx, budgetID, request.LastCategoryID)
	if err != nil {
		return Payee{}, err
	}
	id, err := publicid.New()
	if err != nil {
		return Payee{}, err
	}
	created, err := s.repo.Create(ctx, Payee{
		PublicID: id, BudgetID: budgetID, Name: name,
		LastCategoryID: categoryID, Ignored: request.Ignored,
	}, s.now().UTC())
	if err != nil {
		return Payee{}, err
	}
	return s.repo.Get(ctx, budgetID, created.PublicID)
}

func (s *Service) Update(
	ctx context.Context,
	budgetID int64,
	publicID string,
	request Request,
) (Payee, error) {
	payee, err := s.repo.Get(ctx, budgetID, strings.TrimSpace(publicID))
	if err != nil {
		return Payee{}, err
	}
	name := strings.TrimSpace(request.Name)
	if name == "" || len(name) > nameLengthMax {
		return Payee{}, ErrInvalid
	}
	existing, err := s.repo.FindByName(ctx, budgetID, name)
	if err == nil && existing.ID != payee.ID {
		return Payee{}, ErrNameExists
	}
	categoryID, err := s.category(ctx, budgetID, request.LastCategoryID)
	if err != nil {
		return Payee{}, err
	}
	payee.Name = name
	payee.LastCategoryID = categoryID
	payee.Ignored = request.Ignored
	if err := s.repo.Update(ctx, payee, s.now().UTC()); err != nil {
		return Payee{}, err
	}
	return s.repo.Get(ctx, budgetID, payee.PublicID)
}

func (s *Service) Delete(ctx context.Context, budgetID int64, publicID string) error {
	return s.repo.Delete(ctx, budgetID, strings.TrimSpace(publicID))
}

func (s *Service) category(ctx context.Context, budgetID int64, publicID string) (int64, error) {
	if strings.TrimSpace(publicID) == "" {
		return 0, nil
	}
	id, err := s.repo.CategoryID(ctx, budgetID, publicID)
	if err != nil {
		return 0, ErrCategory
	}
	return id, nil
}
