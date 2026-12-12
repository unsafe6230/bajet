// Package bootstrap composes config, platform boundaries, and feature slices
// into one HTTP application.
package bootstrap

import (
	"context"
	"database/sql"
	"time"

	"bajet/config"
	"bajet/internal/features/accounts"
	"bajet/internal/features/apitoken"
	"bajet/internal/features/auth"
	"bajet/internal/features/budget"
	"bajet/internal/features/categories"
	"bajet/internal/features/passkeys"
	"bajet/internal/features/payees"
	"bajet/internal/features/schedules"
	"bajet/internal/features/setup"
	"bajet/internal/features/transactions"
	"bajet/internal/features/users"
	"bajet/internal/pkg/log"
	"bajet/internal/platform/clock"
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

	// Now overrides the wall clock; nil uses the system clock. Tests pin it.
	Now func() time.Time
}

type application struct {
	config    config.Config
	log       *log.Logger
	db        *sql.DB
	sessions  *sessionstore.Store
	devices   *apitoken.Service
	now       func() time.Time
	readiness ReadinessChecks
	publicDir string

	users        *users.Handler
	auth         *auth.Handler
	passkeys     *passkeys.Handler
	budget       *budget.Handler
	setup        *setup.Handler
	scopes       budgetScoper
	accounts     *users.Service
	ledger       *accounts.Handler
	categories   *categories.Handler
	payees       *payees.Handler
	transactions *transactions.Handler
	schedules    *schedules.Handler
	deviceTokens *apitoken.Handler
}

// budgetScoper resolves the membership a budget route runs under.
type budgetScoper interface {
	Scope(ctx context.Context, budgetPublicID string, userID int64) (budget.Membership, error)
}

// NewApp composes the HTTP surface. The caller owns closing the database.
func NewApp(dependencies Dependencies) *fiber.App {
	now := dependencies.Now
	if now == nil {
		now = clock.System
	}
	app := &application{
		config:    dependencies.Config,
		log:       dependencies.Log,
		db:        dependencies.Database.DB,
		sessions:  dependencies.SessionStore,
		devices:   dependencies.Devices,
		now:       now,
		readiness: dependencies.Readiness,
		publicDir: "public",
	}
	app.buildFeatures(dependencies)
	fiberApp := fiber.New(fiber.Config{
		AppName:      dependencies.Config.App.Name,
		BodyLimit:    int(dependencies.Config.Ingest.MaxBytes),
		ErrorHandler: handleError,
	})
	app.register(fiberApp)
	return fiberApp
}
