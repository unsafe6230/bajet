package budget

import (
	"fmt"
	"testing"

	"bajet/internal/platform/money"

	"codeberg.org/mrrizkin/dstsim"
)

type monthWorld struct {
	input   MonthInput
	nextID  int64
	groupID int64
}

func TestSimulationMonth(t *testing.T) {
	const seed = int64(20261212)
	cfg := dstsim.DefaultConfig(seed)
	cfg.Ops = 80
	cfg.ReplayHint = func(seed int64) string {
		return fmt.Sprintf(
			"go test ./internal/features/budget -run TestSimulationMonth (seed %d)",
			seed,
		)
	}
	t.Logf("dstsim seed: %d", seed)
	dstsim.NewHarness(cfg, monthSandbox).Run()
}

func monthSandbox(sim *dstsim.Sim) {
	world := newMonthWorld()
	register := func(name string, weight int, run func(rng *dstsim.RNG)) {
		sim.Register(dstsim.OpEntry{
			Name:   name,
			Weight: weight,
			Run: func(rng *dstsim.RNG, _ *dstsim.Clock) error {
				run(rng)
				return nil
			},
		})
	}
	register("inflow", 3, world.inflow)
	register("cash_spend", 4, world.cashSpend)
	register("card_spend", 3, world.cardSpend)
	register("assign", 3, world.assign)
	register("move", 2, world.move)
	register("snooze", 1, world.snooze)
	register("yearly_target", 1, world.yearlyTarget)
	register("pay_card", 2, world.payCard)

	sim.Invariant(func(sequence int) {
		for _, month := range []string{"2026-01", "2026-02", "2026-03"} {
			world.input.Month = month
			result, err := Month(world.input)
			sim.Assertf(sequence, err == nil, "month %s: %v", month, err)
			left := mustAdd(result.RTA, sumAvailable(result))
			right := mustSub(balanceAt(world.input, month),
				cardPaymentsThrough(world.input, month))
			sim.Assertf(sequence, left == right,
				"month %s: rta %s + avail %s != balance %s - payments %s",
				month, result.RTA, sumAvailable(result),
				balanceAt(world.input, month),
				cardPaymentsThrough(world.input, month))
		}
	})
}

func newMonthWorld() *monthWorld {
	input := baseInput("2026-01", 10, 20, 30)
	input.Categories[0].Name = "Belanja"
	input.Categories[1].Name = "Transport"
	input.Categories[2].Name = "Pembayaran Kartu"
	input.Accounts[1].PaymentCategoryID = categoryID(30)
	input.Targets = []TargetRaw{
		{CategoryID: 10, Cadence: "monthly", Behavior: "set_aside", Amount: units(300_000)},
		{CategoryID: 20, Cadence: "weekly", Behavior: "refill", Amount: units(50_000)},
	}
	return &monthWorld{input: input, nextID: 100, groupID: 1}
}

func (w *monthWorld) month(rng *dstsim.RNG) string {
	return []string{"2026-01", "2026-02", "2026-03"}[rng.IntN(3)]
}

func (w *monthWorld) add(accountID int64, category *int64, month string, amount money.Amount) {
	w.nextID++
	w.input.Transactions = append(w.input.Transactions, TransactionRaw{
		ID: w.nextID, AccountID: accountID, CategoryID: category,
		OccurredOn: month + "-10", Amount: amount,
	})
}

func (w *monthWorld) inflow(rng *dstsim.RNG) {
	w.add(1, nil, w.month(rng), units(int64(rng.IntN(400_000)+50_000)))
}

func (w *monthWorld) cashSpend(rng *dstsim.RNG) {
	category := int64(10)
	if rng.IntN(2) == 0 {
		category = 20
	}
	w.add(1, categoryID(category), w.month(rng),
		units(-int64(rng.IntN(150_000)+1_000)))
}

func (w *monthWorld) cardSpend(rng *dstsim.RNG) {
	category := int64(10)
	if rng.IntN(2) == 0 {
		category = 20
	}
	w.add(2, categoryID(category), w.month(rng),
		units(-int64(rng.IntN(120_000)+1_000)))
}

func (w *monthWorld) assign(rng *dstsim.RNG) {
	category := int64(10 + rng.IntN(2)*10)
	w.input.Assignments = append(w.input.Assignments, AssignmentRaw{
		Month: w.month(rng), CategoryID: category,
		Amount: units(int64(rng.IntN(250_000))),
	})
}

func (w *monthWorld) move(rng *dstsim.RNG) {
	amount := units(int64(rng.IntN(80_000) + 1_000))
	month := w.month(rng)
	w.input.Assignments = append(w.input.Assignments,
		AssignmentRaw{Month: month, CategoryID: 10, Amount: amount.Neg()},
		AssignmentRaw{Month: month, CategoryID: 20, Amount: amount},
	)
}

func (w *monthWorld) snooze(rng *dstsim.RNG) {
	category := int64(10 + rng.IntN(2)*10)
	month := []string{"2026-01", "2026-02", "2026-03"}[rng.IntN(3)]
	for index, snooze := range w.input.Snoozes {
		if snooze.CategoryID == category && snooze.Month == month {
			w.input.Snoozes = append(w.input.Snoozes[:index], w.input.Snoozes[index+1:]...)
			return
		}
	}
	w.input.Snoozes = append(w.input.Snoozes, SnoozeRaw{CategoryID: category, Month: month})
}

func (w *monthWorld) yearlyTarget(*dstsim.RNG) {
	w.input.Targets = []TargetRaw{
		{CategoryID: 10, Cadence: "monthly", Behavior: "set_aside", Amount: units(300_000)},
		{CategoryID: 20, Cadence: "weekly", Behavior: "refill", Amount: units(50_000)},
		{
			CategoryID: 30, Cadence: "yearly", Behavior: "set_aside", Amount: units(600_000),
			DueMonth: intPtr(12),
		},
	}
}

func (w *monthWorld) payCard(rng *dstsim.RNG) {
	amount := units(int64(rng.IntN(100_000) + 1_000))
	month := w.month(rng)
	w.groupID++
	group := fmt.Sprintf("trf_%d", w.groupID)
	w.nextID++
	w.input.Transactions = append(w.input.Transactions,
		TransactionRaw{
			ID: w.nextID, AccountID: 1, CategoryID: categoryID(30),
			OccurredOn: month + "-20", Amount: amount.Neg(), TransferGroupID: &group,
		},
		TransactionRaw{
			ID: w.nextID + 1, AccountID: 2, OccurredOn: month + "-20",
			Amount: amount, TransferGroupID: &group,
		},
	)
	w.nextID++
}

func cardPaymentsThrough(input MonthInput, month string) money.Amount {
	cardAccounts := make(map[int64]bool)
	for _, account := range input.Accounts {
		if account.Kind == "credit_card" {
			cardAccounts[account.ID] = true
		}
	}
	var total money.Amount
	for _, transaction := range input.Transactions {
		if transaction.OccurredOn[:7] > month || transaction.CategoryID == nil {
			continue
		}
		if transaction.TransferGroupID == nil || cardAccounts[transaction.AccountID] {
			continue
		}
		total = mustAdd(total, transaction.Amount.Neg())
	}
	return total
}

func intPtr(value int) *int { return &value }
