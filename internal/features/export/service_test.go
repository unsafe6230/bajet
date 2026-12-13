package export

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"bajet/internal/platform/database"
)

var moneyPattern = regexp.MustCompile(`^-?\d+\.\d{2}$`)

func fixture(t *testing.T) (*Service, *database.DB, string) {
	t.Helper()
	dataDir := t.TempDir()
	db, err := database.OpenFile(filepath.Join(dataDir, "bajet.db"), true)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	seedExport(t, db, 3)
	now := func() time.Time { return time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC) }
	return NewService(db.DB, "test", now), db, "bud_export"
}

func seedExport(t *testing.T, db *database.DB, transactions int) {
	t.Helper()
	statements := []string{
		`INSERT INTO users (public_id, username, display_name, password_hash, is_admin, created_at, updated_at)
		 VALUES ('usr_export', 'demo', 'Budi', 'x', 1, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		`INSERT INTO budgets (public_id, name, currency, timezone, first_month, created_by, created_at, updated_at)
		 VALUES ('bud_export', 'Rumah Ekspor', 'IDR', 'Asia/Jakarta', '2026-01', 1, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		`INSERT INTO accounts (public_id, budget_id, name, kind, opening_balance_minor, created_at, updated_at)
		 VALUES ('acc_bca', 1, 'BCA', 'checking', 800000000, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		`INSERT INTO category_groups (public_id, budget_id, name, sort_order, created_at, updated_at)
		 VALUES ('grp_home', 1, 'Rumah', 0, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		`INSERT INTO categories (public_id, budget_id, group_id, name, sort_order, created_at, updated_at)
		 VALUES ('cat_rent', 1, 1, 'Sewa', 0, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		`INSERT INTO payees (public_id, budget_id, name, created_at, updated_at)
		 VALUES ('pay_kos', 1, 'Kos', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		`INSERT INTO budget_assignments (budget_id, month, category_id, amount_minor, updated_at)
		 VALUES (1, '2026-01', 1, 250000000, '2026-01-01T00:00:00Z')`,
		`INSERT INTO category_targets (category_id, cadence, behavior, amount_minor, created_at, updated_at)
		 VALUES (1, 'monthly', 'set_aside', 100000000, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	seedTransactions(t, db, transactions)
}

func seedTransactions(t *testing.T, db *database.DB, transactions int) {
	t.Helper()
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	for index := 0; index < transactions; index++ {
		_, err := tx.Exec(
			`INSERT INTO transactions (public_id, budget_id, account_id, payee_id, category_id, occurred_on, amount_minor, memo, state, source, created_at, updated_at)
			 VALUES (?, 1, 1, 1, 1, '2026-01-02', ?, 'baris', 'cleared', 'manual', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
			fmt.Sprintf("txn_%05d", index),
			-12345-index,
		)
		if err != nil {
			t.Fatalf("seed transaction %d: %v", index, err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}
}

func readZip(t *testing.T, data []byte) map[string][][]string {
	t.Helper()
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("zip: %v", err)
	}
	files := make(map[string][][]string, len(reader.File))
	for _, file := range reader.File {
		handle, err := file.Open()
		if err != nil {
			t.Fatalf("open %s: %v", file.Name, err)
		}
		reader := csv.NewReader(handle)
		reader.FieldsPerRecord = -1
		records, err := reader.ReadAll()
		_ = handle.Close()
		if err != nil {
			t.Fatalf("read %s: %v", file.Name, err)
		}
		files[file.Name] = records
	}
	return files
}

func TestCSVHeadersAndRowCountsMatchDatabase(t *testing.T) {
	service, db, budget := fixture(t)
	var output bytes.Buffer
	if err := service.WriteCSV(context.Background(), budget, &output); err != nil {
		t.Fatalf("write csv: %v", err)
	}
	files := readZip(t, output.Bytes())
	counts := map[string]string{
		"accounts.csv":     "SELECT COUNT(*) FROM accounts WHERE budget_id = 1",
		"categories.csv":   "SELECT COUNT(*) FROM categories WHERE budget_id = 1",
		"payees.csv":       "SELECT COUNT(*) FROM payees WHERE budget_id = 1",
		"transactions.csv": "SELECT COUNT(*) FROM transactions WHERE budget_id = 1",
		"splits.csv":       "SELECT COUNT(*) FROM transaction_splits WHERE budget_id = 1",
		"assignments.csv":  "SELECT COUNT(*) FROM budget_assignments WHERE budget_id = 1",
		"targets.csv":      "SELECT COUNT(*) FROM category_targets t JOIN categories c ON c.id = t.category_id WHERE c.budget_id = 1",
		"imports.csv":      "SELECT COUNT(*) FROM statement_imports WHERE budget_id = 1",
		"import_rows.csv":  "SELECT COUNT(*) FROM statement_rows r JOIN statement_imports i ON i.id = r.import_id WHERE i.budget_id = 1",
	}
	for name, query := range counts {
		var expected int
		if err := db.QueryRow(query).Scan(&expected); err != nil {
			t.Fatalf("count %s: %v", name, err)
		}
		records, ok := files[name]
		if !ok {
			t.Fatalf("%s missing from zip", name)
		}
		if len(records)-1 != expected {
			t.Fatalf("%s rows=%d want %d", name, len(records)-1, expected)
		}
		if len(records[0]) == 0 {
			t.Fatalf("%s has no header", name)
		}
	}
	if !strings.Contains(string(files["README.txt"][0][0]), "bajet export") {
		t.Fatalf("README missing title: %v", files["README.txt"])
	}
}

func TestCSVMoneyIsAlwaysDecimalString(t *testing.T) {
	service, _, budget := fixture(t)
	var output bytes.Buffer
	if err := service.WriteCSV(context.Background(), budget, &output); err != nil {
		t.Fatalf("write csv: %v", err)
	}
	files := readZip(t, output.Bytes())
	checks := map[string]int{"accounts.csv": 3, "transactions.csv": 5, "assignments.csv": 2}
	for name, column := range checks {
		for _, record := range files[name][1:] {
			if !moneyPattern.MatchString(record[column]) {
				t.Fatalf("%s money %q does not match", name, record[column])
			}
		}
	}
}

func TestJSONStreamsFiveThousandTransactions(t *testing.T) {
	service, db, budget := fixture(t)
	if _, err := db.Exec("DELETE FROM transactions"); err != nil {
		t.Fatalf("clear transactions: %v", err)
	}
	seedTransactions(t, db, 5000)
	var output bytes.Buffer
	if err := service.WriteJSON(context.Background(), budget, &output); err != nil {
		t.Fatalf("write json: %v", err)
	}
	decoded := map[string]json.RawMessage{}
	if err := json.Unmarshal(output.Bytes(), &decoded); err != nil {
		t.Fatalf("json invalid: %v", err)
	}
	var transactions []Transaction
	if err := json.Unmarshal(decoded["transactions"], &transactions); err != nil {
		t.Fatalf("transactions: %v", err)
	}
	if len(transactions) != 5000 {
		t.Fatalf("transactions=%d want 5000", len(transactions))
	}
	if !moneyPattern.MatchString(transactions[0].Amount) {
		t.Fatalf("amount=%q", transactions[0].Amount)
	}
}

func TestExportPathHasNoFloat64(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") ||
			strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		body, err := os.ReadFile(entry.Name())
		if err != nil {
			t.Fatalf("read %s: %v", entry.Name(), err)
		}
		if strings.Contains(string(body), "float64") {
			t.Fatalf("%s contains float64", entry.Name())
		}
	}
}
