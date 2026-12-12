// Package schedules owns recurring transactions. Posting is explicit: no
// background worker creates money rows.
package schedules

import (
	"regexp"
	"time"
)

const nameLengthMax = 120

var datePattern = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])$`)

var frequencies = map[string]struct{}{
	"weekly":  {},
	"monthly": {},
	"yearly":  {},
}

func validFrequency(value string) bool {
	_, ok := frequencies[value]
	return ok
}

func advance(on string, frequency string) string {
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
