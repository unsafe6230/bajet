// Package imports owns e-statement uploads: the stored PDF, the parse job, the
// review rows, and the commit that turns accepted rows into ledger transactions.
package imports

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"bajet/internal/platform/money"
)

const (
	defaultPerPage = 50
	maxPerPage     = 200

	statusParsing     = "parsing"
	statusNeedsReview = "needs_review"
	statusCommitted   = "committed"
	statusFailed      = "failed"

	rowPending  = "pending"
	rowAccepted = "accepted"
	rowSkipped  = "skipped"

	maxFilenameLength = 255
	maxPayeeLength    = 80

	workerQueueDepth = 256
)

var statuses = map[string]struct{}{
	statusParsing:     {},
	statusNeedsReview: {},
	statusCommitted:   {},
	statusFailed:      {},
}

func validStatus(value string) bool {
	_, ok := statuses[value]
	return ok
}

// Error codes are part of the wire contract; the UI translates them, not the
// server.
const (
	codePasswordRequired  = "password_required"
	codePasswordIncorrect = "password_incorrect"
	codeUnknownBank       = "unknown_bank"
	codeAmbiguousBank     = "ambiguous_bank"
	codeParseFailed       = "parse_failed"
	codeBalanceMismatch   = "balance_mismatch"
	codeDateUnparsable    = "date_unparsable"
	codeInterrupted       = "interrupted"
	codeFileTooLarge      = "file_too_large"
	codeUnsupportedType   = "unsupported_type"
	codeFileGone          = "file_gone"
	codeAlreadyCommitted  = "already_committed"
	codeNotReady          = "not_ready"
)

var whitespace = regexp.MustCompile(`\s+`)

// NormalizeText is the comparison form of a statement description: lower case,
// single spaces, no surrounding punctuation. It is used for both the dedupe
// hash and the similarity score, so the two can never disagree.
func NormalizeText(value string) string {
	text := strings.ToLower(strings.TrimSpace(value))
	text = whitespace.ReplaceAllString(text, " ")
	return strings.Trim(text, " .,;:-")
}

// NormalizePayee tidies a statement payee for matching and insertion: newlines
// and repeated spaces collapse, and a long digit run (an account number the bank
// printed next to the name) is dropped.
func NormalizePayee(value string) string {
	text := whitespace.ReplaceAllString(strings.TrimSpace(value), " ")
	tokens := strings.Fields(text)
	kept := make([]string, 0, len(tokens))
	for _, token := range tokens {
		if len(token) >= 8 && onlyDigits(token) {
			continue
		}
		kept = append(kept, token)
	}
	return strings.TrimSpace(strings.Join(kept, " "))
}

func onlyDigits(value string) bool {
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// BigramDice is the similarity score dedupe uses, as whole percent. 100 means
// the two normalized descriptions share every bigram; 0 means none.
func BigramDice(left, right string) int {
	left = NormalizeText(left)
	right = NormalizeText(right)
	if left == "" || right == "" {
		return 0
	}
	if left == right {
		return 100
	}
	first := bigrams(left)
	second := bigrams(right)
	if len(first) == 0 || len(second) == 0 {
		return 0
	}
	shared := 0
	for gram, count := range first {
		if other, ok := second[gram]; ok {
			shared += minInt(count, other)
		}
	}
	total := len(left) - 1 + len(right) - 1
	if total <= 0 {
		return 0
	}
	return 200 * shared / total
}

func bigrams(value string) map[string]int {
	runes := []rune(value)
	result := make(map[string]int, len(runes))
	for index := 0; index+1 < len(runes); index++ {
		result[string(runes[index:index+2])]++
	}
	return result
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// dedupeHash is the within-import identity from PLAN §7. balance_after is
// optional; an absent balance is an empty field, never zero, because a real
// zero balance is a different row.
func dedupeHash(
	accountID int64,
	postedAt time.Time,
	amount money.Amount,
	description string,
	balance *money.Amount,
) string {
	balanceText := ""
	if balance != nil {
		balanceText = balance.String()
	}
	raw := strings.Join([]string{
		itoa(accountID),
		postedAt.UTC().Format("2006-01-02"),
		amount.String(),
		NormalizeText(description),
		balanceText,
	}, "|")
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func itoa(value int64) string {
	return strconv.FormatInt(value, 10)
}

func amountAbs(value money.Amount) money.Amount {
	if value < 0 && value != math.MinInt64 {
		return -value
	}
	return value
}
