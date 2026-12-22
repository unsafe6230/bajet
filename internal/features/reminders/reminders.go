package reminders

import (
	"regexp"
	"strings"
	"time"
)

const (
	titleLengthMax = 120
	notesLengthMax = 2000
	maxCalendarDay = 400
	maxSteps       = 50000
)

var datePattern = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])$`)

var recurrences = map[string]struct{}{
	"none":    {},
	"daily":   {},
	"weekly":  {},
	"monthly": {},
	"yearly":  {},
}

func validRecurrence(value string) bool {
	_, ok := recurrences[value]
	return ok
}

func parseDate(value string) (time.Time, bool) {
	if !datePattern.MatchString(value) {
		return time.Time{}, false
	}
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil || parsed.Format("2006-01-02") != value {
		return time.Time{}, false
	}
	return parsed, true
}

func formatDate(value time.Time) string {
	return value.Format("2006-01-02")
}

func advanceDate(current time.Time, recurrence string, every int) time.Time {
	if every < 1 {
		every = 1
	}
	switch recurrence {
	case "daily":
		return current.AddDate(0, 0, every)
	case "weekly":
		return current.AddDate(0, 0, 7*every)
	case "monthly":
		return addMonthsClamped(current, every)
	case "yearly":
		return addMonthsClamped(current, 12*every)
	default:
		return current
	}
}

func addMonthsClamped(current time.Time, months int) time.Time {
	year, month, day := current.Date()
	total := int(month) - 1 + months
	year += total / 12
	total %= 12
	if total < 0 {
		total += 12
		year--
	}
	targetMonth := time.Month(total + 1)
	lastDay := time.Date(year, targetMonth+1, 0, 0, 0, 0, 0, time.UTC).Day()
	if day > lastDay {
		day = lastDay
	}
	return time.Date(year, targetMonth, day, 0, 0, 0, 0, time.UTC)
}

func occurrencesBetween(dueOn, recurrence string, repeatEvery int, from, to time.Time) []string {
	start, ok := parseDate(dueOn)
	if !ok || start.After(to) {
		return nil
	}
	if recurrence == "none" {
		if start.Before(from) {
			return nil
		}
		return []string{dueOn}
	}
	result := make([]string, 0)
	current := start
	for step := 0; step < maxSteps && !current.After(to); step++ {
		if !current.Before(from) {
			result = append(result, formatDate(current))
		}
		next := advanceDate(current, recurrence, repeatEvery)
		if !next.After(current) {
			break
		}
		current = next
	}
	return result
}

func scheduleNextDue(dueOn, frequency string, lastPostedOn *string) string {
	current := dueOn
	for lastPostedOn != nil && *lastPostedOn != "" && current <= *lastPostedOn {
		next := advanceSchedule(current, frequency)
		if next <= current {
			break
		}
		current = next
	}
	return current
}

func advanceSchedule(on, frequency string) string {
	parsed, err := time.Parse("2006-01-02", on)
	if err != nil {
		return on
	}
	switch frequency {
	case "weekly":
		parsed = parsed.AddDate(0, 0, 7)
	case "yearly":
		parsed = parsed.AddDate(1, 0, 0)
	default:
		parsed = parsed.AddDate(0, 1, 0)
	}
	return parsed.Format("2006-01-02")
}

func validateTitle(value string) (string, error) {
	title := strings.TrimSpace(value)
	if title == "" || len(title) > titleLengthMax {
		return "", ErrInvalid
	}
	return title, nil
}

func validateNotes(value string) (string, error) {
	if len(value) > notesLengthMax {
		return "", ErrInvalid
	}
	return value, nil
}

func normalizeRecurrence(value string) (string, error) {
	if value == "" {
		return "none", nil
	}
	if !validRecurrence(value) {
		return "", ErrInvalid
	}
	return value, nil
}

func normalizeRepeatEvery(value *int) (int, error) {
	if value == nil {
		return 1, nil
	}
	if *value < 1 || *value > 120 {
		return 0, ErrInvalid
	}
	return *value, nil
}

func normalizeLeadDays(value *int) (int, error) {
	if value == nil {
		return 7, nil
	}
	if *value < 0 || *value > 365 {
		return 0, ErrInvalid
	}
	return *value, nil
}
