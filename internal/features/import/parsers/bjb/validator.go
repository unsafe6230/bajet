package bjb

import (
	"fmt"
	"math"

	"bajet/internal/platform/scanpipe"
)

// Validator reproduces the checks the other statement slices run: required
// header fields, balance progression and the aggregate totals against the
// transaction list. It never repairs anything — a statement that does not add
// up is a finding, not a typo.
type Validator struct{}

// Validate implements scanpipe.Validator.
func (Validator) Validate(result any) []scanpipe.Issue {
	statement, ok := result.(Statement)
	if !ok {
		if pointer, isPointer := result.(*Statement); isPointer && pointer != nil {
			statement = *pointer
		} else {
			return nil
		}
	}

	issues := make([]scanpipe.Issue, 0, 8)
	add := func(field, code, message, severity string) {
		issues = append(
			issues,
			scanpipe.Issue{Field: field, Code: code, Message: message, Severity: severity},
		)
	}

	if statement.Info.AccountNumber == nil {
		add("info.account_number", "missing", "nomor rekening tidak ditemukan", "warning")
	}
	if statement.Info.CustomerName == nil {
		add("info.customer_name", "missing", "nama nasabah tidak ditemukan", "warning")
	}
	if statement.Info.Periode == nil {
		add("info.periode", "missing", "periode tidak ditemukan", "warning")
	}
	if statement.TransactionCount == 0 {
		add("transactions", "empty", "tidak ada transaksi yang terbaca", "warning")
	}

	transactions := statement.Transactions
	if len(transactions) > 0 {
		first := transactions[0]
		expected := first.RunningBalance
		switch {
		case first.DebitAmount > 0:
			expected += first.DebitAmount
		case first.CreditAmount > 0:
			expected -= first.CreditAmount
		}
		if math.Abs(statement.OpeningBalance-expected) > 0.01 {
			add("opening_balance", "mismatch", fmt.Sprintf(
				"saldo awal tidak konsisten: %0.2f vs %0.2f",
				statement.OpeningBalance, expected), "warning")
		}

		last := transactions[len(transactions)-1]
		if math.Abs(statement.ClosingBalance-last.RunningBalance) > 0.01 {
			add("closing_balance", "mismatch", fmt.Sprintf(
				"saldo akhir tidak sama dengan transaksi terakhir: %0.2f vs %0.2f",
				statement.ClosingBalance, last.RunningBalance), "error")
		}
	}

	for index, transaction := range transactions {
		position := index + 1
		if transaction.TransactionDate == nil {
			add(fmt.Sprintf("transactions[%d].transaction_date", index), "missing",
				fmt.Sprintf("transaksi %d tanpa tanggal", position), "warning")
		}
		if transaction.DebitAmount < 0 {
			add(fmt.Sprintf("transactions[%d].debit_amount", index), "negative",
				fmt.Sprintf("transaksi %d punya debit negatif", position), "warning")
		}
		if transaction.CreditAmount < 0 {
			add(fmt.Sprintf("transactions[%d].credit_amount", index), "negative",
				fmt.Sprintf("transaksi %d punya kredit negatif", position), "warning")
		}
		if index == 0 {
			continue
		}
		previous := transactions[index-1]
		expected := previous.RunningBalance + transaction.CreditAmount - transaction.DebitAmount
		if math.Abs(transaction.RunningBalance-expected) > 0.01 {
			add(fmt.Sprintf("transactions[%d].running_balance", index), "mismatch",
				fmt.Sprintf("saldo berjalan transaksi %d tidak konsisten: %0.2f vs %0.2f",
					position, transaction.RunningBalance, expected), "warning")
		}
	}

	if statement.TransactionCount != len(transactions) {
		add("transaction_count", "mismatch", fmt.Sprintf(
			"jumlah transaksi %d tidak sama dengan daftar %d",
			statement.TransactionCount, len(transactions)), "error")
	}

	return issues
}
