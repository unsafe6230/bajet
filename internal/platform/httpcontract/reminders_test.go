package httpcontract_test

import (
	"net/http"
	"testing"
)

func TestReminderCalendarMatchesSpec(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.ledger(t)
	base := "/api/v1/budgets/" + ledger.budgetID

	request, response := ledger.client.do(t, http.MethodPost, base+"/reminders", map[string]any{
		"title":              "Ganti oli",
		"notes":              "Motor",
		"due_on":             "2026-08-31",
		"recurrence":         "monthly",
		"repeat_every":       6,
		"lead_days":          14,
		"amount":             "250000.00",
		"category_public_id": ledger.category,
	}, nil)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create status=%d", response.StatusCode)
	}
	ledger.client.check(t, request, response)
	var created struct {
		PublicID string `json:"public_id"`
	}
	decode(t, response, &created)

	request, response = ledger.client.do(t, http.MethodGet, base+"/reminders", nil, nil)
	ledger.client.check(t, request, response)

	request, response = ledger.client.do(
		t,
		http.MethodGet,
		base+"/calendar?from=2026-08-01&to=2026-09-30",
		nil,
		nil,
	)
	ledger.client.check(t, request, response)
	var calendar struct {
		Reminders []struct {
			PublicID string `json:"public_id"`
			Date     string `json:"date"`
		} `json:"reminders"`
	}
	decode(t, response, &calendar)
	if len(calendar.Reminders) != 1 || calendar.Reminders[0].Date != "2026-08-31" {
		t.Fatalf("calendar=%+v", calendar)
	}

	request, response = ledger.client.do(
		t,
		http.MethodPost,
		base+"/reminders/"+created.PublicID+"/complete",
		nil,
		nil,
	)
	ledger.client.check(t, request, response)
	var completed struct {
		DueOn string `json:"due_on"`
	}
	decode(t, response, &completed)
	if completed.DueOn != "2027-02-28" {
		t.Fatalf("completed due_on=%s", completed.DueOn)
	}

	request, response = ledger.client.do(
		t,
		http.MethodDelete,
		base+"/reminders/"+created.PublicID,
		nil,
		nil,
	)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status=%d", response.StatusCode)
	}
	ledger.client.check(t, request, response)
}
