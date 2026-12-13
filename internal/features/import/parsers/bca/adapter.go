package bca

import (
	"fmt"
	"strings"
	"time"

	estatement "bajet/internal/features/import"
	"bajet/internal/platform/scanpipe"
)

// Adapt maps the legacy parse result to integer money. The parser keeps float64
// because its corpus was frozen against it; this is where that stops.
func Adapt(statement Statement) (estatement.Statement, error) {
	out := estatement.NewStatement(
		DocumentType,
		statement.Info.AccountNumber,
		statement.Info.Currency,
		statement.Info.Periode,
	)
	if err := out.SetBalances(statement.OpeningBalance, statement.ClosingBalance); err != nil {
		return estatement.Statement{}, fmt.Errorf("bca: balance: %w", err)
	}
	for index, transaction := range statement.Transactions {
		row, err := adaptRow(out, transaction)
		if err != nil {
			return estatement.Statement{}, fmt.Errorf("bca: row %d: %w", index, err)
		}
		if row == nil {
			continue
		}
		out.Rows = append(out.Rows, *row)
	}
	return out, nil
}

// adaptRow returns nil for the SALDO AWAL marker, which carries an amount of
// zero and a running balance but moves no money.
func adaptRow(statement estatement.Statement, transaction Transaction) (*estatement.Row, error) {
	amount, err := estatement.SignedMinor(transaction.Amount, transaction.IsCredit)
	if err != nil {
		return nil, err
	}
	if amount == 0 {
		return nil, nil
	}
	posted, err := postedAt(transaction.TransactionDate, statement.PeriodStart)
	if err != nil {
		return nil, err
	}
	row, err := estatement.NewRow(
		posted,
		strings.TrimSpace(transaction.DescriptionLine1),
		description(transaction.DescriptionLine1, transaction.DescriptionLine2),
		amount,
		transaction.RunningBalance,
	)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func description(line1, line2 string) string {
	return strings.TrimSpace(strings.Join([]string{
		strings.TrimSpace(line1),
		strings.TrimSpace(line2),
	}, " "))
}

// postedAt states the PEND rule: BCA prints PEND for a transaction the bank has
// not settled, so it has no calendar date. The row is placed at the statement
// period's first day — inside the month it was printed in — instead of today's
// date, which would move money between budgets depending on the import day.
func postedAt(value any, periodStart *time.Time) (time.Time, error) {
	text, ok := value.(string)
	if !ok {
		if value == nil {
			return time.Time{}, estatement.ErrDateMissing
		}
		return time.Time{}, fmt.Errorf("%w: %T", estatement.ErrDateUnparsable, value)
	}
	if strings.EqualFold(strings.TrimSpace(text), "PEND") {
		if periodStart == nil {
			return time.Time{}, fmt.Errorf(
				"%w: PEND without a period",
				estatement.ErrDateUnparsable,
			)
		}
		return *periodStart, nil
	}
	return estatement.PostedAt(&text)
}

// Parse wires the deterministic parser to the normalised statement.
func Parse(text scanpipe.Text, in scanpipe.Input) (estatement.Statement, error) {
	value, err := (Parser{}).Result(text, in)
	if err != nil {
		return estatement.Statement{}, err
	}
	return Adapt(value.(Statement))
}
