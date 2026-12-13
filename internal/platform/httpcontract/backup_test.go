package httpcontract_test

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/gofiber/fiber/v3"
)

type backupFileView struct {
	Filename  string `json:"filename"`
	SizeBytes int64  `json:"size_bytes"`
	CreatedAt string `json:"created_at"`
}

type backupStatusView struct {
	DatabaseBytes   int64            `json:"database_bytes"`
	AttachmentCount int64            `json:"attachment_count"`
	AttachmentBytes int64            `json:"attachment_bytes"`
	SchemaVersion   int64            `json:"schema_version"`
	Running         bool             `json:"running"`
	LastBackupAt    string           `json:"last_backup_at"`
	Backups         []backupFileView `json:"backups"`
}

func TestBackupLifecycleMatchesSpec(t *testing.T) {
	fixture := newFixture(t, false)
	c := fixture.client()
	c.seed(t)

	request, response := c.do(t, http.MethodGet, "/api/v1/backup", nil, nil)
	c.check(t, request, response)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status=%d", response.StatusCode)
	}
	var status backupStatusView
	decode(t, response, &status)
	if status.SchemaVersion == 0 || len(status.Backups) != 0 {
		t.Fatalf("initial status=%+v", status)
	}

	request, response = c.do(t, http.MethodPost, "/api/v1/backup", nil, nil)
	c.check(t, request, response)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create status=%d", response.StatusCode)
	}
	var created backupFileView
	decode(t, response, &created)
	if created.Filename == "" || created.SizeBytes == 0 {
		t.Fatalf("created=%+v", created)
	}

	request, response = c.do(t, http.MethodGet, "/api/v1/backup/"+created.Filename, nil, nil)
	c.check(t, request, response)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("download status=%d", response.StatusCode)
	}

	request, response = c.do(t, http.MethodGet, "/api/v1/backup", nil, nil)
	c.check(t, request, response)
	decode(t, response, &status)
	if len(status.Backups) != 1 || status.LastBackupAt == "" {
		t.Fatalf("after backup status=%+v", status)
	}

	request, response = c.do(t, http.MethodDelete, "/api/v1/backup/"+created.Filename, nil, nil)
	c.check(t, request, response)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status=%d", response.StatusCode)
	}
}

func TestBackupConflictAndPathValidation(t *testing.T) {
	fixture := newFixture(t, false)
	c := fixture.client()
	c.seed(t)

	release, ok := fixture.backup.Begin()
	if !ok {
		t.Fatal("backup slot must be free")
	}
	defer release()
	request, response := c.do(t, http.MethodPost, "/api/v1/backup", nil, nil)
	c.check(t, request, response)
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("status=%d want 409", response.StatusCode)
	}
	var envelope struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	decode(t, response, &envelope)
	if envelope.Error.Code != "backup_running" {
		t.Fatalf("code=%q", envelope.Error.Code)
	}

	_, response = c.do(t, http.MethodGet, "/api/v1/backup/bajet.db", nil, nil)
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid name status=%d want 400", response.StatusCode)
	}
	_, response = c.do(t, http.MethodGet, "/api/v1/backup/..%2F..%2Fetc%2Fpasswd", nil, nil)
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("traversal status=%d want 400", response.StatusCode)
	}

	request, response = c.do(
		t, http.MethodGet, "/api/v1/backup/bajet-backup-20260101-000000.tar.gz", nil, nil,
	)
	c.check(t, request, response)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("missing status=%d want 404", response.StatusCode)
	}
}

func TestBackupPruneKeepsNewest(t *testing.T) {
	fixture := newFixture(t, false)
	c := fixture.client()
	c.seed(t)
	dir := filepath.Join(fixture.dataDir, "backups")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	names := []string{
		"bajet-backup-20260101-010101.tar.gz",
		"bajet-backup-20260102-010101.tar.gz",
		"bajet-backup-20260103-010101.tar.gz",
	}
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o640); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	request, response := c.do(
		t,
		http.MethodPost,
		"/api/v1/backup/prune",
		map[string]any{"keep": 1},
		nil,
	)
	c.check(t, request, response)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("prune status=%d", response.StatusCode)
	}
	var result struct {
		Removed []backupFileView `json:"removed"`
		Keep    int              `json:"keep"`
	}
	decode(t, response, &result)
	if result.Keep != 1 || len(result.Removed) != 2 {
		t.Fatalf("prune=%+v", result)
	}
	remaining, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	if len(remaining) != 1 || remaining[0].Name() != names[2] {
		t.Fatalf("remaining=%v", remaining)
	}
}

func TestExportMatchesSpec(t *testing.T) {
	fixture := newFixture(t, false)
	c := fixture.client()
	c.seed(t)

	for _, format := range []string{"json", "csv"} {
		request, response := c.do(t, http.MethodGet, "/api/v1/export?format="+format, nil, nil)
		c.check(t, request, response)
		if response.StatusCode != http.StatusOK {
			t.Fatalf("%s status=%d", format, response.StatusCode)
		}
		switch format {
		case "json":
			payload := map[string]json.RawMessage{}
			decode(t, response, &payload)
			if _, ok := payload["budget"]; !ok {
				t.Fatalf("json export has no budget")
			}
		default:
			if response.Header.Get(fiber.HeaderContentType) != "application/zip" {
				t.Fatalf("content-type=%q", response.Header.Get(fiber.HeaderContentType))
			}
		}
	}
}
