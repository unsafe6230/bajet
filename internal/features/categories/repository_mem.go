package categories

import (
	"context"
	"time"
)

type MemoryRepository struct {
	groups     []Group
	categories []Category
	usage      map[int64]int64
	nextID     int64
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{usage: make(map[int64]int64)}
}

// Use records that a pos is referenced, so Delete can refuse to drop it.
func (r *MemoryRepository) Use(categoryID int64) { r.usage[categoryID]++ }

func (r *MemoryRepository) ListGroups(_ context.Context, budgetID int64) ([]Group, error) {
	result := make([]Group, 0, len(r.groups))
	for _, group := range r.groups {
		if group.BudgetID == budgetID {
			result = append(result, group)
		}
	}
	return result, nil
}

func (r *MemoryRepository) GetGroup(
	_ context.Context,
	budgetID int64,
	publicID string,
) (Group, error) {
	for _, group := range r.groups {
		if group.BudgetID == budgetID && group.PublicID == publicID {
			return group, nil
		}
	}
	return Group{}, ErrNotFound
}

func (r *MemoryRepository) CreateGroup(_ context.Context, group Group, _ time.Time) (Group, error) {
	r.nextID++
	group.ID = r.nextID
	r.groups = append(r.groups, group)
	return group, nil
}

func (r *MemoryRepository) UpdateGroup(_ context.Context, group Group, _ time.Time) error {
	for index := range r.groups {
		if r.groups[index].ID == group.ID {
			r.groups[index] = group
			return nil
		}
	}
	return ErrNotFound
}

func (r *MemoryRepository) ReorderGroups(
	_ context.Context,
	budgetID int64,
	groups []Group,
	_ time.Time,
) error {
	byPublic := make(map[string]Group, len(groups))
	for _, group := range groups {
		if group.BudgetID != budgetID {
			return ErrNotFound
		}
		byPublic[group.PublicID] = group
	}
	for index := range r.groups {
		if r.groups[index].BudgetID != budgetID {
			continue
		}
		updated, ok := byPublic[r.groups[index].PublicID]
		if !ok {
			return ErrNotFound
		}
		r.groups[index] = updated
	}
	return nil
}

func (r *MemoryRepository) DeleteGroup(_ context.Context, budgetID int64, publicID string) error {
	for index, group := range r.groups {
		if group.BudgetID != budgetID || group.PublicID != publicID {
			continue
		}
		for _, category := range r.categories {
			if category.GroupID == group.ID {
				return ErrGroupInUse
			}
		}
		r.groups = append(r.groups[:index], r.groups[index+1:]...)
		return nil
	}
	return ErrNotFound
}

func (r *MemoryRepository) List(_ context.Context, budgetID int64) ([]Category, error) {
	result := make([]Category, 0, len(r.categories))
	for _, category := range r.categories {
		if category.BudgetID == budgetID && !category.IsDeleted {
			result = append(result, r.enrich(category))
		}
	}
	return result, nil
}

func (r *MemoryRepository) Get(
	_ context.Context,
	budgetID int64,
	publicID string,
) (Category, error) {
	for _, category := range r.categories {
		if category.BudgetID == budgetID && category.PublicID == publicID && !category.IsDeleted {
			return r.enrich(category), nil
		}
	}
	return Category{}, ErrNotFound
}

func (r *MemoryRepository) Create(
	_ context.Context,
	category Category,
	_ time.Time,
) (Category, error) {
	group, err := r.GetGroup(context.Background(), category.BudgetID, category.GroupPublicID)
	if err != nil {
		return Category{}, err
	}
	r.nextID++
	category.ID = r.nextID
	category.GroupID = group.ID
	r.categories = append(r.categories, category)
	return category, nil
}

func (r *MemoryRepository) Update(_ context.Context, category Category, _ time.Time) error {
	for index := range r.categories {
		if r.categories[index].ID == category.ID {
			r.categories[index] = category
			return nil
		}
	}
	return ErrNotFound
}

func (r *MemoryRepository) ReorderCategories(
	_ context.Context,
	budgetID int64,
	categories []Category,
	_ time.Time,
) error {
	byPublic := make(map[string]Category, len(categories))
	for _, category := range categories {
		if category.BudgetID != budgetID {
			return ErrNotFound
		}
		byPublic[category.PublicID] = category
	}
	for index := range r.categories {
		if r.categories[index].BudgetID != budgetID {
			continue
		}
		updated, ok := byPublic[r.categories[index].PublicID]
		if !ok {
			continue
		}
		r.categories[index].SortOrder = updated.SortOrder
		r.categories[index].GroupID = updated.GroupID
		r.categories[index].GroupPublicID = updated.GroupPublicID
	}
	return nil
}

func (r *MemoryRepository) Delete(
	_ context.Context,
	budgetID int64,
	publicID string,
	_ time.Time,
) error {
	for index, category := range r.categories {
		if category.BudgetID != budgetID || category.PublicID != publicID || category.IsDeleted {
			continue
		}
		if r.usage[category.ID] > 0 {
			r.categories[index].IsDeleted = true
			return ErrCategoryInUse
		}
		r.categories = append(r.categories[:index], r.categories[index+1:]...)
		return nil
	}
	return ErrNotFound
}

func (r *MemoryRepository) enrich(category Category) Category {
	for _, group := range r.groups {
		if group.ID == category.GroupID {
			category.GroupPublicID = group.PublicID
			category.GroupName = group.Name
			break
		}
	}
	return category
}
