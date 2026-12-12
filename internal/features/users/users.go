// Package users owns accounts and their profile data. Accounts are created by
// the setup wizard or an administrator; there is no public sign-up.
package users

const (
	usernameLengthMin = 3
	usernameLengthMax = 32
	displayNameMax    = 80
	localeDefault     = "id"
)

var supportedLocales = map[string]struct{}{
	"id": {},
	"en": {},
}
