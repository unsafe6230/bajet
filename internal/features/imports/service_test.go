package imports

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"bajet/internal/features/transactions"
	"bajet/internal/pkg/log"
	"bajet/internal/platform/database"
)

const corpusRoot = "../../../testdata/corpus"

var fixedNow = func() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }

type testFixture struct {
	service     *Service
	db          *database.DB
	budgetID    int64
	userID      int64
	accountID   int64
	accountPub  string
	categoryID  int64
	categoryPub string
}

func newTestFixture(t *testing.T) testFixture {
	t.Helper()
	db, err := database.OpenFile(filepath.Join(t.TempDir(), "imports.db"), true)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	exec := func(query string) {
		t.Helper()
		if _, err := db.Exec(query); err != nil {
			t.Fatalf("seed: %v\n%s", err, query)
		}
	}
	exec(
		`INSERT INTO users (public_id, username, display_name, password_hash, created_at, updated_at)
	      VALUES ('usr_test', 'test', 'Test', 'x', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
	)
	exec(
		`INSERT INTO budgets (public_id, name, currency, timezone, first_month, created_by, created_at, updated_at)
	      VALUES ('bud_import', 'Rumah', 'IDR', 'Asia/Jakarta', '2026-01', 1, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
	)
	exec(
		`INSERT INTO budget_members (budget_id, user_id, role, created_at) VALUES (1, 1, 'owner', '2026-01-01T00:00:00Z')`,
	)
	exec(
		`INSERT INTO category_groups (public_id, budget_id, name, sort_order, is_hidden, created_at, updated_at)
	      VALUES ('grp_test', 1, 'Belanja', 0, 0, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
	)
	exec(
		`INSERT INTO categories (public_id, budget_id, group_id, name, sort_order, is_hidden, is_deleted, created_at, updated_at)
	      VALUES ('cat_test', 1, 1, 'Makan', 0, 0, 0, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
	)
	exec(
		`INSERT INTO accounts (public_id, budget_id, name, kind, opening_balance_minor, is_on_budget, is_closed, sort_order, created_at, updated_at)
	      VALUES ('acc_test', 1, 'BCA', 'checking', 0, 1, 0, 0, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
	)

	logger := log.NewWriter(io.Discard, "error")
	ledger := transactions.NewService(transactions.NewSQLRepository(db.DB), fixedNow)
	service := NewService(NewSQLRepository(db.DB), db.DB, ledger, Options{
		DataDir: filepath.Join(t.TempDir(), "data"), Workers: 2, MaxBytes: 16 * 1024 * 1024,
	}, logger, fixedNow)
	t.Cleanup(service.Close)
	return testFixture{
		service: service, db: db, budgetID: 1, userID: 1, accountID: 1,
		accountPub: "acc_test", categoryID: 1, categoryPub: "cat_test",
	}
}

func fixtureBytes(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(corpusRoot, name))
	if err != nil {
		t.Fatalf("read corpus %s: %v", name, err)
	}
	return data
}

func (f testFixture) upload(t *testing.T, name, password string) Import {
	t.Helper()
	data := fixtureBytes(t, name)
	item, err := f.service.Upload(context.Background(), f.userID, f.budgetID, UploadInput{
		Reader: data, Filename: filepath.Base(name), Size: int64(len(data)),
		AccountID: f.accountPub, Password: password,
	})
	if err != nil {
		t.Fatalf("upload %s: %v", name, err)
	}
	return item
}

func (f testFixture) wait(t *testing.T, publicID string) Import {
	t.Helper()
	deadline := time.Now().Add(90 * time.Second)
	for time.Now().Before(deadline) {
		item, err := f.service.Get(context.Background(), f.budgetID, publicID)
		if err != nil {
			t.Fatalf("get import: %v", err)
		}
		if item.Status != statusParsing {
			return item
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("import %s still parsing", publicID)
	return Import{}
}

func (f testFixture) acceptFirst(t *testing.T, publicID string, count int) {
	t.Helper()
	rows, _, err := f.service.Rows(context.Background(), f.budgetID, publicID, RowQuery{}, 1, 200)
	if err != nil {
		t.Fatalf("rows: %v", err)
	}
	if len(rows) < count {
		t.Fatalf("rows = %d, want at least %d", len(rows), count)
	}
	updates := make([]RowUpdate, 0, count)
	for index := 0; index < count; index++ {
		category := f.categoryPub
		updates = append(
			updates,
			RowUpdate{LineNo: rows[index].LineNo, Status: rowAccepted, CategoryID: &category},
		)
	}
	if _, err := f.service.UpdateRows(
		context.Background(),
		f.budgetID,
		publicID,
		RowUpdateRequest{Rows: updates},
	); err != nil {
		t.Fatalf("accept rows: %v", err)
	}
}

func (f testFixture) transactionCount(t *testing.T) int {
	t.Helper()
	var count int
	if err := f.db.QueryRow(`SELECT COUNT(*) FROM transactions WHERE account_id = ?`, f.accountID).
		Scan(&count); err != nil {
		t.Fatalf("count transactions: %v", err)
	}
	return count
}

func TestUploadParseReviewCommit(t *testing.T) {
	fixture := newTestFixture(t)
	item := fixture.upload(t, "bca/1350672202Oct2026 GALERI.pdf", "")
	if item.Status != statusParsing {
		t.Fatalf("upload status = %s, want parsing", item.Status)
	}
	parsed := fixture.wait(t, item.PublicID)
	if parsed.Status != statusNeedsReview {
		t.Fatalf("status = %s (%s), want needs_review", parsed.Status, textOf(parsed.ErrorDetail))
	}
	if parsed.Counts.Total != 104 || parsed.RowCount != 104 {
		t.Fatalf("rows = %d/%d, want 104", parsed.Counts.Total, parsed.RowCount)
	}
	if parsed.AccountNumber == nil || *parsed.AccountNumber == "" {
		t.Fatalf("account number is missing: %+v", parsed.AccountNumber)
	}
	var zeroBalances int
	if err := fixture.db.QueryRow(
		`SELECT COUNT(*) FROM statement_rows WHERE import_id = ? AND balance_after_minor = 0`,
		item.ID,
	).Scan(&zeroBalances); err != nil {
		t.Fatalf("count zero balances: %v", err)
	}
	if zeroBalances != 0 {
		t.Fatalf("rows with balance 0 = %d, want NULL for absent balances", zeroBalances)
	}
	var payee, description string
	if err := fixture.db.QueryRow(
		`SELECT payee_text, description FROM statement_rows WHERE import_id = ? ORDER BY line_no LIMIT 1`,
		item.ID,
	).Scan(&payee, &description); err != nil {
		t.Fatalf("first row text: %v", err)
	}
	if strings.Contains(payee, "5260512061054720") || strings.Contains(payee, "\n") {
		t.Fatalf("payee = %q, want a clean single line", payee)
	}
	if !strings.Contains(description, "TRSF") {
		t.Fatalf("description = %q, want the full bank text", description)
	}
	fixture.acceptFirst(t, parsed.PublicID, 3)
	result, err := fixture.service.Commit(
		context.Background(),
		fixture.userID,
		fixture.budgetID,
		parsed.PublicID,
		false,
	)
	if err != nil {
		t.Fatalf("commit: %v", err)
	}
	if result.Imported != 3 {
		t.Fatalf("imported = %d, want 3", result.Imported)
	}
	if got := fixture.transactionCount(t); got != 3 {
		t.Fatalf("transactions = %d, want 3", got)
	}
	var linked int
	if err := fixture.db.QueryRow(`SELECT COUNT(*) FROM statement_rows WHERE import_id = ? AND transaction_id IS NOT NULL`,
		item.ID).
		Scan(&linked); err != nil {
		t.Fatalf("count linked rows: %v", err)
	}
	if linked != 3 {
		t.Fatalf("linked rows = %d, want 3", linked)
	}
	var amount int64
	if err := fixture.db.QueryRow(`SELECT t.amount_minor FROM transactions t JOIN statement_rows r ON r.transaction_id = t.id
		WHERE r.import_id = ? ORDER BY r.line_no LIMIT 1`, item.ID).
		Scan(&amount); err != nil {
		t.Fatalf("amount: %v", err)
	}
	if amount == 0 {
		t.Fatal("committed amount is zero")
	}
	var opening int64
	if err := fixture.db.QueryRow(`SELECT opening_balance_minor FROM accounts WHERE id = ?`,
		fixture.accountID).Scan(&opening); err != nil {
		t.Fatalf("account opening: %v", err)
	}
	if parsed.OpeningMinor == nil || opening != parsed.OpeningMinor.Minor() {
		t.Fatalf("opening = %d, want %v", opening, parsed.OpeningMinor)
	}
	if _, err := fixture.service.Commit(
		context.Background(),
		fixture.userID,
		fixture.budgetID,
		parsed.PublicID,
		false,
	); !errors.Is(
		err,
		ErrAlreadyCommitted,
	) {
		t.Fatalf("second commit err = %v, want ErrAlreadyCommitted", err)
	}
}

func TestDedupeSameStatementAllSkipped(t *testing.T) {
	fixture := newTestFixture(t)
	first := fixture.wait(t, fixture.upload(t, "bca/1350672202Oct2026 GALERI.pdf", "").PublicID)
	fixture.acceptFirst(t, first.PublicID, int(first.Counts.Total))
	if _, err := fixture.service.Commit(
		context.Background(),
		fixture.userID,
		fixture.budgetID,
		first.PublicID,
		false,
	); err != nil {
		t.Fatalf("first commit: %v", err)
	}
	before := fixture.transactionCount(t)
	second := fixture.wait(t, fixture.upload(t, "bca/1350672202Oct2026 GALERI.pdf", "").PublicID)
	if second.Counts.Duplicates != second.Counts.Total {
		t.Fatalf("duplicates = %d of %d, want all", second.Counts.Duplicates, second.Counts.Total)
	}
	if second.Counts.Pending != 0 {
		t.Fatalf("pending = %d, want 0", second.Counts.Pending)
	}
	result, err := fixture.service.Commit(
		context.Background(),
		fixture.userID,
		fixture.budgetID,
		second.PublicID,
		false,
	)
	if err != nil {
		t.Fatalf("second commit: %v", err)
	}
	if result.Imported != 0 || result.Duplicates != int(second.Counts.Total) {
		t.Fatalf("result = %+v", result)
	}
	if got := fixture.transactionCount(t); got != before {
		t.Fatalf("transactions changed %d -> %d", before, got)
	}
}

func TestDedupeOnlyCommittedIntersection(t *testing.T) {
	fixture := newTestFixture(t)
	first := fixture.wait(t, fixture.upload(t, "bca/1350672202Oct2026 GALERI.pdf", "").PublicID)
	fixture.acceptFirst(t, first.PublicID, 5)
	if _, err := fixture.service.Commit(
		context.Background(),
		fixture.userID,
		fixture.budgetID,
		first.PublicID,
		false,
	); err != nil {
		t.Fatalf("first commit: %v", err)
	}
	second := fixture.wait(t, fixture.upload(t, "bca/1350672202Oct2026 GALERI.pdf", "").PublicID)
	if second.Counts.Duplicates != 5 {
		t.Fatalf("duplicates = %d, want 5", second.Counts.Duplicates)
	}
	if second.Counts.Pending == 0 {
		t.Fatal("uncommitted rows must stay pending")
	}
}

func TestBalanceMismatchRejectsCommit(t *testing.T) {
	fixture := newTestFixture(t)
	item := fixture.upload(
		t,
		"mandiri/ConsolidatedStatement_145-00-1531581-1_2026-06-01_2026-06-30.pdf",
		"28121985",
	)
	parsed := fixture.wait(t, item.PublicID)
	if parsed.Status != statusFailed {
		t.Fatalf("status = %s, want failed", parsed.Status)
	}
	if parsed.ErrorCode == nil || *parsed.ErrorCode != codeBalanceMismatch {
		t.Fatalf("error_code = %v, want balance_mismatch", parsed.ErrorCode)
	}
	if parsed.ErrorDetail == nil || *parsed.ErrorDetail == "" {
		t.Fatal("balance mismatch must carry opening/closing/computed detail")
	}
	if _, err := fixture.service.Commit(
		context.Background(),
		fixture.userID,
		fixture.budgetID,
		parsed.PublicID,
		false,
	); !errors.Is(
		err,
		ErrNotReady,
	) {
		t.Fatalf("commit err = %v, want ErrNotReady", err)
	}
}

func TestPasswordRequiredIncorrectAndCorrect(t *testing.T) {
	fixture := newTestFixture(t)
	if _, err := fixture.service.Upload(
		context.Background(),
		fixture.userID,
		fixture.budgetID,
		UploadInput{
			Reader: fixtureBytes(t, "mandiri/DOC-20260519-WA0011..pdf"), Filename: "mandiri.pdf",
			AccountID: fixture.accountPub,
		},
	); !errors.Is(
		err,
		ErrPasswordRequired,
	) {
		t.Fatalf("missing password err = %v, want ErrPasswordRequired", err)
	}
	if _, err := fixture.service.Upload(
		context.Background(),
		fixture.userID,
		fixture.budgetID,
		UploadInput{
			Reader: fixtureBytes(t, "mandiri/DOC-20260519-WA0011..pdf"), Filename: "mandiri.pdf",
			AccountID: fixture.accountPub, Password: "salah",
		},
	); !errors.Is(
		err,
		ErrPasswordIncorrect,
	) {
		t.Fatalf("wrong password err = %v, want ErrPasswordIncorrect", err)
	}
	item := fixture.upload(t, "mandiri/DOC-20260519-WA0011..pdf", "14081989")
	parsed := fixture.wait(t, item.PublicID)
	if parsed.Status != statusNeedsReview {
		t.Fatalf("status = %s (%s), want needs_review", parsed.Status, textOf(parsed.ErrorDetail))
	}
}

func TestRecoveryAndRetry(t *testing.T) {
	fixture := newTestFixture(t)
	attachment, err := fixture.service.storeAttachment(
		context.Background(),
		fixture.budgetID,
		fixture.userID,
		UploadInput{
			Reader: fixtureBytes(t, "bca/1350672202Oct2026 GALERI.pdf"), Filename: "bca.pdf",
			AccountID: fixture.accountPub,
		},
	)
	if err != nil {
		t.Fatalf("store attachment: %v", err)
	}
	created, err := fixture.service.repo.CreateImport(context.Background(), Import{
		PublicID: "imp_stuck", BudgetID: fixture.budgetID, AccountID: fixture.accountID,
		AttachmentID: attachment.ID, Status: statusParsing,
		CreatedAt: "2025-12-31T00:00:00Z", UpdatedAt: "2025-12-31T00:00:00Z",
	})
	if err != nil {
		t.Fatalf("create stuck import: %v", err)
	}
	if _, err := fixture.service.Recover(context.Background()); err != nil {
		t.Fatalf("recover: %v", err)
	}
	failed, err := fixture.service.Get(context.Background(), fixture.budgetID, created.PublicID)
	if err != nil {
		t.Fatalf("get recovered: %v", err)
	}
	if failed.Status != statusFailed || failed.ErrorCode == nil ||
		*failed.ErrorCode != codeInterrupted {
		t.Fatalf("recovered = %s/%v", failed.Status, failed.ErrorCode)
	}
	retried, err := fixture.service.Retry(
		context.Background(),
		fixture.budgetID,
		created.PublicID,
		"bca",
		"",
	)
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if retried.Status != statusParsing {
		t.Fatalf("retry status = %s, want parsing", retried.Status)
	}
	parsed := fixture.wait(t, created.PublicID)
	if parsed.Status != statusNeedsReview {
		t.Fatalf("retried parse status = %s (%s)", parsed.Status, textOf(parsed.ErrorDetail))
	}
}

func TestDeleteAttachmentLeavesFileGone(t *testing.T) {
	fixture := newTestFixture(t)
	item := fixture.wait(t, fixture.upload(t, "bca/1350672202Oct2026 GALERI.pdf", "").PublicID)
	attachments, _, err := fixture.service.Attachments(
		context.Background(),
		fixture.budgetID,
		1,
		200,
	)
	if err != nil || len(attachments) == 0 {
		t.Fatalf("attachments = %d, err = %v", len(attachments), err)
	}
	path, err := fixture.service.FilePath(
		context.Background(),
		fixture.budgetID,
		attachments[0].PublicID,
	)
	if err != nil {
		t.Fatalf("file path: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("stored file missing: %v", err)
	}
	if err := fixture.service.DeleteAttachment(
		context.Background(),
		fixture.budgetID,
		attachments[0].PublicID,
	); err != nil {
		t.Fatalf("delete attachment: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("file still exists: %v", err)
	}
	if _, err := fixture.service.FilePath(
		context.Background(),
		fixture.budgetID,
		attachments[0].PublicID,
	); !errors.Is(
		err,
		ErrAttachmentGone,
	) {
		t.Fatalf("file path err = %v, want ErrAttachmentGone", err)
	}
	detached, err := fixture.service.Get(context.Background(), fixture.budgetID, item.PublicID)
	if err != nil {
		t.Fatalf("get import: %v", err)
	}
	if detached.AttachmentID != 0 {
		t.Fatalf("attachment_id = %d, want null", detached.AttachmentID)
	}
}

func TestConcurrentUploadsCreateTwoImports(t *testing.T) {
	fixture := newTestFixture(t)
	data := fixtureBytes(t, "bca/1350672202Oct2026 GALERI.pdf")
	var wg sync.WaitGroup
	ids := make([]string, 2)
	errs := make([]error, 2)
	for index := 0; index < 2; index++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			item, err := fixture.service.Upload(
				context.Background(),
				fixture.userID,
				fixture.budgetID,
				UploadInput{
					Reader: data, Filename: "bca.pdf", Size: int64(len(data)),
					AccountID: fixture.accountPub,
				},
			)
			if err != nil {
				errs[index] = err
				return
			}
			ids[index] = item.PublicID
		}(index)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatalf("concurrent upload: %v", err)
		}
	}
	for _, id := range ids {
		item := fixture.wait(t, id)
		if item.Status != statusNeedsReview || item.Counts.Total != 104 {
			t.Fatalf("import %s = %s/%d", id, item.Status, item.Counts.Total)
		}
	}
	var attachments int
	if err := fixture.db.QueryRow(`SELECT COUNT(*) FROM attachments`).
		Scan(&attachments); err != nil {
		t.Fatalf("count attachments: %v", err)
	}
	if attachments != 1 {
		t.Fatalf("attachments = %d, want 1", attachments)
	}
}

func textOf(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
