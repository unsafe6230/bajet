// Package auth verifies a password and throttles repeated failures. Session
// storage stays in the composition root so this slice never owns cookies.
package auth

import "time"

const (
	// MaxFailures is how many wrong passwords one (username, client) pair may
	// present inside Window before the pair is locked.
	MaxFailures = 10
	// Window is both the counting interval and the lock duration.
	Window = 15 * time.Minute

	PlatformWeb = "web"
)
