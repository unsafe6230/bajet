// Package access is the authorization boundary: a request either carries an
// authenticated principal, an administrator, or a role inside one budget.
package access

import (
	"github.com/gofiber/fiber/v3"
)

type Requirement string

const (
	Authenticated Requirement = "authenticated"
	Admin         Requirement = "admin"
)

type BudgetRole string

const (
	BudgetOwner  BudgetRole = "owner"
	BudgetMember BudgetRole = "member"
)

// Scope names the permissions a bearer token carries. A cookie session carries
// every scope; a device token carries only what its pairing granted.
type Scope string

const (
	ScopeRead   Scope = "budget:read"
	ScopeWrite  Scope = "budget:write"
	ScopeImport Scope = "import:write"
)

// AllScopes is what a browser session can do.
var AllScopes = []string{
	string(ScopeRead), string(ScopeWrite), string(ScopeImport),
}

type AuthMethod string

const (
	MethodSession AuthMethod = "session"
	MethodToken   AuthMethod = "token"
)

// Principal is the identity attached to a request by the resolver. The budget
// fields are filled only once a budget route has proved the caller's membership.
type Principal struct {
	UserID      int64
	PublicID    string
	Username    string
	DisplayName string
	IsAdmin     bool
	Locale      string
	Method      AuthMethod
	Scopes      []string

	BudgetID       int64
	BudgetPublicID string
	BudgetRole     BudgetRole
}

// Budget is the tenant scope of the current request, if any.
type Budget struct {
	ID       int64
	PublicID string
	Role     BudgetRole
}

type Resolver interface {
	Resolve(c fiber.Ctx) (Principal, bool)
}

// HasScope reports whether a principal carries a permission. A session has
// every scope; a token has only the scopes stored with it.
func HasScope(principal Principal, scope Scope) bool {
	if principal.Method == MethodSession {
		return true
	}
	for _, held := range principal.Scopes {
		if held == string(scope) {
			return true
		}
	}
	return false
}

func Allows(principal Principal, requirement Requirement) bool {
	switch requirement {
	case Authenticated:
		return principal.PublicID != ""
	case Admin:
		return principal.IsAdmin && principal.PublicID != ""
	}
	return false
}

// InBudget reports the tenant the caller was verified against. It fails closed:
// no resolved membership means no budget access.
func InBudget(principal Principal) (Budget, bool) {
	if principal.BudgetID <= 0 || principal.BudgetRole == "" {
		return Budget{}, false
	}
	return Budget{
		ID:       principal.BudgetID,
		PublicID: principal.BudgetPublicID,
		Role:     principal.BudgetRole,
	}, true
}

const principalKey = "bajet.principal"

func Set(c fiber.Ctx, principal Principal) {
	c.Locals(principalKey, principal)
}

func From(c fiber.Ctx) (Principal, bool) {
	principal, ok := c.Locals(principalKey).(Principal)
	return principal, ok && principal.PublicID != ""
}

// Require is the middleware form of Allows. It answers 401 for a missing
// session and 403 for an authenticated caller without the requirement.
func Require(requirement Requirement) fiber.Handler {
	return func(c fiber.Ctx) error {
		principal, ok := From(c)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": fiber.Map{"code": "unauthorized", "message": "Sesi tidak ditemukan."},
			})
		}
		if !Allows(principal, requirement) {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": fiber.Map{"code": "forbidden", "message": "Akses ditolak."},
			})
		}
		return c.Next()
	}
}

// RequireSession refuses a bearer token on browser-only routes. It answers 403,
// not 401: the caller is authenticated, just not allowed here.
func RequireSession() fiber.Handler {
	return func(c fiber.Ctx) error {
		principal, ok := From(c)
		if !ok {
			return c.Next()
		}
		if principal.Method == MethodToken {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": fiber.Map{
					"code": "session_required", "message": "Aksi ini hanya tersedia dari sesi web.",
				},
			})
		}
		return c.Next()
	}
}

// ScopeGuard maps a request to the scope a device token must carry. Browser
// routes outside /api/v1 are not covered; a token must never reach them.
func ScopeGuard() fiber.Handler {
	return func(c fiber.Ctx) error {
		principal, ok := From(c)
		if !ok || principal.Method != MethodToken {
			return c.Next()
		}
		path := c.Path()
		if authPath(path) {
			return c.Next()
		}
		if sessionOnly(c.Method(), path) {
			return insufficient(c, "session_required", "Aksi ini hanya tersedia dari sesi web.")
		}
		required := requiredScope(c.Method(), path)
		if !HasScope(principal, required) {
			return insufficient(
				c,
				"insufficient_scope",
				"Token tidak memiliki izin untuk aksi ini.",
			)
		}
		return c.Next()
	}
}

func insufficient(c fiber.Ctx, code, message string) error {
	return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
		"error": fiber.Map{"code": code, "message": message},
	})
}

func authPath(path string) bool {
	return hasSegment(path, "/api/v1/auth")
}

func sessionOnly(method, path string) bool {
	if method == fiber.MethodDelete && hasSegment(path, "/api/v1/devices") &&
		path != "/api/v1/devices" {
		return false
	}
	for _, prefix := range []string{
		"/api/v1/users", "/api/v1/audit", "/api/v1/devices", "/api/v1/device-pairings",
	} {
		if path == prefix || len(path) > len(prefix) && path[:len(prefix)+1] == prefix+"/" {
			return true
		}
	}
	return false
}

func requiredScope(method, path string) Scope {
	switch method {
	case fiber.MethodGet, fiber.MethodHead, fiber.MethodOptions:
		return ScopeRead
	}
	if hasSegment(path, "/api/v1/imports") || hasSegment(path, "/api/v1/attachments") {
		return ScopeImport
	}
	return ScopeWrite
}

func hasSegment(path, prefix string) bool {
	return path == prefix || len(path) > len(prefix) && path[:len(prefix)+1] == prefix+"/"
}
