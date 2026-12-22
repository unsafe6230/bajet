package httpcontract_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"bajet/config"
	"bajet/internal/bootstrap"
	"bajet/internal/features/apitoken"
	"bajet/internal/features/backup"
	"bajet/internal/features/users"
	"bajet/internal/pkg/log"
	"bajet/internal/platform/database"
	"bajet/internal/platform/httpcontract"
	"bajet/internal/platform/sessionstore"

	"github.com/gofiber/fiber/v3"
)

const (
	specPath     = "../../../api/openapi.yaml"
	testPassword = "kata-sandi-panjang"
)

type fixture struct {
	validator *httpcontract.Validator
	app       *fiber.App
	db        *database.DB
	token     string
	dataDir   string
	backup    *backup.Service
}

func newFixtureWithImportMax(t *testing.T, seeded bool, importMax int64) fixture {
	t.Helper()
	validator, err := httpcontract.Load(specPath)
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	db, err := database.OpenFile(filepath.Join(t.TempDir(), "contract.db"), true)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	var token string
	if seeded {
		if _, err := db.Exec(
			`INSERT INTO users (public_id, username, display_name, password_hash, created_at, updated_at)
			 VALUES ('usr_contract', 'budi', 'Budi', 'x', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		); err != nil {
			t.Fatalf("seed user: %v", err)
		}
	}

	now := func() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }
	sessions := sessionstore.New(db.DB)
	t.Cleanup(func() { _ = sessions.Close() })

	devices := apitoken.NewServiceWithClock(apitoken.NewSQLRepository(db.DB), now)
	if seeded {
		created, err := devices.Create(t.Context(), 1, apitoken.CreateRequest{
			Name:     "contract",
			Platform: apitoken.PlatformDesktop,
		})
		if err != nil {
			t.Fatalf("create device token: %v", err)
		}
		token = created.Token
	}

	dataDir := t.TempDir()
	backupPath := filepath.Join(dataDir, "bajet.db")
	backupService := backup.NewService(backup.Options{
		DB: db.DB, DBPath: backupPath, DataDir: dataDir,
		BackupsDir: filepath.Join(dataDir, "backups"), Version: "test", Now: now,
	})
	cfg := config.Config{
		App: config.AppConfig{
			Name:    "Bajet",
			Env:     "test",
			Addr:    ":0",
			BaseURL: "http://localhost:8080",
			DataDir: dataDir,
		},
		Ingest:   config.IngestConfig{MaxBytes: 16 * 1024 * 1024},
		Import:   config.ImportConfig{MaxBytes: importMax},
		Security: config.SecurityConfig{CookieSameSite: "Lax", SessionTimeout: time.Hour},
	}
	app := bootstrap.NewApp(bootstrap.Dependencies{
		Config:       cfg,
		Database:     db,
		Log:          log.NewWriter(io.Discard, "error"),
		SessionStore: sessions,
		Devices:      devices,
		Backup:       backupService,
		Readiness:    bootstrap.ReadinessChecks{Database: db.DB, Sessions: sessions},
		Now:          now,
	})
	t.Cleanup(func() { _ = app.Shutdown() })
	return fixture{
		validator: validator,
		app:       app,
		db:        db,
		token:     token,
		dataDir:   dataDir,
		backup:    backupService,
	}
}

func newFixture(t *testing.T, seeded bool) fixture {
	return newFixtureWithImportMax(t, seeded, 0)
}

type client struct {
	fixture fixture
	cookies map[string]string
}

func (f fixture) client() *client {
	return &client{fixture: f, cookies: make(map[string]string)}
}

func (c *client) do(
	t *testing.T,
	method, path string,
	body any,
	header map[string]string,
) (*http.Request, *http.Response) {
	t.Helper()
	var payload io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("encode body: %v", err)
		}
		payload = bytes.NewReader(encoded)
	}
	request := httptest.NewRequest(method, "http://localhost:8080"+path, payload)
	if body != nil {
		request.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	}
	for name, value := range c.cookies {
		request.AddCookie(&http.Cookie{Name: name, Value: value})
	}
	if method != http.MethodGet && c.cookies["bajet_csrf"] != "" {
		request.Header.Set("X-CSRF-Token", c.cookies["bajet_csrf"])
	}
	for name, value := range header {
		request.Header.Set(name, value)
	}
	response, err := c.fixture.app.Test(request, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	_ = response.Body.Close()
	response.Body = io.NopCloser(bytes.NewReader(raw))
	for _, cookie := range response.Cookies() {
		if cookie.MaxAge < 0 {
			delete(c.cookies, cookie.Name)
			continue
		}
		c.cookies[cookie.Name] = cookie.Value
	}
	return request, response
}

func (c *client) check(t *testing.T, request *http.Request, response *http.Response) {
	t.Helper()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	_ = response.Body.Close()
	response.Body = io.NopCloser(bytes.NewReader(raw))
	if err := c.fixture.validator.Check(request, response); err != nil {
		t.Fatalf("contract %s %s (status %d): %v",
			request.Method, request.URL.Path, response.StatusCode, err)
	}
	response.Body = io.NopCloser(bytes.NewReader(raw))
}

func setupBody(username, budgetName string) map[string]any {
	return map[string]any{
		"username":     username,
		"display_name": "Budi",
		"password":     testPassword,
		"budget_name":  budgetName,
		"first_month":  "2026-01",
	}
}

func (c *client) seed(t *testing.T) {
	t.Helper()
	request, response := c.do(t, http.MethodGet, "/api/v1/setup", nil, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("setup status=%d", response.StatusCode)
	}
	c.check(t, request, response)
	request, response = c.do(t, http.MethodPost, "/api/v1/setup", setupBody("budi", "Rumah"), nil)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("setup status=%d", response.StatusCode)
	}
	c.check(t, request, response)
}

func TestHealthMatchesSpec(t *testing.T) {
	fixture := newFixture(t, true)
	c := fixture.client()
	request, response := c.do(t, http.MethodGet, "/health", nil, nil)
	c.check(t, request, response)
}

func TestReadyMatchesSpec(t *testing.T) {
	fixture := newFixture(t, true)
	c := fixture.client()
	request, response := c.do(t, http.MethodGet, "/ready", nil, nil)
	c.check(t, request, response)
}

func TestMeRejectsAnonymousAndAcceptsToken(t *testing.T) {
	fixture := newFixture(t, true)
	c := fixture.client()
	request, response := c.do(t, http.MethodGet, "/api/v1/me", nil, nil)
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("anonymous status=%d", response.StatusCode)
	}
	c.check(t, request, response)

	request, response = c.do(t, http.MethodGet, "/api/v1/me", nil, map[string]string{
		fiber.HeaderAuthorization: "Bearer " + fixture.token,
	})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("token status=%d", response.StatusCode)
	}
	c.check(t, request, response)
}

func TestSetupConflictWhenInitialized(t *testing.T) {
	fixture := newFixture(t, true)
	c := fixture.client()
	c.do(t, http.MethodGet, "/api/v1/setup", nil, nil)
	request, response := c.do(t, http.MethodPost, "/api/v1/setup", setupBody("siti", "Rumah"), nil)
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("second setup status=%d", response.StatusCode)
	}
	c.check(t, request, response)
}

func TestSetupLoginMeAndNonMemberFlow(t *testing.T) {
	fixture := newFixture(t, false)
	c := fixture.client()
	c.seed(t)
	request, response := c.do(t, http.MethodPost, "/api/v1/setup", setupBody("siti", "Rumah"), nil)
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("second setup status=%d", response.StatusCode)
	}
	c.check(t, request, response)

	wrong := fixture.client()
	wrong.do(t, http.MethodGet, "/api/v1/setup", nil, nil)
	request, response = wrong.do(t, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "budi", "password": "salah-sekali-panjang",
	}, nil)
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong password status=%d", response.StatusCode)
	}
	c.check(t, request, response)

	owner := fixture.client()
	owner.do(t, http.MethodGet, "/api/v1/setup", nil, nil)
	request, response = owner.do(t, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "budi", "password": testPassword,
	}, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("login status=%d", response.StatusCode)
	}
	c.check(t, request, response)
	if owner.cookies["bajet_session"] == "" {
		t.Fatal("login must set the session cookie")
	}

	request, response = owner.do(t, http.MethodGet, "/api/v1/me", nil, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("me status=%d", response.StatusCode)
	}
	c.check(t, request, response)

	var budgetsBody struct {
		Items []struct {
			PublicID string `json:"public_id"`
		} `json:"items"`
	}
	request, response = owner.do(t, http.MethodGet, "/api/v1/budgets", nil, nil)
	c.check(t, request, response)
	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read budgets: %v", err)
	}
	if err := json.Unmarshal(payload, &budgetsBody); err != nil {
		t.Fatalf("decode budgets: %v", err)
	}
	if len(budgetsBody.Items) != 1 {
		t.Fatalf("budgets=%s", payload)
	}
	budgetID := budgetsBody.Items[0].PublicID

	ctx := t.Context()
	usersService := users.NewService(users.NewSQLRepository(fixture.db.DB), func() time.Time {
		return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	})
	siti, err := usersService.Create(ctx, users.CreateInput{
		Username: "siti", DisplayName: "Siti", Password: testPassword,
	})
	if err != nil {
		t.Fatalf("create siti: %v", err)
	}
	request, response = owner.do(
		t,
		http.MethodPost,
		"/api/v1/budgets/"+budgetID+"/members",
		map[string]any{"user_public_id": siti.PublicID},
		nil,
	)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("add member status=%d", response.StatusCode)
	}
	c.check(t, request, response)

	stranger, err := usersService.Create(ctx, users.CreateInput{
		Username: "tamu", DisplayName: "Tamu", Password: testPassword,
	})
	if err != nil || stranger.PublicID == "" {
		t.Fatalf("create tamu: %v", err)
	}
	tamu := fixture.client()
	tamu.do(t, http.MethodGet, "/api/v1/setup", nil, nil)
	request, response = tamu.do(t, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "tamu", "password": testPassword,
	}, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("tamu login status=%d", response.StatusCode)
	}
	c.check(t, request, response)

	for _, target := range []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/api/v1/budgets/" + budgetID, nil},
		{http.MethodPatch, "/api/v1/budgets/" + budgetID, map[string]any{"name": "Curian"}},
		{http.MethodGet, "/api/v1/budgets/" + budgetID + "/members", nil},
		{http.MethodPost, "/api/v1/budgets/" + budgetID + "/members", map[string]any{
			"user_public_id": stranger.PublicID,
		}},
		{http.MethodDelete, "/api/v1/budgets/" + budgetID + "/members/" + siti.PublicID, nil},
	} {
		request, response = tamu.do(t, target.method, target.path, target.body, nil)
		if response.StatusCode != http.StatusNotFound {
			t.Fatalf("stranger %s %s status=%d",
				target.method, target.path, response.StatusCode)
		}
		c.check(t, request, response)
	}
}

func TestCategoryReorderAndTransferMatchSpec(t *testing.T) {
	fixture := newFixture(t, false)
	c := fixture.client()
	c.seed(t)

	var budgets struct {
		Items []struct {
			PublicID string `json:"public_id"`
		} `json:"items"`
	}
	request, response := c.do(t, http.MethodGet, "/api/v1/budgets", nil, nil)
	c.check(t, request, response)
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read budgets: %v", err)
	}
	if err := json.Unmarshal(raw, &budgets); err != nil || len(budgets.Items) != 1 {
		t.Fatalf("budgets=%s err=%v", raw, err)
	}
	base := "/api/v1/budgets/" + budgets.Items[0].PublicID

	createGroup := func(name string, order int) string {
		var created struct {
			PublicID string `json:"public_id"`
		}
		request, response := c.do(t, http.MethodPost, base+"/category-groups", map[string]any{
			"name": name, "sort_order": order,
		}, nil)
		c.check(t, request, response)
		body, _ := io.ReadAll(response.Body)
		if err := json.Unmarshal(body, &created); err != nil {
			t.Fatalf("decode group: %v", err)
		}
		return created.PublicID
	}
	first := createGroup("Satu", 0)
	second := createGroup("Dua", 1)
	request, response = c.do(t, http.MethodPut, base+"/category-groups/order", map[string]any{
		"ids": []string{second, first},
	}, nil)
	c.check(t, request, response)

	createCategory := func(group, name string) string {
		var created struct {
			PublicID string `json:"public_id"`
		}
		request, response := c.do(t, http.MethodPost, base+"/categories", map[string]any{
			"group_public_id": group, "name": name,
		}, nil)
		c.check(t, request, response)
		body, _ := io.ReadAll(response.Body)
		if err := json.Unmarshal(body, &created); err != nil {
			t.Fatalf("decode category: %v", err)
		}
		return created.PublicID
	}
	categoryFirst := createCategory(first, "A")
	categorySecond := createCategory(second, "B")
	request, response = c.do(t, http.MethodPut, base+"/categories/order", map[string]any{
		"items": []map[string]string{
			{"id": categorySecond, "group_id": second},
			{"id": categoryFirst, "group_id": first},
		},
	}, nil)
	c.check(t, request, response)

	createAccount := func(name, kind, opening string) string {
		var created struct {
			PublicID string `json:"public_id"`
		}
		request, response := c.do(t, http.MethodPost, base+"/accounts", map[string]any{
			"name": name, "kind": kind, "opening_balance": opening,
		}, nil)
		c.check(t, request, response)
		body, _ := io.ReadAll(response.Body)
		if err := json.Unmarshal(body, &created); err != nil {
			t.Fatalf("decode account: %v", err)
		}
		return created.PublicID
	}
	checking := createAccount("Giro", "checking", "1000.00")
	savings := createAccount("Tabungan", "savings", "0.00")
	request, response = c.do(t, http.MethodPost, base+"/transactions/transfers", map[string]any{
		"from_account_public_id": checking,
		"to_account_public_id":   savings,
		"amount":                 "10.00",
		"occurred_on":            "2026-01-02",
	}, nil)
	c.check(t, request, response)
}
