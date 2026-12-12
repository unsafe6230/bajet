package bootstrap

import (
	"encoding/json"
	"errors"

	"bajet/internal/features/auth"
	"bajet/internal/features/budget"
	"bajet/internal/features/setup"
	"bajet/internal/features/users"

	"github.com/gofiber/fiber/v3"
	fibersession "github.com/gofiber/fiber/v3/middleware/session"
)

var errNoSession = errors.New("session middleware is not installed")

const ceremonyKey = "auth.passkey.ceremony"

// sessionSigner writes the cookie session for password, passkey, and setup
// logins. It lives in bootstrap because it is the only place that knows both the
// session middleware and the identity a slice produced.
type sessionSigner struct {
	users   *users.Service
	budgets *budget.Service
}

func (s sessionSigner) Start(c fiber.Ctx, session auth.Session) error {
	return s.write(c, session.UserID, session.PublicID)
}

func (s sessionSigner) StartSetup(c fiber.Ctx, initialized setup.Initialized) error {
	return s.write(c, initialized.UserID, initialized.UserPublicID)
}

func (s sessionSigner) StartPasskey(c fiber.Ctx, publicID string) error {
	user, err := s.users.Get(c.Context(), publicID)
	if err != nil {
		return err
	}
	return s.write(c, user.ID, user.PublicID)
}

func (s sessionSigner) End(c fiber.Ctx) error {
	store := fibersession.FromContext(c)
	if store == nil {
		return errNoSession
	}
	return store.Destroy()
}

// write rotates the session id before storing the identity, so a pre-login id
// cannot be reused after the login.
func (s sessionSigner) write(c fiber.Ctx, userID int64, publicID string) error {
	store := fibersession.FromContext(c)
	if store == nil {
		return errNoSession
	}
	if err := store.Regenerate(); err != nil {
		return err
	}
	identity := sessionIdentity{UserPublicID: publicID}
	if budgets, err := s.budgets.List(c.Context(), userID); err == nil && len(budgets) > 0 {
		identity.BudgetPublicID = budgets[0].PublicID
	}
	payload, err := json.Marshal(identity)
	if err != nil {
		return err
	}
	store.Set(identityKey, payload)
	return nil
}

// ceremonyStore keeps the WebAuthn challenge in the same cookie session, so a
// begin and its finish must come from one browser.
type ceremonyStore struct{}

func (ceremonyStore) Save(c fiber.Ctx, _ string, _ string, payload []byte) error {
	store := fibersession.FromContext(c)
	if store == nil {
		return errNoSession
	}
	store.Set(ceremonyKey, payload)
	return nil
}

func (ceremonyStore) Take(c fiber.Ctx, _ string, _ string) ([]byte, error) {
	store := fibersession.FromContext(c)
	if store == nil {
		return nil, errNoSession
	}
	raw, _ := store.Get(ceremonyKey).([]byte)
	store.Delete(ceremonyKey)
	return raw, nil
}
