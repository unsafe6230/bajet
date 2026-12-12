// Package passkeys owns WebAuthn registration, discoverable sign-in, and the
// credential list of one account.
package passkeys

const (
	nameLengthMax = 80
	ceremonyTTL   = 10 * 60
)

// User is the account a credential belongs to.
type User struct {
	PublicID    string
	Username    string
	DisplayName string
}
