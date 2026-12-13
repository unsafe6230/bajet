package kanti

import (
	"errors"
	"fmt"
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
		return estatement.Statement{}, fmt.Errorf("kanti: balance: %w", err)
	}
	for index, transaction := range statement.Transactions {
		amount, err := estatement.SignedMinor(transaction.Amount, transaction.IsCredit)
		if err != nil {
			return estatement.Statement{}, fmt.Errorf("kanti: row %d: %w", index, err)
		}
		if amount == 0 {
			continue
		}
		posted, err := kantiDate(transaction)
		if err != nil {
			return estatement.Statement{}, fmt.Errorf("kanti: row %d: %w", index, err)
		}
		row, err := estatement.NewRow(
			posted,
			transaction.Description,
			transaction.Description,
			amount,
			transaction.RunningBalance,
		)
		if err != nil {
			return estatement.Statement{}, fmt.Errorf("kanti: row %d: %w", index, err)
		}
		out.Rows = append(out.Rows, row)
	}
	return out, nil
}

// Parse wires the deterministic parser to the normalised statement.
func Parse(text scanpipe.Text, in scanpipe.Input) (estatement.Statement, error) {
	value, err := (Parser{}).Result(text, in)
	if err != nil {
		return estatement.Statement{}, err
	}
	return Adapt(value.(Statement))
}

// kantiDate falls back to the value date: the statement prints a blank posting
// date for rows that were booked on the same day, and the value date is the
// calendar date the row carries.
func kantiDate(transaction Transaction) (time.Time, error) {
	posted, err := estatement.PostedAt(transaction.PostingDate)
	if err == nil {
		return posted, nil
	}
	if !errors.Is(err, estatement.ErrDateMissing) {
		return time.Time{}, err
	}
	return estatement.PostedAt(transaction.ValutaDate)
}
