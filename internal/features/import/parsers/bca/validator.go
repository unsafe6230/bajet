package bca

import (
	"errors"
	"fmt"
	"math"

	"bajet/internal/platform/scanpipe"
)

// System, Prompt and Decode exist only because scanpipe.Parser is the shape a
// source hands to the runner. Statements are parsed by Result, which the runner
// prefers; reaching these would mean a wiring mistake.
func (Parser) System() string { return "" }

func (Parser) Prompt(scanpipe.Text) string { return "" }

func (Parser) Decode(string) (any, error) {
	return nil, errors.New("bca: statements are parsed from the layout, not prompted")
}

// Validator reproduces the legacy checks: balance progression, totals, and the
// required header fields. It never repairs anything — a statement that does not
// add up is a finding, not a typo.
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
		if first.IsCredit {
			expected -= first.Amount
		} else {
			expected += first.Amount
		}
		if math.Abs(statement.OpeningBalance-expected) > 0.01 {
			add(
				"opening_balance",
				"mismatch",
				fmt.Sprintf(
					"saldo awal seharusnya %.2f, terbaca %.2f",
					expected,
					statement.OpeningBalance,
				),
				"warning",
			)
		}

		last := transactions[len(transactions)-1]
		if math.Abs(statement.ClosingBalance-last.RunningBalance) > 0.01 {
			add(
				"closing_balance",
				"mismatch",
				fmt.Sprintf(
					"saldo akhir seharusnya %.2f, terbaca %.2f",
					last.RunningBalance,
					statement.ClosingBalance,
				),
				"error",
			)
		}

		for index, transaction := range transactions {
			if transaction.TransactionDate == nil {
				add(fmt.Sprintf("transactions.%d.transaction_date", index), "missing",
					fmt.Sprintf("transaksi %d tidak bertanggal", index+1), "warning")
			}
			if transaction.Amount < 0 {
				add(
					fmt.Sprintf("transactions.%d.amount", index),
					"negative",
					fmt.Sprintf(
						"transaksi %d bernilai negatif: %f",
						index+1,
						transaction.Amount,
					),
					"warning",
				)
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
				add(fmt.Sprintf("transactions.%d.running_balance", index), "mismatch",
					fmt.Sprintf("transaksi %d: saldo berjalan seharusnya %.2f, terbaca %.2f",
						index+1, expected, transaction.RunningBalance),
					"warning")
			}
		}
	}

	if statement.TransactionCount != len(transactions) {
		add(
			"transaction_count",
			"mismatch",
			fmt.Sprintf(
				"jumlah transaksi tercatat %d, ditemukan %d",
				statement.TransactionCount,
				len(transactions),
			),
			"error",
		)
	}

	credits, debits := 0, 0
	for _, transaction := range transactions {
		if transaction.IsCredit {
			credits++
			continue
		}
		debits++
	}
	if statement.TotalCredit != credits {
		add(
			"total_credit",
			"mismatch",
			fmt.Sprintf(
				"jumlah kredit tercatat %d, ditemukan %d",
				statement.TotalCredit,
				credits,
			),
			"warning",
		)
	}
	if statement.TotalDebit != debits {
		add(
			"total_debit",
			"mismatch",
			fmt.Sprintf(
				"jumlah debit tercatat %d, ditemukan %d",
				statement.TotalDebit,
				debits,
			),
			"warning",
		)
	}

	return issues
}
