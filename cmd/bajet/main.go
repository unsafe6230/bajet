// Command bajet runs the HTTP server and the readiness probe.
package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"bajet/config"
	"bajet/internal/bootstrap"
	"bajet/internal/features/apitoken"
	"bajet/internal/pkg/log"
	"bajet/internal/platform/database"
	"bajet/internal/platform/sessionstore"

	"github.com/gofiber/fiber/v3"
)

const healthcheckTimeout = 5 * time.Second

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		healthcheck()
		return
	}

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
	url := fmt.Sprintf("http://%s/health", net.JoinHostPort(host, port))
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
