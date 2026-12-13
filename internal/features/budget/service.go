package budget

import (
	"context"
	"strings"
	"time"

	"bajet/internal/features/audit"
	"bajet/internal/pkg/publicid"
	"bajet/internal/platform/clock"
	"bajet/internal/platform/money"
)

type Service struct {
	repo  Repository
	audit Recorder
	now   func() time.Time
}

// Recorder is the audit sink; a failed record never fails the budget change.
type Recorder interface {
	Record(ctx context.Context, event audit.Event)
}

func NewService(repo Repository, now func() time.Time) *Service {
	if now == nil {
		now = clock.System
	}
	return &Service{repo: repo, now: now}
}

func (s *Service) WithAudit(recorder Recorder) *Service {
	s.audit = recorder
	return s
}

func (s *Service) List(ctx context.Context, userID int64) ([]Budget, error) {
	return s.repo.ListForMember(ctx, userID)
}

// DefaultScope resolves the first budget the caller belongs to. Routes that are
// not nested under /budgets/:id (imports, attachments) use it so the same
// budgetScope rule still applies.
func (s *Service) DefaultScope(ctx context.Context, userID int64) (Membership, error) {
	budgets, err := s.repo.ListForMember(ctx, userID)
	if err != nil {
		return Membership{}, err
	}
	if len(budgets) == 0 {
		return Membership{}, ErrNotFound
	}
	return s.repo.Membership(ctx, budgets[0].PublicID, userID)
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
	userRef := strings.TrimSpace(request.UserPublicID)
	if userRef == "" {
		userRef = strings.TrimSpace(request.Username)
	}
	if userRef == "" {
		return nil, ErrInvalid
	}
	if err := s.repo.AddMember(ctx, membership.ID, userRef, role, s.now().UTC()); err != nil {
		return nil, err
	}
	s.record(ctx, membership, audit.ActionMemberAdded, userRef)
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
	s.record(ctx, membership, audit.ActionMemberRemoved, trimmed)
	return s.repo.ListMembers(ctx, membership.ID)
}

func (s *Service) record(ctx context.Context, membership Membership, action, target string) {
	if s.audit == nil {
		return
	}
	var actor *int64
	if membership.ActorUserID > 0 {
		actor = &membership.ActorUserID
	}
	budgetID := membership.ID
	s.audit.Record(ctx, audit.Event{
		BudgetID: &budgetID, ActorUserID: actor, Action: action, Target: target,
	})
}

func (s *Service) Month(
	ctx context.Context,
	budgetPublicID, month string,
) (MonthResult, error) {
	budget, err := s.repo.Get(ctx, budgetPublicID)
	if err != nil {
		return MonthResult{}, err
	}
	if err := validateMonth(budget.FirstMonth, month); err != nil {
		return MonthResult{}, err
	}
	input, err := s.repo.MonthInput(ctx, budget.ID, budget.FirstMonth, month)
	if err != nil {
		return MonthResult{}, err
	}
	return Month(input)
}

func (s *Service) Months(ctx context.Context, budgetPublicID string) (MonthListResponse, error) {
	budget, err := s.repo.Get(ctx, budgetPublicID)
	if err != nil {
		return MonthListResponse{}, err
	}
	months, err := s.repo.Months(ctx, budget.ID)
	if err != nil {
		return MonthListResponse{}, err
	}
	items := make([]MonthListItem, 0, len(months)+1)
	items = append(items, MonthListItem{Month: budget.FirstMonth})
	for _, month := range months {
		if month != budget.FirstMonth {
			items = append(items, MonthListItem{Month: month})
		}
	}
	return MonthListResponse{FirstMonth: budget.FirstMonth, Items: items}, nil
}

func (s *Service) Assign(
	ctx context.Context,
	budgetPublicID, month string,
	request AssignmentsRequest,
) (MonthResult, error) {
	budget, err := s.repo.Get(ctx, budgetPublicID)
	if err != nil {
		return MonthResult{}, err
	}
	if err := validateMonth(budget.FirstMonth, month); err != nil {
		return MonthResult{}, err
	}
	items := make([]assignmentInput, 0, len(request.Items))
	for _, item := range request.Items {
		category, err := s.repo.CategoryRef(ctx, budget.ID, strings.TrimSpace(item.CategoryID))
		if err != nil {
			return MonthResult{}, ErrCategoryNotFound
		}
		amount, err := money.ParsePlain(strings.TrimSpace(item.Amount))
		if err != nil {
			return MonthResult{}, ErrInvalid
		}
		items = append(items, assignmentInput{CategoryID: category.ID, Amount: amount})
	}
	if err := s.repo.UpsertAssignments(ctx, budget.ID, month, items, s.now().UTC()); err != nil {
		return MonthResult{}, err
	}
	return s.Month(ctx, budgetPublicID, month)
}

func (s *Service) Move(
	ctx context.Context,
	budgetPublicID, month string,
	request MoveRequest,
) (MonthResult, error) {
	budget, err := s.repo.Get(ctx, budgetPublicID)
	if err != nil {
		return MonthResult{}, err
	}
	if err := validateMonth(budget.FirstMonth, month); err != nil {
		return MonthResult{}, err
	}
	amount, err := money.ParsePlain(strings.TrimSpace(request.Amount))
	if err != nil {
		return MonthResult{}, ErrInvalid
	}
	if amount <= 0 {
		return MonthResult{}, ErrAmount
	}
	from, err := s.repo.CategoryRef(ctx, budget.ID, strings.TrimSpace(request.FromCategoryID))
	if err != nil {
		return MonthResult{}, ErrCategoryNotFound
	}
	to, err := s.repo.CategoryRef(ctx, budget.ID, strings.TrimSpace(request.ToCategoryID))
	if err != nil {
		return MonthResult{}, ErrCategoryNotFound
	}
	if err := s.repo.MoveAssignment(
		ctx, budget.ID, month, from.ID, to.ID, amount, s.now().UTC(),
	); err != nil {
		return MonthResult{}, err
	}
	return s.Month(ctx, budgetPublicID, month)
}

func (s *Service) Targets(ctx context.Context, budgetPublicID string) ([]CategoryTarget, error) {
	budget, err := s.repo.Get(ctx, budgetPublicID)
	if err != nil {
		return nil, err
	}
	return s.repo.ListTargets(ctx, budget.ID)
}

func (s *Service) PutTarget(
	ctx context.Context,
	budgetPublicID, categoryPublicID string,
	request TargetRequest,
) (CategoryTarget, error) {
	budget, err := s.repo.Get(ctx, budgetPublicID)
	if err != nil {
		return CategoryTarget{}, err
	}
	category, err := s.repo.CategoryRef(ctx, budget.ID, strings.TrimSpace(categoryPublicID))
	if err != nil {
		return CategoryTarget{}, ErrCategoryNotFound
	}
	target, err := targetFromRequest(category.ID, request)
	if err != nil {
		return CategoryTarget{}, err
	}
	if err := s.repo.UpsertTarget(ctx, budget.ID, category.ID, target, s.now().UTC()); err != nil {
		return CategoryTarget{}, err
	}
	targets, err := s.repo.ListTargets(ctx, budget.ID)
	if err != nil {
		return CategoryTarget{}, err
	}
	for _, stored := range targets {
		if stored.CategoryID == category.ID {
			return stored, nil
		}
	}
	return target, nil
}

func (s *Service) DeleteTarget(
	ctx context.Context,
	budgetPublicID, categoryPublicID string,
) error {
	budget, err := s.repo.Get(ctx, budgetPublicID)
	if err != nil {
		return err
	}
	category, err := s.repo.CategoryRef(ctx, budget.ID, strings.TrimSpace(categoryPublicID))
	if err != nil {
		return ErrCategoryNotFound
	}
	return s.repo.DeleteTarget(ctx, budget.ID, category.ID)
}

func (s *Service) Snooze(
	ctx context.Context,
	budgetPublicID, month, categoryPublicID string,
) error {
	budget, err := s.repo.Get(ctx, budgetPublicID)
	if err != nil {
		return err
	}
	if err := validateMonth(budget.FirstMonth, month); err != nil {
		return err
	}
	category, err := s.repo.CategoryRef(ctx, budget.ID, strings.TrimSpace(categoryPublicID))
	if err != nil {
		return ErrCategoryNotFound
	}
	return s.repo.SnoozeTarget(ctx, budget.ID, month, category.ID, s.now().UTC())
}

func (s *Service) Unsnooze(
	ctx context.Context,
	budgetPublicID, month, categoryPublicID string,
) error {
	budget, err := s.repo.Get(ctx, budgetPublicID)
	if err != nil {
		return err
	}
	if err := validateMonth(budget.FirstMonth, month); err != nil {
		return err
	}
	category, err := s.repo.CategoryRef(ctx, budget.ID, strings.TrimSpace(categoryPublicID))
	if err != nil {
		return ErrCategoryNotFound
	}
	return s.repo.UnsnoozeTarget(ctx, budget.ID, month, category.ID)
}

func targetFromRequest(categoryID int64, request TargetRequest) (CategoryTarget, error) {
	if !validCadence(request.Cadence) || !validBehavior(request.Behavior) {
		return CategoryTarget{}, ErrInvalid
	}
	amount, err := targetAmount(request.Amount)
	if err != nil {
		return CategoryTarget{}, err
	}
	if err := validateTargetFields(request); err != nil {
		return CategoryTarget{}, err
	}
	return CategoryTarget{
		CategoryID: categoryID, Cadence: request.Cadence, Behavior: request.Behavior,
		Amount: amount, DueDay: request.DueDay, DueMonth: request.DueMonth,
		DueDate: request.DueDate, RepeatMonths: request.RepeatMonths,
		StartMonth: request.StartMonth, EndMonth: request.EndMonth,
	}, nil
}

func targetAmount(raw string) (money.Amount, error) {
	amount, err := money.ParsePlain(strings.TrimSpace(raw))
	if err != nil || amount < 0 {
		return 0, ErrInvalid
	}
	return amount, nil
}

func validateTargetFields(request TargetRequest) error {
	if err := validateTargetRange(request); err != nil {
		return err
	}
	if request.DueDate != nil && !datePattern.MatchString(*request.DueDate) {
		return ErrInvalid
	}
	for _, month := range []*string{request.StartMonth, request.EndMonth} {
		if month != nil && *month != "" && !monthPattern.MatchString(*month) {
			return ErrInvalid
		}
	}
	return nil
}

func validateTargetRange(request TargetRequest) error {
	if request.DueMonth != nil && (*request.DueMonth < 1 || *request.DueMonth > 12) {
		return ErrInvalid
	}
	if request.DueDay != nil && (*request.DueDay < 1 || *request.DueDay > 31) {
		return ErrInvalid
	}
	if request.RepeatMonths != nil && *request.RepeatMonths <= 0 {
		return ErrInvalid
	}
	return nil
}

func validateMonth(firstMonth, month string) error {
	if !monthPattern.MatchString(month) {
		return ErrInvalidMonth
	}
	start, err := time.Parse("2006-01", firstMonth)
	if err != nil {
		return ErrInvalidMonth
	}
	value, err := time.Parse("2006-01", month)
	if err != nil {
		return ErrInvalidMonth
	}
	last := start.AddDate(0, 36, 0)
	if value.Before(start) || value.After(last) {
		return ErrInvalidMonth
	}
	return nil
}

func validCadence(cadence string) bool {
	switch cadence {
	case "weekly", "monthly", "yearly", "custom", "by_date":
		return true
	}
	return false
}

func validBehavior(behavior string) bool {
	switch behavior {
	case "set_aside", "refill", "have_balance":
		return true
	}
	return false
}
