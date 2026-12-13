package bootstrap

import (
	"encoding/json"
	"strings"

	"bajet/internal/features/apitoken"
	"bajet/internal/features/audit"
	"bajet/internal/features/users"
	"bajet/internal/platform/access"

	"github.com/gofiber/fiber/v3"
	fibersession "github.com/gofiber/fiber/v3/middleware/session"
)

const identityKey = "identity"

// sessionIdentity is all the cookie carries: who signed in and which budget the
// UI should open. Roles are read from the database per request so a revoked
// membership takes effect immediately.
type sessionIdentity struct {
	UserPublicID   string `json:"user_public_id"`
	BudgetPublicID string `json:"budget_public_id,omitempty"`
}

type resolver struct {
	users   *users.Service
	devices *apitoken.Service
}

func (r resolver) Resolve(c fiber.Ctx) (access.Principal, bool) {
	if principal, ok := access.From(c); ok {
		return principal, true
	}
	if principal, ok := r.sessionPrincipal(c); ok {
		return principal, true
	}
	return r.bearerPrincipal(c)
}

func (r resolver) sessionPrincipal(c fiber.Ctx) (access.Principal, bool) {
	identity, ok := readIdentity(c)
	if !ok || r.users == nil {
		return access.Principal{}, false
	}
	user, err := r.users.Get(c.Context(), identity.UserPublicID)
	if err != nil || !user.IsActive {
		return access.Principal{}, false
	}
	return access.Principal{
		UserID:      user.ID,
		PublicID:    user.PublicID,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		IsAdmin:     user.IsAdmin,
		Locale:      user.Locale,
		Method:      access.MethodSession,
		Scopes:      access.AllScopes,
	}, true
}

func (r resolver) bearerPrincipal(c fiber.Ctx) (access.Principal, bool) {
	header := c.Get(fiber.HeaderAuthorization)
	scheme, secret, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") || r.devices == nil {
		return access.Principal{}, false
	}
	device, err := r.devices.Authenticate(c.Context(), strings.TrimSpace(secret), c.IP())
	if err != nil {
		return access.Principal{}, false
	}
	return access.Principal{
		UserID:      device.UserID,
		PublicID:    device.PublicID,
		Username:    device.Username,
		DisplayName: device.DisplayName,
		IsAdmin:     device.IsAdmin,
		Method:      access.MethodToken,
		Scopes:      device.Scopes,
	}, true
}

func readIdentity(c fiber.Ctx) (sessionIdentity, bool) {
	store := fibersession.FromContext(c)
	if store == nil {
		return sessionIdentity{}, false
	}
	raw, ok := store.Get(identityKey).([]byte)
	if !ok || len(raw) == 0 {
		return sessionIdentity{}, false
	}
	var identity sessionIdentity
	if err := json.Unmarshal(raw, &identity); err != nil {
		return sessionIdentity{}, false
	}
	return identity, identity.UserPublicID != ""
}

func authentication(userResolver access.Resolver) fiber.Handler {
	return func(c fiber.Ctx) error {
		if principal, ok := userResolver.Resolve(c); ok {
			access.Set(c, principal)
			c.SetContext(audit.WithRequest(c.Context(), c.IP(), c.Get(fiber.HeaderUserAgent)))
		}
		return c.Next()
	}
}
