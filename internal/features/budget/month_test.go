package budget

import (
	"testing"

	"bajet/internal/platform/money"
)

func units(value int64) money.Amount { return money.MustFromUnits(value) }

func categoryID(value int64) *int64 { return &value }

func groupText(value string) *string { return &value }

func baseInput(month string, categories ...int64) MonthInput {
	input := MonthInput{
		FirstMonth: "2026-01", Month: month,
		Groups: []GroupRaw{{ID: 1, PublicID: "grp_1", Name: "Rumah", SortOrder: 1}},
		Accounts: []AccountRaw{
			{ID: 1, PublicID: "acc_bank", Name: "Bank", Kind: "checking", IsOnBudget: true},
			{ID: 2, PublicID: "acc_card", Name: "Kartu", Kind: "credit_card", IsOnBudget: true},
		},
	}
	for index, id := range categories {
		input.Categories = append(input.Categories, CategoryRaw{
			ID:       id,
			PublicID: "cat_" + string(rune('A'+index)),
			GroupID:  1,
			Name:     "Pos " + string(rune('A'+index)),
		})
	}
	return input
}

func appendSpend(input *MonthInput, month string, account, category int64, amount money.Amount) {
	input.Transactions = append(input.Transactions, TransactionRaw{
		ID: int64(len(input.Transactions) + 1), AccountID: account,
		CategoryID: categoryID(category), OccurredOn: month + "-05", Amount: amount,
	})
}

func appendInflow(input *MonthInput, month string, account int64, amount money.Amount) {
	input.Transactions = append(input.Transactions, TransactionRaw{
		ID: int64(len(input.Transactions) + 1), AccountID: account,
		OccurredOn: month + "-01", Amount: amount,
	})
}

func TestGoldenAssignedSpendingLeavesFiftyThousand(t *testing.T) {
	input := baseInput("2026-01", 10)
	input.Assignments = []AssignmentRaw{{Month: "2026-01", CategoryID: 10, Amount: units(200_000)}}
	appendSpend(&input, "2026-01", 1, 10, units(-150_000))
	result, err := Month(input)
	if err != nil {
		t.Fatalf("month: %v", err)
	}
	category := result.Groups[0].Categories[0]
	if category.Assigned != units(200_000) || category.Activity != units(-150_000) ||
		category.Available != units(50_000) {
		t.Fatalf("category=%+v", category)
	}
}

func TestGoldenOverspendResetsAndReducesNextRTA(t *testing.T) {
	input := baseInput("2026-01", 10)
	appendSpend(&input, "2026-01", 1, 10, units(-50_000))
	january, err := Month(input)
	if err != nil {
		t.Fatalf("january: %v", err)
	}
	if january.Overspend != units(50_000) || january.RTA != 0 {
		t.Fatalf("january=%+v", january)
	}
	input.Month = "2026-02"
	february, err := Month(input)
	if err != nil {
		t.Fatalf("february: %v", err)
	}
	category := february.Groups[0].Categories[0]
	if category.Available != 0 {
		t.Fatalf("february available=%s", category.Available)
	}
	if february.RTA != units(-50_000) {
		t.Fatalf("february RTA=%s", february.RTA)
	}
}

func TestGoldenRefillTargetUnderfunded(t *testing.T) {
	input := baseInput("2026-01", 10)
	input.Assignments = []AssignmentRaw{{Month: "2026-01", CategoryID: 10, Amount: units(100_000)}}
	input.Targets = []TargetRaw{{
		CategoryID: 10, Cadence: "monthly", Behavior: "refill", Amount: units(500_000),
	}}
	result, err := Month(input)
	if err != nil {
		t.Fatalf("month: %v", err)
	}
	target := result.Groups[0].Categories[0].Target
	if target == nil || target.Underfunded != units(400_000) {
		t.Fatalf("target=%+v", target)
	}
}

func TestCardSpendingAndPaymentMoveTheRightColumns(t *testing.T) {
	input := baseInput("2026-01", 10, 20)
	input.Accounts[1].PaymentCategoryID = categoryID(20)
	appendSpend(&input, "2026-01", 2, 10, units(-100_000))

	january, err := Month(input)
	if err != nil {
		t.Fatalf("january: %v", err)
	}
	spend := january.Groups[0].Categories[0]
	if spend.Available != units(-100_000) || january.Overspend != units(100_000) {
		t.Fatalf("spend=%+v month=%+v", spend, january)
	}

	input.Month = "2026-02"
	february, err := Month(input)
	if err != nil {
		t.Fatalf("february: %v", err)
	}
	if february.RTA != units(-100_000) {
		t.Fatalf("february RTA=%s", february.RTA)
	}

	paidInput := baseInput("2026-01", 10, 20)
	paidInput.Accounts[1].PaymentCategoryID = categoryID(20)
	appendInflow(&paidInput, "2026-01", 1, units(100_000))
	appendSpend(&paidInput, "2026-01", 2, 10, units(-100_000))
	pay(&paidInput, "2026-01", 20, units(100_000))
	paid, err := Month(paidInput)
	if err != nil {
		t.Fatalf("paid: %v", err)
	}
	payment := paid.Groups[0].Categories[1]
	if payment.Available != units(-100_000) {
		t.Fatalf("payment available=%s", payment.Available)
	}
	if paid.CreditAccounts[0].Balance != 0 {
		t.Fatalf("card balance=%s", paid.CreditAccounts[0].Balance)
	}
	if balance(paidInput) != 0 {
		t.Fatalf("total on-budget=%s, want 0", balance(paidInput))
	}
}

func pay(input *MonthInput, month string, category int64, amount money.Amount) {
	group := "trf_1"
	input.Transactions = append(input.Transactions,
		TransactionRaw{
			ID: 10, AccountID: 1, CategoryID: categoryID(category),
			OccurredOn: month + "-09", Amount: amount.Neg(), TransferGroupID: &group,
		},
		TransactionRaw{
			ID: 11, AccountID: 2, OccurredOn: month + "-09", Amount: amount,
			TransferGroupID: &group,
		},
	)
}

func balance(input MonthInput) money.Amount {
	var total money.Amount
	for _, account := range input.Accounts {
		if !account.IsOnBudget {
			continue
		}
		total = mustAdd(total, account.OpeningBalance)
		for _, transaction := range input.Transactions {
			if transaction.AccountID == account.ID {
				total = mustAdd(total, transaction.Amount)
			}
		}
	}
	return total
}

func TestTargetCadencesAndSnooze(t *testing.T) {
	input := baseInput("2026-02", 10)
	input.Categories[0].Name = "Pos A"
	input.Targets = []TargetRaw{{
		CategoryID: 10, Cadence: "weekly", Behavior: "set_aside", Amount: units(70_000),
	}}
	result, err := Month(input)
	if err != nil {
		t.Fatalf("month: %v", err)
	}
	target := result.Groups[0].Categories[0].Target
	if target == nil || target.Underfunded != units(280_000) {
		t.Fatalf("weekly target=%+v", target)
	}
	input.Snoozes = []SnoozeRaw{{CategoryID: 10, Month: "2026-02"}}
	result, err = Month(input)
	if err != nil {
		t.Fatalf("snoozed month: %v", err)
	}
	target = result.Groups[0].Categories[0].Target
	if target == nil || target.Underfunded != 0 || !target.Snoozed {
		t.Fatalf("snoozed target=%+v", target)
	}
}

var _ = groupText

func TestCardBalanceStopsAtSelectedMonthEnd(t *testing.T) {
	input := baseInput("2026-01", 10, 20)
	input.Accounts[1].PaymentCategoryID = categoryID(20)
	appendSpend(&input, "2026-01", 2, 10, units(-100_000))
	appendSpend(&input, "2026-02", 2, 10, units(-25_000))

	january, err := Month(input)
	if err != nil {
		t.Fatalf("january: %v", err)
	}
	if january.CreditAccounts[0].Balance != units(-100_000) {
		t.Fatalf("january card balance=%s, want -100000", january.CreditAccounts[0].Balance)
	}

	input.Month = "2026-02"
	february, err := Month(input)
	if err != nil {
		t.Fatalf("february: %v", err)
	}
	if february.CreditAccounts[0].Balance != units(-125_000) {
		t.Fatalf("february card balance=%s, want -125000", february.CreditAccounts[0].Balance)
	}
}

func TestGroupsSortByOrderThenName(t *testing.T) {
	input := baseInput("2026-01", 10, 20, 30)
	input.Categories[0].Name = "Apel"
	input.Categories[0].SortOrder = 2
	input.Categories[1].Name = "Zebra"
	input.Categories[1].SortOrder = 1
	input.Categories[2].Name = "Anggur"
	input.Categories[2].SortOrder = 1

	result, err := Month(input)
	if err != nil {
		t.Fatalf("month: %v", err)
	}
	got := make([]string, 0, len(result.Groups[0].Categories))
	for _, category := range result.Groups[0].Categories {
		got = append(got, category.Name)
	}
	want := []string{"Anggur", "Zebra", "Apel"}
	if len(got) != len(want) {
		t.Fatalf("categories=%v", got)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("categories=%v, want %v", got, want)
		}
	}
}

func TestPaymentGroupIsLocked(t *testing.T) {
	input := baseInput("2026-01", 10, 20)
	input.Accounts[1].PaymentCategoryID = categoryID(20)
	result, err := Month(input)
	if err != nil {
		t.Fatalf("month: %v", err)
	}
	if !result.Groups[0].IsLocked {
		t.Fatal("group containing payment category must be locked")
	}
	plain := baseInput("2026-01", 10)
	result, err = Month(plain)
	if err != nil {
		t.Fatalf("month: %v", err)
	}
	if result.Groups[0].IsLocked {
		t.Fatal("ordinary group must not be locked")
	}
}
