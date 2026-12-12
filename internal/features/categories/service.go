package categories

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

func (s *Service) ListGroups(ctx context.Context, budgetID int64) ([]Group, error) {
	return s.repo.ListGroups(ctx, budgetID)
}

func (s *Service) CreateGroup(
	ctx context.Context,
	budgetID int64,
	request GroupRequest,
) (Group, error) {
	name := strings.TrimSpace(request.Name)
	if name == "" || len(name) > nameLengthMax {
		return Group{}, ErrInvalid
	}
	id, err := publicid.New()
	if err != nil {
		return Group{}, err
	}
	return s.repo.CreateGroup(ctx, Group{
		PublicID: id, BudgetID: budgetID, Name: name,
		SortOrder: request.SortOrder, IsHidden: request.IsHidden,
	}, s.now().UTC())
}

func (s *Service) UpdateGroup(
	ctx context.Context,
	budgetID int64,
	publicID string,
	request GroupRequest,
) (Group, error) {
	group, err := s.repo.GetGroup(ctx, budgetID, strings.TrimSpace(publicID))
	if err != nil {
		return Group{}, err
	}
	name := strings.TrimSpace(request.Name)
	if name == "" || len(name) > nameLengthMax {
		return Group{}, ErrInvalid
	}
	group.Name = name
	group.SortOrder = request.SortOrder
	group.IsHidden = request.IsHidden
	if err := s.repo.UpdateGroup(ctx, group, s.now().UTC()); err != nil {
		return Group{}, err
	}
	return group, nil
}

func (s *Service) DeleteGroup(ctx context.Context, budgetID int64, publicID string) error {
	return s.repo.DeleteGroup(ctx, budgetID, strings.TrimSpace(publicID))
}

func (s *Service) List(ctx context.Context, budgetID int64) ([]Category, []Group, error) {
	groups, err := s.repo.ListGroups(ctx, budgetID)
	if err != nil {
		return nil, nil, err
	}
	items, err := s.repo.List(ctx, budgetID)
	if err != nil {
		return nil, nil, err
	}
	return items, groups, nil
}

func (s *Service) Create(
	ctx context.Context,
	budgetID int64,
	request CategoryRequest,
) (Category, error) {
	name := strings.TrimSpace(request.Name)
	if name == "" || len(name) > nameLengthMax || request.GroupPublicID == "" {
		return Category{}, ErrInvalid
	}
	if _, err := s.repo.GetGroup(ctx, budgetID, request.GroupPublicID); err != nil {
		return Category{}, err
	}
	id, err := publicid.New()
	if err != nil {
		return Category{}, err
	}
	created, err := s.repo.Create(ctx, Category{
		PublicID: id, BudgetID: budgetID, GroupPublicID: request.GroupPublicID,
		Name: name, SortOrder: request.SortOrder, IsHidden: request.IsHidden,
	}, s.now().UTC())
	if err != nil {
		return Category{}, err
	}
	return s.repo.Get(ctx, budgetID, created.PublicID)
}

func (s *Service) Update(
	ctx context.Context,
	budgetID int64,
	publicID string,
	request CategoryRequest,
) (Category, error) {
	category, err := s.repo.Get(ctx, budgetID, strings.TrimSpace(publicID))
	if err != nil {
		return Category{}, err
	}
	name := strings.TrimSpace(request.Name)
	if name == "" || len(name) > nameLengthMax || request.GroupPublicID == "" {
		return Category{}, ErrInvalid
	}
	category.Name = name
	category.GroupPublicID = request.GroupPublicID
	category.SortOrder = request.SortOrder
	category.IsHidden = request.IsHidden
	if err := s.repo.Update(ctx, category, s.now().UTC()); err != nil {
		return Category{}, err
	}
	return s.repo.Get(ctx, budgetID, category.PublicID)
}

func (s *Service) Delete(ctx context.Context, budgetID int64, publicID string) error {
	return s.repo.Delete(ctx, budgetID, strings.TrimSpace(publicID), s.now().UTC())
}
