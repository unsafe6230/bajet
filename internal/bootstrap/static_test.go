package bootstrap_test

import (
	"bytes"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

func TestEmbeddedSPAServesIndexAndHashedAssets(t *testing.T) {
	h := newHarness(t)
	c := h.client()
	index := c.get(t, "/")
	if index.status != http.StatusOK {
		t.Fatalf("GET / status=%d body=%s", index.status, index.body)
	}
	if !bytes.Contains(index.body, []byte(`<div id="app">`)) {
		t.Fatalf("GET / did not serve index.html: %s", index.body)
	}
	if got := index.header.Get("Cache-Control"); got != "no-cache" {
		t.Fatalf("index cache-control=%q want %q", got, "no-cache")
	}
	asset := regexp.MustCompile(`/assets/[A-Za-z0-9._-]+\.js`).FindString(string(index.body))
	if asset == "" {
		t.Fatal("index.html has no built JS asset")
	}
	script := c.get(t, asset)
	if script.status != http.StatusOK {
		t.Fatalf("GET %s status=%d", asset, script.status)
	}
	if got := script.header.Get("Content-Type"); !strings.Contains(got, "javascript") {
		t.Fatalf("asset content-type=%q want javascript", got)
	}
	if got := script.header.Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Fatalf("asset cache-control=%q want %q", got, "public, max-age=31536000, immutable")
	}
	for _, path := range []string{"/some/client/route", "/login", "/budget/2026-12"} {
		route := c.get(t, path)
		if route.status != http.StatusNotFound {
			t.Fatalf("unknown path %s status=%d want 404", path, route.status)
		}
	}
	indexHTML := c.get(t, "/index.html")
	if indexHTML.status != http.StatusOK ||
		!bytes.Contains(indexHTML.body, []byte(`<div id="app">`)) {
		t.Fatalf("GET /index.html status=%d body=%s", indexHTML.status, indexHTML.body)
	}
	missing := c.get(t, "/assets/missing-file.js")
	if missing.status != http.StatusNotFound {
		t.Fatalf("missing asset status=%d want 404", missing.status)
	}
	manifest := c.get(t, "/manifest.webmanifest")
	if manifest.status != http.StatusOK ||
		!strings.Contains(manifest.header.Get("Content-Type"), "manifest+json") {
		t.Fatalf(
			"manifest status=%d content-type=%q",
			manifest.status,
			manifest.header.Get("Content-Type"),
		)
	}
	if !bytes.Contains(manifest.body, []byte(`"icons"`)) {
		t.Fatalf("manifest missing icons: %s", manifest.body)
	}
	if !bytes.Contains(index.body, []byte(`rel="manifest"`)) {
		t.Fatalf("index.html missing manifest link: %s", index.body)
	}
	api := c.get(t, "/api/v1/does-not-exist")
	if api.status != http.StatusNotFound || !bytes.Contains(api.body, []byte(`not_found`)) {
		t.Fatalf("unknown API status=%d body=%s", api.status, api.body)
	}
}
