package bootstrap_test

import (
	"context"
	"net/http"
	"testing"

	"bajet/internal/features/users"
)

type ledgerFixture struct {
	client   *client
	budgetID string
	checking string
	savings  string
	food     string
	fun      string
}

func (h *harness) ledger(t *testing.T) ledgerFixture {
	t.Helper()
	owner := h.seeded(t)
	var budgets struct {
		Items []struct {
			PublicID string `json:"public_id"`
		} `json:"items"`
	}
	owner.get(t, "/api/v1/budgets").decode(t, &budgets)
	if len(budgets.Items) != 1 {
		t.Fatalf("budgets=%+v", budgets)
	}
	budgetID := budgets.Items[0].PublicID
	base := "/api/v1/budgets/" + budgetID

	checking := createAccount(t, owner, base, "Rekening", "checking", "1000.00")
	savings := createAccount(t, owner, base, "Tabungan", "savings", "0.00")
	group := createGroup(t, owner, base, "Rumah")
	food := createCategory(t, owner, base, group, "Makan")
	fun := createCategory(t, owner, base, group, "Hiburan")
	return ledgerFixture{
		client: owner, budgetID: budgetID, checking: checking, savings: savings,
		food: food, fun: fun,
	}
}

func createAccount(t *testing.T, owner *client, base, name, kind, opening string) string {
	t.Helper()
	var created struct {
		PublicID string `json:"public_id"`
	}
	reply := owner.post(t, base+"/accounts", map[string]any{
		"name": name, "kind": kind, "opening_balance": opening,
	})
	if reply.status != http.StatusCreated {
		t.Fatalf("create account %s: %d %s", name, reply.status, reply.body)
	}
	reply.decode(t, &created)
	return created.PublicID
}

func createGroup(t *testing.T, owner *client, base, name string) string {
	t.Helper()
	var created struct {
		PublicID string `json:"public_id"`
	}
	reply := owner.post(t, base+"/category-groups", map[string]any{"name": name})
	if reply.status != http.StatusCreated {
		t.Fatalf("create group: %d %s", reply.status, reply.body)
	}
	reply.decode(t, &created)
	return created.PublicID
}

func createCategory(t *testing.T, owner *client, base, group, name string) string {
	t.Helper()
	var created struct {
		PublicID string `json:"public_id"`
	}
	reply := owner.post(t, base+"/categories", map[string]any{
		"group_public_id": group, "name": name,
	})
	if reply.status != http.StatusCreated {
		t.Fatalf("create category: %d %s", reply.status, reply.body)
	}
	reply.decode(t, &created)
	return created.PublicID
}

func (f ledgerFixture) createTransaction(t *testing.T, amount, memo string) string {
	t.Helper()
	var created struct {
		PublicID string `json:"public_id"`
	}
	reply := f.client.post(t, "/api/v1/budgets/"+f.budgetID+"/transactions", map[string]any{
		"account_public_id": f.checking, "category_public_id": f.food,
		"occurred_on": "2026-08-02", "amount": amount, "memo": memo,
	})
	if reply.status != http.StatusCreated {
		t.Fatalf("create transaction: %d %s", reply.status, reply.body)
	}
	reply.decode(t, &created)
	return created.PublicID
}

func TestLedgerEndToEndBalances(t *testing.T) {
	h := newHarness(t)
	ledger := h.ledger(t)
	base := "/api/v1/budgets/" + ledger.budgetID

	ledger.createTransaction(t, "-100.00", "Belanja")
	ledger.createTransaction(t, "-50.00", "Belanja lagi")
	ledger.createTransaction(t, "-25.00", "Kopi")

	splitReply := ledger.client.post(t, base+"/transactions", map[string]any{
		"account_public_id": ledger.checking, "occurred_on": "2026-08-03",
		"amount": "-30.00",
		"splits": []map[string]any{
			{"category_public_id": ledger.food, "amount": "-10.00"},
			{"category_public_id": ledger.fun, "amount": "-20.00"},
		},
	})
	if splitReply.status != http.StatusCreated {
		t.Fatalf("create split: %d %s", splitReply.status, splitReply.body)
	}

	transferReply := ledger.client.post(t, base+"/transactions/transfers", map[string]any{
		"from_account_public_id": ledger.checking,
		"to_account_public_id":   ledger.savings,
		"amount":                 "200.00", "occurred_on": "2026-08-04",
	})
	if transferReply.status != http.StatusCreated {
		t.Fatalf("transfer: %d %s", transferReply.status, transferReply.body)
	}
	var transfer struct {
		Items []struct {
			PublicID string `json:"public_id"`
		} `json:"items"`
	}
	transferReply.decode(t, &transfer)
	if len(transfer.Items) != 2 {
		t.Fatalf("transfer rows=%d", len(transfer.Items))
	}

	reconcileReply := ledger.client.post(
		t,
		base+"/accounts/"+ledger.checking+"/reconciliations",
		map[string]any{"statement_balance": "590.00", "reconciled_on": "2026-08-31"},
	)
	if reconcileReply.status != http.StatusCreated {
		t.Fatalf("reconcile: %d %s", reconcileReply.status, reconcileReply.body)
	}
	var reconciliation struct {
		AdjustmentID *string `json:"adjustment_transaction_id"`
	}
	reconcileReply.decode(t, &reconciliation)
	if reconciliation.AdjustmentID == nil {
		t.Fatalf("reconciliation must create an adjustment: %s", reconcileReply.body)
	}

	var reconciled struct {
		Items []struct {
			State string `json:"state"`
		} `json:"items"`
		Page struct {
			Total int64 `json:"total"`
		} `json:"page"`
	}
	ledger.client.get(
		t,
		base+"/transactions?account_id="+ledger.checking+"&state=reconciled",
	).decode(t, &reconciled)
	if reconciled.Page.Total != 6 {
		t.Fatalf("reconciled rows=%d, want 6", reconciled.Page.Total)
	}
	for _, item := range reconciled.Items {
		if item.State != "reconciled" {
			t.Fatalf("state=%q, want reconciled", item.State)
		}
	}

	var accounts struct {
		Items []struct {
			PublicID string `json:"public_id"`
			Balance  string `json:"balance"`
		} `json:"items"`
	}
	ledger.client.get(t, base+"/accounts").decode(t, &accounts)
	balances := map[string]string{}
	for _, account := range accounts.Items {
		balances[account.PublicID] = account.Balance
	}
	if balances[ledger.checking] != "590.00" {
		t.Fatalf("checking balance=%s, want 590.00", balances[ledger.checking])
	}
	if balances[ledger.savings] != "200.00" {
		t.Fatalf("savings balance=%s, want 200.00", balances[ledger.savings])
	}

	var list struct {
		Items []struct {
			PublicID     string `json:"public_id"`
			BalanceAfter string `json:"balance_after"`
			Amount       string `json:"amount"`
		} `json:"items"`
		Page struct {
			Page    int   `json:"page"`
			PerPage int   `json:"per_page"`
			Total   int64 `json:"total"`
			HasNext bool  `json:"has_next"`
		} `json:"page"`
	}
	ledger.client.get(t, base+"/transactions?account_id="+ledger.checking).
		decode(t, &list)
	if list.Page.Total != 6 || list.Page.PerPage != 50 {
		t.Fatalf("page=%+v", list.Page)
	}
	if len(list.Items) == 0 || list.Items[0].BalanceAfter != "590.00" {
		t.Fatalf("latest balance_after=%+v", list.Items)
	}
}

func TestTransferToAccountOfAnotherBudgetIsInvisible(t *testing.T) {
	h := newHarness(t)
	ledger := h.ledger(t)
	var other struct {
		PublicID string `json:"public_id"`
	}
	created := ledger.client.post(t, "/api/v1/budgets", map[string]any{
		"name": "Kantor", "first_month": "2026-08",
	})
	if created.status != http.StatusCreated {
		t.Fatalf("second budget: %d %s", created.status, created.body)
	}
	created.decode(t, &other)
	foreign := createAccount(
		t, ledger.client, "/api/v1/budgets/"+other.PublicID, "Bank Lain", "checking", "10.00",
	)
	reply := ledger.client.post(
		t,
		"/api/v1/budgets/"+ledger.budgetID+"/transactions/transfers",
		map[string]any{
			"from_account_public_id": ledger.checking,
			"to_account_public_id":   foreign,
			"amount":                 "1.00", "occurred_on": "2026-08-02",
		},
	)
	if reply.status != http.StatusNotFound {
		t.Fatalf("cross-budget transfer: %d %s", reply.status, reply.body)
	}
}

func TestNonMemberIsInvisibleOnEveryLedgerRoute(t *testing.T) {
	h := newHarness(t)
	ledger := h.ledger(t)
	base := "/api/v1/budgets/" + ledger.budgetID
	tamu, err := h.users().Create(context.Background(), users.CreateInput{
		Username: "tamu", DisplayName: "Tamu", Password: testPassword,
	})
	if err != nil {
		t.Fatalf("create tamu: %v", err)
	}
	stranger := h.client()
	stranger.get(t, "/api/v1/setup")
	if got := stranger.post(t, "/api/v1/auth/login", map[string]any{
		"username": "tamu", "password": testPassword,
	}); got.status != http.StatusOK {
		t.Fatalf("login: %d %s", got.status, got.body)
	}
	_ = tamu
	routes := []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/accounts", nil},
		{http.MethodPost, "/accounts", map[string]any{"name": "X", "kind": "cash"}},
		{http.MethodGet, "/categories", nil},
		{http.MethodGet, "/category-groups", nil},
		{http.MethodGet, "/payees", nil},
		{http.MethodGet, "/transactions", nil},
		{http.MethodPost, "/transactions", map[string]any{
			"account_public_id": ledger.checking, "occurred_on": "2026-08-02", "amount": "-1.00",
		}},
		{http.MethodPost, "/transactions/transfers", map[string]any{
			"from_account_public_id": ledger.checking,
			"to_account_public_id":   ledger.savings,
			"amount":                 "1.00", "occurred_on": "2026-08-02",
		}},
		{http.MethodPost, "/accounts/" + ledger.checking + "/reconciliations", map[string]any{
			"statement_balance": "0.00", "reconciled_on": "2026-08-31",
		}},
		{http.MethodGet, "/schedules", nil},
		{http.MethodGet, "/schedules/due?until=2026-08-31", nil},
	}
	for _, route := range routes {
		reply := stranger.do(t, route.method, base+route.path, route.body, nil)
		if reply.status != http.StatusNotFound {
			t.Fatalf("stranger %s %s: %d %s", route.method, route.path, reply.status, reply.body)
		}
	}
}

func TestBudgetMonthScenario(t *testing.T) {
	h := newHarness(t)
	ledger := h.ledger(t)
	base := "/api/v1/budgets/" + ledger.budgetID

	if got := ledger.client.post(t, base+"/transactions", map[string]any{
		"account_public_id": ledger.checking, "occurred_on": "2026-08-01",
		"amount": "1000000.00",
	}); got.status != http.StatusCreated {
		t.Fatalf("inflow: %d %s", got.status, got.body)
	}
	assign := ledger.client.do(t, http.MethodPut, base+"/months/2026-08/assignments",
		map[string]any{"items": []map[string]any{
			{"category_id": ledger.food, "amount_minor": "300000.00"},
		}}, nil)
	if assign.status != http.StatusOK {
		t.Fatalf("assign: %d %s", assign.status, assign.body)
	}
	if got := ledger.client.post(t, base+"/transactions", map[string]any{
		"account_public_id": ledger.checking, "category_public_id": ledger.food,
		"occurred_on": "2026-08-05", "amount": "-350000.00",
	}); got.status != http.StatusCreated {
		t.Fatalf("spend: %d %s", got.status, got.body)
	}

	var august monthReply
	ledger.client.get(t, base+"/months/2026-08").decode(t, &august)
	if august.RTA != "700000.00" || august.available(ledger.food) != "-50000.00" {
		t.Fatalf("august=%+v", august)
	}
	var september monthReply
	ledger.client.get(t, base+"/months/2026-09").decode(t, &september)
	if september.RTA != "650000.00" || september.available(ledger.food) != "0.00" {
		t.Fatalf("september=%+v", september)
	}
}

type monthReply struct {
	RTA    string `json:"rta_minor"`
	Groups []struct {
		Categories []struct {
			ID        string `json:"id"`
			Available string `json:"available_minor"`
		} `json:"categories"`
	} `json:"groups"`
}

func (m monthReply) available(categoryPublicID string) string {
	for _, group := range m.Groups {
		for _, category := range group.Categories {
			if category.ID == categoryPublicID {
				return category.Available
			}
		}
	}
	return ""
}

func createGroupWithOrder(t *testing.T, owner *client, base, name string, order int) string {
	t.Helper()
	var created struct {
		PublicID string `json:"public_id"`
	}
	reply := owner.post(t, base+"/category-groups", map[string]any{
		"name": name, "sort_order": order,
	})
	if reply.status != http.StatusCreated {
		t.Fatalf("create group %s: %d %s", name, reply.status, reply.body)
	}
	reply.decode(t, &created)
	return created.PublicID
}

func TestCategoryReorderLocksPaymentGroup(t *testing.T) {
	h := newHarness(t)
	owner := h.seeded(t)
	var budgets struct {
		Items []struct {
			PublicID string `json:"public_id"`
		} `json:"items"`
	}
	owner.get(t, "/api/v1/budgets").decode(t, &budgets)
	base := "/api/v1/budgets/" + budgets.Items[0].PublicID

	createAccount(t, owner, base, "Kartu", "credit_card", "0.00")
	first := createGroupWithOrder(t, owner, base, "Satu", 10)
	second := createGroupWithOrder(t, owner, base, "Dua", 20)

	type groupItem struct {
		PublicID string `json:"public_id"`
		Name     string `json:"name"`
		Locked   bool   `json:"is_locked"`
	}
	var groups struct {
		Items []groupItem `json:"items"`
	}
	owner.get(t, base+"/category-groups").decode(t, &groups)
	ids := make([]string, 0, len(groups.Items))
	lockedIndex := -1
	lockedID := ""
	for index, item := range groups.Items {
		ids = append(ids, item.PublicID)
		if item.Locked {
			lockedIndex = index
			lockedID = item.PublicID
		}
	}
	if lockedIndex < 0 {
		t.Fatalf("no locked payment group in %+v", groups.Items)
	}
	moved := append([]string(nil), ids...)
	target := 0
	if lockedIndex == 0 {
		target = 1
	}
	moved[target], moved[lockedIndex] = moved[lockedIndex], moved[target]
	bad := owner.do(
		t,
		http.MethodPut,
		base+"/category-groups/order",
		map[string]any{"ids": moved},
		nil,
	)
	if bad.status != http.StatusConflict {
		t.Fatalf("move locked group: %d %s", bad.status, bad.body)
	}

	valid := append([]string(nil), ids...)
	swapA, swapB := -1, -1
	for index, id := range ids {
		if id == lockedID {
			continue
		}
		if swapA < 0 {
			swapA = index
		} else if swapB < 0 {
			swapB = index
		}
	}
	if swapA >= 0 && swapB >= 0 {
		valid[swapA], valid[swapB] = valid[swapB], valid[swapA]
	}
	ok := owner.do(
		t,
		http.MethodPut,
		base+"/category-groups/order",
		map[string]any{"ids": valid},
		nil,
	)
	if ok.status != http.StatusOK {
		t.Fatalf("reorder groups: %d %s", ok.status, ok.body)
	}
	var reordered struct {
		Items []groupItem `json:"items"`
	}
	ok.decode(t, &reordered)
	if len(reordered.Items) != len(ids) || reordered.Items[lockedIndex].PublicID != lockedID ||
		!reordered.Items[lockedIndex].Locked {
		t.Fatalf("locked group moved: %+v", reordered.Items)
	}

	createCategory(t, owner, base, first, "Listrik")
	createCategory(t, owner, base, second, "Air")
	type categoryItem struct {
		PublicID      string `json:"public_id"`
		GroupPublicID string `json:"group_public_id"`
		Name          string `json:"name"`
		SortOrder     int    `json:"sort_order"`
	}
	var categories struct {
		Items  []categoryItem `json:"items"`
		Groups []groupItem    `json:"groups"`
	}
	owner.get(t, base+"/categories").decode(t, &categories)
	categoryIDs := make([]string, 0, len(categories.Items))
	paymentCategory := categoryItem{}
	for _, item := range categories.Items {
		categoryIDs = append(categoryIDs, item.PublicID)
		if item.GroupPublicID == lockedID {
			paymentCategory = item
		}
	}
	reversed := append([]string(nil), categoryIDs...)
	for left, right := 0, len(reversed)-1; left < right; left, right = left+1, right-1 {
		reversed[left], reversed[right] = reversed[right], reversed[left]
	}
	groupOf := map[string]string{}
	for _, item := range categories.Items {
		groupOf[item.PublicID] = item.GroupPublicID
	}
	orderItems := make([]map[string]string, 0, len(reversed))
	for _, id := range reversed {
		orderItems = append(orderItems, map[string]string{"id": id, "group_id": groupOf[id]})
	}
	// The locked group holds one payment category, so its relative order is unchanged.
	orderReply := owner.do(
		t,
		http.MethodPut,
		base+"/categories/order",
		map[string]any{"items": orderItems},
		nil,
	)
	if orderReply.status != http.StatusOK {
		t.Fatalf("reorder categories: %d %s", orderReply.status, orderReply.body)
	}
	if paymentCategory.PublicID != "" {
		patch := owner.do(
			t,
			http.MethodPatch,
			base+"/categories/"+paymentCategory.PublicID,
			map[string]any{
				"group_public_id": paymentCategory.GroupPublicID,
				"name":            paymentCategory.Name,
				"sort_order":      99,
			},
			nil,
		)
		if patch.status != http.StatusConflict {
			t.Fatalf("patch locked category order: %d %s", patch.status, patch.body)
		}
	}
}
