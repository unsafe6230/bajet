package budget

import (
	"testing"
	"testing/quick"

	"bajet/internal/platform/money"
)

type monthOps struct {
	Inflow [3]int32
	Spends [3][3]int32
	Assign [3][3]int32
	Target int32
	Snooze int32
}

func TestPropertyMonthIdentity(t *testing.T) {
	property := func(ops monthOps) bool {
		input := baseInput("2026-01", 10, 20, 30)
		input.Categories[0].Name = "A"
		input.Categories[1].Name = "B"
		input.Categories[2].Name = "C"
		for index, month := range []string{"2026-01", "2026-02", "2026-03"} {
			if ops.Inflow[index] != 0 {
				appendInflow(&input, month, 1,
					units(int64(abs(ops.Inflow[index]))%900_000+1))
			}
			for category := 0; category < 3; category++ {
				raw := ops.Spends[index][category]
				if raw == 0 {
					continue
				}
				appendSpend(&input, month, 1, int64(category+1)*10,
					units(-(int64(abs(raw))%500_000 + 1)))
			}
			for category := 0; category < 3; category++ {
				raw := ops.Assign[index][category]
				if raw == 0 {
					continue
				}
				input.Assignments = append(input.Assignments, AssignmentRaw{
					Month: month, CategoryID: int64(category+1) * 10,
					Amount: units(int64(abs(raw)) % 700_000),
				})
			}
		}
		input.Targets = []TargetRaw{{
			CategoryID: 10, Cadence: cadenceFor(ops.Target),
			Behavior: behaviorFor(ops.Target), Amount: units(100_000),
		}}
		if ops.Snooze != 0 {
			input.Snoozes = []SnoozeRaw{{CategoryID: 10, Month: "2026-02"}}
		}
		for _, month := range []string{"2026-01", "2026-02", "2026-03"} {
			input.Month = month
			result, err := Month(input)
			if err != nil {
				t.Logf("month %s: %v", month, err)
				return false
			}
			if result.RTA+sumAvailable(result) != balanceAt(input, month) {
				t.Logf(
					"month %s: rta %s + avail %s != balance %s",
					month, result.RTA, sumAvailable(result), balanceAt(input, month),
				)
				return false
			}
		}
		return true
	}
	if err := quick.Check(property, &quick.Config{MaxCount: 80}); err != nil {
		t.Fatalf("month identity property failed: %v", err)
	}
}

func TestPropertyRTAIsNotClamped(t *testing.T) {
	property := func(assign int32) bool {
		input := baseInput("2026-01", 10)
		amount := units(int64(abs(assign))%500_000 + 1)
		input.Assignments = []AssignmentRaw{{Month: "2026-01", CategoryID: 10, Amount: amount}}
		result, err := Month(input)
		if err != nil {
			return false
		}
		return result.RTA == amount.Neg()
	}
	if err := quick.Check(property, &quick.Config{MaxCount: 40}); err != nil {
		t.Fatalf("RTA property failed: %v", err)
	}
}

func sumAvailable(result MonthResult) money.Amount {
	var total money.Amount
	for _, group := range result.Groups {
		for _, category := range group.Categories {
			total = mustAdd(total, category.Available)
		}
	}
	return total
}

func balanceAt(input MonthInput, month string) money.Amount {
	var total money.Amount
	for _, account := range input.Accounts {
		if !account.IsOnBudget {
			continue
		}
		total = mustAdd(total, account.OpeningBalance)
		for _, transaction := range input.Transactions {
			if transaction.AccountID == account.ID && transaction.OccurredOn[:7] <= month {
				total = mustAdd(total, transaction.Amount)
			}
		}
	}
	return total
}

func abs(value int32) int32 {
	if value < 0 {
		return -value
	}
	return value
}

func cadenceFor(seed int32) string {
	cadences := []string{"monthly", "weekly", "yearly", "custom", "by_date"}
	return cadences[int(abs(seed))%len(cadences)]
}

func behaviorFor(seed int32) string {
	behaviors := []string{"set_aside", "refill", "have_balance"}
	return behaviors[int(abs(seed)/3)%len(behaviors)]
}
