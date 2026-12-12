package transactions

import (
	"context"
	"fmt"
	"testing"
	"testing/quick"
	"time"

	"bajet/internal/platform/money"
)

type propertyInput struct {
	Ops [24]int32
}

type propertyWorld struct {
	fx       fixture
	expected map[int64]money.Amount
	created  []string
	failure  string
}

func TestPropertyLedgerBalancesAndSplitSums(t *testing.T) {
	property := func(input propertyInput) bool {
		world := newPropertyWorld()
		world.failure = ""
		for index, raw := range input.Ops {
			world.apply(raw)
			if world.failure != "" {
				t.Logf("op %d (%d): %s", index, raw, world.failure)
				return false
			}
		}
		return true
	}
	if err := quick.Check(property, &quick.Config{MaxCount: 40}); err != nil {
		t.Fatalf("ledger property failed: %v", err)
	}
}

func newPropertyWorld() *propertyWorld {
	fx := newFixture()
	return &propertyWorld{
		fx: fx,
		expected: map[int64]money.Amount{
			fx.checking: money.MustFromUnits(1000),
			fx.savings:  0,
		},
	}
}

func (w *propertyWorld) apply(raw int32) {
	value := int64(raw)
	if value < 0 {
		value = -value
	}
	switch value % 5 {
	case 0:
		w.create(value)
	case 1:
		w.createSplit(value)
	case 2:
		w.transfer(value)
	case 3:
		w.update(value)
	case 4:
		w.delete(value)
	}
	w.check()
}

func (w *propertyWorld) create(value int64) {
	amount := money.FromMinor(-(value%4000 + 1))
	created, err := w.fx.service.Create(context.Background(), 1, 1, CreateRequest{
		AccountPublicID: "acc_checking", CategoryPublicID: "cat_food",
		OccurredOn: "2026-08-02", Amount: amount.String(),
	})
	if err != nil {
		return
	}
	w.expected[w.fx.checking] = mustAdd(w.expected[w.fx.checking], created.Amount)
	w.created = append(w.created, created.PublicID)
}

func (w *propertyWorld) createSplit(value int64) {
	first := money.FromMinor(-(value%1500 + 1))
	second := money.FromMinor(-(value%700 + 1))
	total, err := first.Add(second)
	if err != nil {
		w.failure = err.Error()
		return
	}
	created, err := w.fx.service.Create(context.Background(), 1, 1, CreateRequest{
		AccountPublicID: "acc_checking", OccurredOn: "2026-08-02", Amount: total.String(),
		Splits: []SplitRequest{
			{CategoryPublicID: "cat_food", Amount: first.String()},
			{CategoryPublicID: "cat_fun", Amount: second.String()},
		},
	})
	if err != nil {
		w.failure = fmt.Sprintf("split create: %v", err)
		return
	}
	w.expected[w.fx.checking] = mustAdd(w.expected[w.fx.checking], created.Amount)
	w.created = append(w.created, created.PublicID)
}

func (w *propertyWorld) transfer(value int64) {
	amount := money.FromMinor(value%2000 + 1)
	rows, err := w.fx.service.Transfer(context.Background(), 1, 1, TransferRequest{
		FromAccountPublicID: "acc_checking", ToAccountPublicID: "acc_savings",
		Amount: amount.String(), OccurredOn: "2026-08-03",
	})
	if err != nil {
		w.failure = fmt.Sprintf("transfer: %v", err)
		return
	}
	for _, row := range rows {
		w.expected[row.AccountID] = mustAdd(w.expected[row.AccountID], row.Amount)
	}
}

func (w *propertyWorld) update(value int64) {
	if len(w.created) == 0 {
		return
	}
	publicID := w.created[int(value)%len(w.created)]
	before, err := w.fx.service.Get(context.Background(), 1, publicID)
	if err != nil || len(before.Splits) > 0 {
		return
	}
	amount := money.FromMinor(-(value%3000 + 1))
	updated, err := w.fx.service.Update(context.Background(), 1, publicID, UpdateRequest{
		Amount: ptr(amount.String()),
	})
	if err != nil {
		w.failure = fmt.Sprintf("update: %v", err)
		return
	}
	delta, err := updated.Amount.Sub(before.Amount)
	if err != nil {
		w.failure = err.Error()
		return
	}
	w.expected[updated.AccountID] = mustAdd(w.expected[updated.AccountID], delta)
}

func (w *propertyWorld) delete(value int64) {
	if len(w.created) == 0 {
		return
	}
	index := int(value) % len(w.created)
	publicID := w.created[index]
	before, err := w.fx.service.Get(context.Background(), 1, publicID)
	if err != nil {
		return
	}
	if err := w.fx.service.Delete(context.Background(), 1, publicID); err != nil {
		w.failure = fmt.Sprintf("delete: %v", err)
		return
	}
	w.expected[before.AccountID] = mustAdd(w.expected[before.AccountID], before.Amount.Neg())
	w.created = append(w.created[:index], w.created[index+1:]...)
}

func (w *propertyWorld) check() {
	if w.failure != "" {
		return
	}
	for accountID, want := range w.expected {
		if got := w.fx.repo.Balance(accountID); got != want {
			w.failure = fmt.Sprintf("account %d balance %s, want %s", accountID, got, want)
			return
		}
	}
	for _, row := range w.fx.repo.Rows() {
		if len(row.Splits) == 0 {
			continue
		}
		sum, err := splitSum(row.Splits)
		if err != nil || sum != row.Amount {
			w.failure = fmt.Sprintf("split %s sums %s, parent %s", row.PublicID, sum, row.Amount)
			return
		}
	}
}

func mustAdd(left, right money.Amount) money.Amount {
	sum, err := left.Add(right)
	if err != nil {
		panic(err)
	}
	return sum
}

func ptr[T any](value T) *T { return &value }

var _ = time.Now
