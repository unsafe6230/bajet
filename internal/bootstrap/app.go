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
	"bajet/internal/features/audit"
	"bajet/internal/features/auth"
	"bajet/internal/features/backup"
	"bajet/internal/features/budget"
	"bajet/internal/features/categories"
	"bajet/internal/features/export"
	"bajet/internal/features/imports"
	"bajet/internal/features/passkeys"
	"bajet/internal/features/payees"
	"bajet/internal/features/reminders"
	"bajet/internal/features/schedules"
	"bajet/internal/features/setup"
	"bajet/internal/features/sitesettings"
	"bajet/internal/features/transactions"
	"bajet/internal/features/undo"
	"bajet/internal/features/users"
	"bajet/internal/pkg/log"
	"bajet/internal/platform/clock"
	"bajet/internal/platform/database"
	"bajet/internal/platform/sessionstore"

	"github.com/gofiber/fiber/v3"
)

var (
	buildVersion = "dev"
	buildCommit  = "dev"
	buildDate    = "dev"
)

// SetBuildInfo records the build identity the binary was stamped with. The
// command sets it once before any subcommand runs, so /health, backups, and
// exports all read the same value.
func SetBuildInfo(version, commit, date string) {
	if version != "" {
		buildVersion = version
	}
	if commit != "" {
		buildCommit = commit
	}
	if date != "" {
		buildDate = date
	}
}

// Version is the compiled release version, or "dev".
func Version() string { return buildVersion }

// Commit is the revision the binary was built from, or "dev".
func Commit() string { return buildCommit }

// BuildDate is the UTC timestamp the binary was built at, or "dev".
func BuildDate() string { return buildDate }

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
	Backup       *backup.Service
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
	backupSvc *backup.Service
	now       func() time.Time
	readiness ReadinessChecks

	users        *users.Handler
	auth         *auth.Handler
	siteSettings *sitesettings.Handler
	passkeys     *passkeys.Handler
	budget       *budget.Handler
	setup        *setup.Handler
	scopes       budgetScoper
	accounts     *users.Service
	ledger       *accounts.Handler
	categories   *categories.Handler
	payees       *payees.Handler
	transactions *transactions.Handler
	undo         *undo.Handler
	undoSvc      *undo.Service
	schedules    *schedules.Handler
	reminders    *reminders.Handler
	imports      *imports.Handler
	importRunner *imports.Service
	deviceTokens *apitoken.Handler
	audit        *audit.Handler
	backup       *backup.Handler
	exports      *export.Handler
}

// budgetScoper resolves the membership a budget route runs under.
type budgetScoper interface {
	Scope(ctx context.Context, budgetPublicID string, userID int64) (budget.Membership, error)
	DefaultScope(ctx context.Context, userID int64) (budget.Membership, error)
}

func bodyLimit(cfg config.Config) int64 {
	limit := cfg.Ingest.MaxBytes
	if cfg.Import.MaxBytes > limit {
		limit = cfg.Import.MaxBytes
	}
	if limit < 1 {
		return 16 * 1024 * 1024
	}
	return limit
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
		backupSvc: dependencies.Backup,
		now:       now,
		readiness: dependencies.Readiness,
	}
	app.buildFeatures(dependencies)
	fiberApp := fiber.New(fiber.Config{
		AppName:      dependencies.Config.App.Name,
		BodyLimit:    int(bodyLimit(dependencies.Config)),
		ErrorHandler: handleError,
	})
	app.register(fiberApp)
	fiberApp.Hooks().OnPostShutdown(func(error) error {
		if app.importRunner != nil {
			app.importRunner.Close()
		}
		return nil
	})
	return fiberApp
}
