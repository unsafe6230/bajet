package bootstrap

import (
	"context"
	"time"

	"bajet/internal/platform/access"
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
	api.Use(fibersession.New(fibersession.Config{
		Storage:        a.sessions,
		Extractor:      extractors.FromCookie(sessionCookie),
		IdleTimeout:    a.config.Security.SessionTimeout,
		CookieSecure:   a.config.Security.CookieSecure,
		CookieHTTPOnly: true,
		CookieSameSite: a.config.Security.CookieSameSite,
		CookiePath:     "/",
	}))
	api.Use(authentication(resolver{devices: a.devices}))

	api.Get("/me", a.me)
	api.Post("/auth/login", a.login)
	api.Post("/auth/logout", a.logout)

	app.Get("/*", a.spa)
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
	return c.JSON(meResponse{User: userResponse{
		PublicID:    principal.PublicID,
		Username:    principal.Username,
		DisplayName: principal.DisplayName,
	}})
}

// Login belongs to P1. The route exists so clients and the contract are fixed
// before the credential store lands.
func (a *application) login(c fiber.Ctx) error {
	return httperror.Write(
		c,
		fiber.StatusNotImplemented,
		"not_implemented",
		"Login belum tersedia.",
	)
}

func (a *application) logout(c fiber.Ctx) error {
	if middleware := fibersession.FromContext(c); middleware != nil {
		if err := middleware.Session.Destroy(); err != nil {
			return httperror.Write(
				c,
				fiber.StatusInternalServerError,
				"internal",
				"Gagal mengakhiri sesi.",
			)
		}
	}
	return c.SendStatus(fiber.StatusNoContent)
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
}

type meResponse struct {
	User userResponse `json:"user"`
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
