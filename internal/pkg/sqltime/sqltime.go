// Package sqltime converts between RFC3339 text columns and time.Time.
package sqltime

import (
	"database/sql"
	"time"
)

const Layout = time.RFC3339

// Format renders t for a TEXT column. Zero values stay empty rather than
// becoming year one.
func Format(value time.Time) string {
	return value.UTC().Format(Layout)
}

// Parse reads a TEXT column, returning the zero time for malformed input.
func Parse(raw string) time.Time {
	parsed, err := time.Parse(Layout, raw)
	if err != nil {
		return time.Time{}
	}
	return parsed
}

// ParseOptional reads a nullable TEXT column.
func ParseOptional(raw sql.NullString) *time.Time {
	if !raw.Valid || raw.String == "" {
		return nil
	}
	parsed := Parse(raw.String)
	return &parsed
}

// Optional renders a nullable timestamp parameter.
func Optional(value *time.Time) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: Format(*value), Valid: true}
}
