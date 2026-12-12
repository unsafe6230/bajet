// Package assert fails fast at construction boundaries.
package assert

import "fmt"

// OK returns value or panics with the parse error.
func OK[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

// Assert panics when condition is false.
func Assert(condition bool, message string) {
	if !condition {
		panic(message)
	}
}

// NoError panics when err is not nil.
func NoError(err error) {
	if err != nil {
		panic(fmt.Errorf("invalid configuration: %w", err))
	}
}
