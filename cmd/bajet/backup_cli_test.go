package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"bajet/internal/platform/database"
)

func runWithDataDir(t *testing.T, binary, dataDir, stdin string, args ...string) (string, string) {
	t.Helper()
	command := exec.Command(binary, args...)
	command.Env = append(os.Environ(), "APP_ENV=test", "APP_DATA_DIR="+dataDir, "LOG_LEVEL=error")
	command.Stdin = strings.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		t.Fatalf("%v: %v\n%s", args, err, stderr.String())
	}
	return stdout.String(), stderr.String()
}

func fileDigest(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

func queryRows(t *testing.T, dbPath, query string) []string {
	t.Helper()
	db, err := database.OpenFile(dbPath, false)
	if err != nil {
		t.Fatalf("open %s: %v", dbPath, err)
	}
	defer func() { _ = db.Close() }()
	rows, err := db.Query(query)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer func() { _ = rows.Close() }()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatalf("columns: %v", err)
	}
	values := make([]any, len(columns))
	pointers := make([]any, len(columns))
	for index := range values {
		pointers[index] = &values[index]
	}
	result := make([]string, 0)
	for rows.Next() {
		if err := rows.Scan(pointers...); err != nil {
			t.Fatalf("scan: %v", err)
		}
		parts := make([]string, len(values))
		for index, value := range values {
			parts[index] = fmt.Sprint(value)
		}
		result = append(result, strings.Join(parts, "|"))
	}
	return result
}

func TestCLIBackupRestoreRoundTrip(t *testing.T) {
	binary, _ := buildCLI(t)
	source := filepath.Join(t.TempDir(), "source")
	runWithDataDir(t, binary, source, "", "demo", "seed", "--data-dir", source)

	attachmentDir := filepath.Join(source, "attachments")
	if err := os.MkdirAll(attachmentDir, 0o750); err != nil {
		t.Fatalf("attachments: %v", err)
	}
	first := filepath.Join(attachmentDir, "satu.pdf")
	second := filepath.Join(attachmentDir, "dua.pdf")
	if err := os.WriteFile(first, []byte("%PDF-1.4 satu"), 0o640); err != nil {
		t.Fatalf("write first: %v", err)
	}
	if err := os.WriteFile(second, []byte("%PDF-1.4 dua"), 0o640); err != nil {
		t.Fatalf("write second: %v", err)
	}

	archive := filepath.Join(t.TempDir(), "bajet-backup.tar.gz")
	stdout, _ := runWithDataDir(t, binary, source, "", "backup", "--out", archive)
	if !strings.Contains(stdout, "bajet-backup.tar.gz") {
		t.Fatalf("backup stdout=%q", stdout)
	}
	if _, err := os.Stat(archive); err != nil {
		t.Fatalf("archive: %v", err)
	}

	target := filepath.Join(t.TempDir(), "target")
	stdout, _ = runWithDataDir(
		t,
		binary,
		source,
		"",
		"restore",
		"--from",
		archive,
		"--data-dir",
		target,
	)
	if !strings.Contains(stdout, "transactions=") {
		t.Fatalf("restore stdout=%q", stdout)
	}

	sourceDB := filepath.Join(source, "bajet.db")
	targetDB := filepath.Join(target, "bajet.db")
	for _, table := range []string{"transactions", "accounts", "categories", "budget_assignments", "statement_imports"} {
		query := "SELECT COUNT(*) FROM " + table
		sourceCount := queryRows(t, sourceDB, query)
		targetCount := queryRows(t, targetDB, query)
		if strings.Join(sourceCount, ",") != strings.Join(targetCount, ",") {
			t.Fatalf("%s source=%v target=%v", table, sourceCount, targetCount)
		}
	}

	transactionQuery := `SELECT public_id, account_id, category_id, occurred_on, amount_minor, memo, state
		FROM transactions ORDER BY id`
	if strings.Join(queryRows(t, sourceDB, transactionQuery), "\n") !=
		strings.Join(queryRows(t, targetDB, transactionQuery), "\n") {
		t.Fatal("transactions differ after restore")
	}
	assignmentQuery := `SELECT budget_id, month, category_id, amount_minor
		FROM budget_assignments ORDER BY month, category_id`
	if strings.Join(queryRows(t, sourceDB, assignmentQuery), "\n") !=
		strings.Join(queryRows(t, targetDB, assignmentQuery), "\n") {
		t.Fatal("assignments differ after restore")
	}
	for _, name := range []string{"satu.pdf", "dua.pdf"} {
		before := fileDigest(t, filepath.Join(source, "attachments", name))
		after := fileDigest(t, filepath.Join(target, "attachments", name))
		if before != after {
			t.Fatalf("%s sha256 %s != %s", name, before, after)
		}
	}
}
