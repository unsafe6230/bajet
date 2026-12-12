// Package bootstrap composes config, platform boundaries, and feature slices
// into one HTTP application.
package bootstrap

import (
	"context"
	"database/sql"

	"bajet/config"
	"bajet/internal/features/apitoken"
	"bajet/internal/pkg/log"
	"bajet/internal/platform/database"
	"bajet/internal/platform/sessionstore"

	"github.com/gofiber/fiber/v3"
)

// buildVersion is stamped by the build with -ldflags.
var buildVersion = "dev"

// Version is the compiled revision, or "dev".
func Version() string { return buildVersion }

// Pingable is anything readiness can probe.
type Pingable interface {
	PingContext(ctx context.Context) error
}

type SessionPinger interface {
	Ping(ctx context.Context) error
}

// ReadinessChecks names the dependencies a ready server must reach.
type ReadinessChecks struct {
	Database Pingable
	Sessions SessionPinger
}

type Dependencies struct {
	Config       config.Config
	Database     *database.DB
	Log          *log.Logger
	SessionStore *sessionstore.Store
	Devices      *apitoken.Service
	Readiness    ReadinessChecks
}

type application struct {
	config    config.Config
	log       *log.Logger
	db        *sql.DB
	sessions  *sessionstore.Store
	devices   *apitoken.Service
	readiness ReadinessChecks
	publicDir string
}

// NewApp composes the HTTP surface. The caller owns closing the database.
func NewApp(dependencies Dependencies) *fiber.App {
	app := &application{
		config:    dependencies.Config,
		log:       dependencies.Log,
		db:        dependencies.Database.DB,
		sessions:  dependencies.SessionStore,
		devices:   dependencies.Devices,
		readiness: dependencies.Readiness,
		publicDir: "public",
	}
	fiberApp := fiber.New(fiber.Config{
		AppName:      dependencies.Config.App.Name,
		BodyLimit:    int(dependencies.Config.Ingest.MaxBytes),
		ErrorHandler: handleError,
	})
	app.register(fiberApp)
	return fiberApp
}
