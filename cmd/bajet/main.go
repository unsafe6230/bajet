// Command bajet runs the HTTP server and the readiness probe.
package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"bajet/config"
	"bajet/internal/bootstrap"
	"bajet/internal/features/apitoken"
	"bajet/internal/features/users"
	"bajet/internal/pkg/log"
	"bajet/internal/platform/clock"
	"bajet/internal/platform/database"
	"bajet/internal/platform/sessionstore"

	"github.com/gofiber/fiber/v3"
)

const healthcheckTimeout = 5 * time.Second

var (
	version   = "dev"
	commit    = "dev"
	buildDate = "dev"
)

func main() {
	bootstrap.SetBuildInfo(version, commit, buildDate)
	args := extractDataDir(os.Args[1:])
	if len(args) > 0 {
		switch args[0] {
		case "version":
			fmt.Printf("bajet %s (%s, %s)\n", version, commit, buildDate)
			return
		case "healthcheck":
			healthcheck()
			return
		case "user":
			os.Exit(runUser(args[1:]))
		case "demo":
			os.Exit(runDemo(args[1:], os.Stdout))
		case "statement":
			os.Exit(runStatement(args[1:], os.Stdout, os.Stderr))
		case "backup":
			os.Exit(runBackup(args[1:], os.Stdout))
		case "restore":
			os.Exit(runRestore(args[1:], os.Stdout))
		case "export":
			os.Exit(runExport(args[1:], os.Stdout))
		case "upgrade-notes":
			os.Exit(runUpgradeNotes(args[1:], os.Stdout))
		}
	}
	serve()
}

// extractDataDir makes --data-dir available to every subcommand without each
// flag set repeating it. The value wins over APP_DATA_DIR for one invocation.
func extractDataDir(args []string) []string {
	kept := make([]string, 0, len(args))
	for index := 0; index < len(args); index++ {
		value := args[index]
		if value == "--data-dir" && index+1 < len(args) {
			_ = os.Setenv("APP_DATA_DIR", args[index+1])
			index++
			continue
		}
		if strings.HasPrefix(value, "--data-dir=") {
			_ = os.Setenv("APP_DATA_DIR", strings.TrimPrefix(value, "--data-dir="))
			continue
		}
		kept = append(kept, value)
	}
	return kept
}

// runUser is the administrative CLI. It reuses the same services the HTTP
// handlers use, so a rule added to one exists in both.
func runUser(args []string) int {
	cfg := config.Load()
	path := cfg.DB.FilePath(cfg.App.DataDir)
	db, err := database.OpenFile(path, true)
	if err != nil {
		fmt.Fprintf(os.Stderr, "bajet user: buka basis data: %v\n", err)
		return 1
	}
	defer func() { _ = db.Close() }()

	service := users.NewService(users.NewSQLRepository(db.DB), clock.System)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := userCommand(ctx, args, service, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "bajet user: %v\n", err)
		return 1
	}
	return 0
}

func serve() {
	cfg := config.Load()
	logger := log.New(cfg.Log.Level)
	path := cfg.DB.FilePath(cfg.App.DataDir)

	db, err := database.OpenFile(path, cfg.App.AutoMigrate)
	if err != nil {
		logger.Errorw("open database failed", "error", err, "path", path)
		os.Exit(1)
	}
	defer func() { _ = db.Close() }()

	sessions := sessionstore.New(db.DB)
	defer func() { _ = sessions.Close() }()

	devices := apitoken.NewService(apitoken.NewSQLRepository(db.DB))
	app := bootstrap.NewApp(bootstrap.Dependencies{
		Config:       cfg,
		Database:     db,
		Log:          logger,
		SessionStore: sessions,
		Devices:      devices,
		Readiness: bootstrap.ReadinessChecks{
			Database: db.DB,
			Sessions: sessions,
		},
	})

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger.Infow(
		"bajet listening",
		"addr",
		cfg.App.Addr,
		"database",
		path,
		"version",
		bootstrap.Version(),
	)
	if err := app.Listen(cfg.App.Addr, fiber.ListenConfig{GracefulContext: ctx}); err != nil {
		logger.Errorw("server stopped", "error", err)
		os.Exit(1)
	}
}

func healthcheck() {
	cfg := config.Load()
	host, port, err := net.SplitHostPort(cfg.App.Addr)
	if err != nil || host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	url := fmt.Sprintf("http://%s/ready", net.JoinHostPort(host, port))
	client := &http.Client{Timeout: healthcheckTimeout}

	response, err := client.Get(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "healthcheck: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "healthcheck: status %d\n", response.StatusCode)
		os.Exit(1)
	}
}
