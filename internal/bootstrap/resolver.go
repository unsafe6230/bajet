package bootstrap

import (
	"encoding/json"
	"strings"

	"bajet/internal/features/apitoken"
	"bajet/internal/platform/access"

	"github.com/gofiber/fiber/v3"
	fibersession "github.com/gofiber/fiber/v3/middleware/session"
)

const identityKey = "identity"

type resolver struct {
	devices *apitoken.Service
}

func (r resolver) Resolve(c fiber.Ctx) (access.Principal, bool) {
	if principal, ok := access.From(c); ok {
		return principal, true
	}
	if principal, ok := sessionPrincipal(c); ok {
		return principal, true
	}
	return bearerPrincipal(c, r.devices)
}

func sessionPrincipal(c fiber.Ctx) (access.Principal, bool) {
	middleware := fibersession.FromContext(c)
	if middleware == nil {
		return access.Principal{}, false
	}
	raw, ok := middleware.Session.Get(identityKey).([]byte)
	if !ok {
		return access.Principal{}, false
	}
	var principal access.Principal
	if err := json.Unmarshal(raw, &principal); err != nil {
		return access.Principal{}, false
	}
	return principal, principal.PublicID != ""
}

func bearerPrincipal(c fiber.Ctx, devices *apitoken.Service) (access.Principal, bool) {
	header := c.Get(fiber.HeaderAuthorization)
	scheme, secret, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") || devices == nil {
		return access.Principal{}, false
	}
	device, err := devices.Authenticate(c.Context(), strings.TrimSpace(secret))
	if err != nil {
		return access.Principal{}, false
	}
	return access.Principal{
		UserID:      device.UserID,
		PublicID:    device.PublicID,
		Username:    device.Username,
		DisplayName: device.DisplayName,
		IsAdmin:     device.IsAdmin,
	}, true
}

func authentication(resolveResolver access.Resolver) fiber.Handler {
	return func(c fiber.Ctx) error {
		if principal, ok := resolveResolver.Resolve(c); ok {
			access.Set(c, principal)
		}
		return c.Next()
	}
}
