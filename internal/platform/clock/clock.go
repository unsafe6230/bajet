// Package clock supplies the wall clock that feature code never reads directly.
package clock

import "time"

// System is the production wall clock, in UTC. This is the only place in the
// repository that reads it; slices take a clock instead.
func System() time.Time { return time.Now().UTC() } //bajet:allow-nondeterminism the one real clock

// Clock is the seam a slice takes when it needs "now". A parser that has to
// resolve an omitted year reads it here rather than from the machine.
type Clock interface {
	Now() time.Time
}

// Fixed returns the same instant every time. Tests use it so a statement with a
// missing period cannot depend on the day the suite runs.
type Fixed struct {
	T time.Time
}

func (f Fixed) Now() time.Time { return f.T }

type wall struct{}

func (wall) Now() time.Time { return System() }

// Wall is the production Clock.
func Wall() Clock { return wall{} }
