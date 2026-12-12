package httpcontract_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
)

type ledgerClient struct {
	client   *client
	budgetID string
	account  string
	category string
}

func (f fixture) ledger(t *testing.T) ledgerClient {
	t.Helper()
	c := f.client()
	c.seed(t)
	var budgets struct {
		Items []struct {
			PublicID string `json:"public_id"`
		} `json:"items"`
	}
	request, response := c.do(t, http.MethodGet, "/api/v1/budgets", nil, nil)
	c.check(t, request, response)
	decode(t, response, &budgets)
	budgetID := budgets.Items[0].PublicID
	base := "/api/v1/budgets/" + budgetID

	request, response = c.do(t, http.MethodPost, base+"/accounts", map[string]any{
		"name": "Rekening", "kind": "checking", "opening_balance": "1000.00",
	}, nil)
	c.check(t, request, response)
	var account struct {
		PublicID string `json:"public_id"`
	}
	decode(t, response, &account)

	request, response = c.do(t, http.MethodPost, base+"/category-groups", map[string]any{
		"name": "Rumah",
	}, nil)
	c.check(t, request, response)
	var group struct {
		PublicID string `json:"public_id"`
	}
	decode(t, response, &group)
	request, response = c.do(t, http.MethodPost, base+"/categories", map[string]any{
		"group_public_id": group.PublicID, "name": "Makan",
	}, nil)
	c.check(t, request, response)
	var category struct {
		PublicID string `json:"public_id"`
	}
	decode(t, response, &category)
	return ledgerClient{
		client: c, budgetID: budgetID, account: account.PublicID, category: category.PublicID,
	}
}

func decode(t *testing.T, response *http.Response, target any) {
	t.Helper()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	_ = response.Body.Close()
	response.Body = io.NopCloser(bytes.NewReader(raw))
	if err := json.Unmarshal(raw, target); err != nil {
		t.Fatalf("decode %q: %v", raw, err)
	}
}

func TestTransactionsListIsPaginatedAndMatchesSpec(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.ledger(t)
	base := "/api/v1/budgets/" + ledger.budgetID
	request, response := ledger.client.do(t, http.MethodPost, base+"/transactions", map[string]any{
		"account_public_id": ledger.account, "category_public_id": ledger.category,
		"occurred_on": "2026-08-02", "amount": "-12.50", "memo": "Sayur",
	}, nil)
	ledger.client.check(t, request, response)
	request, response = ledger.client.do(
		t,
		http.MethodGet,
		base+"/transactions?page=1&per_page=20",
		nil,
		nil,
	)
	ledger.client.check(t, request, response)
	var list struct {
		Items []struct {
			Amount string `json:"amount"`
		} `json:"items"`
		Page struct {
			Page    int   `json:"page"`
			PerPage int   `json:"per_page"`
			Total   int64 `json:"total"`
			HasNext bool  `json:"has_next"`
		} `json:"page"`
	}
	decode(t, response, &list)
	if list.Page.Page != 1 || list.Page.PerPage != 20 || list.Page.Total != 1 ||
		list.Page.HasNext || len(list.Items) != 1 || list.Items[0].Amount != "-12.50" {
		t.Fatalf("list=%+v", list)
	}
}

func TestCreateTransactionZeroIs422(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.ledger(t)
	request, response := ledger.client.do(
		t,
		http.MethodPost,
		"/api/v1/budgets/"+ledger.budgetID+"/transactions",
		map[string]any{
			"account_public_id": ledger.account, "occurred_on": "2026-08-02",
			"amount": "0.00",
		},
		nil,
	)
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status=%d", response.StatusCode)
	}
	ledger.client.check(t, request, response)
}

func TestTransferReturnsTwoRows(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.ledger(t)
	base := "/api/v1/budgets/" + ledger.budgetID
	request, response := ledger.client.do(t, http.MethodPost, base+"/accounts", map[string]any{
		"name": "Tabungan", "kind": "savings", "opening_balance": "0.00",
	}, nil)
	ledger.client.check(t, request, response)
	var savings struct {
		PublicID string `json:"public_id"`
	}
	decode(t, response, &savings)
	request, response = ledger.client.do(
		t,
		http.MethodPost,
		base+"/transactions/transfers",
		map[string]any{
			"from_account_public_id": ledger.account,
			"to_account_public_id":   savings.PublicID,
			"amount":                 "250.00", "occurred_on": "2026-08-03",
		},
		nil,
	)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("status=%d", response.StatusCode)
	}
	ledger.client.check(t, request, response)
	var result struct {
		Items []struct {
			Amount          string  `json:"amount"`
			CategoryPublic  *string `json:"category_public_id"`
			TransferGroupID *string `json:"transfer_group_id"`
		} `json:"items"`
	}
	decode(t, response, &result)
	if len(result.Items) != 2 || result.Items[0].TransferGroupID == nil ||
		result.Items[1].TransferGroupID == nil || result.Items[0].Amount != "-250.00" ||
		result.Items[1].Amount != "250.00" || result.Items[0].CategoryPublic != nil {
		t.Fatalf("transfer=%+v", result)
	}
}

func TestNonMemberGets404OnLedgerRoutes(t *testing.T) {
	fixture := newFixture(t, true)
	c := fixture.client()
	request, response := c.do(
		t,
		http.MethodGet,
		"/api/v1/budgets/unknown/transactions",
		nil,
		map[string]string{
			fiber.HeaderAuthorization: "Bearer " + fixture.token,
		},
	)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("status=%d", response.StatusCode)
	}
	c.check(t, request, response)
}

func TestSplitMismatchIs422(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.ledger(t)
	request, response := ledger.client.do(
		t,
		http.MethodPost,
		"/api/v1/budgets/"+ledger.budgetID+"/transactions",
		map[string]any{
			"account_public_id": ledger.account, "occurred_on": "2026-08-02",
			"amount": "-10.00",
			"splits": []map[string]any{
				{"category_public_id": ledger.category, "amount": "-5.00"},
				{"category_public_id": ledger.category, "amount": "-4.99"},
			},
		},
		nil,
	)
	ledger.client.check(t, request, response)
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status=%d", response.StatusCode)
	}
	assertErrorCode(t, response, "split_mismatch")
}

func TestThreeDecimalAmountIs422(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.ledger(t)
	_, response := ledger.client.do(
		t,
		http.MethodPost,
		"/api/v1/budgets/"+ledger.budgetID+"/transactions",
		map[string]any{
			"account_public_id": ledger.account, "occurred_on": "2026-08-02",
			"amount": "1.234",
		},
		nil,
	)
	// The wire format itself allows only two decimals, so this request is
	// rejected by the server before the contract validator would accept it.
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status=%d", response.StatusCode)
	}
}

func TestDeleteUsedCategoryIs409(t *testing.T) {
	fixture := newFixture(t, false)
	ledger := fixture.ledger(t)
	base := "/api/v1/budgets/" + ledger.budgetID
	request, response := ledger.client.do(t, http.MethodPost, base+"/transactions", map[string]any{
		"account_public_id": ledger.account, "category_public_id": ledger.category,
		"occurred_on": "2026-08-02", "amount": "-5.00",
	}, nil)
	ledger.client.check(t, request, response)
	request, response = ledger.client.do(
		t,
		http.MethodDelete,
		base+"/categories/"+ledger.category,
		nil,
		nil,
	)
	ledger.client.check(t, request, response)
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("status=%d", response.StatusCode)
	}
	assertErrorCode(t, response, "category_in_use")
}

func assertErrorCode(t *testing.T, response *http.Response, want string) {
	t.Helper()
	var envelope struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	decode(t, response, &envelope)
	if envelope.Error.Code != want {
		t.Fatalf("code=%q, want %q", envelope.Error.Code, want)
	}
}
