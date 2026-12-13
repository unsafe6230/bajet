// Package apitoken issues per-device bearer tokens for desktop and mobile
// clients, and pairs a device from an authenticated browser session. A token or
// pairing code is shown once and stored as a SHA-256 hash.
package apitoken

const (
	PlatformWeb     = "web"
	PlatformDesktop = "desktop"
	PlatformMobile  = "mobile"
	PlatformCLI     = "cli"

	ScopeRead   = "budget:read"
	ScopeWrite  = "budget:write"
	ScopeImport = "import:write"

	tokenPrefix = "bjt_"
	tokenBytes  = 32

	pairingCodeDigits = 6
	pairingTTL        = 5 * 60 // seconds
	pairingMaxTries   = 5
	pairingWindow     = 10 * 60 // seconds
)

var platforms = map[string]struct{}{
	PlatformWeb:     {},
	PlatformDesktop: {},
	PlatformMobile:  {},
	PlatformCLI:     {},
}

var allScopes = []string{ScopeRead, ScopeWrite, ScopeImport}

func defaultScopes(platform string) []string {
	switch platform {
	case PlatformDesktop, PlatformMobile:
		return append([]string(nil), allScopes...)
	default:
		return []string{ScopeRead}
	}
}
