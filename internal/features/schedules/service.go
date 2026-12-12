package schedules

import (
	"context"
	"strings"
	"time"

	"bajet/internal/pkg/publicid"
	"bajet/internal/platform/clock"
	"bajet/internal/platform/money"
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

func (s *Service) List(ctx context.Context, budgetID int64) ([]Schedule, error) {
	items, err := s.repo.List(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	for index := range items {
		items[index].NextDueOn = nextDue(
			items[index].DueOn,
			items[index].Frequency,
			items[index].LastPostedOn,
		)
	}
	return items, nil
}

func (s *Service) Due(ctx context.Context, budgetID int64, until string) ([]Schedule, error) {
	if !datePattern.MatchString(until) {
		return nil, ErrInvalid
	}
	items, err := s.List(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	result := make([]Schedule, 0, len(items))
	for _, item := range items {
		if !item.IsActive {
			continue
		}
		due := nextDue(item.DueOn, item.Frequency, item.LastPostedOn)
		if due <= until {
			item.NextDueOn = due
			result = append(result, item)
		}
	}
	return result, nil
}

func (s *Service) Create(
	ctx context.Context,
	budgetID int64,
	request CreateRequest,
) (Schedule, error) {
	name := strings.TrimSpace(request.Name)
	if name == "" || len(name) > nameLengthMax ||
		!validFrequency(request.Frequency) || !datePattern.MatchString(request.DueOn) {
		return Schedule{}, ErrInvalid
	}
	amount, err := money.ParsePlain(request.Amount)
	if err != nil {
		return Schedule{}, ErrInvalid
	}
	if amount == 0 {
		return Schedule{}, ErrInvalid
	}
	accountID, err := s.repo.AccountID(ctx, budgetID, request.AccountPublicID)
	if err != nil {
		return Schedule{}, ErrAccountNotFound
	}
	payeeID, err := s.optionalPayee(ctx, budgetID, request.PayeePublicID)
	if err != nil {
		return Schedule{}, err
	}
	categoryID, err := s.optionalCategory(ctx, budgetID, request.CategoryPublicID)
	if err != nil {
		return Schedule{}, err
	}
	id, err := publicid.New()
	if err != nil {
		return Schedule{}, err
	}
	active := request.IsActive == nil || *request.IsActive
	created, err := s.repo.Create(ctx, Schedule{
		PublicID: id, BudgetID: budgetID, AccountID: accountID, PayeeID: payeeID,
		CategoryID: categoryID, Name: name, Amount: amount, Memo: request.Memo,
		Frequency: request.Frequency, DueOn: request.DueOn, IsActive: active,
	}, s.now().UTC())
	if err != nil {
		return Schedule{}, err
	}
	return s.repo.Get(ctx, budgetID, created.PublicID)
}

func (s *Service) Update(
	ctx context.Context,
	budgetID int64,
	publicID string,
	request UpdateRequest,
) (Schedule, error) {
	schedule, err := s.repo.Get(ctx, budgetID, strings.TrimSpace(publicID))
	if err != nil {
		return Schedule{}, err
	}
	if err := s.apply(ctx, &schedule, budgetID, request); err != nil {
		return Schedule{}, err
	}
	if err := s.repo.Update(ctx, schedule, s.now().UTC()); err != nil {
		return Schedule{}, err
	}
	return s.repo.Get(ctx, budgetID, schedule.PublicID)
}

func (s *Service) apply(
	ctx context.Context,
	schedule *Schedule,
	budgetID int64,
	request UpdateRequest,
) error {
	if err := applyFields(schedule, request); err != nil {
		return err
	}
	return s.applyRefs(ctx, schedule, budgetID, request)
}

func applyFields(schedule *Schedule, request UpdateRequest) error {
	if err := applyScheduleText(schedule, request); err != nil {
		return err
	}
	return applyScheduleTerms(schedule, request)
}

func applyScheduleText(schedule *Schedule, request UpdateRequest) error {
	if request.Name != nil {
		name := strings.TrimSpace(*request.Name)
		if name == "" || len(name) > nameLengthMax {
			return ErrInvalid
		}
		schedule.Name = name
	}
	if request.Memo != nil {
		schedule.Memo = *request.Memo
	}
	if request.IsActive != nil {
		schedule.IsActive = *request.IsActive
	}
	return nil
}

func applyScheduleTerms(schedule *Schedule, request UpdateRequest) error {
	if request.Amount != nil {
		amount, err := money.ParsePlain(*request.Amount)
		if err != nil || amount == 0 {
			return ErrInvalid
		}
		schedule.Amount = amount
	}
	if request.Frequency != nil {
		if !validFrequency(*request.Frequency) {
			return ErrInvalid
		}
		schedule.Frequency = *request.Frequency
	}
	if request.DueOn != nil {
		if !datePattern.MatchString(*request.DueOn) {
			return ErrInvalid
		}
		schedule.DueOn = *request.DueOn
	}
	return nil
}

func (s *Service) applyRefs(
	ctx context.Context,
	schedule *Schedule,
	budgetID int64,
	request UpdateRequest,
) error {
	if request.AccountPublicID != nil {
		accountID, err := s.repo.AccountID(ctx, budgetID, *request.AccountPublicID)
		if err != nil {
			return ErrAccountNotFound
		}
		schedule.AccountID = accountID
	}
	if request.PayeePublicID != nil {
		payeeID, err := s.optionalPayee(ctx, budgetID, *request.PayeePublicID)
		if err != nil {
			return err
		}
		schedule.PayeeID = payeeID
	}
	if request.CategoryPublicID != nil {
		categoryID, err := s.optionalCategory(ctx, budgetID, *request.CategoryPublicID)
		if err != nil {
			return err
		}
		schedule.CategoryID = categoryID
	}
	return nil
}

func (s *Service) Delete(ctx context.Context, budgetID int64, publicID string) error {
	return s.repo.Delete(ctx, budgetID, strings.TrimSpace(publicID))
}

func (s *Service) Post(
	ctx context.Context,
	budgetID int64,
	publicID string,
	request PostRequest,
) (string, error) {
	schedule, err := s.repo.Get(ctx, budgetID, strings.TrimSpace(publicID))
	if err != nil {
		return "", err
	}
	occurredOn := nextDue(schedule.DueOn, schedule.Frequency, schedule.LastPostedOn)
	if request.OccurredOn != "" {
		if !datePattern.MatchString(request.OccurredOn) {
			return "", ErrInvalid
		}
		occurredOn = request.OccurredOn
	}
	month := occurredOn[:7]
	if schedule.PostedMonth != nil && *schedule.PostedMonth == month {
		return "", ErrAlreadyPosted
	}
	return s.repo.Post(ctx, schedule, occurredOn, s.now().UTC())
}

func (s *Service) optionalPayee(
	ctx context.Context,
	budgetID int64,
	publicID string,
) (int64, error) {
	if strings.TrimSpace(publicID) == "" {
		return 0, nil
	}
	id, err := s.repo.PayeeID(ctx, budgetID, publicID)
	if err != nil {
		return 0, ErrPayeeNotFound
	}
	return id, nil
}

func (s *Service) optionalCategory(
	ctx context.Context,
	budgetID int64,
	publicID string,
) (int64, error) {
	if strings.TrimSpace(publicID) == "" {
		return 0, nil
	}
	id, err := s.repo.CategoryID(ctx, budgetID, publicID)
	if err != nil {
		return 0, ErrCategoryNotFound
	}
	return id, nil
}

func nextDue(dueOn, frequency string, lastPostedOn *string) string {
	current := dueOn
	for lastPostedOn != nil && *lastPostedOn != "" && current <= *lastPostedOn {
		current = advance(current, frequency)
	}
	return current
}
