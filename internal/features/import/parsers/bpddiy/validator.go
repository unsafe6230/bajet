package bpddiy

import (
	"fmt"
	"math"

	"bajet/internal/platform/scanpipe"
	"bajet/internal/platform/stmt"
)

// Validator reproduces the legacy checks: required header fields, balance
// progression and the totals against the transaction list. It never repairs
// anything.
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
	if statement.Info.Currency == nil {
		add("info.currency", "missing", "mata uang tidak ditemukan", "warning")
	}
	if statement.Info.Periode == nil {
		add("info.periode", "missing", "periode tidak ditemukan", "warning")
	}
	if statement.TransactionCount == 0 {
		add("transactions", "empty", "tidak ada transaksi yang terbaca", "warning")
	}

	transactions := statement.Transactions
	if len(transactions) > 0 {
		last := transactions[len(transactions)-1]
		if math.Abs(statement.ClosingBalance-last.RunningBalance) > 0.01 {
			add("closing_balance", "mismatch", fmt.Sprintf(
				"saldo akhir tidak sama dengan transaksi terakhir: %0.2f vs %0.2f",
				statement.ClosingBalance, last.RunningBalance), "error")
		}

		first := transactions[0]
		expected := first.RunningBalance
		if first.IsCredit {
			expected -= first.Amount
		} else {
			expected += first.Amount
		}
		if math.Abs(statement.OpeningBalance-expected) > 0.01 {
			add("opening_balance", "mismatch", fmt.Sprintf(
				"saldo awal tidak konsisten: %0.2f vs %0.2f",
				statement.OpeningBalance, expected), "warning")
		}
	}

	for index, transaction := range transactions {
		position := index + 1
		if transaction.TransactionDate == nil {
			add(fmt.Sprintf("transactions[%d].transaction_date", index), "missing",
				fmt.Sprintf("transaksi %d tanpa tanggal", position), "warning")
		}
		if transaction.Amount < 0 {
			add(fmt.Sprintf("transactions[%d].amount", index), "negative",
				fmt.Sprintf("transaksi %d punya nominal negatif", position), "warning")
		}
		if transaction.Description == "" {
			add(fmt.Sprintf("transactions[%d].description", index), "missing",
				fmt.Sprintf("transaksi %d tanpa keterangan", position), "warning")
		}
		if index == 0 {
			continue
		}
		previous := transactions[index-1].RunningBalance
		expected := previous - transaction.Amount
		if transaction.IsCredit {
			expected = previous + transaction.Amount
		}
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

	creditCount, debitCount := 0, 0
	credits := make([]float64, 0, len(transactions))
	debits := make([]float64, 0, len(transactions))
	for _, transaction := range transactions {
		if transaction.IsCredit {
			creditCount++
			credits = append(credits, transaction.Amount)
			continue
		}
		debitCount++
		debits = append(debits, transaction.Amount)
	}
	if statement.TotalCredit != creditCount {
		add("total_credit", "mismatch", fmt.Sprintf(
			"total kredit %d tidak sama dengan hitungan %d",
			statement.TotalCredit,
			creditCount,
		), "warning")
	}
	if statement.TotalDebit != debitCount {
		add("total_debit", "mismatch", fmt.Sprintf(
			"total debit %d tidak sama dengan hitungan %d",
			statement.TotalDebit,
			debitCount,
		), "warning")
	}
	if total := stmt.SumCompensated(credits); math.Abs(statement.TotalCreditAmount-total) > 0.01 {
		add("total_credit_amount", "mismatch", fmt.Sprintf(
			"jumlah kredit %0.2f tidak sama dengan hitungan %0.2f",
			statement.TotalCreditAmount,
			total,
		), "warning")
	}
	if total := stmt.SumCompensated(debits); math.Abs(statement.TotalDebitAmount-total) > 0.01 {
		add("total_debit_amount", "mismatch", fmt.Sprintf(
			"jumlah debit %0.2f tidak sama dengan hitungan %0.2f",
			statement.TotalDebitAmount,
			total,
		), "warning")
	}

	return issues
}
