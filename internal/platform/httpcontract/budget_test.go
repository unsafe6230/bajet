package httpcontract_test

import (
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
)

type monthView struct {
	Month     string `json:"month"`
	RTA       string `json:"rta_minor"`
	Income    string `json:"income_minor"`
	Assigned  string `json:"assigned_minor"`
	Activity  string `json:"activity_minor"`
	Overspend string `json:"overspend_minor"`
	Groups    []struct {
		ID         string `json:"id"`
		Categories []struct {
			ID        string `json:"id"`
			Assigned  string `json:"assigned_minor"`
			Activity  string `json:"activity_minor"`
			Available string `json:"available_minor"`
		} `json:"categories"`
	} `json:"groups"`
	CreditAccounts []any `json:"credit_accounts"`
}

func (f fixture) monthLedger(t *testing.T) ledgerClient {
	t.Helper()
	ledger := f.ledger(t)
	base := "/api/v1/budgets/" + ledger.budgetID
	request, response := ledger.client.do(t, http.MethodPost, base+"/transactions", map[string]any{
		"account_public_id": ledger.account, "occurred_on": "2026-01-01",
		"amount": "1000000.00",
	}, nil)
	ledger.client.check(t, request, response)
	return ledger
}

func assign(t *testing.T, ledger ledgerClient, month, category, amount string) monthView {
	t.Helper()
	base := "/api/v1/budgets/" + ledger.budgetID + "/months/" + month + "/assignments"
	request, response := ledger.client.do(t, http.MethodPut, base, map[string]any{
		"items": []map[string]any{{"category_id": category, "amount_minor": amount}},
	}, nil)
	ledger.client.check(t, request, response)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("assign status=%d", response.StatusCode)
	}
	var view monthView
	decode(t, response, &view)
	return view
}

func spend(t *testing.T, ledger ledgerClient, amount, date string) {
	t.Helper()
	base := "/api/v1/budgets/" + ledger.budgetID + "/transactions"
	request, response := ledger.client.do(t, http.MethodPost, base, map[string]any{
		"account_public_id": ledger.account, "category_public_id": ledger.category,
		"occurred_on": date, "amount": amount,
	}, nil)
	ledger.client.check(t, request, response)
}

func TestMonthViewMatchesSpec(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.monthLedger(t)
	view := assign(t, ledger, "2026-01", ledger.category, "300000.00")
	if view.RTA != "700000.00" || len(view.Groups) != 1 ||
		len(view.Groups[0].Categories) != 1 ||
		view.Groups[0].Categories[0].Assigned != "300000.00" {
		t.Fatalf("view=%+v", view)
	}
	request, response := ledger.client.do(
		t, http.MethodGet,
		"/api/v1/budgets/"+ledger.budgetID+"/months/2026-01", nil, nil,
	)
	ledger.client.check(t, request, response)
}

func TestAssignmentsAreIdempotent(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.monthLedger(t)
	first := assign(t, ledger, "2026-01", ledger.category, "300000.00")
	second := assign(t, ledger, "2026-01", ledger.category, "300000.00")
	if first.RTA != second.RTA || first.Assigned != second.Assigned ||
		first.Groups[0].Categories[0].Available != second.Groups[0].Categories[0].Available {
		t.Fatalf("first=%+v second=%+v", first, second)
	}
}

func TestMoveRejectsZero(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.monthLedger(t)
	for _, amount := range []string{"0.00", "-1000.00"} {
		request, response := ledger.client.do(
			t, http.MethodPost,
			"/api/v1/budgets/"+ledger.budgetID+"/months/2026-01/move",
			map[string]any{
				"from_category_id": ledger.category,
				"to_category_id":   ledger.category,
				"amount_minor":     amount,
			}, nil,
		)
		if response.StatusCode != http.StatusUnprocessableEntity {
			t.Fatalf("amount %s status=%d", amount, response.StatusCode)
		}
		ledger.client.check(t, request, response)
		assertErrorCode(t, response, "amount_must_be_positive")
	}
}

func TestSnoozeIsIdempotent(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.monthLedger(t)
	path := "/api/v1/budgets/" + ledger.budgetID + "/months/2026-01/snooze/" + ledger.category
	for attempt := 0; attempt < 2; attempt++ {
		request, response := ledger.client.do(t, http.MethodPost, path, nil, nil)
		if response.StatusCode != http.StatusNoContent {
			t.Fatalf("snooze %d status=%d", attempt, response.StatusCode)
		}
		ledger.client.check(t, request, response)
	}
	for attempt := 0; attempt < 2; attempt++ {
		request, response := ledger.client.do(t, http.MethodDelete, path, nil, nil)
		if response.StatusCode != http.StatusNoContent {
			t.Fatalf("unsnooze %d status=%d", attempt, response.StatusCode)
		}
		ledger.client.check(t, request, response)
	}
}

func TestMonthScenarioMatchesTask(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.monthLedger(t)
	assign(t, ledger, "2026-01", ledger.category, "300000.00")
	spend(t, ledger, "-350000.00", "2026-01-05")

	var january, february monthView
	decode(t, ledger.client.get(t, "/api/v1/budgets/"+ledger.budgetID+"/months/2026-01"),
		&january)
	if january.Groups[0].Categories[0].Available != "-50000.00" ||
		january.RTA != "700000.00" {
		t.Fatalf("january=%+v category=%+v", january, january.Groups[0].Categories[0])
	}
	decode(t, ledger.client.get(t, "/api/v1/budgets/"+ledger.budgetID+"/months/2026-02"),
		&february)
	if february.Groups[0].Categories[0].Available != "0.00" ||
		february.RTA != "650000.00" {
		t.Fatalf("february=%+v category=%+v", february, february.Groups[0].Categories[0])
	}
}

func TestMonthOutOfRangeIs422(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.monthLedger(t)
	for _, month := range []string{"2025-12", "2029-02"} {
		request, response := ledger.client.do(
			t, http.MethodGet,
			"/api/v1/budgets/"+ledger.budgetID+"/months/"+month, nil, nil,
		)
		if response.StatusCode != http.StatusUnprocessableEntity {
			t.Fatalf("month %s status=%d", month, response.StatusCode)
		}
		ledger.client.check(t, request, response)
		assertErrorCode(t, response, "month_out_of_range")
	}
}

func TestAssignZeroClearsTheRow(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.monthLedger(t)
	assign(t, ledger, "2026-01", ledger.category, "300000.00")
	cleared := assign(t, ledger, "2026-01", ledger.category, "0.00")
	if cleared.Assigned != "0.00" || cleared.RTA != "1000000.00" ||
		cleared.Groups[0].Categories[0].Assigned != "0.00" {
		t.Fatalf("cleared=%+v", cleared)
	}
}

func TestMonthNonMemberIs404(t *testing.T) {
	fixture := newFixture(t, true)
	c := fixture.client()
	request, response := c.do(
		t, http.MethodGet, "/api/v1/budgets/unknown/months/2026-01", nil,
		map[string]string{fiber.HeaderAuthorization: "Bearer " + fixture.token},
	)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("status=%d", response.StatusCode)
	}
	c.check(t, request, response)
}

func (c *client) get(t *testing.T, path string) *http.Response {
	t.Helper()
	request, response := c.do(t, http.MethodGet, path, nil, nil)
	c.check(t, request, response)
	return response
}

func TestCardPaymentTransferCarriesCategory(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.monthLedger(t)
	base := "/api/v1/budgets/" + ledger.budgetID
	request, response := ledger.client.do(t, http.MethodPost, base+"/accounts", map[string]any{
		"name": "Kartu", "kind": "credit_card", "opening_balance": "0.00",
	}, nil)
	ledger.client.check(t, request, response)
	var card struct {
		PublicID string `json:"public_id"`
	}
	decode(t, response, &card)

	request, response = ledger.client.do(t, http.MethodPost, base+"/transactions/transfers",
		map[string]any{
			"from_account_public_id": ledger.account,
			"to_account_public_id":   card.PublicID,
			"amount":                 "100000.00", "occurred_on": "2026-01-10",
			"category_public_id": ledger.category,
		}, nil)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("transfer status=%d %s", response.StatusCode, response.Body)
	}
	ledger.client.check(t, request, response)
	var result struct {
		Items []struct {
			Amount         string  `json:"amount"`
			CategoryPublic *string `json:"category_public_id"`
		} `json:"items"`
	}
	decode(t, response, &result)
	if len(result.Items) != 2 {
		t.Fatalf("items=%+v", result)
	}
	if result.Items[0].Amount != "-100000.00" ||
		result.Items[0].CategoryPublic == nil ||
		*result.Items[0].CategoryPublic != ledger.category ||
		result.Items[1].CategoryPublic != nil {
		t.Fatalf("transfer=%+v", result)
	}
}

func TestTransferCategoryOnNonCardIs422(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.monthLedger(t)
	base := "/api/v1/budgets/" + ledger.budgetID
	request, response := ledger.client.do(t, http.MethodPost, base+"/accounts", map[string]any{
		"name": "Tabungan", "kind": "savings", "opening_balance": "0.00",
	}, nil)
	ledger.client.check(t, request, response)
	var savings struct {
		PublicID string `json:"public_id"`
	}
	decode(t, response, &savings)
	request, response = ledger.client.do(t, http.MethodPost, base+"/transactions/transfers",
		map[string]any{
			"from_account_public_id": ledger.account,
			"to_account_public_id":   savings.PublicID,
			"amount":                 "10.00", "occurred_on": "2026-01-10",
			"category_public_id": ledger.category,
		}, nil)
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status=%d", response.StatusCode)
	}
	ledger.client.check(t, request, response)
	assertErrorCode(t, response, "category_only_for_card_payment")
}
