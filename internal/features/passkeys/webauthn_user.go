package passkeys

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/go-webauthn/webauthn/webauthn"
)

type webAuthnUser struct {
	user        User
	credentials []webauthn.Credential
}

var _ webauthn.User = (*webAuthnUser)(nil)

func newWebAuthnUser(user User, credentials []webauthn.Credential) *webAuthnUser {
	return &webAuthnUser{user: user, credentials: credentials}
}

// WebAuthnID is the public id itself, so a discoverable assertion can be mapped
// back to an account without storing a second handle.
func (u *webAuthnUser) WebAuthnID() []byte { return []byte(u.user.PublicID) }

func (u *webAuthnUser) WebAuthnName() string { return u.user.Username }

func (u *webAuthnUser) WebAuthnDisplayName() string { return u.user.DisplayName }

func (u *webAuthnUser) WebAuthnCredentials() []webauthn.Credential {
	return append([]webauthn.Credential(nil), u.credentials...)
}

func encodeID(id []byte) string { return base64.RawURLEncoding.EncodeToString(id) }

func decodeID(raw string) ([]byte, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return nil, fmt.Errorf("decode credential id: %w", err)
	}
	return decoded, nil
}

// resolveUser is the discoverable-login callback WebAuthn calls with the raw
// credential id; the service owns the lookup.
func resolveUser(
	ctx context.Context,
	service *Service,
) func(rawID, userHandle []byte) (webauthn.User, error) {
	return func(rawID, _ []byte) (webauthn.User, error) {
		user, err := service.FindLoginUser(ctx, rawID)
		if err != nil {
			return nil, err
		}
		records, err := service.Records(ctx, user.PublicID)
		if err != nil {
			return nil, err
		}
		return newWebAuthnUser(user, records), nil
	}
}
