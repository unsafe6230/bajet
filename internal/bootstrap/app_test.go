package bootstrap_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bajet/config"
	"bajet/internal/bootstrap"
	"bajet/internal/features/apitoken"
	"bajet/internal/features/users"
	"bajet/internal/pkg/log"
	"bajet/internal/platform/database"
	"bajet/internal/platform/sessionstore"

	"github.com/gofiber/fiber/v3"
)

const testPassword = "kata-sandi-panjang"

type harness struct {
	app     *fiber.App
	db      *database.DB
	now     func() time.Time
	devices *apitoken.Service
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	db, err := database.OpenFile(filepath.Join(t.TempDir(), "app.db"), true)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	sessions := sessionstore.New(db.DB)
	t.Cleanup(func() { _ = sessions.Close() })
	now := func() time.Time { return time.Date(2026, 8, 1, 9, 0, 0, 0, time.UTC) }
	devices := apitoken.NewServiceWithClock(apitoken.NewSQLRepository(db.DB), now)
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
		Now:          now,
	})
	return &harness{app: app, db: db, now: now, devices: devices}
}

func (h *harness) users() *users.Service {
	return users.NewService(users.NewSQLRepository(h.db.DB), h.now)
}

// client keeps the cookies a browser would keep and mirrors the double-submit
// header the SPA derives from the cookie.
type client struct {
	app     *fiber.App
	cookies map[string]string
}

func (h *harness) client() *client {
	return &client{app: h.app, cookies: make(map[string]string)}
}

type reply struct {
	status int
	body   []byte
	header http.Header
}

func (r reply) decode(t *testing.T, target any) {
	t.Helper()
	if len(r.body) == 0 {
		t.Fatalf("empty body for status %d", r.status)
	}
	if err := json.Unmarshal(r.body, target); err != nil {
		t.Fatalf("decode %q: %v", r.body, err)
	}
}

func (c *client) do(t *testing.T, method, path string, body any, extra map[string]string) reply {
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
	for name, value := range extra {
		request.Header.Set(name, value)
	}
	response, err := c.app.Test(request, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer func() { _ = response.Body.Close() }()
	for _, cookie := range response.Cookies() {
		if cookie.MaxAge < 0 {
			delete(c.cookies, cookie.Name)
			continue
		}
		c.cookies[cookie.Name] = cookie.Value
	}
	// Keep the double-submit header in step with a rotated cookie.
	if token, ok := c.cookies["bajet_csrf"]; ok {
		c.cookies["bajet_csrf"] = token
	}
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return reply{status: response.StatusCode, body: raw, header: response.Header}
}

func (c *client) get(t *testing.T, path string) reply {
	t.Helper()
	return c.do(t, http.MethodGet, path, nil, nil)
}

func (c *client) post(t *testing.T, path string, body any) reply {
	t.Helper()
	return c.do(t, http.MethodPost, path, body, nil)
}

func setupBody(username, budgetName string) map[string]any {
	return map[string]any{
		"username":     username,
		"display_name": strings.ToUpper(username[:1]) + username[1:],
		"password":     testPassword,
		"budget_name":  budgetName,
		"first_month":  "2026-08",
	}
}

func (h *harness) seeded(t *testing.T) *client {
	t.Helper()
	c := h.client()
	if got := c.get(t, "/api/v1/setup"); got.status != http.StatusOK {
		t.Fatalf("setup status: %d %s", got.status, got.body)
	}
	if got := c.post(
		t,
		"/api/v1/setup",
		setupBody("budi", "Rumah"),
	); got.status != http.StatusCreated {
		t.Fatalf("setup: %d %s", got.status, got.body)
	}
	return c
}

func TestSetupInitializesOnceAndSignsIn(t *testing.T) {
	h := newHarness(t)
	c := h.client()
	status := c.get(t, "/api/v1/setup")
	var statusBody struct {
		Required bool `json:"required"`
	}
	status.decode(t, &statusBody)
	if !statusBody.Required {
		t.Fatal("fresh install must require setup")
	}
	if got := c.post(
		t,
		"/api/v1/setup",
		setupBody("budi", "Rumah"),
	); got.status != http.StatusCreated {
		t.Fatalf("setup: %d %s", got.status, got.body)
	}
	if c.cookies["bajet_session"] == "" {
		t.Fatal("setup must sign the administrator in")
	}
	again := c.post(t, "/api/v1/setup", setupBody("siti", "Rumah"))
	if again.status != http.StatusConflict {
		t.Fatalf("second setup: %d %s", again.status, again.body)
	}
	if !bytes.Contains(again.body, []byte("already_initialized")) {
		t.Fatalf("second setup code: %s", again.body)
	}
	me := c.get(t, "/api/v1/me")
	if me.status != http.StatusOK {
		t.Fatalf("me: %d %s", me.status, me.body)
	}
}

func TestShortPasswordIsRejectedWithAFieldMessage(t *testing.T) {
	h := newHarness(t)
	c := h.client()
	c.get(t, "/api/v1/setup")
	body := setupBody("budi", "Rumah")
	body["password"] = "pendek"
	got := c.post(t, "/api/v1/setup", body)
	if got.status != http.StatusBadRequest {
		t.Fatalf("status=%d %s", got.status, got.body)
	}
	if !bytes.Contains(got.body, []byte("minimal 12 karakter")) {
		t.Fatalf("message=%s", got.body)
	}
}

func TestLoginWrongPasswordAndLockout(t *testing.T) {
	h := newHarness(t)
	h.seeded(t)
	c := h.client()
	c.get(t, "/api/v1/setup")
	wrong := c.post(t, "/api/v1/auth/login", map[string]any{
		"username": "budi", "password": "salah-sekali-panjang",
	})
	if wrong.status != http.StatusUnauthorized {
		t.Fatalf("wrong password: %d %s", wrong.status, wrong.body)
	}
	if !bytes.Contains(wrong.body, []byte("invalid_credentials")) {
		t.Fatalf("wrong password code: %s", wrong.body)
	}
	for attempt := 1; attempt <= 10; attempt++ {
		c.post(t, "/api/v1/auth/login", map[string]any{
			"username": "budi", "password": "salah-sekali-panjang",
		})
	}
	locked := c.post(t, "/api/v1/auth/login", map[string]any{
		"username": "budi", "password": testPassword,
	})
	if locked.status != http.StatusLocked {
		t.Fatalf("locked: %d %s", locked.status, locked.body)
	}
	if !bytes.Contains(locked.body, []byte("account_locked")) {
		t.Fatalf("locked code: %s", locked.body)
	}
}

func TestCSRFRequiresTheMatchingHeader(t *testing.T) {
	h := newHarness(t)
	owner := h.seeded(t)
	// A fresh browser picks up the CSRF cookie from a safe request.
	browser := h.client()
	if got := browser.get(t, "/api/v1/setup"); browser.cookies["bajet_csrf"] == "" {
		t.Fatalf("no csrf cookie: %d %s", got.status, got.body)
	}
	withoutHeader := browser.do(t, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "budi", "password": testPassword,
	}, map[string]string{"X-CSRF-Token": ""})
	if withoutHeader.status != http.StatusForbidden {
		t.Fatalf("missing header: %d %s", withoutHeader.status, withoutHeader.body)
	}
	if !bytes.Contains(withoutHeader.body, []byte("csrf_invalid")) {
		t.Fatalf("missing header code: %s", withoutHeader.body)
	}
	withHeader := browser.post(t, "/api/v1/auth/login", map[string]any{
		"username": "budi", "password": testPassword,
	})
	if withHeader.status != http.StatusOK {
		t.Fatalf("with header: %d %s", withHeader.status, withHeader.body)
	}
	if got := owner.post(t, "/api/v1/auth/logout", nil); got.status != http.StatusNoContent {
		t.Fatalf("logout: %d %s", got.status, got.body)
	}
}

func TestBearerTokenNeedsNoCSRFAndLogoutKillsTheSession(t *testing.T) {
	h := newHarness(t)
	c := h.seeded(t)
	user, err := h.users().Credentials(context.Background(), "budi")
	if err != nil {
		t.Fatalf("lookup budi: %v", err)
	}
	created, err := h.devices.Create(context.Background(), user.ID, apitoken.CreateRequest{
		Name: "cli", Platform: apitoken.PlatformCLI,
	})
	if err != nil {
		t.Fatalf("device token: %v", err)
	}
	bearer := &client{
		app:     h.app,
		cookies: map[string]string{},
	}
	response := bearer.do(t, http.MethodPost, "/api/v1/auth/logout", nil, map[string]string{
		fiber.HeaderAuthorization: "Bearer " + created.Token,
	})
	if response.status != http.StatusNoContent {
		t.Fatalf("bearer logout: %d %s", response.status, response.body)
	}

	sessionCookie := c.cookies["bajet_session"]
	logout := c.post(t, "/api/v1/auth/logout", nil)
	if logout.status != http.StatusNoContent {
		t.Fatalf("logout: %d %s", logout.status, logout.body)
	}
	after := &client{app: h.app, cookies: map[string]string{"bajet_session": sessionCookie}}
	if got := after.get(t, "/api/v1/me"); got.status != http.StatusUnauthorized {
		t.Fatalf("session survived logout: %d %s", got.status, got.body)
	}
}

func TestSharedBudgetAndNonMemberIsInvisible(t *testing.T) {
	h := newHarness(t)
	owner := h.seeded(t)
	ctx := context.Background()

	usersService := h.users()
	siti, err := usersService.Create(ctx, users.CreateInput{
		Username: "siti", DisplayName: "Siti", Password: testPassword,
	})
	if err != nil {
		t.Fatalf("create siti: %v", err)
	}
	tamu, err := usersService.Create(ctx, users.CreateInput{
		Username: "tamu", DisplayName: "Tamu", Password: testPassword,
	})
	if err != nil {
		t.Fatalf("create tamu: %v", err)
	}

	list := owner.get(t, "/api/v1/budgets")
	var budgetsBody struct {
		Items []struct {
			PublicID string `json:"public_id"`
		} `json:"items"`
	}
	list.decode(t, &budgetsBody)
	if len(budgetsBody.Items) != 1 {
		t.Fatalf("owner budgets=%s", list.body)
	}
	budgetID := budgetsBody.Items[0].PublicID
	added := owner.post(t, "/api/v1/budgets/"+budgetID+"/members", map[string]any{
		"user_public_id": siti.PublicID,
	})
	if added.status != http.StatusCreated {
		t.Fatalf("add member: %d %s", added.status, added.body)
	}

	sitiClient := h.client()
	sitiClient.get(t, "/api/v1/setup")
	if got := sitiClient.post(t, "/api/v1/auth/login", map[string]any{
		"username": "siti", "password": testPassword,
	}); got.status != http.StatusOK {
		t.Fatalf("siti login: %d %s", got.status, got.body)
	}
	sitiBudgets := sitiClient.get(t, "/api/v1/budgets")
	if !bytes.Contains(sitiBudgets.body, []byte(budgetID)) {
		t.Fatalf("member does not see the shared budget: %s", sitiBudgets.body)
	}
	if got := sitiClient.get(t, "/api/v1/budgets/"+budgetID); got.status != http.StatusOK {
		t.Fatalf("member get: %d %s", got.status, got.body)
	}

	tamuClient := h.client()
	tamuClient.get(t, "/api/v1/setup")
	if got := tamuClient.post(t, "/api/v1/auth/login", map[string]any{
		"username": "tamu", "password": testPassword,
	}); got.status != http.StatusOK {
		t.Fatalf("tamu login: %d %s", got.status, got.body)
	}
	for _, path := range []string{
		"/api/v1/budgets/" + budgetID,
		"/api/v1/budgets/" + budgetID + "/members",
	} {
		if got := tamuClient.get(t, path); got.status != http.StatusNotFound {
			t.Fatalf("stranger GET %s: %d %s", path, got.status, got.body)
		}
	}
	for _, request := range []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodPatch, "/api/v1/budgets/" + budgetID, map[string]any{"name": "Curian"}},
		{http.MethodPost, "/api/v1/budgets/" + budgetID + "/members", map[string]any{
			"user_public_id": tamu.PublicID,
		}},
		{http.MethodDelete, "/api/v1/budgets/" + budgetID + "/members/" + siti.PublicID, nil},
	} {
		got := tamuClient.do(t, request.method, request.path, request.body, nil)
		if got.status != http.StatusNotFound {
			t.Fatalf("stranger %s %s: %d %s", request.method, request.path, got.status, got.body)
		}
	}
}

func TestMemberCannotManageMembers(t *testing.T) {
	h := newHarness(t)
	owner := h.seeded(t)
	ctx := context.Background()
	siti, err := h.users().Create(ctx, users.CreateInput{
		Username: "siti", DisplayName: "Siti", Password: testPassword,
	})
	if err != nil {
		t.Fatalf("create siti: %v", err)
	}
	list := owner.get(t, "/api/v1/budgets")
	var budgetsBody struct {
		Items []struct {
			PublicID string `json:"public_id"`
		} `json:"items"`
	}
	list.decode(t, &budgetsBody)
	budgetID := budgetsBody.Items[0].PublicID
	owner.post(t, "/api/v1/budgets/"+budgetID+"/members", map[string]any{
		"user_public_id": siti.PublicID,
	})

	sitiClient := h.client()
	sitiClient.get(t, "/api/v1/setup")
	sitiClient.post(t, "/api/v1/auth/login", map[string]any{
		"username": "siti", "password": testPassword,
	})
	denied := sitiClient.do(t, http.MethodPatch, "/api/v1/budgets/"+budgetID, map[string]any{
		"name": "Rumah Siti",
	}, nil)
	if denied.status != http.StatusForbidden {
		t.Fatalf("member patch: %d %s", denied.status, denied.body)
	}
	denied = sitiClient.post(t, "/api/v1/budgets/"+budgetID+"/members", map[string]any{
		"user_public_id": siti.PublicID,
	})
	if denied.status != http.StatusForbidden {
		t.Fatalf("member add: %d %s", denied.status, denied.body)
	}
}

func TestAdminOnlyUserRoutes(t *testing.T) {
	h := newHarness(t)
	c := h.seeded(t)
	ctx := context.Background()
	siti, err := h.users().Create(ctx, users.CreateInput{
		Username: "siti", DisplayName: "Siti", Password: testPassword,
	})
	if err != nil {
		t.Fatalf("create siti: %v", err)
	}
	member := h.client()
	member.get(t, "/api/v1/setup")
	member.post(t, "/api/v1/auth/login", map[string]any{
		"username": "siti", "password": testPassword,
	})
	if got := member.get(t, "/api/v1/users"); got.status != http.StatusForbidden {
		t.Fatalf("member list users: %d %s", got.status, got.body)
	}
	if got := c.get(t, "/api/v1/users/"+siti.PublicID); got.status != http.StatusOK {
		t.Fatalf("admin get user: %d %s", got.status, got.body)
	}
	if got := c.get(t, "/api/v1/users"); !bytes.Contains(got.body, []byte(siti.PublicID)) {
		t.Fatalf("admin list users: %s", got.body)
	}
	profile := c.do(t, http.MethodPatch, "/api/v1/me", map[string]any{
		"display_name": "Budi Santoso", "locale": "en",
	}, nil)
	if profile.status != http.StatusOK || !bytes.Contains(profile.body, []byte("Budi Santoso")) {
		t.Fatalf("own profile: %d %s", profile.status, profile.body)
	}
}

func TestPasskeyEndpointsNeedASession(t *testing.T) {
	h := newHarness(t)
	c := h.client()
	c.get(t, "/api/v1/setup")
	if got := c.post(
		t,
		"/api/v1/auth/passkeys/register/begin",
		nil,
	); got.status != http.StatusUnauthorized {
		t.Fatalf("anonymous begin registration: %d %s", got.status, got.body)
	}
	if got := c.get(t, "/api/v1/me/passkeys"); got.status != http.StatusUnauthorized {
		t.Fatalf("anonymous list: %d %s", got.status, got.body)
	}
	owner := h.seeded(t)
	if got := owner.get(t, "/api/v1/me/passkeys"); got.status != http.StatusOK {
		t.Fatalf("owner list: %d %s", got.status, got.body)
	}
	begin := owner.post(t, "/api/v1/auth/passkeys/register/begin", nil)
	if begin.status != http.StatusOK {
		t.Fatalf("begin registration: %d %s", begin.status, begin.body)
	}
	loginBegin := h.client().post(t, "/api/v1/auth/passkeys/login/begin", nil)
	if loginBegin.status != http.StatusOK {
		t.Fatalf("begin login: %d %s", loginBegin.status, loginBegin.body)
	}
}

func TestDesktopOriginsGetCORSWhileCookiesStaySameOrigin(t *testing.T) {
	h := newHarness(t)
	owner := h.seeded(t)
	user, err := h.users().Credentials(context.Background(), "budi")
	if err != nil {
		t.Fatalf("lookup budi: %v", err)
	}
	created, err := h.devices.Create(context.Background(), user.ID, apitoken.CreateRequest{
		Name: "desktop", Platform: apitoken.PlatformDesktop,
	})
	if err != nil {
		t.Fatalf("device token: %v", err)
	}

	anonymous := h.client()
	preflight := anonymous.do(t, http.MethodOptions, "/api/v1/me", nil, map[string]string{
		fiber.HeaderOrigin:                      "tauri://localhost",
		fiber.HeaderAccessControlRequestMethod:  http.MethodGet,
		fiber.HeaderAccessControlRequestHeaders: "authorization",
	})
	if preflight.status != http.StatusNoContent {
		t.Fatalf("preflight: %d %s", preflight.status, preflight.body)
	}
	if origin := preflight.header.Get(
		fiber.HeaderAccessControlAllowOrigin,
	); origin != "tauri://localhost" {
		t.Fatalf("preflight allow-origin = %q", origin)
	}

	bearer := &client{app: h.app, cookies: map[string]string{}}
	response := bearer.do(t, http.MethodGet, "/api/v1/me", nil, map[string]string{
		fiber.HeaderAuthorization: "Bearer " + created.Token,
		fiber.HeaderOrigin:        "http://tauri.localhost",
	})
	if response.status != http.StatusOK {
		t.Fatalf("desktop me: %d %s", response.status, response.body)
	}
	if origin := response.header.Get(
		fiber.HeaderAccessControlAllowOrigin,
	); origin != "http://tauri.localhost" {
		t.Fatalf("desktop allow-origin = %q", origin)
	}

	foreign := anonymous.do(t, http.MethodGet, "/api/v1/setup", nil, map[string]string{
		fiber.HeaderOrigin: "https://evil.example",
	})
	if origin := foreign.header.Get(fiber.HeaderAccessControlAllowOrigin); origin != "" {
		t.Fatalf("foreign origin was allowed: %q", origin)
	}
	if got := owner.get(t, "/api/v1/me"); got.status != http.StatusOK {
		t.Fatalf("cookie session broke: %d %s", got.status, got.body)
	}
}
