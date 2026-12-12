package httpcontract_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"bajet/config"
	"bajet/internal/bootstrap"
	"bajet/internal/features/apitoken"
	"bajet/internal/pkg/log"
	"bajet/internal/platform/database"
	"bajet/internal/platform/httpcontract"
	"bajet/internal/platform/sessionstore"

	"github.com/gofiber/fiber/v3"
)

const specPath = "../../../api/openapi.yaml"

type fixture struct {
	app     *fiber.App
	devices *apitoken.Service
	db      *database.DB
	token   string
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	db, err := database.OpenFile(filepath.Join(t.TempDir(), "contract.db"), true)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if _, err := db.Exec(
		`INSERT INTO users (public_id, username, display_name, password_hash, created_at, updated_at)
		 VALUES ('usr_contract', 'budi', 'Budi', 'x', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
	); err != nil {
		t.Fatalf("seed user: %v", err)
	}

	sessions := sessionstore.New(db.DB)
	t.Cleanup(func() { _ = sessions.Close() })

	devices := apitoken.NewServiceWithClock(apitoken.NewSQLRepository(db.DB), func() time.Time {
		return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	})
	created, err := devices.Create(context.Background(), 1, apitoken.CreateRequest{
		Name:     "contract",
		Platform: apitoken.PlatformDesktop,
	})
	if err != nil {
		t.Fatalf("create device token: %v", err)
	}

	cfg := config.Config{
		App: config.AppConfig{
			Name:    "Bajet",
			Env:     "test",
			Addr:    ":0",
			BaseURL: "http://localhost:8080",
			DataDir: t.TempDir(),
		},
		Ingest:   config.IngestConfig{MaxBytes: 16 * 1024 * 1024},
		Security: config.SecurityConfig{CookieSameSite: "Lax", SessionTimeout: time.Hour},
	}
	app := bootstrap.NewApp(bootstrap.Dependencies{
		Config:       cfg,
		Database:     db,
		Log:          log.NewWriter(io.Discard, "error"),
		SessionStore: sessions,
		Devices:      devices,
		Readiness:    bootstrap.ReadinessChecks{Database: db.DB, Sessions: sessions},
	})
	return fixture{app: app, devices: devices, db: db, token: created.Token}
}

func (f fixture) exchange(
	t *testing.T,
	method, path, token string,
) (*http.Request, *http.Response) {
	t.Helper()
	request := httptest.NewRequest(method, "http://localhost:8080"+path, nil)
	if token != "" {
		request.Header.Set(fiber.HeaderAuthorization, "Bearer "+token)
	}
	response, err := f.app.Test(request, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	t.Cleanup(func() { _ = response.Body.Close() })
	return request, response
}

func TestHealthMatchesSpec(t *testing.T) {
	validator, err := httpcontract.Load(specPath)
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	fixture := newFixture(t)
	request, response := fixture.exchange(t, http.MethodGet, "/health", "")
	if err := validator.Check(request, response); err != nil {
		t.Fatalf("health contract: %v", err)
	}
}

func TestReadyMatchesSpec(t *testing.T) {
	validator, err := httpcontract.Load(specPath)
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	fixture := newFixture(t)
	request, response := fixture.exchange(t, http.MethodGet, "/ready", "")
	if err := validator.Check(request, response); err != nil {
		t.Fatalf("ready contract: %v", err)
	}
}

func TestMeRejectsAnonymousAndAcceptsToken(t *testing.T) {
	validator, err := httpcontract.Load(specPath)
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	fixture := newFixture(t)

	anonymous, anonymousResponse := fixture.exchange(t, http.MethodGet, "/api/v1/me", "")
	if anonymousResponse.StatusCode != http.StatusUnauthorized {
		t.Fatalf("anonymous status=%d", anonymousResponse.StatusCode)
	}
	if err := validator.Check(anonymous, anonymousResponse); err != nil {
		t.Fatalf("anonymous contract: %v", err)
	}

	authenticated, authenticatedResponse := fixture.exchange(
		t,
		http.MethodGet,
		"/api/v1/me",
		fixture.token,
	)
	if authenticatedResponse.StatusCode != http.StatusOK {
		t.Fatalf("token status=%d", authenticatedResponse.StatusCode)
	}
	if err := validator.Check(authenticated, authenticatedResponse); err != nil {
		t.Fatalf("token contract: %v", err)
	}
}
