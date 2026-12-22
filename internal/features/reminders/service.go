package reminders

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

func (s *Service) List(ctx context.Context, budgetID int64) ([]Reminder, error) {
	return s.repo.List(ctx, budgetID)
}

func (s *Service) Create(
	ctx context.Context,
	budgetID int64,
	request CreateRequest,
) (Reminder, error) {
	title, err := validateTitle(request.Title)
	if err != nil {
		return Reminder{}, err
	}
	notes, err := validateNotes(request.Notes)
	if err != nil {
		return Reminder{}, err
	}
	if _, ok := parseDate(request.DueOn); !ok {
		return Reminder{}, ErrInvalid
	}
	recurrence, err := normalizeRecurrence(request.Recurrence)
	if err != nil {
		return Reminder{}, err
	}
	repeatEvery, err := normalizeRepeatEvery(request.RepeatEvery)
	if err != nil {
		return Reminder{}, err
	}
	leadDays, err := normalizeLeadDays(request.LeadDays)
	if err != nil {
		return Reminder{}, err
	}
	amount, err := parseAmount(request.Amount)
	if err != nil {
		return Reminder{}, err
	}
	categoryID, err := s.optionalCategory(ctx, budgetID, request.CategoryPublicID)
	if err != nil {
		return Reminder{}, err
	}
	id, err := publicid.New()
	if err != nil {
		return Reminder{}, err
	}
	active := request.IsActive == nil || *request.IsActive
	created, err := s.repo.Create(ctx, Reminder{
		PublicID: id, BudgetID: budgetID, Title: title, Notes: notes,
		DueOn: request.DueOn, Recurrence: recurrence, RepeatEvery: repeatEvery,
		LeadDays: leadDays, Amount: amount, CategoryID: categoryID,
		IsActive: active,
	}, s.now().UTC())
	if err != nil {
		return Reminder{}, err
	}
	return s.repo.Get(ctx, budgetID, created.PublicID)
}

func (s *Service) Update(
	ctx context.Context,
	budgetID int64,
	publicID string,
	request UpdateRequest,
) (Reminder, error) {
	reminder, err := s.repo.Get(ctx, budgetID, strings.TrimSpace(publicID))
	if err != nil {
		return Reminder{}, err
	}
	if err := s.apply(ctx, &reminder, budgetID, request); err != nil {
		return Reminder{}, err
	}
	if err := s.repo.Update(ctx, reminder, s.now().UTC()); err != nil {
		return Reminder{}, err
	}
	return s.repo.Get(ctx, budgetID, reminder.PublicID)
}

func (s *Service) apply(
	ctx context.Context,
	reminder *Reminder,
	budgetID int64,
	request UpdateRequest,
) error {
	if err := applyReminderFields(reminder, request); err != nil {
		return err
	}
	return s.applyCategory(ctx, reminder, budgetID, request.CategoryPublicID)
}

func applyReminderFields(reminder *Reminder, request UpdateRequest) error {
	if err := applyReminderText(reminder, request); err != nil {
		return err
	}
	return applyReminderSchedule(reminder, request)
}

func applyReminderText(reminder *Reminder, request UpdateRequest) error {
	if request.Title != nil {
		title, err := validateTitle(*request.Title)
		if err != nil {
			return err
		}
		reminder.Title = title
	}
	if request.Notes != nil {
		notes, err := validateNotes(*request.Notes)
		if err != nil {
			return err
		}
		reminder.Notes = notes
	}
	if request.IsActive != nil {
		reminder.IsActive = *request.IsActive
		if reminder.IsActive {
			reminder.CompletedAt = nil
		}
	}
	return nil
}

func applyReminderSchedule(reminder *Reminder, request UpdateRequest) error {
	if request.DueOn != nil {
		if _, ok := parseDate(*request.DueOn); !ok {
			return ErrInvalid
		}
		reminder.DueOn = *request.DueOn
	}
	if request.Recurrence != nil {
		recurrence, err := normalizeRecurrence(*request.Recurrence)
		if err != nil {
			return err
		}
		reminder.Recurrence = recurrence
	}
	if request.RepeatEvery != nil {
		repeatEvery, err := normalizeRepeatEvery(request.RepeatEvery)
		if err != nil {
			return err
		}
		reminder.RepeatEvery = repeatEvery
	}
	if request.LeadDays != nil {
		leadDays, err := normalizeLeadDays(request.LeadDays)
		if err != nil {
			return err
		}
		reminder.LeadDays = leadDays
	}
	if request.Amount != nil {
		amount, err := parseAmount(*request.Amount)
		if err != nil {
			return err
		}
		reminder.Amount = amount
	}
	return nil
}

func (s *Service) applyCategory(
	ctx context.Context,
	reminder *Reminder,
	budgetID int64,
	publicID *string,
) error {
	if publicID == nil {
		return nil
	}
	categoryID, err := s.optionalCategory(ctx, budgetID, *publicID)
	if err != nil {
		return err
	}
	reminder.CategoryID = categoryID
	return nil
}

func (s *Service) Delete(ctx context.Context, budgetID int64, publicID string) error {
	return s.repo.Delete(ctx, budgetID, strings.TrimSpace(publicID))
}

func (s *Service) Complete(
	ctx context.Context,
	budgetID int64,
	publicID string,
) (Reminder, error) {
	reminder, err := s.repo.Get(ctx, budgetID, strings.TrimSpace(publicID))
	if err != nil {
		return Reminder{}, err
	}
	if !reminder.IsActive {
		return Reminder{}, ErrAlreadyDone
	}
	now := s.now().UTC()
	today, err := s.today(ctx, budgetID, now)
	if err != nil {
		return Reminder{}, err
	}
	previous := reminder.DueOn
	reminder.LastDoneOn = &previous
	if reminder.Recurrence == "none" {
		reminder.IsActive = false
		completed := now.Format(time.RFC3339)
		reminder.CompletedAt = &completed
	} else {
		reminder.DueOn = nextCompletionDue(
			reminder.DueOn,
			reminder.Recurrence,
			reminder.RepeatEvery,
			today,
		)
	}
	if err := s.repo.Update(ctx, reminder, now); err != nil {
		return Reminder{}, err
	}
	return s.repo.Get(ctx, budgetID, reminder.PublicID)
}

func nextCompletionDue(dueOn, recurrence string, every int, today time.Time) string {
	current, ok := parseDate(dueOn)
	if !ok {
		return dueOn
	}
	for step := 0; step < maxSteps; step++ {
		next := advanceDate(current, recurrence, every)
		if !next.After(current) {
			return formatDate(current)
		}
		current = next
		if !current.Before(today) && !current.Equal(today) {
			break
		}
	}
	return formatDate(current)
}

func (s *Service) today(ctx context.Context, budgetID int64, now time.Time) (time.Time, error) {
	timezone, err := s.repo.BudgetTimezone(ctx, budgetID)
	if err != nil {
		return time.Time{}, err
	}
	location, err := time.LoadLocation(timezone)
	if err != nil {
		location = time.UTC
	}
	local := now.In(location)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC), nil
}

func (s *Service) Calendar(
	ctx context.Context,
	budgetID int64,
	fromRaw, toRaw string,
) (CalendarResponse, error) {
	from, ok := parseDate(fromRaw)
	if !ok {
		return CalendarResponse{}, ErrInvalid
	}
	to, ok := parseDate(toRaw)
	if !ok || to.Before(from) || to.Sub(from) > maxCalendarDay*24*time.Hour {
		return CalendarResponse{}, ErrInvalid
	}
	reminders, err := s.repo.List(ctx, budgetID)
	if err != nil {
		return CalendarResponse{}, err
	}
	schedules, err := s.repo.ListSchedules(ctx, budgetID)
	if err != nil {
		return CalendarResponse{}, err
	}
	return CalendarResponse{
		From:      fromRaw,
		To:        toRaw,
		Reminders: calendarReminders(reminders, from, to),
		Schedules: calendarSchedules(schedules, from, to),
	}, nil
}

func calendarReminders(items []Reminder, from, to time.Time) []CalendarReminderResponse {
	result := make([]CalendarReminderResponse, 0)
	for _, item := range items {
		if !item.IsActive {
			continue
		}
		dates := occurrencesBetween(item.DueOn, item.Recurrence, item.RepeatEvery, from, to)
		for _, date := range dates {
			result = append(result, CalendarReminderResponse{
				PublicID: item.PublicID, Title: item.Title, Notes: item.Notes,
				Date: date, DueOn: item.DueOn, Recurrence: item.Recurrence,
				RepeatEvery: item.RepeatEvery, LeadDays: item.LeadDays,
				Amount: item.Amount.String(), CategoryPublicID: item.CategoryPublicID,
				CategoryName: item.CategoryName, IsActive: item.IsActive,
				LastDoneOn: item.LastDoneOn, CompletedAt: item.CompletedAt,
			})
		}
	}
	return result
}

func calendarSchedules(items []CalendarSchedule, from, to time.Time) []CalendarScheduleResponse {
	result := make([]CalendarScheduleResponse, 0)
	for _, item := range items {
		nextDue := scheduleNextDue(item.DueOn, item.Frequency, item.LastPostedOn)
		dates := occurrencesBetween(nextDue, scheduleRecurrence(item.Frequency), 1, from, to)
		for _, date := range dates {
			result = append(result, CalendarScheduleResponse{
				PublicID: item.PublicID, Name: item.Name, Date: date,
				DueOn: item.DueOn, Frequency: item.Frequency,
				Amount: item.Amount.String(), Memo: item.Memo,
				AccountPublicID:  item.AccountPublicID,
				CategoryPublicID: item.CategoryPublicID,
				CategoryName:     item.CategoryName,
			})
		}
	}
	return result
}

func scheduleRecurrence(frequency string) string {
	if validRecurrence(frequency) && frequency != "none" {
		return frequency
	}
	return "none"
}

func parseAmount(raw string) (money.Amount, error) {
	if strings.TrimSpace(raw) == "" {
		return 0, nil
	}
	amount, err := money.ParsePlain(raw)
	if err != nil || amount < 0 {
		return 0, ErrInvalid
	}
	return amount, nil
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
