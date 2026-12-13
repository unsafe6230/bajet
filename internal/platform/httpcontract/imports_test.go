package httpcontract_test

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

func (c *client) multipart(
	t *testing.T,
	path string,
	fields map[string]string,
	filename string,
	data []byte,
	extra ...map[string]string,
) (*http.Request, *http.Response) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for name, value := range fields {
		if err := writer.WriteField(name, value); err != nil {
			t.Fatalf("field %s: %v", name, err)
		}
	}
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("file part: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("file bytes: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("multipart close: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "http://localhost:8080"+path, &body)
	request.Header.Set(fiber.HeaderContentType, writer.FormDataContentType())
	for name, value := range c.cookies {
		request.AddCookie(&http.Cookie{Name: name, Value: value})
	}
	if c.cookies["bajet_csrf"] != "" {
		request.Header.Set("X-CSRF-Token", c.cookies["bajet_csrf"])
	}
	for _, header := range extra {
		for name, value := range header {
			request.Header.Set(name, value)
		}
	}
	response, err := c.fixture.app.Test(request, fiber.TestConfig{Timeout: 30 * time.Second})
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	_ = response.Body.Close()
	response.Body = io.NopCloser(bytes.NewReader(raw))
	for _, cookie := range response.Cookies() {
		c.cookies[cookie.Name] = cookie.Value
	}
	return request, response
}

func readCorpus(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "corpus", name))
	if err != nil {
		t.Fatalf("read corpus: %v", err)
	}
	return data
}

type importView struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

type importSummary struct {
	PublicID string `json:"public_id"`
	Status   string `json:"status"`
	Counts   struct {
		Total int64 `json:"total"`
	} `json:"counts"`
}

func waitImport(t *testing.T, c *client, id string) importSummary {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		request, response := c.do(t, http.MethodGet, "/api/v1/imports/"+id, nil, nil)
		c.check(t, request, response)
		if response.StatusCode != http.StatusOK {
			t.Fatalf("get import status=%d", response.StatusCode)
		}
		var item importSummary
		decode(t, response, &item)
		if item.Status != "parsing" {
			return item
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("import %s still parsing", id)
	return importSummary{}
}

func TestImportUploadReviewCommitAndFileGone(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.ledger(t)
	data := readCorpus(t, "bca/1350672202Oct2026 GALERI.pdf")

	request, response := ledger.client.multipart(t, "/api/v1/imports", map[string]string{
		"account_id": ledger.account,
	}, "bca.pdf", data)
	if response.StatusCode != http.StatusAccepted {
		t.Fatalf("upload status=%d", response.StatusCode)
	}
	ledger.client.check(t, request, response)
	var uploaded importView
	decode(t, response, &uploaded)
	if uploaded.ID == "" || uploaded.Status != "parsing" {
		t.Fatalf("upload=%+v", uploaded)
	}

	item := waitImport(t, ledger.client, uploaded.ID)
	if item.Status != "needs_review" || item.Counts.Total != 104 {
		t.Fatalf("import=%+v", item)
	}

	request, response = ledger.client.do(t, http.MethodGet,
		"/api/v1/imports/"+uploaded.ID+"/rows?per_page=5", nil, nil)
	ledger.client.check(t, request, response)
	var rows struct {
		Items []struct {
			LineNo int64 `json:"line_no"`
		} `json:"items"`
	}
	decode(t, response, &rows)
	if len(rows.Items) < 3 {
		t.Fatalf("rows=%d", len(rows.Items))
	}
	updates := make([]map[string]any, 0, 3)
	for index := 0; index < 3; index++ {
		updates = append(updates, map[string]any{
			"line_no": rows.Items[index].LineNo, "status": "accepted",
			"category_id": ledger.category,
		})
	}
	request, response = ledger.client.do(t, http.MethodPatch,
		"/api/v1/imports/"+uploaded.ID+"/rows", map[string]any{"rows": updates}, nil)
	ledger.client.check(t, request, response)

	request, response = ledger.client.do(t, http.MethodPost,
		"/api/v1/imports/"+uploaded.ID+"/commit", map[string]any{}, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("commit status=%d", response.StatusCode)
	}
	ledger.client.check(t, request, response)
	var result struct {
		Imported int `json:"imported"`
	}
	decode(t, response, &result)
	if result.Imported != 3 {
		t.Fatalf("imported=%d", result.Imported)
	}
	var audited int
	if err := fixture.db.QueryRow(
		`SELECT COUNT(*) FROM audit_events WHERE action = 'import.committed'`,
	).Scan(&audited); err != nil || audited == 0 {
		t.Fatalf("import commit was not audited: count=%d error=%v", audited, err)
	}

	request, response = ledger.client.do(t, http.MethodPost,
		"/api/v1/imports/"+uploaded.ID+"/commit", map[string]any{}, nil)
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("second commit status=%d", response.StatusCode)
	}
	ledger.client.check(t, request, response)

	request, response = ledger.client.do(t, http.MethodGet, "/api/v1/attachments", nil, nil)
	ledger.client.check(t, request, response)
	var attachments struct {
		Items []struct {
			PublicID string `json:"public_id"`
			SHA256   string `json:"sha256"`
		} `json:"items"`
	}
	decode(t, response, &attachments)
	if len(attachments.Items) != 1 {
		t.Fatalf("attachments=%d", len(attachments.Items))
	}
	path := filepath.Join(fixture.dataDir, "attachments", attachments.Items[0].SHA256+".pdf")
	if err := os.Remove(path); err != nil {
		t.Fatalf("remove stored file: %v", err)
	}
	request, response = ledger.client.do(t, http.MethodGet,
		"/api/v1/attachments/"+attachments.Items[0].PublicID+"/file", nil, nil)
	if response.StatusCode != http.StatusGone {
		t.Fatalf("file gone status=%d", response.StatusCode)
	}
	ledger.client.check(t, request, response)

	request, response = ledger.client.do(t, http.MethodDelete,
		"/api/v1/attachments/"+attachments.Items[0].PublicID, nil, nil)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("delete attachment status=%d", response.StatusCode)
	}
	ledger.client.check(t, request, response)
	request, response = ledger.client.do(t, http.MethodGet,
		"/api/v1/attachments/"+attachments.Items[0].PublicID+"/file", nil, nil)
	if response.StatusCode != http.StatusGone {
		t.Fatalf("deleted attachment file status=%d", response.StatusCode)
	}
	ledger.client.check(t, request, response)
}

func TestImportPasswordResponsesMatchSpec(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.ledger(t)
	data := readCorpus(t, "mandiri/DOC-20260519-WA0011..pdf")
	for _, password := range []string{"", "salah"} {
		request, response := ledger.client.multipart(t, "/api/v1/imports", map[string]string{
			"account_id": ledger.account, "password": password,
		}, "mandiri.pdf", data)
		if response.StatusCode != http.StatusUnprocessableEntity {
			t.Fatalf("password %q status=%d", password, response.StatusCode)
		}
		ledger.client.check(t, request, response)
	}
}

func TestImportTooLargeResponseMatchesSpec(t *testing.T) {
	fixture := newFixtureWithImportMax(t, false, 10)
	ledger := fixture.ledger(t)
	large := bytes.Repeat([]byte("P"), 1024)
	request, response := ledger.client.multipart(t, "/api/v1/imports", map[string]string{
		"account_id": ledger.account,
	}, "besar.pdf", large)
	if response.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("large status=%d", response.StatusCode)
	}
	ledger.client.check(t, request, response)
}

func TestImportsNonMemberIs404(t *testing.T) {
	fixture := newFixture(t, true)
	client := fixture.client()
	request, response := client.do(t, http.MethodGet, "/api/v1/imports", nil,
		map[string]string{fiber.HeaderAuthorization: "Bearer " + fixture.token})
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("status=%d", response.StatusCode)
	}
	client.check(t, request, response)
}

var _ = json.Marshal
