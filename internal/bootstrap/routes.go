package bootstrap

import (
	"context"
	"time"

	"bajet/internal/platform/access"
	"bajet/internal/platform/csrf"
	"bajet/internal/platform/httperror"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/extractors"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	fibersession "github.com/gofiber/fiber/v3/middleware/session"
)

const (
	readinessTimeout = 2 * time.Second
	sessionCookie    = "bajet_session"
)

func (a *application) register(app *fiber.App) {
	app.Use(requestid.New())

	app.Get("/health", a.health)
	app.Get("/ready", a.ready)

	api := app.Group("/api/v1")
	api.Use(csrf.New(csrf.Config{
		SessionCookie: sessionCookie,
		Secure:        a.config.Security.CookieSecure,
		SameSite:      a.config.Security.CookieSameSite,
	}))
	api.Use(fibersession.New(fibersession.Config{
		Storage:        a.sessions,
		Extractor:      extractors.FromCookie(sessionCookie),
		IdleTimeout:    a.config.Security.SessionTimeout,
		CookieSecure:   a.config.Security.CookieSecure,
		CookieHTTPOnly: true,
		CookieSameSite: a.config.Security.CookieSameSite,
		CookiePath:     "/",
	}))
	api.Use(authentication(resolver{users: a.accounts, devices: a.devices}))

	api.Get("/setup", a.setup.Status)
	api.Post("/setup", a.setup.Initialize)

	api.Post("/auth/login", a.auth.Login)
	api.Post("/auth/logout", a.auth.Logout)
	api.Post("/auth/passkeys/register/begin", a.passkeys.BeginRegistration)
	api.Post("/auth/passkeys/register/finish", a.passkeys.FinishRegistration)
	api.Post("/auth/passkeys/login/begin", a.passkeys.BeginLogin)
	api.Post("/auth/passkeys/login/finish", a.passkeys.FinishLogin)

	api.Get("/me", a.me)
	api.Patch("/me", a.users.UpdateProfile)
	api.Post("/me/password", a.users.ChangeOwnPassword)
	api.Get("/me/passkeys", a.passkeys.List)
	api.Delete("/me/passkeys/:credentialID", a.passkeys.Delete)

	api.Get("/budgets", a.budget.List)
	api.Post("/budgets", a.budget.Create)
	api.Get("/budgets/:id", a.budgetScope, a.budget.Get)
	api.Patch("/budgets/:id", a.budgetScope, a.budget.Update)
	api.Get("/budgets/:id/members", a.budgetScope, a.budget.ListMembers)
	api.Post("/budgets/:id/members", a.budgetScope, a.budget.AddMember)
	api.Delete("/budgets/:id/members/:userID", a.budgetScope, a.budget.RemoveMember)

	admin := access.Require(access.Admin)
	api.Get("/users", admin, a.users.List)
	api.Get("/users/:publicID", admin, a.users.Get)
	api.Post("/users", admin, a.users.Create)
	api.Patch("/users/:publicID", admin, a.users.UpdateProfile)
	api.Post("/users/:publicID/password", admin, a.users.SetPassword)
	api.Post("/users/:publicID/active", admin, a.users.SetActive)

	app.Get("/*", a.spa)
}

// budgetScope resolves membership once per budget route and attaches the tenant
// to the principal. A non-member gets 404, never 403.
func (a *application) budgetScope(c fiber.Ctx) error {
	principal, ok := access.From(c)
	if !ok {
		return httperror.Write(c, fiber.StatusUnauthorized, "unauthorized", "Sesi tidak ditemukan.")
	}
	membership, err := a.scopes.Scope(c.Context(), c.Params("id"), principal.UserID)
	if err != nil {
		return httperror.Write(c, fiber.StatusNotFound, "not_found", "Anggaran tidak ditemukan.")
	}
	principal.BudgetID = membership.ID
	principal.BudgetPublicID = membership.PublicID
	principal.BudgetRole = access.BudgetRole(membership.Role)
	access.Set(c, principal)
	return c.Next()
}

func (a *application) health(c fiber.Ctx) error {
	return c.JSON(healthResponse{Status: "ok", Version: Version()})
}

func (a *application) ready(c fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), readinessTimeout)
	defer cancel()

	checks := readyChecks{Database: "ok", Sessions: "ok"}
	status := "ready"
	code := fiber.StatusOK

	if a.readiness.Database == nil || a.readiness.Database.PingContext(ctx) != nil {
		checks.Database = "error"
	}
	if a.readiness.Database == nil || a.readiness.Sessions == nil ||
		a.readiness.Sessions.Ping(ctx) != nil {
		checks.Sessions = "error"
	}
	if checks.Database != "ok" || checks.Sessions != "ok" {
		status = "unavailable"
		code = fiber.StatusServiceUnavailable
	}
	return c.Status(code).JSON(readyResponse{Status: status, Checks: checks})
}

func (a *application) me(c fiber.Ctx) error {
	principal, ok := access.From(c)
	if !ok {
		return httperror.Write(c, fiber.StatusUnauthorized, "unauthorized", "Sesi tidak ditemukan.")
	}
	identity, _ := readIdentity(c)
	response := meResponse{User: userResponse{
		PublicID:    principal.PublicID,
		Username:    principal.Username,
		DisplayName: principal.DisplayName,
		Locale:      principal.Locale,
		IsAdmin:     principal.IsAdmin,
	}}
	if identity.BudgetPublicID != "" {
		budgetPublicID := identity.BudgetPublicID
		response.DefaultBudgetPublic = &budgetPublicID
	}
	return c.JSON(response)
}

type healthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

type readyChecks struct {
	Database string `json:"database"`
	Sessions string `json:"sessions"`
}

type readyResponse struct {
	Status string      `json:"status"`
	Checks readyChecks `json:"checks"`
}

type userResponse struct {
	PublicID    string `json:"public_id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Locale      string `json:"locale"`
	IsAdmin     bool   `json:"is_admin"`
}

type meResponse struct {
	User                userResponse `json:"user"`
	DefaultBudgetPublic *string      `json:"default_budget_public_id"`
}

func handleError(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	if fiberErr, ok := err.(*fiber.Error); ok {
		code = fiberErr.Code
	}
	return c.Status(code).JSON(httperror.Envelope{Error: httperror.Problem{
		Code:    "internal",
		Message: "Terjadi kesalahan pada server.",
	}})
}
