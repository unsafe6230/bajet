// Package clock supplies the wall clock that feature code never reads directly.
package clock

import "time"

// System is the production wall clock, in UTC. This is the only place in the
// repository that reads it; slices take a clock instead.
func System() time.Time { return time.Now().UTC() } //bajet:allow-nondeterminism the one real clock
