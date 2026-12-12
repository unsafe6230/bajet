package budget

import (
	"context"
	"fmt"
	"sort"
	"time"

	"bajet/internal/platform/money"
)

// MemoryRepository keeps budgets in memory for service tests.
type MemoryRepository struct {
	budgets     []Budget
	members     map[int64]map[int64]string
	ids         map[string]int64
	nextID      int64
	monthInput  map[int64]MonthInput
	assignments map[string]map[int64]money.Amount
	targets     map[int64]CategoryTarget
	snoozes     map[string]bool
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		members:     make(map[int64]map[int64]string),
		ids:         make(map[string]int64),
		monthInput:  make(map[int64]MonthInput),
		assignments: make(map[string]map[int64]money.Amount),
		targets:     make(map[int64]CategoryTarget),
		snoozes:     make(map[string]bool),
	}
}

// SetMonthInput seeds the raw rows a memory-backed month view returns.
func (r *MemoryRepository) SetMonthInput(budgetID int64, input MonthInput) {
	r.monthInput[budgetID] = input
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

func (r *MemoryRepository) MonthInput(
	_ context.Context,
	budgetID int64,
	firstMonth, month string,
) (MonthInput, error) {
	input := r.monthInput[budgetID]
	input.FirstMonth = firstMonth
	input.Month = month
	key := assignmentKey(budgetID, month)
	for categoryID, amount := range r.assignments[key] {
		input.Assignments = append(input.Assignments, AssignmentRaw{
			Month: month, CategoryID: categoryID, Amount: amount,
		})
	}
	for _, target := range r.targets {
		input.Targets = append(input.Targets, TargetRaw{
			CategoryID: target.CategoryID, Cadence: target.Cadence,
			Behavior: target.Behavior, Amount: target.Amount, DueDay: target.DueDay,
			DueMonth: target.DueMonth, DueDate: target.DueDate,
			RepeatMonths: target.RepeatMonths, StartMonth: target.StartMonth,
			EndMonth: target.EndMonth,
		})
	}
	for key := range r.snoozes {
		if len(key) < 9 || key[:7] > month {
			continue
		}
		var categoryID int64
		if _, err := fmt.Sscanf(key[8:], "%d", &categoryID); err != nil {
			continue
		}
		input.Snoozes = append(input.Snoozes, SnoozeRaw{Month: key[:7], CategoryID: categoryID})
	}
	return input, nil
}

func (r *MemoryRepository) Months(_ context.Context, budgetID int64) ([]string, error) {
	seen := map[string]struct{}{}
	prefix := assignmentPrefix(budgetID)
	for key := range r.assignments {
		if len(key) > len(prefix) && key[:len(prefix)] == prefix {
			seen[key[len(prefix):]] = struct{}{}
		}
	}
	result := make([]string, 0, len(seen))
	for month := range seen {
		result = append(result, month)
	}
	sort.Strings(result)
	return result, nil
}

func (r *MemoryRepository) UpsertAssignments(
	_ context.Context,
	budgetID int64,
	month string,
	items []assignmentInput,
	_ time.Time,
) error {
	key := assignmentKey(budgetID, month)
	if r.assignments[key] == nil {
		r.assignments[key] = make(map[int64]money.Amount)
	}
	for _, item := range items {
		if item.Amount == 0 {
			delete(r.assignments[key], item.CategoryID)
			continue
		}
		r.assignments[key][item.CategoryID] = item.Amount
	}
	return nil
}

func (r *MemoryRepository) MoveAssignment(
	_ context.Context,
	budgetID int64,
	month string,
	fromCategoryID, toCategoryID int64,
	amount money.Amount,
	_ time.Time,
) error {
	if fromCategoryID == toCategoryID {
		return nil
	}
	key := assignmentKey(budgetID, month)
	if r.assignments[key] == nil {
		r.assignments[key] = make(map[int64]money.Amount)
	}
	r.assignments[key][fromCategoryID] = mustSub(r.assignments[key][fromCategoryID], amount)
	r.assignments[key][toCategoryID] = mustAdd(r.assignments[key][toCategoryID], amount)
	if r.assignments[key][fromCategoryID] == 0 {
		delete(r.assignments[key], fromCategoryID)
	}
	return nil
}

func (r *MemoryRepository) CategoryRef(
	_ context.Context,
	budgetID int64,
	publicID string,
) (CategoryRef, error) {
	for _, input := range r.monthInput {
		for _, category := range input.Categories {
			if category.PublicID == publicID {
				return CategoryRef{ID: category.ID, PublicID: category.PublicID}, nil
			}
		}
	}
	return CategoryRef{}, ErrCategoryNotFound
}

func (r *MemoryRepository) ListTargets(
	_ context.Context,
	_ int64,
) ([]CategoryTarget, error) {
	result := make([]CategoryTarget, 0, len(r.targets))
	for _, target := range r.targets {
		result = append(result, target)
	}
	sort.Slice(result, func(left, right int) bool {
		return result[left].CategoryID < result[right].CategoryID
	})
	return result, nil
}

func (r *MemoryRepository) UpsertTarget(
	_ context.Context,
	_ int64,
	categoryID int64,
	target CategoryTarget,
	_ time.Time,
) error {
	target.CategoryID = categoryID
	r.targets[categoryID] = target
	return nil
}

func (r *MemoryRepository) DeleteTarget(
	_ context.Context,
	_ int64,
	categoryID int64,
) error {
	delete(r.targets, categoryID)
	return nil
}

func (r *MemoryRepository) SnoozeTarget(
	_ context.Context,
	_ int64,
	month string,
	categoryID int64,
	_ time.Time,
) error {
	r.snoozes[snoozeKey(month, categoryID)] = true
	return nil
}

func (r *MemoryRepository) UnsnoozeTarget(
	_ context.Context,
	_ int64,
	month string,
	categoryID int64,
) error {
	delete(r.snoozes, snoozeKey(month, categoryID))
	return nil
}

func assignmentKey(budgetID int64, month string) string {
	return assignmentPrefix(budgetID) + month
}

func assignmentPrefix(budgetID int64) string {
	return fmt.Sprintf("%d|", budgetID)
}

func snoozeKey(month string, categoryID int64) string {
	return fmt.Sprintf("%s|%d", month, categoryID)
}
