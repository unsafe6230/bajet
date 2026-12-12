package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"bajet/config"
	"bajet/internal/features/accounts"
	"bajet/internal/features/budget"
	"bajet/internal/features/categories"
	"bajet/internal/features/payees"
	"bajet/internal/features/transactions"
	"bajet/internal/features/users"
	"bajet/internal/platform/clock"
	"bajet/internal/platform/database"
)

const (
	demoUsername = "demo"
	demoPassword = "demo-password-123"
)

type demoSeed struct {
	users        *users.Service
	budgets      *budget.Service
	accounts     *accounts.Service
	categories   *categories.Service
	payees       *payees.Service
	transactions *transactions.Service
}

type demoIDs struct {
	budgetPublic  string
	budgetID      int64
	userID        int64
	accounts      map[string]string
	categories    map[string]string
	paymentGroups map[string]string
}

func runDemo(args []string, stdout io.Writer) int {
	if len(args) > 0 && args[0] == "reset" {
		return runDemoReset(stdout)
	}
	if len(args) == 0 || args[0] != "seed" {
		fmt.Fprintln(os.Stderr, "bajet demo: usage: bajet demo seed [--reset] | bajet demo reset")
		return 2
	}
	reset := false
	for _, arg := range args[1:] {
		if arg == "--reset" {
			reset = true
		}
	}
	cfg := config.Load()
	path := cfg.DB.FilePath(cfg.App.DataDir)
	if reset {
		if err := removeDatabase(path); err != nil {
			fmt.Fprintf(os.Stderr, "bajet demo: reset: %v\n", err)
			return 1
		}
	}
	db, err := database.OpenFile(path, true)
	if err != nil {
		fmt.Fprintf(os.Stderr, "bajet demo: open database: %v\n", err)
		return 1
	}
	defer func() { _ = db.Close() }()

	seed := demoSeed{
		users:        users.NewService(users.NewSQLRepository(db.DB), clock.System),
		budgets:      budget.NewService(budget.NewSQLRepository(db.DB), clock.System),
		accounts:     accounts.NewService(accounts.NewSQLRepository(db.DB), clock.System),
		categories:   categories.NewService(categories.NewSQLRepository(db.DB), clock.System),
		payees:       payees.NewService(payees.NewSQLRepository(db.DB), clock.System),
		transactions: transactions.NewService(transactions.NewSQLRepository(db.DB), clock.System),
	}
	ctx := context.Background()
	existing, err := seed.users.Credentials(ctx, demoUsername)
	if err == nil && existing.Username != "" && !reset {
		fmt.Fprintf(stdout, "demo: already seeded (user %s)\n", demoUsername)
		return 0
	}
	if err := seed.run(ctx, stdout); err != nil {
		fmt.Fprintf(os.Stderr, "bajet demo: seed: %v\n", err)
		return 1
	}
	return 0
}

func runDemoReset(stdout io.Writer) int {
	cfg := config.Load()
	if err := removeDatabase(cfg.DB.FilePath(cfg.App.DataDir)); err != nil {
		fmt.Fprintf(os.Stderr, "bajet demo: reset: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, "demo: database removed")
	return 0
}

func removeDatabase(path string) error {
	for _, suffix := range []string{"", "-wal", "-shm"} {
		err := os.Remove(path + suffix)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	return nil
}

func (s demoSeed) run(ctx context.Context, stdout io.Writer) error {
	user, err := s.users.Create(ctx, users.CreateInput{
		Username: demoUsername, DisplayName: "Budi", Password: demoPassword,
		Locale: "id", IsAdmin: true,
	})
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	createdBudget, err := s.budgets.Create(ctx, user.ID, budget.CreateRequest{
		Name: "Rumah Demo", Currency: "IDR", Timezone: "Asia/Jakarta", FirstMonth: "2025-12",
	})
	if err != nil {
		return fmt.Errorf("create budget: %w", err)
	}
	ids, err := s.seedLedger(ctx, user.ID, createdBudget)
	if err != nil {
		return err
	}
	if err := s.seedBudget(ctx, ids); err != nil {
		return err
	}
	fmt.Fprintf(
		stdout,
		"demo: budget %s, user %s, password %s\n",
		ids.budgetPublic,
		demoUsername,
		demoPassword,
	)
	return nil
}

func (s demoSeed) seedLedger(
	ctx context.Context,
	userID int64,
	created budget.Budget,
) (demoIDs, error) {
	ids := demoIDs{
		budgetPublic:  created.PublicID,
		budgetID:      created.ID,
		userID:        userID,
		accounts:      map[string]string{},
		categories:    map[string]string{},
		paymentGroups: map[string]string{},
	}
	if err := s.seedAccounts(ctx, created.ID, userID, &ids); err != nil {
		return ids, err
	}
	if err := s.seedCategories(ctx, created.ID, &ids); err != nil {
		return ids, err
	}
	payeesByName, err := s.seedPayees(ctx, created.ID)
	if err != nil {
		return ids, err
	}
	if err := s.seedTransactions(ctx, ids, payeesByName); err != nil {
		return ids, err
	}
	return ids, nil
}

func (s demoSeed) seedAccounts(ctx context.Context, budgetID, userID int64, ids *demoIDs) error {
	for _, entry := range []accounts.CreateRequest{
		{Name: "BCA", Kind: "checking", OpeningBalance: "8000000.00"},
		{Name: "Dompet", Kind: "cash", OpeningBalance: "500000.00"},
		{Name: "Kartu BCA", Kind: "credit_card", OpeningBalance: "0.00"},
	} {
		account, err := s.accounts.Create(ctx, budgetID, userID, entry)
		if err != nil {
			return fmt.Errorf("create account %s: %w", entry.Name, err)
		}
		ids.accounts[entry.Name] = account.PublicID
	}
	return nil
}

func (s demoSeed) seedCategories(ctx context.Context, budgetID int64, ids *demoIDs) error {
	for index, name := range []string{"Rumah", "Makan", "Transport", "Pribadi", "Tabungan"} {
		group, err := s.categories.CreateGroup(
			ctx,
			budgetID,
			categories.GroupRequest{Name: name, SortOrder: index},
		)
		if err != nil {
			return fmt.Errorf("create group %s: %w", name, err)
		}
		ids.paymentGroups[name] = group.PublicID
	}
	for groupName, names := range map[string][]string{
		"Rumah":     {"Sewa", "Listrik", "Air", "Internet"},
		"Makan":     {"Belanja dapur", "Makan di luar"},
		"Transport": {"Bensin", "Angkutan"},
		"Pribadi":   {"Kesehatan", "Hiburan", "Pakaian"},
		"Tabungan":  {"Dana darurat", "Liburan", "Pendidikan"},
	} {
		if err := s.seedCategoriesOfGroup(ctx, budgetID, groupName, names, ids); err != nil {
			return err
		}
	}
	return nil
}

func (s demoSeed) seedCategoriesOfGroup(
	ctx context.Context,
	budgetID int64,
	groupName string,
	names []string,
	ids *demoIDs,
) error {
	for index, name := range names {
		category, err := s.categories.Create(ctx, budgetID, categories.CategoryRequest{
			GroupPublicID: ids.paymentGroups[groupName], Name: name, SortOrder: index,
		})
		if err != nil {
			return fmt.Errorf("create category %s: %w", name, err)
		}
		ids.categories[name] = category.PublicID
	}
	return nil
}

func (s demoSeed) seedPayees(ctx context.Context, budgetID int64) (map[string]string, error) {
	for _, name := range []string{"Warung Bu Tini", "Supermarket", "PLN", "Kopi Kenangan", "Bensin", "Kos"} {
		if _, err := s.payees.Create(ctx, budgetID, payees.Request{Name: name}); err != nil {
			return nil, fmt.Errorf("create payee %s: %w", name, err)
		}
	}
	list, err := s.payees.List(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	byName := make(map[string]string, len(list))
	for _, payee := range list {
		byName[payee.Name] = payee.PublicID
	}
	return byName, nil
}

func (s demoSeed) seedTransactions(
	ctx context.Context,
	ids demoIDs,
	payeesByName map[string]string,
) error {
	type spend struct {
		month, account, category, payee, amount, memo string
	}
	rows := []spend{
		{"2025-12", "BCA", "", "", "6000000.00", "Gaji Desember"},
		{"2025-12", "BCA", "Sewa", "Kos", "-2500000.00", "Sewa"},
		{"2025-12", "BCA", "Listrik", "PLN", "-350000.00", "Listrik"},
		{"2025-12", "BCA", "Internet", "", "-300000.00", "Internet"},
		{"2025-12", "BCA", "Belanja dapur", "Supermarket", "-800000.00", "Belanja"},
		{"2025-12", "Dompet", "Makan di luar", "Warung Bu Tini", "-150000.00", "Makan"},
		{"2025-12", "Kartu BCA", "Bensin", "Bensin", "-200000.00", "Bensin"},
		{"2025-12", "Dompet", "Angkutan", "", "-50000.00", "Angkutan"},
		{"2025-12", "BCA", "Kesehatan", "", "-120000.00", "Obat"},
		{"2025-12", "Kartu BCA", "Hiburan", "Kopi Kenangan", "-100000.00", "Kopi"},
		{"2025-12", "BCA", "Dana darurat", "", "-500000.00", "Sisihkan"},
		{"2025-12", "BCA", "Pakaian", "", "-250000.00", "Baju"},
		{"2026-01", "BCA", "", "", "6200000.00", "Gaji Januari"},
		{"2026-01", "BCA", "Sewa", "Kos", "-2500000.00", "Sewa"},
		{"2026-01", "BCA", "Listrik", "PLN", "-375000.00", "Listrik"},
		{"2026-01", "BCA", "Air", "", "-85000.00", "Air"},
		{"2026-01", "BCA", "Internet", "", "-300000.00", "Internet"},
		{"2026-01", "BCA", "Belanja dapur", "Supermarket", "-915000.00", "Belanja"},
		{"2026-01", "Dompet", "Makan di luar", "Warung Bu Tini", "-165000.00", "Makan"},
		{"2026-01", "Kartu BCA", "Bensin", "Bensin", "-210000.00", "Bensin"},
		{"2026-01", "Dompet", "Angkutan", "", "-60000.00", "Angkutan"},
		{"2026-01", "BCA", "Kesehatan", "", "-135000.00", "Obat"},
		{"2026-01", "Kartu BCA", "Hiburan", "Kopi Kenangan", "-110000.00", "Kopi"},
		{"2026-01", "BCA", "Dana darurat", "", "-750000.00", "Sisihkan"},
	}
	for index, row := range rows {
		accountID, ok := ids.accounts[row.account]
		if !ok {
			return fmt.Errorf("unknown account %s", row.account)
		}
		categoryID, ok := ids.categories[row.category]
		if row.category != "" && !ok {
			return fmt.Errorf("unknown category %s", row.category)
		}
		state := "cleared"
		if index%5 == 0 {
			state = "uncleared"
		}
		_, err := s.transactions.Create(ctx, ids.budgetID, ids.userID, transactions.CreateRequest{
			AccountPublicID:  accountID,
			PayeePublicID:    payeesByName[row.payee],
			CategoryPublicID: categoryID,
			OccurredOn:       row.month + "-" + twoDigits(index%27+1),
			Amount:           row.amount,
			Memo:             row.memo,
			State:            state,
		})
		if err != nil {
			return fmt.Errorf("create transaction %s: %w", row.memo, err)
		}
	}
	return nil
}

func (s demoSeed) seedBudget(ctx context.Context, ids demoIDs) error {
	assignments := map[string]string{
		"Sewa": "2500000.00", "Listrik": "400000.00", "Air": "100000.00",
		"Internet": "300000.00", "Belanja dapur": "900000.00", "Makan di luar": "200000.00",
		"Bensin": "250000.00", "Angkutan": "100000.00", "Kesehatan": "200000.00",
		"Hiburan": "150000.00", "Pakaian": "150000.00", "Dana darurat": "750000.00",
	}
	items := make([]budget.AssignmentItem, 0, len(assignments))
	for name, amount := range assignments {
		items = append(
			items,
			budget.AssignmentItem{CategoryID: ids.categories[name], Amount: amount},
		)
	}
	if _, err := s.budgets.Assign(
		ctx,
		ids.budgetPublic,
		"2026-01",
		budget.AssignmentsRequest{Items: items},
	); err != nil {
		return fmt.Errorf("assign: %w", err)
	}
	for _, target := range []struct {
		category, cadence, behavior, amount string
	}{
		{"Dana darurat", "monthly", "set_aside", "1000000.00"},
		{"Liburan", "monthly", "refill", "500000.00"},
		{"Pendidikan", "monthly", "set_aside", "300000.00"},
	} {
		_, err := s.budgets.PutTarget(
			ctx,
			ids.budgetPublic,
			ids.categories[target.category],
			budget.TargetRequest{
				Cadence: target.cadence, Behavior: target.behavior, Amount: target.amount,
			},
		)
		if err != nil {
			return fmt.Errorf("target %s: %w", target.category, err)
		}
	}
	return nil
}

func twoDigits(value int) string {
	if value < 10 {
		return "0" + fmt.Sprint(value)
	}
	return fmt.Sprint(value)
}
