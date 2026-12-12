package budget

import (
	"context"
	"time"
)

// MemoryRepository keeps budgets in memory for service tests.
type MemoryRepository struct {
	budgets []Budget
	members map[int64]map[int64]string
	ids     map[string]int64
	nextID  int64
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		members: make(map[int64]map[int64]string),
		ids:     make(map[string]int64),
	}
}

// RegisterUser teaches the repository which public id belongs to which row id,
// the join the SQL repository gets for free.
func (r *MemoryRepository) RegisterUser(userID int64, publicID string) {
	r.ids[publicID] = userID
}

func (r *MemoryRepository) ListForMember(_ context.Context, userID int64) ([]Budget, error) {
	result := make([]Budget, 0, len(r.budgets))
	for _, entry := range r.budgets {
		role, ok := r.roleOf(entry.ID, userID)
		if !ok {
			continue
		}
		entry.Role = role
		result = append(result, entry)
	}
	return result, nil
}

func (r *MemoryRepository) Membership(
	_ context.Context,
	budgetPublicID string,
	userID int64,
) (Membership, error) {
	for _, entry := range r.budgets {
		if entry.PublicID != budgetPublicID {
			continue
		}
		if role, ok := r.roleOf(entry.ID, userID); ok {
			return Membership{ID: entry.ID, PublicID: entry.PublicID, Role: role}, nil
		}
	}
	return Membership{}, ErrNotFound
}

func (r *MemoryRepository) Get(_ context.Context, publicID string) (Budget, error) {
	for _, entry := range r.budgets {
		if entry.PublicID == publicID {
			return entry, nil
		}
	}
	return Budget{}, ErrNotFound
}

func (r *MemoryRepository) Create(
	_ context.Context,
	budget Budget,
	ownerUserID int64,
	_ time.Time,
) (Budget, error) {
	r.nextID++
	budget.ID = r.nextID
	budget.Role = roleOwner
	r.budgets = append(r.budgets, budget)
	r.members[budget.ID] = map[int64]string{ownerUserID: roleOwner}
	return budget, nil
}

func (r *MemoryRepository) Update(
	_ context.Context,
	publicID, name, timezone string,
	_ time.Time,
) error {
	for index := range r.budgets {
		if r.budgets[index].PublicID == publicID {
			r.budgets[index].Name = name
			r.budgets[index].Timezone = timezone
			return nil
		}
	}
	return ErrNotFound
}

func (r *MemoryRepository) AddMember(
	_ context.Context,
	budgetID int64,
	userPublicID, role string,
	_ time.Time,
) error {
	userID, ok := r.ids[userPublicID]
	if !ok {
		return ErrMemberTaken
	}
	if r.members[budgetID] == nil {
		r.members[budgetID] = make(map[int64]string)
	}
	r.members[budgetID][userID] = role
	return nil
}

func (r *MemoryRepository) RemoveMember(
	_ context.Context,
	budgetID int64,
	userPublicID string,
) error {
	userID, ok := r.ids[userPublicID]
	if !ok {
		return ErrMemberTaken
	}
	if _, exists := r.members[budgetID][userID]; !exists {
		return ErrMemberTaken
	}
	delete(r.members[budgetID], userID)
	return nil
}

func (r *MemoryRepository) ListMembers(_ context.Context, budgetID int64) ([]Member, error) {
	result := make([]Member, 0, len(r.members[budgetID]))
	for userID, role := range r.members[budgetID] {
		result = append(result, Member{
			UserPublicID: r.publicIDOf(userID),
			Username:     r.publicIDOf(userID),
			DisplayName:  r.publicIDOf(userID),
			Role:         role,
		})
	}
	return result, nil
}

func (r *MemoryRepository) publicIDOf(userID int64) string {
	for publicID, id := range r.ids {
		if id == userID {
			return publicID
		}
	}
	return ""
}

func (r *MemoryRepository) OwnerCount(_ context.Context, budgetID int64) (int64, error) {
	var total int64
	for _, role := range r.members[budgetID] {
		if role == roleOwner {
			total++
		}
	}
	return total, nil
}

func (r *MemoryRepository) roleOf(budgetID, userID int64) (string, bool) {
	role, ok := r.members[budgetID][userID]
	return role, ok
}
