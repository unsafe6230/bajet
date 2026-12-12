//go:build !race

package budget

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"bajet/internal/pkg/log"
	"bajet/internal/platform/access"
	"bajet/internal/platform/database"

	"github.com/gofiber/fiber/v3"
)

// perfSeed is what the HTTP measurement needs to fake a resolved membership.
type perfSeed struct {
	UserID   int64
	BudgetID int64
}

func TestMonthViewPerformance(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open("file:month_perf?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	seedPerformanceBudget(t, db.DB, ctx)

	service := NewService(NewSQLRepository(db.DB), nil)
	if _, err := service.Month(ctx, "bdg_perf", "2027-12"); err != nil {
		t.Fatalf("warmup: %v", err)
	}
	started := time.Now()
	result, err := service.Month(ctx, "bdg_perf", "2027-12")
	elapsed := time.Since(started)
	if err != nil {
		t.Fatalf("month: %v", err)
	}
	categories := 0
	for _, group := range result.Groups {
		categories += len(group.Categories)
	}
	t.Logf("500 categories x 24 months: %s, %d categories", elapsed, categories)
	if categories != 500 {
		t.Fatalf("categories=%d", categories)
	}
	if elapsed >= 200*time.Millisecond {
		t.Fatalf("month view took %s, want < 200ms", elapsed)
	}
}

func TestMonthEndpointPerformance(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open("file:month_http_perf?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	seed := seedPerformanceBudget(t, db.DB, ctx)

	handler := NewHandler(NewService(NewSQLRepository(db.DB), nil), log.New("error"))
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		access.Set(c, access.Principal{
			UserID: seed.UserID, PublicID: "usr_perf",
			BudgetID: seed.BudgetID, BudgetPublicID: "bdg_perf",
			BudgetRole: access.BudgetOwner,
		})
		return c.Next()
	})
	app.Get("/api/v1/budgets/:id/months/:month", handler.Month)

	if status, _ := monthGet(t, app); status != http.StatusOK {
		t.Fatalf("warmup status=%d", status)
	}
	started := time.Now()
	status, body := monthGet(t, app)
	elapsed := time.Since(started)
	if status != http.StatusOK {
		t.Fatalf("status=%d body=%s", status, body)
	}
	categories := bytes.Count(body, []byte("cat_perf_"))
	t.Logf("GET /months/2027-12: %s, %d bytes, %d categories", elapsed, len(body), categories)
	if categories != 500 {
		t.Fatalf("categories=%d", categories)
	}
	if elapsed >= 200*time.Millisecond {
		t.Fatalf("month endpoint took %s, want < 200ms", elapsed)
	}
}

func monthGet(t *testing.T, app *fiber.App) (int, []byte) {
	t.Helper()
	request := httptest.NewRequest(
		http.MethodGet, "/api/v1/budgets/bdg_perf/months/2027-12", nil,
	)
	response, err := app.Test(request)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return response.StatusCode, body
}

func seedPerformanceBudget(
	t *testing.T,
	db *sql.DB,
	ctx context.Context,
) perfSeed {
	t.Helper()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	const at = "2026-01-01T00:00:00Z"
	if _, err := tx.ExecContext(
		ctx,
		`INSERT INTO users (public_id, username, display_name, password_hash, created_at, updated_at)
		 VALUES ('usr_perf', 'perf', 'Perf', 'x', ?, ?)`,
		at,
		at,
	); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	var userID int64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM users WHERE public_id = 'usr_perf'`).
		Scan(&userID); err != nil {
		t.Fatalf("user id: %v", err)
	}
	var budgetID int64
	if err := tx.QueryRowContext(
		ctx,
		`INSERT INTO budgets (public_id, name, currency, timezone, first_month, created_by, created_at, updated_at)
		 VALUES ('bdg_perf', 'Perf', 'IDR', 'Asia/Jakarta', '2026-01', ?, ?, ?)
		 RETURNING id`,
		userID,
		at,
		at,
	).Scan(&budgetID); err != nil {
		t.Fatalf("seed budget: %v", err)
	}
	var groupID int64
	if err := tx.QueryRowContext(
		ctx,
		`INSERT INTO category_groups (public_id, budget_id, name, sort_order, is_hidden, created_at, updated_at)
		 VALUES ('grp_perf', ?, 'Perf', 0, 0, ?, ?) RETURNING id`,
		budgetID,
		at,
		at,
	).
		Scan(&groupID); err != nil {
		t.Fatalf("seed group: %v", err)
	}
	categoryIDs := make([]int64, 0, 500)
	for index := 0; index < 500; index++ {
		var categoryID int64
		if err := tx.QueryRowContext(
			ctx,
			`INSERT INTO categories (public_id, budget_id, group_id, name, sort_order, is_hidden, is_deleted, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, 0, 0, ?, ?) RETURNING id`,
			fmt.Sprintf("cat_perf_%03d", index),
			budgetID,
			groupID,
			fmt.Sprintf("Pos %03d", index),
			index,
			at,
			at,
		).Scan(&categoryID); err != nil {
			t.Fatalf("seed category: %v", err)
		}
		categoryIDs = append(categoryIDs, categoryID)
	}
	months := make([]string, 0, 24)
	start, _ := time.Parse("2006-01", "2026-01")
	for index := 0; index < 24; index++ {
		months = append(months, start.AddDate(0, index, 0).Format("2006-01"))
	}
	for _, month := range months {
		for _, categoryID := range categoryIDs {
			if _, err := tx.ExecContext(
				ctx,
				`INSERT INTO budget_assignments (budget_id, month, category_id, amount_minor, updated_at)
				 VALUES (?, ?, ?, ?, ?)`,
				budgetID,
				month,
				categoryID,
				100_000,
				at,
			); err != nil {
				t.Fatalf("seed assignment: %v", err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit seed: %v", err)
	}
	return perfSeed{UserID: userID, BudgetID: budgetID}
}
