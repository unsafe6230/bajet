package transactions

import (
	"context"
	"fmt"
	"testing"

	"bajet/internal/platform/money"

	"codeberg.org/mrrizkin/dstsim"
)

func TestSimulationLedger(t *testing.T) {
	const seed = int64(20260801)
	cfg := dstsim.DefaultConfig(seed)
	cfg.Ops = 200
	cfg.ReplayHint = func(seed int64) string {
		return fmt.Sprintf(
			"go test ./internal/features/transactions -run TestSimulationLedger (seed %d)",
			seed,
		)
	}
	t.Logf("dstsim seed: %d", seed)
	dstsim.NewHarness(cfg, ledgerSandbox).Run()
}

func ledgerSandbox(sim *dstsim.Sim) {
	fx := newFixture()
	ctx := context.Background()
	expected := map[int64]money.Amount{
		fx.checking: money.MustFromUnits(1000),
		fx.savings:  0,
	}
	created := make([]string, 0, 32)

	register := func(name string, weight int, run func(rng *dstsim.RNG) error) {
		sim.Register(dstsim.OpEntry{
			Name:   name,
			Weight: weight,
			Run:    func(rng *dstsim.RNG, _ *dstsim.Clock) error { return run(rng) },
		})
	}

	register("create_split", 4, func(rng *dstsim.RNG) error {
		first := money.FromMinor(-int64(rng.IntN(900) + 1))
		second := money.FromMinor(-int64(rng.IntN(900) + 1))
		total, err := first.Add(second)
		if err != nil {
			return err
		}
		result, err := fx.service.Create(ctx, 1, 1, CreateRequest{
			AccountPublicID: "acc_checking", OccurredOn: "2026-08-02", Amount: total.String(),
			Splits: []SplitRequest{
				{CategoryPublicID: "cat_food", Amount: first.String()},
				{CategoryPublicID: "cat_fun", Amount: second.String()},
			},
		})
		if err != nil {
			return fmt.Errorf("create split: %w", err)
		}
		expected[fx.checking] = add(expected[fx.checking], result.Amount)
		created = append(created, result.PublicID)
		return nil
	})

	register("create", 3, func(rng *dstsim.RNG) error {
		amount := money.FromMinor(-int64(rng.IntN(5000) + 1))
		result, err := fx.service.Create(ctx, 1, 1, CreateRequest{
			AccountPublicID: "acc_checking", CategoryPublicID: "cat_food",
			OccurredOn: "2026-08-03", Amount: amount.String(),
		})
		if err != nil {
			return fmt.Errorf("create: %w", err)
		}
		expected[fx.checking] = add(expected[fx.checking], result.Amount)
		created = append(created, result.PublicID)
		return nil
	})

	register("transfer", 3, func(rng *dstsim.RNG) error {
		amount := money.FromMinor(int64(rng.IntN(2000) + 1))
		rows, err := fx.service.Transfer(ctx, 1, 1, TransferRequest{
			FromAccountPublicID: "acc_checking", ToAccountPublicID: "acc_savings",
			Amount: amount.String(), OccurredOn: "2026-08-04",
		})
		if err != nil {
			return fmt.Errorf("transfer: %w", err)
		}
		for _, row := range rows {
			expected[row.AccountID] = add(expected[row.AccountID], row.Amount)
		}
		return nil
	})

	register("delete", 2, func(rng *dstsim.RNG) error {
		if len(created) == 0 {
			return nil
		}
		index := rng.IntN(len(created))
		before, err := fx.service.Get(ctx, 1, created[index])
		if err != nil {
			return nil
		}
		if err := fx.service.Delete(ctx, 1, before.PublicID); err != nil {
			return fmt.Errorf("delete: %w", err)
		}
		expected[before.AccountID] = add(expected[before.AccountID], before.Amount.Neg())
		created = append(created[:index], created[index+1:]...)
		return nil
	})

	sim.Invariant(func(seq int) {
		for accountID, want := range expected {
			got := fx.repo.Balance(accountID)
			sim.Assertf(seq, got == want, "account %d balance %s, want %s", accountID, got, want)
		}
		for _, row := range fx.repo.Rows() {
			if len(row.Splits) == 0 {
				continue
			}
			sum, err := splitSum(row.Splits)
			sim.Assertf(seq, err == nil && sum == row.Amount,
				"split %s sums %s, parent %s", row.PublicID, sum, row.Amount)
		}
	})
}

func add(left, right money.Amount) money.Amount {
	sum, err := left.Add(right)
	if err != nil {
		panic(err)
	}
	return sum
}
