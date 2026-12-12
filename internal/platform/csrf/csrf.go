// Package csrf implements the double-submit cookie check for requests that are
// authenticated by cookie. Bearer requests are exempt: a native client cannot be
// tricked into sending someone else's session.
package csrf

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v3"
)

const (
	CookieName = "bajet_csrf"
	HeaderName = "X-CSRF-Token"

	tokenBytes = 32
	cookieAge  = 24 * 60 * 60
)

type Config struct {
	SessionCookie string
	Secure        bool
	SameSite      string
}

// New issues the token cookie on every request and rejects an unsafe request
// that presents cookies without a matching header.
func New(cfg Config) fiber.Handler {
	return func(c fiber.Ctx) error {
		token := c.Cookies(CookieName)
		if token == "" {
			generated, err := newToken()
			if err != nil {
				return fiber.NewError(fiber.StatusInternalServerError, "csrf token")
			}
			token = generated
			setCookie(c, cfg, token)
		}
		if exempt(c, cfg) {
			return c.Next()
		}
		if !matches(token, c.Get(HeaderName)) {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": fiber.Map{
					"code":    "csrf_invalid",
					"message": "Permintaan ditolak: token keamanan tidak cocok.",
				},
			})
		}
		return c.Next()
	}
}

func setCookie(c fiber.Ctx, cfg Config, token string) {
	c.Cookie(&fiber.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   cookieAge,
		SameSite: cfg.SameSite,
		Secure:   cfg.Secure,
	})
}

// exempt covers safe methods and callers who never present a cookie.
func exempt(c fiber.Ctx, cfg Config) bool {
	switch c.Method() {
	case fiber.MethodGet, fiber.MethodHead, fiber.MethodOptions:
		return true
	}
	if bearer(c) {
		return true
	}
	return c.Cookies(cfg.SessionCookie) == "" && c.Cookies(CookieName) == ""
}

func bearer(c fiber.Ctx) bool {
	scheme, _, found := strings.Cut(c.Get(fiber.HeaderAuthorization), " ")
	return found && strings.EqualFold(strings.TrimSpace(scheme), "Bearer")
}

func matches(cookie, header string) bool {
	if cookie == "" || header == "" || len(cookie) != len(header) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(cookie), []byte(header)) == 1
}

func newToken() (string, error) {
	raw := make([]byte, tokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generate csrf token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}
