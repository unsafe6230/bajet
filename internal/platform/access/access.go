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

// Principal is the identity attached to a request by the resolver. The budget
// fields are filled only once a budget route has proved the caller's membership.
type Principal struct {
	UserID      int64
	PublicID    string
	Username    string
	DisplayName string
	IsAdmin     bool
	Locale      string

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
