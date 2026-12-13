package estatement

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	periodSeparator = regexp.MustCompile(`(?i)\s+s/d\s+|\s+-\s+|\s*–\s*`)
	numericDate     = regexp.MustCompile(`^(\d{1,2})/(\d{1,2})/(\d{2,4})$`)
	dayRange        = regexp.MustCompile(`^(\d{1,2})-(\d{1,2}/\d{1,2}/\d{2,4})$`)

	// The month names the twelve banks print, English and Indonesian, keyed by
	// the lower-case prefix either language uses.
	monthNames = map[string]time.Month{
		"jan": time.January, "januari": time.January, "january": time.January,
		"feb": time.February, "februari": time.February, "february": time.February,
		"mar": time.March, "maret": time.March, "march": time.March,
		"apr": time.April, "april": time.April,
		"mei": time.May, "mai": time.May, "may": time.May,
		"jun": time.June, "juni": time.June, "june": time.June,
		"jul": time.July, "juli": time.July, "july": time.July,
		"agu": time.August, "agustus": time.August, "aug": time.August,
		"august": time.August,
		"sep":    time.September, "september": time.September,
		"okt": time.October, "oktober": time.October, "oct": time.October,
		"october": time.October,
		"nov":     time.November, "november": time.November,
		"des": time.December, "desember": time.December, "dec": time.December,
		"december": time.December,
	}
)

type partialDate struct {
	day   int
	month time.Month
	year  int
}

func parsePeriodText(text string) (*time.Time, *time.Time) {
	if match := dayRange.FindStringSubmatch(text); match != nil {
		text = match[1] + " - " + match[2]
	}
	parts := periodSeparator.Split(text, -1)
	if len(parts) == 1 {
		return wholeMonth(parts[0])
	}
	if len(parts) != 2 {
		return nil, nil
	}
	start, ok := parsePartial(parts[0])
	if !ok {
		return nil, nil
	}
	end, ok := parsePartial(parts[1])
	if !ok {
		return nil, nil
	}
	start, end = mergePartial(start, end)
	startDate, endDate, ok := resolve(start, end)
	if !ok {
		return nil, nil
	}
	return datePtr(startDate), datePtr(endDate)
}

// wholeMonth turns a single "Month Year" or numeric token into the calendar
// month it names. A single day label ("01 May 2026") is a one-day period.
func wholeMonth(text string) (*time.Time, *time.Time) {
	value, ok := parsePartial(text)
	if !ok {
		return nil, nil
	}
	if value.day == 0 {
		start, end, ok := resolve(value, partialDate{month: value.month, year: value.year})
		if !ok {
			return nil, nil
		}
		return datePtr(start), datePtr(end)
	}
	start, end, ok := resolve(value, value)
	if !ok {
		return nil, nil
	}
	return datePtr(start), datePtr(end)
}

func parsePartial(text string) (partialDate, bool) {
	text = strings.TrimSpace(strings.Trim(text, ".,"))
	if match := numericDate.FindStringSubmatch(strings.ReplaceAll(text, "-", "/")); match != nil {
		return numericPartial(match)
	}
	named := strings.NewReplacer("-", " ", "/", " ").Replace(text)
	return namedPartial(named)
}

func numericPartial(match []string) (partialDate, bool) {
	day, err := strconv.Atoi(match[1])
	if err != nil {
		return partialDate{}, false
	}
	month, err := strconv.Atoi(match[2])
	if err != nil || month < 1 || month > 12 {
		return partialDate{}, false
	}
	year, err := strconv.Atoi(match[3])
	if err != nil {
		return partialDate{}, false
	}
	if year < 100 {
		year += 2000
	}
	return partialDate{day: day, month: time.Month(month), year: year}, true
}

func namedPartial(text string) (partialDate, bool) {
	fields := strings.Fields(text)
	if len(fields) == 0 || len(fields) > 3 {
		return partialDate{}, false
	}
	var value partialDate
	for _, field := range fields {
		lower := strings.ToLower(strings.Trim(field, ".,"))
		if month, ok := monthNames[lower]; ok {
			value.month = month
			continue
		}
		number, err := strconv.Atoi(lower)
		if err != nil {
			return partialDate{}, false
		}
		if len(lower) == 4 {
			value.year = number
			continue
		}
		value.day = number
	}
	if value.month == 0 && value.year == 0 && value.day == 0 {
		return partialDate{}, false
	}
	return value, true
}

func mergePartial(start, end partialDate) (partialDate, partialDate) {
	if start.month == 0 {
		start.month = end.month
	}
	if end.month == 0 {
		end.month = start.month
	}
	if start.year == 0 {
		start.year = end.year
	}
	if end.year == 0 {
		end.year = start.year
	}
	return start, end
}

func resolve(start, end partialDate) (time.Time, time.Time, bool) {
	if start.month == 0 || start.year == 0 || end.month == 0 || end.year == 0 {
		return time.Time{}, time.Time{}, false
	}
	first := time.Date(start.year, start.month, 1, 0, 0, 0, 0, time.UTC)
	last := time.Date(end.year, end.month+1, 0, 0, 0, 0, 0, time.UTC)
	if start.day > 0 {
		first = time.Date(start.year, start.month, start.day, 0, 0, 0, 0, time.UTC)
	}
	if end.day > 0 {
		last = time.Date(end.year, end.month, end.day, 0, 0, 0, 0, time.UTC)
	}
	if first.After(last) {
		return time.Time{}, time.Time{}, false
	}
	return first, last, true
}

func datePtr(value time.Time) *time.Time { return &value }
