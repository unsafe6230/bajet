// Package transactions owns the ledger: manual rows, splits, transfers between
// two accounts, and the balance_after a filtered account statement shows.
package transactions

import (
	"regexp"

	"bajet/internal/platform/money"
)

const (
	defaultPerPage = 50
	maxPerPage     = 200
	nameLengthMax  = 200
)

var datePattern = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])$`)

var states = map[string]struct{}{
	"uncleared":  {},
	"cleared":    {},
	"reconciled": {},
}

func validState(state string) bool {
	_, ok := states[state]
	return ok
}

func parseAmount(raw string) (money.Amount, error) {
	return money.ParsePlain(raw)
}
