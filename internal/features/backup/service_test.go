package backup

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"bajet/internal/platform/database"
)

func testService(t *testing.T) (*Service, *database.DB, string) {
	t.Helper()
	dataDir := t.TempDir()
	path := filepath.Join(dataDir, "bajet.db")
	db, err := database.OpenFile(path, true)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	now := func() time.Time { return time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC) }
	service := NewService(Options{
		DB: db.DB, DBPath: path, DataDir: dataDir,
		BackupsDir: filepath.Join(dataDir, "backups"), Version: "test", Now: now,
	})
	return service, db, dataDir
}

func seedLedger(t *testing.T, db *database.DB, dataDir string) {
	t.Helper()
	statements := []string{
		`INSERT INTO users (public_id, username, display_name, password_hash, is_admin, created_at, updated_at)
		 VALUES ('usr_demo', 'demo', 'Budi', 'x', 1, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		`INSERT INTO budgets (public_id, name, currency, timezone, first_month, created_by, created_at, updated_at)
		 VALUES ('bud_demo', 'Rumah', 'IDR', 'Asia/Jakarta', '2026-01', 1, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		`INSERT INTO accounts (public_id, budget_id, name, kind, opening_balance_minor, created_at, updated_at)
		 VALUES ('acc_bca', 1, 'BCA', 'checking', 800000000, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		`INSERT INTO category_groups (public_id, budget_id, name, sort_order, created_at, updated_at)
		 VALUES ('grp_home', 1, 'Rumah', 0, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		`INSERT INTO categories (public_id, budget_id, group_id, name, sort_order, created_at, updated_at)
		 VALUES ('cat_rent', 1, 1, 'Sewa', 0, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		`INSERT INTO transactions (public_id, budget_id, account_id, category_id, occurred_on, amount_minor, memo, state, source, created_at, updated_at)
		 VALUES ('txn_rent', 1, 1, 1, '2026-01-02', -250000000, 'Sewa', 'cleared', 'manual', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		`INSERT INTO budget_assignments (budget_id, month, category_id, amount_minor, updated_at)
		 VALUES (1, '2026-01', 1, 250000000, '2026-01-01T00:00:00Z')`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dataDir, "attachments"), 0o750); err != nil {
		t.Fatalf("attachments dir: %v", err)
	}
	if err := os.WriteFile(
		filepath.Join(dataDir, "attachments", "statement.pdf"),
		[]byte("%PDF-1.4 fixture"),
		0o640,
	); err != nil {
		t.Fatalf("attachment: %v", err)
	}
}

func makeBackup(t *testing.T, service *Service) string {
	t.Helper()
	file, err := service.Start(context.Background(), Actor{})
	if err != nil {
		t.Fatalf("backup: %v", err)
	}
	return filepath.Join(service.backupsDir, file.Filename)
}

func rewriteManifest(t *testing.T, archive string, mutate func(*Manifest)) {
	t.Helper()
	handle, err := os.Open(archive)
	if err != nil {
		t.Fatalf("open archive: %v", err)
	}
	gzipReader, err := gzip.NewReader(handle)
	if err != nil {
		t.Fatalf("gzip: %v", err)
	}
	reader := tar.NewReader(gzipReader)
	entries := make([]struct {
		header  *tar.Header
		content []byte
	}, 0)
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("tar: %v", err)
		}
		content, err := io.ReadAll(reader)
		if err != nil {
			t.Fatalf("read entry: %v", err)
		}
		entries = append(entries, struct {
			header  *tar.Header
			content []byte
		}{header: header, content: content})
	}
	_ = handle.Close()
	_ = gzipReader.Close()

	output, err := os.Create(archive)
	if err != nil {
		t.Fatalf("rewrite archive: %v", err)
	}
	writer := gzip.NewWriter(output)
	tarWriter := tar.NewWriter(writer)
	for _, entry := range entries {
		content := entry.content
		if entry.header.Name == manifestEntry {
			manifest := Manifest{}
			if err := json.Unmarshal(content, &manifest); err != nil {
				t.Fatalf("decode manifest: %v", err)
			}
			mutate(&manifest)
			content, err = json.Marshal(manifest)
			if err != nil {
				t.Fatalf("encode manifest: %v", err)
			}
		}
		header := *entry.header
		header.Size = int64(len(content))
		if err := tarWriter.WriteHeader(&header); err != nil {
			t.Fatalf("write header: %v", err)
		}
		if _, err := tarWriter.Write(content); err != nil {
			t.Fatalf("write entry: %v", err)
		}
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatalf("close tar: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close gzip: %v", err)
	}
	if err := output.Close(); err != nil {
		t.Fatalf("close archive: %v", err)
	}
}

func TestRestoreRejectsCorruptChecksumWithoutPartialFiles(t *testing.T) {
	service, db, dataDir := testService(t)
	seedLedger(t, db, dataDir)
	archive := makeBackup(t, service)
	rewriteManifest(t, archive, func(manifest *Manifest) {
		manifest.Entries[0].SHA256 = "deadbeef"
	})
	target := filepath.Join(t.TempDir(), "restored")
	_, err := service.Restore(context.Background(), RestoreOptions{From: archive, DataDir: target})
	if err != ErrManifestMismatch {
		t.Fatalf("err=%v, want ErrManifestMismatch", err)
	}
	if entries, err := os.ReadDir(target); err == nil && len(entries) > 0 {
		t.Fatalf("target must stay empty, got %d entries", len(entries))
	}
	if _, err := os.Stat(target + ".tmp"); !os.IsNotExist(err) {
		t.Fatalf("staging directory was left behind")
	}
}

func TestRestoreRejectsNewerSchema(t *testing.T) {
	service, db, dataDir := testService(t)
	seedLedger(t, db, dataDir)
	archive := makeBackup(t, service)
	rewriteManifest(t, archive, func(manifest *Manifest) {
		manifest.SchemaVersion = 99999999999999
	})
	target := filepath.Join(t.TempDir(), "restored")
	_, err := service.Restore(context.Background(), RestoreOptions{From: archive, DataDir: target})
	if err != ErrSchemaNewer {
		t.Fatalf("err=%v, want ErrSchemaNewer", err)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("target must not be created")
	}
}

func TestRestoreRefusesDataWithoutForce(t *testing.T) {
	service, db, dataDir := testService(t)
	seedLedger(t, db, dataDir)
	archive := makeBackup(t, service)
	target := filepath.Join(t.TempDir(), "restored")
	if err := os.MkdirAll(target, 0o750); err != nil {
		t.Fatalf("target: %v", err)
	}
	marker := filepath.Join(target, "keep.txt")
	if err := os.WriteFile(marker, []byte("keep"), 0o640); err != nil {
		t.Fatalf("marker: %v", err)
	}
	_, err := service.Restore(context.Background(), RestoreOptions{From: archive, DataDir: target})
	if err != ErrTargetNotEmpty {
		t.Fatalf("err=%v, want ErrTargetNotEmpty", err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("existing data must stay: %v", err)
	}
	if _, err := service.Restore(context.Background(), RestoreOptions{
		From: archive, DataDir: target, Force: true,
	}); err != nil {
		t.Fatalf("force restore: %v", err)
	}
	if _, err := os.Stat(filepath.Join(target, "bajet.db")); err != nil {
		t.Fatalf("restored database missing: %v", err)
	}
}

func TestBackupWhileWritingIsConsistent(t *testing.T) {
	service, db, dataDir := testService(t)
	seedLedger(t, db, dataDir)
	started := make(chan struct{})
	var once sync.Once
	var group sync.WaitGroup
	group.Add(1)
	go func() {
		defer group.Done()
		for index := 0; index < 200; index++ {
			_, err := db.Exec(
				`INSERT INTO transactions (public_id, budget_id, account_id, category_id, occurred_on, amount_minor, memo, state, source, created_at, updated_at)
				 VALUES (?, 1, 1, 1, '2026-01-03', -100, 'tulis', 'uncleared', 'manual', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
				"txn_write_"+time.Duration(index).String(),
			)
			if err != nil {
				t.Errorf("concurrent write: %v", err)
				return
			}
			once.Do(func() { close(started) })
		}
	}()
	<-started
	archive := makeBackup(t, service)
	group.Wait()
	snapshot := extractDatabase(t, archive)
	opened, err := database.Open(database.DSN(snapshot))
	if err != nil {
		t.Fatalf("open snapshot: %v", err)
	}
	defer func() { _ = opened.Close() }()
	var integrity string
	if err := opened.QueryRow("PRAGMA integrity_check").Scan(&integrity); err != nil {
		t.Fatalf("integrity_check: %v", err)
	}
	if integrity != "ok" {
		t.Fatalf("integrity_check=%q", integrity)
	}
	var total int
	if err := opened.QueryRow("SELECT COUNT(*) FROM transactions").Scan(&total); err != nil {
		t.Fatalf("count: %v", err)
	}
	if total < 1 {
		t.Fatalf("snapshot has no transactions")
	}
}

func extractDatabase(t *testing.T, archive string) string {
	t.Helper()
	handle, err := os.Open(archive)
	if err != nil {
		t.Fatalf("open archive: %v", err)
	}
	defer func() { _ = handle.Close() }()
	gzipReader, err := gzip.NewReader(handle)
	if err != nil {
		t.Fatalf("gzip: %v", err)
	}
	defer func() { _ = gzipReader.Close() }()
	reader := tar.NewReader(gzipReader)
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("tar: %v", err)
		}
		if header.Name != databaseEntry {
			continue
		}
		path := filepath.Join(t.TempDir(), databaseEntry)
		file, err := os.Create(path)
		if err != nil {
			t.Fatalf("create snapshot: %v", err)
		}
		if _, err := io.Copy(file, reader); err != nil {
			t.Fatalf("copy snapshot: %v", err)
		}
		_ = file.Close()
		return path
	}
	t.Fatalf("archive has no %s", databaseEntry)
	return ""
}
