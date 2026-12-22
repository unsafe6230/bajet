package categories

import (
	"context"
	"slices"
	"sort"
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
	groups, err := s.repo.ListGroups(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	sortGroups(groups)
	return groups, nil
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
	if group.IsLocked && request.SortOrder != group.SortOrder {
		return Group{}, ErrLocked
	}
	group.Name = name
	group.SortOrder = request.SortOrder
	group.IsHidden = request.IsHidden
	if err := s.repo.UpdateGroup(ctx, group, s.now().UTC()); err != nil {
		return Group{}, err
	}
	return group, nil
}

func (s *Service) ReorderGroups(
	ctx context.Context,
	budgetID int64,
	request OrderRequest,
) ([]Group, error) {
	groups, err := s.repo.ListGroups(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	sortGroups(groups)
	if len(request.IDs) != len(groups) || len(request.IDs) > maxReorderItems {
		return nil, ErrInvalid
	}
	indexByPublic := make(map[string]int, len(groups))
	for index, group := range groups {
		indexByPublic[group.PublicID] = index
	}
	seen := make(map[string]bool, len(groups))
	ordered := make([]Group, 0, len(groups))
	for index, id := range request.IDs {
		currentIndex, ok := indexByPublic[id]
		if !ok || seen[id] {
			return nil, ErrInvalid
		}
		seen[id] = true
		group := groups[currentIndex]
		if group.IsLocked && index != currentIndex {
			return nil, ErrLocked
		}
		group.SortOrder = index
		ordered = append(ordered, group)
	}
	if err := s.repo.ReorderGroups(ctx, budgetID, ordered, s.now().UTC()); err != nil {
		return nil, err
	}
	return s.ListGroups(ctx, budgetID)
}

func (s *Service) DeleteGroup(ctx context.Context, budgetID int64, publicID string) error {
	group, err := s.repo.GetGroup(ctx, budgetID, strings.TrimSpace(publicID))
	if err != nil {
		return err
	}
	if group.IsLocked {
		return ErrLocked
	}
	return s.repo.DeleteGroup(ctx, budgetID, group.PublicID)
}

func (s *Service) List(ctx context.Context, budgetID int64) ([]Category, []Group, error) {
	groups, err := s.ListGroups(ctx, budgetID)
	if err != nil {
		return nil, nil, err
	}
	items, err := s.repo.List(ctx, budgetID)
	if err != nil {
		return nil, nil, err
	}
	sortCategoriesByGroups(items, groups)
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
	group, err := s.repo.GetGroup(ctx, budgetID, request.GroupPublicID)
	if err != nil {
		return Category{}, err
	}
	if group.IsLocked {
		return Category{}, ErrLocked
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
	currentGroup, err := s.repo.GetGroup(ctx, budgetID, category.GroupPublicID)
	if err != nil {
		return Category{}, err
	}
	targetGroup, err := s.repo.GetGroup(ctx, budgetID, request.GroupPublicID)
	if err != nil {
		return Category{}, err
	}
	if currentGroup.IsLocked || targetGroup.IsLocked {
		if currentGroup.ID != targetGroup.ID || request.SortOrder != category.SortOrder {
			return Category{}, ErrLocked
		}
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

func (s *Service) ReorderCategories(
	ctx context.Context,
	budgetID int64,
	request CategoryOrderRequest,
) ([]Category, []Group, error) {
	groups, err := s.ListGroups(ctx, budgetID)
	if err != nil {
		return nil, nil, err
	}
	items, err := s.repo.List(ctx, budgetID)
	if err != nil {
		return nil, nil, err
	}
	ordered, groupByID, err := applyCategoryOrder(groups, items, request)
	if err != nil {
		return nil, nil, err
	}
	if lockedCategoryOrderChanged(items, ordered, groupByID) {
		return nil, nil, ErrLocked
	}
	updates := categoryOrderUpdates(ordered, groupByID)
	if err := s.repo.ReorderCategories(ctx, budgetID, updates, s.now().UTC()); err != nil {
		return nil, nil, err
	}
	items, groups, err = s.List(ctx, budgetID)
	return items, groups, err
}

func applyCategoryOrder(
	groups []Group,
	items []Category,
	request CategoryOrderRequest,
) ([]Category, map[int64]Group, error) {
	if len(request.Items) != len(items) || len(request.Items) > maxReorderItems {
		return nil, nil, ErrInvalid
	}
	groupByID := make(map[int64]Group, len(groups))
	groupByPublic := make(map[string]Group, len(groups))
	for _, group := range groups {
		groupByID[group.ID] = group
		groupByPublic[group.PublicID] = group
	}
	categoryByPublic := make(map[string]Category, len(items))
	for _, item := range items {
		categoryByPublic[item.PublicID] = item
	}
	seen := make(map[string]bool, len(items))
	ordered := make([]Category, 0, len(items))
	for _, entry := range request.Items {
		item, err := resolveCategoryOrderItem(
			entry,
			categoryByPublic,
			seen,
			groupByID,
			groupByPublic,
		)
		if err != nil {
			return nil, nil, err
		}
		ordered = append(ordered, item)
	}
	return ordered, groupByID, nil
}

func resolveCategoryOrderItem(
	entry CategoryOrderItem,
	categoryByPublic map[string]Category,
	seen map[string]bool,
	groupByID map[int64]Group,
	groupByPublic map[string]Group,
) (Category, error) {
	item, ok := categoryByPublic[entry.ID]
	if !ok || seen[entry.ID] {
		return Category{}, ErrInvalid
	}
	target, ok := groupByPublic[entry.GroupID]
	if !ok {
		return Category{}, ErrInvalid
	}
	current := groupByID[item.GroupID]
	if (current.IsLocked || target.IsLocked) && current.ID != target.ID {
		return Category{}, ErrLocked
	}
	seen[entry.ID] = true
	item.GroupID = target.ID
	item.GroupPublicID = target.PublicID
	item.GroupName = target.Name
	return item, nil
}

func categoryOrderUpdates(ordered []Category, groupByID map[int64]Group) []Category {
	updates := make([]Category, 0, len(ordered))
	nextOrder := make(map[int64]int, len(groupByID))
	for _, item := range ordered {
		if groupByID[item.GroupID].IsLocked {
			continue
		}
		item.SortOrder = nextOrder[item.GroupID]
		nextOrder[item.GroupID]++
		updates = append(updates, item)
	}
	return updates
}

func lockedCategoryOrderChanged(
	current, requested []Category,
	groups map[int64]Group,
) bool {
	currentByGroup := lockedCategoryIDs(current, groups, true)
	requestedByGroup := lockedCategoryIDs(requested, groups, false)
	for groupID, currentIDs := range currentByGroup {
		if !slices.Equal(currentIDs, requestedByGroup[groupID]) {
			return true
		}
	}
	return false
}

func lockedCategoryIDs(items []Category, groups map[int64]Group, sorted bool) map[int64][]string {
	ordered := append([]Category(nil), items...)
	if sorted {
		sortCategories(ordered)
	}
	result := make(map[int64][]string)
	for _, item := range ordered {
		if groups[item.GroupID].IsLocked {
			result[item.GroupID] = append(result[item.GroupID], item.PublicID)
		}
	}
	return result
}

func sortGroups(groups []Group) {
	sort.SliceStable(groups, func(left, right int) bool {
		if groups[left].SortOrder != groups[right].SortOrder {
			return groups[left].SortOrder < groups[right].SortOrder
		}
		if groups[left].Name != groups[right].Name {
			return groups[left].Name < groups[right].Name
		}
		return groups[left].ID < groups[right].ID
	})
}

func sortCategoriesByGroups(items []Category, groups []Group) {
	groupOrder := make(map[int64]int, len(groups))
	for index, group := range groups {
		groupOrder[group.ID] = index
	}
	sort.SliceStable(items, func(left, right int) bool {
		if groupOrder[items[left].GroupID] != groupOrder[items[right].GroupID] {
			return groupOrder[items[left].GroupID] < groupOrder[items[right].GroupID]
		}
		if items[left].SortOrder != items[right].SortOrder {
			return items[left].SortOrder < items[right].SortOrder
		}
		if items[left].Name != items[right].Name {
			return items[left].Name < items[right].Name
		}
		return items[left].ID < items[right].ID
	})
}

func sortCategories(items []Category) {
	sort.SliceStable(items, func(left, right int) bool {
		if items[left].GroupID != items[right].GroupID {
			return items[left].GroupID < items[right].GroupID
		}
		if items[left].SortOrder != items[right].SortOrder {
			return items[left].SortOrder < items[right].SortOrder
		}
		if items[left].Name != items[right].Name {
			return items[left].Name < items[right].Name
		}
		return items[left].ID < items[right].ID
	})
}

func (s *Service) Delete(ctx context.Context, budgetID int64, publicID string) error {
	category, err := s.repo.Get(ctx, budgetID, strings.TrimSpace(publicID))
	if err != nil {
		return err
	}
	group, err := s.repo.GetGroup(ctx, budgetID, category.GroupPublicID)
	if err != nil {
		return err
	}
	if group.IsLocked {
		return ErrLocked
	}
	return s.repo.Delete(ctx, budgetID, category.PublicID, s.now().UTC())
}
