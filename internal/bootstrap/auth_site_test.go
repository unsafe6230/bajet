package bootstrap_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestPublicRegistrationAndOAuthSettings(t *testing.T) {
	h := newHarness(t)
	owner := h.seeded(t)

	public := owner.get(t, "/api/v1/auth/providers")
	if public.status != http.StatusOK {
		t.Fatalf("public providers: %d %s", public.status, public.body)
	}
	if !strings.Contains(string(public.body), `"public_registration":false`) {
		t.Fatalf("public providers body=%s", public.body)
	}
	closed := owner.post(t, "/api/v1/auth/register", map[string]any{
		"username": "siti", "display_name": "Siti", "password": testPassword,
	})
	if closed.status != http.StatusForbidden {
		t.Fatalf("closed register: %d %s", closed.status, closed.body)
	}

	update := owner.do(t, http.MethodPut, "/api/v1/admin/site", map[string]any{
		"public_registration": true,
		"providers": map[string]any{
			"google": map[string]any{
				"enabled":       true,
				"client_id":     "google-client",
				"client_secret": "google-secret",
				"scopes":        "openid email profile",
			},
		},
	}, nil)
	if update.status != http.StatusOK {
		t.Fatalf("update site: %d %s", update.status, update.body)
	}
	if strings.Contains(string(update.body), "google-secret") {
		t.Fatalf("admin response leaks secret: %s", update.body)
	}
	if !strings.Contains(string(update.body), `"has_client_secret":true`) {
		t.Fatalf("admin response missing secret flag: %s", update.body)
	}

	public = owner.get(t, "/api/v1/auth/providers")
	if !strings.Contains(string(public.body), `"id":"google"`) {
		t.Fatalf("public providers body=%s", public.body)
	}
	begin := owner.get(t, "/api/v1/auth/oauth/google")
	if begin.status != http.StatusFound {
		t.Fatalf("oauth begin: %d %s", begin.status, begin.body)
	}
	if !strings.HasPrefix(begin.header.Get("Location"), "https://accounts.google.com/") {
		t.Fatalf("oauth location=%q", begin.header.Get("Location"))
	}
	callback := owner.get(t, "/api/v1/auth/oauth/google/callback?state=wrong&code=x")
	if callback.status != http.StatusFound ||
		!strings.Contains(callback.header.Get("Location"), "oauth_error=invalid_state") {
		t.Fatalf("oauth callback: %d %q", callback.status, callback.header.Get("Location"))
	}

	guest := h.client()
	created := guest.post(t, "/api/v1/auth/register", map[string]any{
		"username": "siti", "display_name": "Siti", "password": testPassword,
	})
	if created.status != http.StatusCreated {
		t.Fatalf("register: %d %s", created.status, created.body)
	}
	if me := guest.get(t, "/api/v1/me"); me.status != http.StatusOK {
		t.Fatalf("me after register: %d %s", me.status, me.body)
	}
	if denied := guest.get(t, "/api/v1/admin/site"); denied.status != http.StatusForbidden {
		t.Fatalf("non-admin site settings: %d %s", denied.status, denied.body)
	}
}
