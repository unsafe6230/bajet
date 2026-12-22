package bootstrap

import (
	"context"
	"time"

	"bajet/internal/features/budget"
	"bajet/internal/platform/access"
	"bajet/internal/platform/csrf"
	"bajet/internal/platform/httperror"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/extractors"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	fibersession "github.com/gofiber/fiber/v3/middleware/session"
)

const (
	readinessTimeout = 2 * time.Second
	sessionCookie    = "bajet_session"
)

// The desktop shell loads the SPA from Tauri's custom protocol, so its API
// calls are cross-origin bearer requests. Web stays same-origin; no credentials
// are allowed across origins.
var desktopOrigins = []string{
	"tauri://localhost",
	"http://tauri.localhost",
	"https://tauri.localhost",
}

func (a *application) register(app *fiber.App) {
	app.Use(requestid.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: desktopOrigins,
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Authorization", "Content-Type", "Accept", "X-Budget-Id"},
		MaxAge:       600,
	}))

	app.Get("/health", a.health)
	app.Get("/ready", a.ready)

	api := app.Group("/api/v1")
	api.Use(fibersession.New(fibersession.Config{
		Storage:        a.sessions,
		Extractor:      extractors.FromCookie(sessionCookie),
		IdleTimeout:    a.config.Security.SessionTimeout,
		CookieSecure:   a.config.Security.CookieSecure,
		CookieHTTPOnly: true,
		CookieSameSite: a.config.Security.CookieSameSite,
		CookiePath:     "/",
	}))
	// Provider callbacks are cross-site POSTs (Apple form_post) and are
	// authenticated by the state saved in this cookie session, not by CSRF.
	api.Get("/auth/oauth/:provider/callback", a.auth.OAuthCallback)
	api.Post("/auth/oauth/:provider/callback", a.auth.OAuthCallback)
	api.Use(csrf.New(csrf.Config{
		SessionCookie: sessionCookie,
		Secure:        a.config.Security.CookieSecure,
		SameSite:      a.config.Security.CookieSameSite,
	}))
	api.Use(authentication(resolver{users: a.accounts, devices: a.devices}))
	api.Use(access.ScopeGuard())

	api.Get("/setup", a.setup.Status)
	api.Post("/setup", a.setup.Initialize)

	api.Post("/auth/login", a.auth.Login)
	api.Post("/auth/register", a.auth.Register)
	api.Get("/auth/providers", a.siteSettings.Public)
	api.Get("/auth/oauth/:provider", a.auth.OAuthBegin)
	api.Post("/auth/logout", a.auth.Logout)
	api.Post("/auth/passkeys/register/begin", a.passkeys.BeginRegistration)
	api.Post("/auth/passkeys/register/finish", a.passkeys.FinishRegistration)
	api.Post("/auth/passkeys/login/begin", a.passkeys.BeginLogin)
	api.Post("/auth/passkeys/login/finish", a.passkeys.FinishLogin)

	api.Get("/me", a.me)
	api.Patch("/me", a.users.UpdateProfile)
	api.Post("/me/password", a.users.ChangeOwnPassword)
	if a.deviceTokens != nil {
		a.deviceTokens.Register(api)
	}
	api.Get("/me/passkeys", a.passkeys.List)
	api.Delete("/me/passkeys/:credentialID", a.passkeys.Delete)

	if a.audit != nil {
		api.Get("/audit", a.ownerScope, a.audit.List)
	}

	api.Get("/budgets", a.budget.List)
	api.Post("/budgets", a.budget.Create)
	api.Get("/budgets/:id", a.budgetScope, a.budget.Get)
	api.Get("/budgets/:id/undo", a.budgetScope, a.undo.Tree)
	api.Post("/budgets/:id/undo", a.budgetScope, a.undo.Undo)
	api.Post("/budgets/:id/undo/redo", a.budgetScope, a.undo.Redo)
	api.Post("/budgets/:id/undo/checkout", a.budgetScope, a.undo.Checkout)
	api.Patch("/budgets/:id", a.budgetScope, a.budget.Update)
	api.Get("/budgets/:id/months", a.budgetScope, a.budget.ListMonths)
	api.Get("/budgets/:id/months/:month", a.budgetScope, a.budget.Month)
	api.Put(
		"/budgets/:id/months/:month/assignments",
		a.budgetScope,
		a.trackUndo("budget.assign"),
		a.budget.Assign,
	)
	api.Post(
		"/budgets/:id/months/:month/move",
		a.budgetScope,
		a.trackUndo("budget.move"),
		a.budget.Move,
	)
	api.Post(
		"/budgets/:id/months/:month/snooze/:categoryID",
		a.budgetScope,
		a.trackUndo("budget.snooze"),
		a.budget.Snooze,
	)
	api.Delete(
		"/budgets/:id/months/:month/snooze/:categoryID",
		a.budgetScope,
		a.trackUndo("budget.unsnooze"),
		a.budget.Unsnooze,
	)
	api.Get("/budgets/:id/reminders", a.budgetScope, a.reminders.List)
	api.Get("/budgets/:id/calendar", a.budgetScope, a.reminders.Calendar)
	api.Post(
		"/budgets/:id/reminders",
		a.budgetScope,
		a.trackUndo("reminder.create"),
		a.reminders.Create,
	)
	api.Patch(
		"/budgets/:id/reminders/:reminderID",
		a.budgetScope,
		a.trackUndo("reminder.update"),
		a.reminders.Update,
	)
	api.Delete(
		"/budgets/:id/reminders/:reminderID",
		a.budgetScope,
		a.trackUndo("reminder.delete"),
		a.reminders.Delete,
	)
	api.Post(
		"/budgets/:id/reminders/:reminderID/complete",
		a.budgetScope,
		a.trackUndo("reminder.complete"),
		a.reminders.Complete,
	)
	api.Get("/budgets/:id/targets", a.budgetScope, a.budget.ListTargets)
	api.Put(
		"/budgets/:id/targets/:categoryID",
		a.budgetScope,
		a.trackUndo("target.set"),
		a.budget.PutTarget,
	)
	api.Delete(
		"/budgets/:id/targets/:categoryID",
		a.budgetScope,
		a.trackUndo("target.delete"),
		a.budget.DeleteTarget,
	)
	registerLedger(api, a)
	registerImports(api, a)
	registerOperations(api, a)

	api.Get("/budgets/:id/members", a.budgetScope, a.budget.ListMembers)
	api.Post("/budgets/:id/members", a.budgetScope, a.budget.AddMember)
	api.Delete("/budgets/:id/members/:userID", a.budgetScope, a.budget.RemoveMember)

	admin := access.Require(access.Admin)
	api.Get("/admin/site", access.RequireSession(), admin, a.siteSettings.AdminGet)
	api.Put("/admin/site", access.RequireSession(), admin, a.siteSettings.AdminUpdate)
	api.Get("/users", admin, a.users.List)
	api.Get("/users/:publicID", admin, a.users.Get)
	api.Post("/users", admin, a.users.Create)
	api.Patch("/users/:publicID", admin, a.users.UpdateProfile)
	api.Post("/users/:publicID/password", admin, a.users.SetPassword)
	api.Post("/users/:publicID/active", admin, a.users.SetActive)
	api.Post("/users/:publicID/admin", admin, a.users.SetAdmin)

	app.Get("/", a.index)
	app.Get("/*", a.asset)
}

// trackUndo snapshots budget data around one successful mutation. Imports are
// deliberately not routed through this middleware.
func (a *application) trackUndo(action string) fiber.Handler {
	return func(c fiber.Ctx) error {
		principal, ok := access.From(c)
		scope, scoped := access.InBudget(principal)
		if !ok || !scoped {
			return c.Next()
		}
		target := c.Method() + " " + c.Path()
		return a.undoSvc.Capture(
			c.Context(),
			scope.ID,
			principal.UserID,
			action,
			target,
			func() error {
				return c.Next()
			},
		)
	}
}

func registerLedger(api fiber.Router, a *application) {
	api.Get("/budgets/:id/accounts", a.budgetScope, a.ledger.List)
	api.Post("/budgets/:id/accounts", a.budgetScope, a.ledger.Create)
	api.Get("/budgets/:id/accounts/:accountID", a.budgetScope, a.ledger.Get)
	api.Patch(
		"/budgets/:id/accounts/:accountID",
		a.budgetScope,
		a.trackUndo("account.update"),
		a.ledger.Update,
	)
	api.Delete(
		"/budgets/:id/accounts/:accountID",
		a.budgetScope,
		a.trackUndo("account.delete"),
		a.ledger.Delete,
	)
	api.Post(
		"/budgets/:id/accounts/:accountID/reconciliations",
		a.budgetScope,
		a.trackUndo("account.reconcile"),
		a.ledger.Reconcile,
	)

	api.Get("/budgets/:id/categories", a.budgetScope, a.categories.List)
	api.Post(
		"/budgets/:id/categories",
		a.budgetScope,
		a.trackUndo("category.create"),
		a.categories.Create,
	)
	api.Put(
		"/budgets/:id/categories/order",
		a.budgetScope,
		a.trackUndo("category.reorder"),
		a.categories.ReorderCategories,
	)
	api.Patch(
		"/budgets/:id/categories/:categoryID",
		a.budgetScope,
		a.trackUndo("category.update"),
		a.categories.Update,
	)
	api.Delete(
		"/budgets/:id/categories/:categoryID",
		a.budgetScope,
		a.trackUndo("category.delete"),
		a.categories.Delete,
	)
	api.Get("/budgets/:id/category-groups", a.budgetScope, a.categories.ListGroups)
	api.Post(
		"/budgets/:id/category-groups",
		a.budgetScope,
		a.trackUndo("group.create"),
		a.categories.CreateGroup,
	)
	api.Put(
		"/budgets/:id/category-groups/order",
		a.budgetScope,
		a.trackUndo("group.reorder"),
		a.categories.ReorderGroups,
	)
	api.Patch(
		"/budgets/:id/category-groups/:groupID",
		a.budgetScope,
		a.trackUndo("group.update"),
		a.categories.UpdateGroup,
	)
	api.Delete(
		"/budgets/:id/category-groups/:groupID",
		a.budgetScope,
		a.trackUndo("group.delete"),
		a.categories.DeleteGroup,
	)

	api.Get("/budgets/:id/payees", a.budgetScope, a.payees.List)
	api.Post("/budgets/:id/payees", a.budgetScope, a.trackUndo("payee.create"), a.payees.Create)
	api.Patch(
		"/budgets/:id/payees/:payeeID",
		a.budgetScope,
		a.trackUndo("payee.update"),
		a.payees.Update,
	)
	api.Delete(
		"/budgets/:id/payees/:payeeID",
		a.budgetScope,
		a.trackUndo("payee.delete"),
		a.payees.Delete,
	)

	api.Get("/budgets/:id/transactions", a.budgetScope, a.transactions.List)
	api.Post(
		"/budgets/:id/transactions",
		a.budgetScope,
		a.trackUndo("transaction.create"),
		a.transactions.Create,
	)
	api.Post(
		"/budgets/:id/transactions/transfers",
		a.budgetScope,
		a.trackUndo("transaction.transfer"),
		a.transactions.Transfer,
	)
	api.Get("/budgets/:id/transactions/:transactionID", a.budgetScope, a.transactions.Get)
	api.Patch(
		"/budgets/:id/transactions/:transactionID",
		a.budgetScope,
		a.trackUndo("transaction.update"),
		a.transactions.Update,
	)
	api.Delete(
		"/budgets/:id/transactions/:transactionID",
		a.budgetScope,
		a.trackUndo("transaction.delete"),
		a.transactions.Delete,
	)

	api.Get("/budgets/:id/schedules", a.budgetScope, a.schedules.List)
	api.Post(
		"/budgets/:id/schedules",
		a.budgetScope,
		a.trackUndo("schedule.create"),
		a.schedules.Create,
	)
	api.Get("/budgets/:id/schedules/due", a.budgetScope, a.schedules.Due)
	api.Patch(
		"/budgets/:id/schedules/:scheduleID",
		a.budgetScope,
		a.trackUndo("schedule.update"),
		a.schedules.Update,
	)
	api.Delete(
		"/budgets/:id/schedules/:scheduleID",
		a.budgetScope,
		a.trackUndo("schedule.delete"),
		a.schedules.Delete,
	)
	api.Post(
		"/budgets/:id/schedules/:scheduleID/post",
		a.budgetScope,
		a.trackUndo("schedule.post"),
		a.schedules.Post,
	)
}

func registerImports(api fiber.Router, a *application) {
	api.Post("/imports", a.defaultScope, a.imports.Upload)
	api.Get("/imports", a.defaultScope, a.imports.List)
	api.Get("/imports/:id", a.defaultScope, a.imports.Get)
	api.Delete("/imports/:id", a.defaultScope, a.imports.Delete)
	api.Get("/imports/:id/rows", a.defaultScope, a.imports.Rows)
	api.Patch("/imports/:id/rows", a.defaultScope, a.imports.UpdateRows)
	api.Post("/imports/:id/commit", a.defaultScope, a.imports.Commit)
	api.Post("/imports/:id/retry", a.defaultScope, a.imports.Retry)
	api.Get("/attachments", a.defaultScope, a.imports.Attachments)
	api.Delete("/attachments", a.defaultScope, a.imports.DeleteAttachments)
	api.Get("/attachments/:id/file", a.defaultScope, a.imports.File)
	api.Delete("/attachments/:id", a.defaultScope, a.imports.DeleteAttachment)
}

func registerOperations(api fiber.Router, a *application) {
	session := access.RequireSession()
	api.Get("/backup", session, a.ownerScope, a.backup.Status)
	api.Post("/backup", session, a.ownerScope, a.backup.Create)
	api.Post("/backup/prune", session, a.ownerScope, a.backup.Prune)
	api.Get("/backup/:filename", session, a.ownerScope, a.backup.Download)
	api.Delete("/backup/:filename", session, a.ownerScope, a.backup.Delete)
	api.Get("/export", a.defaultScope, a.exports.Export)
}

// defaultScope resolves the default budget for routes that are not nested under
// /budgets/:id. A caller without a budget gets the same 404 as a non-member.
func (a *application) defaultScope(c fiber.Ctx) error {
	principal, ok := access.From(c)
	if !ok {
		return httperror.Write(c, fiber.StatusUnauthorized, "unauthorized", "Sesi tidak ditemukan.")
	}
	identity, _ := readIdentity(c)
	var membership budget.Membership
	var err error
	switch {
	case c.Get("X-Budget-Id") != "":
		membership, err = a.scopes.Scope(c.Context(), c.Get("X-Budget-Id"), principal.UserID)
	case identity.BudgetPublicID != "":
		membership, err = a.scopes.Scope(c.Context(), identity.BudgetPublicID, principal.UserID)
	default:
		membership, err = a.scopes.DefaultScope(c.Context(), principal.UserID)
	}
	if err != nil {
		return httperror.Write(c, fiber.StatusNotFound, "not_found", "Anggaran tidak ditemukan.")
	}
	principal.BudgetID = membership.ID
	principal.BudgetPublicID = membership.PublicID
	principal.BudgetRole = access.BudgetRole(membership.Role)
	access.Set(c, principal)
	return c.Next()
}

// ownerScope resolves the caller's default budget and requires ownership. The
// audit list is the only route that needs it.
func (a *application) ownerScope(c fiber.Ctx) error {
	principal, ok := access.From(c)
	if !ok {
		return httperror.Write(c, fiber.StatusUnauthorized, "unauthorized", "Sesi tidak ditemukan.")
	}
	membership, err := a.scopes.DefaultScope(c.Context(), principal.UserID)
	if err != nil {
		return httperror.Write(c, fiber.StatusNotFound, "not_found", "Anggaran tidak ditemukan.")
	}
	if membership.Role != string(access.BudgetOwner) {
		return httperror.Write(
			c,
			fiber.StatusForbidden,
			"forbidden",
			"Hanya pemilik anggaran yang dapat melihat aktivitas.",
		)
	}
	principal.BudgetID = membership.ID
	principal.BudgetPublicID = membership.PublicID
	principal.BudgetRole = access.BudgetRole(membership.Role)
	access.Set(c, principal)
	return c.Next()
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
