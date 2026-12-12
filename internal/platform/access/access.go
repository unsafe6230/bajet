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

// Principal is the identity attached to a request by the resolver.
type Principal struct {
	UserID      int64
	PublicID    string
	Username    string
	DisplayName string
	IsAdmin     bool
	Roles       map[int64]BudgetRole
}

type Resolver interface {
	Resolve(c fiber.Ctx) (Principal, bool)
}

func Allows(principal Principal, requirement Requirement) bool {
	switch requirement {
	case Authenticated:
		return principal.PublicID != ""
	case Admin:
		return principal.IsAdmin
	}
	return false
}

func RoleIn(principal Principal, budgetID int64) (BudgetRole, bool) {
	role, ok := principal.Roles[budgetID]
	return role, ok
}

const principalKey = "bajet.principal"

func Set(c fiber.Ctx, principal Principal) {
	c.Locals(principalKey, principal)
}

func From(c fiber.Ctx) (Principal, bool) {
	principal, ok := c.Locals(principalKey).(Principal)
	return principal, ok && principal.PublicID != ""
}
