// Package apitoken issues per-device bearer tokens for desktop and mobile
// clients. A token is shown once on creation and stored as a SHA-256 hash.
package apitoken

const (
	PlatformWeb     = "web"
	PlatformDesktop = "desktop"
	PlatformAndroid = "android"
	PlatformIOS     = "ios"
	PlatformCLI     = "cli"

	tokenPrefix = "bjt_"
	tokenBytes  = 32
)

var platforms = map[string]struct{}{
	PlatformWeb:     {},
	PlatformDesktop: {},
	PlatformAndroid: {},
	PlatformIOS:     {},
	PlatformCLI:     {},
}
