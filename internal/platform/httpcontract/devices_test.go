package httpcontract_test

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

type pairingView struct {
	Code      string   `json:"code"`
	ExpiresAt string   `json:"expires_at"`
	Scopes    []string `json:"scopes"`
}

type claimView struct {
	Token  string `json:"token"`
	Device struct {
		PublicID string `json:"public_id"`
	} `json:"device"`
	User struct {
		Username string `json:"username"`
	} `json:"user"`
	Budget struct {
		PublicID string `json:"public_id"`
	} `json:"budget"`
	Scopes []string `json:"scopes"`
}

func createPairing(t *testing.T, c *client, platform string, scopes []string) pairingView {
	t.Helper()
	body := map[string]any{"platform": platform, "label": "Laptop uji"}
	if len(scopes) > 0 {
		body["scopes"] = scopes
	}
	request, response := c.do(t, http.MethodPost, "/api/v1/device-pairings", body, nil)
	if response.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(response.Body)
		t.Fatalf("create pairing status=%d body=%s", response.StatusCode, raw)
	}
	c.check(t, request, response)
	var created pairingView
	decode(t, response, &created)
	if len(created.Code) != 6 || created.ExpiresAt == "" {
		t.Fatalf("pairing=%+v", created)
	}
	return created
}

func claimPairing(t *testing.T, c *client, code string) (*http.Request, *http.Response, claimView) {
	t.Helper()
	request, response := c.do(t, http.MethodPost, "/api/v1/device-pairings/claim", map[string]any{
		"code": code, "device_name": "Laptop uji",
	}, nil)
	var claimed claimView
	if response.StatusCode == http.StatusOK {
		decode(t, response, &claimed)
	}
	return request, response, claimed
}

func TestPairingClaimCreatesAUsableToken(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.ledger(t)
	created := createPairing(t, ledger.client, "desktop", nil)

	var stored string
	if err := fixture.db.QueryRow(
		`SELECT code_hash FROM device_pairings WHERE user_id = 1`,
	).Scan(&stored); err != nil {
		t.Fatalf("read hash: %v", err)
	}
	if stored == created.Code {
		t.Fatal("pairing code was stored in plaintext")
	}

	device := fixture.client()
	request, response, claimed := claimPairing(t, device, created.Code)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("claim status=%d", response.StatusCode)
	}
	device.check(t, request, response)
	if claimed.Token == "" || len(claimed.Scopes) != 3 || claimed.User.Username == "" {
		t.Fatalf("claim=%+v", claimed)
	}

	request, response = device.do(t, http.MethodGet, "/api/v1/budgets", nil, map[string]string{
		fiber.HeaderAuthorization: "Bearer " + claimed.Token,
	})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("token budgets status=%d", response.StatusCode)
	}
	device.check(t, request, response)

	request, response, _ = claimPairing(t, fixture.client(), created.Code)
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("second claim status=%d", response.StatusCode)
	}
	device.check(t, request, response)

	request, response = ledger.client.do(t, http.MethodGet, "/api/v1/devices", nil, nil)
	ledger.client.check(t, request, response)
	var devices struct {
		Items []struct {
			Label    string `json:"label"`
			Platform string `json:"platform"`
		} `json:"items"`
	}
	decode(t, response, &devices)
	if len(devices.Items) != 1 || devices.Items[0].Label != "Laptop uji" {
		t.Fatalf("devices=%+v", devices.Items)
	}
}

func TestPairingExpiredAndLockedResponses(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.ledger(t)
	created := createPairing(t, ledger.client, "mobile", nil)
	if _, err := fixture.db.Exec(
		`UPDATE device_pairings SET expires_at = '2020-01-01T00:00:00Z' WHERE user_id = 1`,
	); err != nil {
		t.Fatalf("expire pairing: %v", err)
	}
	device := fixture.client()
	request, response, _ := claimPairing(t, device, created.Code)
	if response.StatusCode != http.StatusGone {
		t.Fatalf("expired status=%d", response.StatusCode)
	}
	device.check(t, request, response)

	lockedFixture := newFixture(t, false)
	lockedLedger := lockedFixture.ledger(t)
	_ = lockedLedger
	locked := lockedFixture.client()
	for attempt := 1; attempt <= 5; attempt++ {
		request, response, _ = claimPairing(t, locked, "000000")
		if response.StatusCode != http.StatusUnauthorized {
			t.Fatalf("attempt %d status=%d", attempt, response.StatusCode)
		}
		locked.check(t, request, response)
	}
	request, response, _ = claimPairing(t, locked, "000000")
	if response.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("sixth attempt status=%d", response.StatusCode)
	}
	locked.check(t, request, response)
}

func TestScopesLimitTokenWrites(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.ledger(t)

	readPairing := createPairing(t, ledger.client, "desktop", []string{"budget:read"})
	reader := fixture.client()
	_, response, read := claimPairing(t, reader, readPairing.Code)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("read claim status=%d", response.StatusCode)
	}
	auth := map[string]string{fiber.HeaderAuthorization: "Bearer " + read.Token}
	request, response := reader.do(t, http.MethodGet,
		"/api/v1/budgets/"+ledger.budgetID+"/transactions", nil, auth)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("read transactions status=%d", response.StatusCode)
	}
	reader.check(t, request, response)

	request, response = reader.do(t, http.MethodDelete,
		"/api/v1/budgets/"+ledger.budgetID+"/transactions/trx_tidak_ada", nil, auth)
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("write with read scope status=%d", response.StatusCode)
	}
	reader.check(t, request, response)
	var problem struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	decode(t, response, &problem)
	if problem.Error.Code != "insufficient_scope" {
		t.Fatalf("error code=%q", problem.Error.Code)
	}

	importPairing := createPairing(t, ledger.client, "mobile", []string{"import:write"})
	importer := fixture.client()
	_, response, imported := claimPairing(t, importer, importPairing.Code)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("import claim status=%d", response.StatusCode)
	}
	data := readCorpus(t, "bca/1350672202Oct2026 GALERI.pdf")
	request, response = importer.multipart(t, "/api/v1/imports", map[string]string{
		"account_id": ledger.account,
	}, "bca.pdf", data, map[string]string{
		fiber.HeaderAuthorization: "Bearer " + imported.Token,
	})
	if response.StatusCode != http.StatusAccepted {
		t.Fatalf("import upload status=%d", response.StatusCode)
	}
	importer.check(t, request, response)

	request, response = importer.do(t, http.MethodPost,
		"/api/v1/budgets/"+ledger.budgetID+"/transactions", map[string]any{
			"account_public_id": ledger.account, "occurred_on": "2026-08-02",
			"amount": "-1.00", "memo": "x",
		}, map[string]string{fiber.HeaderAuthorization: "Bearer " + imported.Token})
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("transaction with import scope status=%d", response.StatusCode)
	}
	importer.check(t, request, response)
}

func TestRotateRevokeAndAuditList(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.ledger(t)
	pairing := createPairing(t, ledger.client, "desktop", nil)
	device := fixture.client()
	_, response, claimed := claimPairing(t, device, pairing.Code)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("claim status=%d", response.StatusCode)
	}

	request, response := ledger.client.do(t, http.MethodGet, "/api/v1/devices", nil, nil)
	ledger.client.check(t, request, response)
	var list struct {
		Items []struct {
			PublicID string `json:"public_id"`
		} `json:"items"`
	}
	decode(t, response, &list)
	if len(list.Items) != 1 {
		t.Fatalf("devices=%+v", list.Items)
	}
	deviceID := list.Items[0].PublicID

	request, response = ledger.client.do(t, http.MethodPost,
		"/api/v1/devices/"+deviceID+"/rotate", map[string]any{}, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("rotate status=%d", response.StatusCode)
	}
	ledger.client.check(t, request, response)
	var rotated claimView
	decode(t, response, &rotated)
	if rotated.Token == "" || rotated.Token == claimed.Token {
		t.Fatal("rotate must return a new token")
	}

	request, response = device.do(t, http.MethodGet, "/api/v1/me", nil, map[string]string{
		fiber.HeaderAuthorization: "Bearer " + claimed.Token,
	})
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("old token status=%d", response.StatusCode)
	}
	device.check(t, request, response)

	request, response = device.do(t, http.MethodGet, "/api/v1/me", nil, map[string]string{
		fiber.HeaderAuthorization: "Bearer " + rotated.Token,
	})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("new token status=%d", response.StatusCode)
	}
	device.check(t, request, response)

	request, response = ledger.client.do(t, http.MethodPost,
		"/api/v1/devices/"+deviceID+"/rotate", map[string]any{}, nil)
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("double rotate status=%d", response.StatusCode)
	}
	ledger.client.check(t, request, response)

	request, response = ledger.client.do(t, http.MethodDelete,
		"/api/v1/devices/"+rotated.Device.PublicID, nil, nil)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("revoke status=%d", response.StatusCode)
	}
	ledger.client.check(t, request, response)

	request, response = device.do(t, http.MethodGet, "/api/v1/me", nil, map[string]string{
		fiber.HeaderAuthorization: "Bearer " + rotated.Token,
	})
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("revoked token status=%d", response.StatusCode)
	}
	device.check(t, request, response)

	request, response = ledger.client.do(t, http.MethodGet,
		"/api/v1/audit?page=1&per_page=10&action=device.paired", nil, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("audit status=%d", response.StatusCode)
	}
	ledger.client.check(t, request, response)
	var audit struct {
		Items []struct {
			Action string `json:"action"`
			Device string `json:"device"`
		} `json:"items"`
		Page struct {
			Total int64 `json:"total"`
		} `json:"page"`
	}
	decode(t, response, &audit)
	if len(audit.Items) == 0 || audit.Items[0].Action != "device.paired" {
		t.Fatalf("audit=%+v", audit)
	}

	request, response = device.do(t, http.MethodGet, "/api/v1/audit", nil, map[string]string{
		fiber.HeaderAuthorization: "Bearer " + rotated.Token,
	})
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("token audit status=%d", response.StatusCode)
	}
	device.check(t, request, response)
}

func TestDeviceTokenCanRevokeItself(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.ledger(t)
	pairing := createPairing(t, ledger.client, "mobile", nil)
	device := fixture.client()
	_, response, claimed := claimPairing(t, device, pairing.Code)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("claim status=%d", response.StatusCode)
	}
	if claimed.Device.PublicID == "" {
		t.Fatal("claim must return the device public id")
	}
	auth := map[string]string{fiber.HeaderAuthorization: "Bearer " + claimed.Token}
	request, response := device.do(t, http.MethodDelete,
		"/api/v1/devices/"+claimed.Device.PublicID, nil, auth)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("self revoke status=%d", response.StatusCode)
	}
	device.check(t, request, response)

	request, response = device.do(t, http.MethodGet, "/api/v1/me", nil, auth)
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("revoked token status=%d", response.StatusCode)
	}
	device.check(t, request, response)
}

func TestDeviceAndAuditEndpointsRejectBearerToken(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.ledger(t)
	pairing := createPairing(t, ledger.client, "desktop", nil)
	device := fixture.client()
	_, response, claimed := claimPairing(t, device, pairing.Code)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("claim status=%d", response.StatusCode)
	}
	auth := map[string]string{fiber.HeaderAuthorization: "Bearer " + claimed.Token}
	for _, path := range []string{"/api/v1/devices", "/api/v1/audit", "/api/v1/device-pairings"} {
		request, response := device.do(t, http.MethodGet, path, nil, auth)
		if response.StatusCode != http.StatusForbidden {
			t.Fatalf("%s with bearer status=%d", path, response.StatusCode)
		}
		device.check(t, request, response)
		var problem struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		decode(t, response, &problem)
		if problem.Error.Code != "session_required" {
			t.Fatalf("%s error code=%q", path, problem.Error.Code)
		}
	}
}

func TestAuditRecordsLoginFailuresWithoutSecrets(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.ledger(t)
	request, response := ledger.client.do(t, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "budi", "password": testPassword,
	}, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("login status=%d", response.StatusCode)
	}
	ledger.client.check(t, request, response)
	ledger.client.do(t, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "budi", "password": "kata-sandi-salah",
	}, nil)
	request, response = ledger.client.do(t, http.MethodGet, "/api/v1/audit", nil, nil)
	ledger.client.check(t, request, response)
	var audit struct {
		Items []struct {
			Action string `json:"action"`
			Detail string `json:"detail"`
		} `json:"items"`
	}
	decode(t, response, &audit)
	if len(audit.Items) == 0 {
		t.Fatal("audit is empty")
	}
	actions := make(map[string]bool, len(audit.Items))
	for _, item := range audit.Items {
		actions[item.Action] = true
	}
	if !actions["auth.login"] || !actions["auth.login_failed"] {
		t.Fatalf("actions=%v", actions)
	}
	raw, err := json.Marshal(audit.Items)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	for _, secret := range []string{"kata-sandi-salah", testPassword, "bjt_"} {
		if contains(string(raw), secret) {
			t.Fatalf("audit leaks %q: %s", secret, raw)
		}
	}
}

func contains(haystack, needle string) bool {
	return len(needle) > 0 && len(haystack) >= len(needle) &&
		indexOf(haystack, needle) >= 0
}

func indexOf(haystack, needle string) int {
	for index := 0; index+len(needle) <= len(haystack); index++ {
		if haystack[index:index+len(needle)] == needle {
			return index
		}
	}
	return -1
}

var (
	_ = io.Discard
	_ = time.Now
)
