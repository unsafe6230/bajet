package transactions

import (
	"path/filepath"
	"strings"
	"testing"

	"bajet/internal/platform/database"
)

const planQuery = `
WITH ledger AS (
    SELECT t.id, t.account_id, t.occurred_on, t.amount_minor,
           a.opening_balance_minor + SUM(t.amount_minor) OVER (
               PARTITION BY t.account_id ORDER BY t.occurred_on, t.id
               ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW
           ) AS balance_after
    FROM transactions t
    JOIN accounts a ON a.id = t.account_id
    WHERE t.budget_id = 1
      AND t.deleted_at IS NULL
      AND t.parent_id IS NULL
)
SELECT * FROM ledger
WHERE (NULL IS NULL OR account_id = NULL)
  AND (NULL IS NULL OR substr(occurred_on, 1, 7) = NULL)
ORDER BY occurred_on DESC, id DESC
LIMIT 50 OFFSET 0`

func TestListTransactionsQueryPlanUsesAnIndex(t *testing.T) {
	db, err := database.OpenFile(filepath.Join(t.TempDir(), "plan.db"), true)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	rows, err := db.Query("EXPLAIN QUERY PLAN " + planQuery)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	defer func() { _ = rows.Close() }()
	var plan strings.Builder
	for rows.Next() {
		var id, parent, unused int
		var detail string
		if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
			t.Fatalf("scan plan: %v", err)
		}
		plan.WriteString(detail)
		plan.WriteString("\n")
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("plan rows: %v", err)
	}
	output := plan.String()
	if !strings.Contains(output, "USING INDEX") {
		t.Fatalf("list transactions must scan by index:\n%s", output)
	}
	if !strings.Contains(output, "transactions_budget_date") &&
		!strings.Contains(output, "transactions_account_date") {
		t.Fatalf("plan does not use a transactions date index:\n%s", output)
	}
}
