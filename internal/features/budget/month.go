package budget

import (
	"fmt"
	"sort"
	"strconv"
	"time"

	"bajet/internal/platform/money"
)

// GroupRaw is one category group as stored.
type GroupRaw struct {
	ID        int64
	PublicID  string
	Name      string
	SortOrder int
	IsHidden  bool
}

// CategoryRaw is one active category as stored.
type CategoryRaw struct {
	ID        int64
	PublicID  string
	GroupID   int64
	Name      string
	SortOrder int
	IsHidden  bool
}

// AccountRaw is one account, including the category that pays its card.
type AccountRaw struct {
	ID                int64
	PublicID          string
	Name              string
	Kind              string
	IsOnBudget        bool
	OpeningBalance    money.Amount
	PaymentCategoryID *int64
}

type AssignmentRaw struct {
	Month      string
	CategoryID int64
	Amount     money.Amount
}

type TargetRaw struct {
	CategoryID   int64
	Cadence      string
	Behavior     string
	Amount       money.Amount
	DueDay       *int
	DueMonth     *int
	DueDate      *string
	RepeatMonths *int
	StartMonth   *string
	EndMonth     *string
}

type SnoozeRaw struct {
	CategoryID int64
	Month      string
}

type SplitRaw struct {
	CategoryID int64
	Amount     money.Amount
}

// TransactionRaw is one parent ledger row. Splits are carried on the parent so
// the engine never has to join two list shapes itself.
type TransactionRaw struct {
	ID              int64
	AccountID       int64
	CategoryID      *int64
	OccurredOn      string
	Amount          money.Amount
	TransferGroupID *string
	Splits          []SplitRaw
}

// MonthInput is every raw row one month view depends on. Repository reads it;
// Month is the only place that turns it into numbers.
type MonthInput struct {
	FirstMonth   string
	Month        string
	Groups       []GroupRaw
	Categories   []CategoryRaw
	Accounts     []AccountRaw
	Assignments  []AssignmentRaw
	Targets      []TargetRaw
	Snoozes      []SnoozeRaw
	Transactions []TransactionRaw
}

type MonthTarget struct {
	Cadence      string
	Behavior     string
	Amount       money.Amount
	Underfunded  money.Amount
	DueDay       *int
	DueMonth     *int
	DueDate      *string
	RepeatMonths *int
	StartMonth   *string
	EndMonth     *string
	Snoozed      bool
}

type MonthCategory struct {
	PublicID  string
	Name      string
	SortOrder int
	Assigned  money.Amount
	Activity  money.Amount
	Available money.Amount
	Target    *MonthTarget
	IsHidden  bool
}

type MonthGroup struct {
	PublicID   string
	Name       string
	SortOrder  int
	IsHidden   bool
	IsLocked   bool
	Categories []MonthCategory
}

type PaymentCategory struct {
	PublicID  string
	Assigned  money.Amount
	Activity  money.Amount
	Available money.Amount
}

type CreditAccount struct {
	AccountPublicID string
	Name            string
	Balance         money.Amount
	PaymentCategory *PaymentCategory
}

// MonthResult is the computed month. No caller may recompute any of it.
type MonthResult struct {
	Month          string
	RTA            money.Amount
	Income         money.Amount
	Assigned       money.Amount
	Activity       money.Amount
	Overspend      money.Amount
	Groups         []MonthGroup
	CreditAccounts []CreditAccount
}

// Month computes RTA, three columns per category, targets, snoozes, rollover,
// deficits, and credit-card payment categories from raw rows.
func Month(input MonthInput) (MonthResult, error) {
	months, err := monthRange(input.FirstMonth, input.Month)
	if err != nil {
		return MonthResult{}, err
	}
	index := make(map[string]int, len(months))
	for position, month := range months {
		index[month] = position
	}

	onBudget := make(map[int64]bool, len(input.Accounts))
	for _, account := range input.Accounts {
		onBudget[account.ID] = account.IsOnBudget
	}
	assigned := groupAssignments(input.Assignments)
	activity, inflow := groupTransactions(input.Transactions, onBudget, index)
	targets := make(map[int64]TargetRaw, len(input.Targets))
	for _, target := range input.Targets {
		targets[target.CategoryID] = target
	}
	snoozes := make(map[string]bool, len(input.Snoozes))
	for _, snooze := range input.Snoozes {
		snoozes[monthKey(snooze.Month, snooze.CategoryID)] = true
	}

	previous := make(map[int64]money.Amount, len(input.Categories))
	var cumulativeInflow, cumulativeAssigned, cumulativeDeficit money.Amount
	var result MonthResult
	for position, month := range months {
		monthlyInflow := inflow[month]
		monthlyAssigned := sumAmounts(assigned[month])
		cumulativeInflow = mustAdd(cumulativeInflow, monthlyInflow)
		cumulativeAssigned = mustAdd(cumulativeAssigned, monthlyAssigned)
		rta := mustSub(mustSub(cumulativeInflow, cumulativeAssigned), cumulativeDeficit)

		current := make(map[int64]money.Amount, len(input.Categories))
		computed := make(map[int64]MonthCategory, len(input.Categories))
		var overspend money.Amount
		for _, category := range input.Categories {
			carry := positive(previous[category.ID])
			column := MonthCategory{
				PublicID:  category.PublicID,
				Name:      category.Name,
				SortOrder: category.SortOrder,
				Assigned:  amountFor(assigned[month], category.ID),
				Activity:  amountFor(activity[month], category.ID),
				IsHidden:  category.IsHidden,
			}
			column.Available = mustAdd(mustAdd(column.Assigned, column.Activity), carry)
			current[category.ID] = column.Available
			computed[category.ID] = column
			if column.Available < 0 {
				overspend = mustSub(overspend, column.Available)
			}
		}
		cumulativeDeficit = mustAdd(cumulativeDeficit, overspend)

		if position == len(months)-1 {
			result = MonthResult{
				Month: month, RTA: rta, Income: monthlyInflow,
				Assigned: monthlyAssigned, Activity: sumAmounts(activity[month]),
				Overspend: overspend,
				Groups:    groupsFor(input, computed, targets, snoozes, month),
				CreditAccounts: creditAccountsFor(input, computed, assigned[month],
					activity[month]),
			}
		}
		previous = current
	}
	return result, nil
}

func groupsFor(
	input MonthInput,
	computed map[int64]MonthCategory,
	targets map[int64]TargetRaw,
	snoozes map[string]bool,
	month string,
) []MonthGroup {
	locked := lockedGroupIDs(input)
	result := make([]MonthGroup, 0, len(input.Groups))
	for _, group := range input.Groups {
		entry := MonthGroup{
			PublicID:  group.PublicID,
			Name:      group.Name,
			SortOrder: group.SortOrder,
			IsHidden:  group.IsHidden,
			IsLocked:  locked[group.ID],
		}
		for _, category := range input.Categories {
			if category.GroupID != group.ID {
				continue
			}
			column := computed[category.ID]
			if target, ok := targets[category.ID]; ok {
				snoozed := snoozes[monthKey(month, category.ID)]
				column.Target = &MonthTarget{
					Cadence: target.Cadence, Behavior: target.Behavior,
					Amount: target.Amount, DueDay: target.DueDay,
					DueMonth: target.DueMonth, DueDate: target.DueDate,
					RepeatMonths: target.RepeatMonths, StartMonth: target.StartMonth,
					EndMonth: target.EndMonth, Snoozed: snoozed,
					Underfunded: underfundedFor(target, input.FirstMonth, month,
						column, snoozed),
				}
			}
			entry.Categories = append(entry.Categories, column)
		}
		sort.SliceStable(entry.Categories, func(left, right int) bool {
			if entry.Categories[left].SortOrder != entry.Categories[right].SortOrder {
				return entry.Categories[left].SortOrder < entry.Categories[right].SortOrder
			}
			return entry.Categories[left].Name < entry.Categories[right].Name
		})
		result = append(result, entry)
	}
	return result
}

func lockedGroupIDs(input MonthInput) map[int64]bool {
	groupByCategory := make(map[int64]int64, len(input.Categories))
	for _, category := range input.Categories {
		groupByCategory[category.ID] = category.GroupID
	}
	result := make(map[int64]bool)
	for _, account := range input.Accounts {
		if account.Kind != "credit_card" || !account.IsOnBudget ||
			account.PaymentCategoryID == nil {
			continue
		}
		if groupID, ok := groupByCategory[*account.PaymentCategoryID]; ok {
			result[groupID] = true
		}
	}
	return result
}

func creditAccountsFor(
	input MonthInput,
	computed map[int64]MonthCategory,
	assigned map[int64]money.Amount,
	activity map[int64]money.Amount,
) []CreditAccount {
	lastDay := input.Month + "-" + strconv.Itoa(daysInMonth(input.Month))
	balances := make(map[int64]money.Amount, len(input.Accounts))
	for _, transaction := range input.Transactions {
		if transaction.OccurredOn > lastDay {
			continue
		}
		balances[transaction.AccountID] = mustAdd(balances[transaction.AccountID],
			transaction.Amount)
	}
	result := make([]CreditAccount, 0)
	for _, account := range input.Accounts {
		if account.Kind != "credit_card" || !account.IsOnBudget {
			continue
		}
		entry := CreditAccount{
			AccountPublicID: account.PublicID, Name: account.Name,
			Balance: mustAdd(account.OpeningBalance, balances[account.ID]),
		}
		if account.PaymentCategoryID != nil {
			if category, ok := computed[*account.PaymentCategoryID]; ok {
				entry.PaymentCategory = &PaymentCategory{
					PublicID:  category.PublicID,
					Assigned:  amountFor(assigned, *account.PaymentCategoryID),
					Activity:  amountFor(activity, *account.PaymentCategoryID),
					Available: category.Available,
				}
			}
		}
		result = append(result, entry)
	}
	return result
}

func groupAssignments(rows []AssignmentRaw) map[string]map[int64]money.Amount {
	result := make(map[string]map[int64]money.Amount)
	for _, row := range rows {
		if result[row.Month] == nil {
			result[row.Month] = make(map[int64]money.Amount)
		}
		result[row.Month][row.CategoryID] = mustAdd(
			result[row.Month][row.CategoryID], row.Amount,
		)
	}
	return result
}

func groupTransactions(
	rows []TransactionRaw,
	onBudget map[int64]bool,
	index map[string]int,
) (map[string]map[int64]money.Amount, map[string]money.Amount) {
	activity := make(map[string]map[int64]money.Amount)
	inflow := make(map[string]money.Amount)
	counterpartOnBudget := transferCounterparts(rows, onBudget)
	for _, row := range rows {
		month := row.OccurredOn[:7]
		if _, ok := index[month]; !ok {
			continue
		}
		applyTransaction(activity, inflow, row, month, onBudget, counterpartOnBudget)
	}
	return activity, inflow
}

func applyTransaction(
	activity map[string]map[int64]money.Amount,
	inflow map[string]money.Amount,
	row TransactionRaw,
	month string,
	onBudget map[int64]bool,
	counterpartOnBudget map[string]bool,
) {
	if onBudget[row.AccountID] && len(row.Splits) > 0 {
		for _, split := range row.Splits {
			addActivity(activity, month, split.CategoryID, split.Amount)
		}
		return
	}
	if onBudget[row.AccountID] && row.CategoryID != nil {
		addActivity(activity, month, *row.CategoryID, row.Amount)
		return
	}
	if isInflowRow(row, onBudget, counterpartOnBudget) {
		inflow[month] = mustAdd(inflow[month], row.Amount)
	}
}

func isInflowRow(
	row TransactionRaw,
	onBudget map[int64]bool,
	counterpartOnBudget map[string]bool,
) bool {
	if !onBudget[row.AccountID] || row.CategoryID != nil || row.Amount <= 0 {
		return false
	}
	return row.TransferGroupID == nil || !counterpartOnBudget[*row.TransferGroupID]
}

func addActivity(
	activity map[string]map[int64]money.Amount,
	month string,
	categoryID int64,
	amount money.Amount,
) {
	if activity[month] == nil {
		activity[month] = make(map[int64]money.Amount)
	}
	activity[month][categoryID] = mustAdd(activity[month][categoryID], amount)
}

func transferCounterparts(rows []TransactionRaw, onBudget map[int64]bool) map[string]bool {
	groups := make(map[string][]int64)
	for _, row := range rows {
		if row.TransferGroupID == nil {
			continue
		}
		groups[*row.TransferGroupID] = append(groups[*row.TransferGroupID], row.AccountID)
	}
	result := make(map[string]bool, len(groups))
	for group, accountIDs := range groups {
		for _, accountID := range accountIDs[1:] {
			if onBudget[accountID] {
				result[group] = true
				break
			}
		}
	}
	return result
}

func underfundedFor(
	target TargetRaw,
	firstMonth, month string,
	column MonthCategory,
	snoozed bool,
) money.Amount {
	if snoozed {
		return 0
	}
	needed := neededFor(target, firstMonth, month, column)
	if needed <= column.Assigned {
		return 0
	}
	return mustSub(needed, column.Assigned)
}

func neededFor(
	target TargetRaw,
	firstMonth, month string,
	column MonthCategory,
) money.Amount {
	if target.Cadence == "by_date" {
		return byDateNeeded(target, month, column)
	}
	multiplier := cadenceMultiplier(target, firstMonth, month)
	if multiplier == 0 {
		return 0
	}
	var base money.Amount
	switch target.Behavior {
	case "refill":
		base = positive(mustSub(target.Amount, mustAdd(positive(carryFrom(column)),
			positive(column.Activity))))
	case "have_balance":
		base = positive(mustSub(target.Amount, column.Available))
	default:
		base = target.Amount
	}
	return mustMul(base, multiplier)
}

func cadenceMultiplier(target TargetRaw, firstMonth, month string) int64 {
	switch target.Cadence {
	case "weekly":
		if target.DueDay != nil && *target.DueDay >= 1 && *target.DueDay <= 7 {
			return weeklyDueCount(month, *target.DueDay)
		}
		return int64((daysInMonth(month) + 6) / 7)
	case "yearly":
		return boolMultiplier(yearlyDue(target, month))
	case "custom":
		return boolMultiplier(customDue(target, firstMonth, month))
	default:
		return 1
	}
}

func weeklyDueCount(month string, isoWeekday int) int64 {
	start, err := time.Parse("2006-01", month)
	if err != nil {
		return 0
	}
	var count int64
	for day := 1; day <= daysInMonth(month); day++ {
		weekday := int(time.Date(start.Year(), start.Month(), day, 0, 0, 0, 0, time.UTC).Weekday())
		if weekday == 0 {
			weekday = 7
		}
		if weekday == isoWeekday {
			count++
		}
	}
	return count
}

func yearlyDue(target TargetRaw, month string) bool {
	return target.DueMonth != nil && monthNumber(month) == *target.DueMonth
}

func customDue(target TargetRaw, firstMonth, month string) bool {
	if target.RepeatMonths == nil || *target.RepeatMonths <= 0 {
		return false
	}
	start := firstMonth
	if target.StartMonth != nil && *target.StartMonth != "" {
		start = *target.StartMonth
	}
	if target.EndMonth != nil && *target.EndMonth != "" && month > *target.EndMonth {
		return false
	}
	if month < start {
		return false
	}
	return monthDiff(start, month)%int64(*target.RepeatMonths) == 0
}

func boolMultiplier(value bool) int64 {
	if value {
		return 1
	}
	return 0
}

func byDateNeeded(target TargetRaw, month string, column MonthCategory) money.Amount {
	if target.DueDate == nil || len(*target.DueDate) < 7 {
		return 0
	}
	dueMonth := (*target.DueDate)[:7]
	remaining := positive(mustSub(target.Amount,
		mustAdd(positive(carryFrom(column)), positive(column.Activity))))
	monthsLeft := monthDiff(month, dueMonth) + 1
	if monthsLeft < 1 {
		monthsLeft = 1
	}
	return ceilDivide(remaining, monthsLeft)
}

// carryFrom reconstructs the rollover part of Available. Available is exactly
// assigned + activity + carry, so subtracting the two is lossless.
func carryFrom(column MonthCategory) money.Amount {
	return mustSub(mustSub(column.Available, column.Assigned), column.Activity)
}

func monthRange(first, last string) ([]string, error) {
	start, err := time.Parse("2006-01", first)
	if err != nil {
		return nil, fmt.Errorf("invalid first month %q: %w", first, err)
	}
	end, err := time.Parse("2006-01", last)
	if err != nil {
		return nil, fmt.Errorf("invalid month %q: %w", last, err)
	}
	if end.Before(start) {
		return nil, fmt.Errorf("month %s is before first month %s", last, first)
	}
	result := make([]string, 0, 40)
	for !end.Before(start) {
		result = append(result, start.Format("2006-01"))
		start = start.AddDate(0, 1, 0)
		if len(result) > 37 {
			return nil, fmt.Errorf("month range %s..%s is too wide", first, last)
		}
	}
	return result, nil
}

func monthDiff(from, to string) int64 {
	start, err := time.Parse("2006-01", from)
	if err != nil {
		return 0
	}
	end, err := time.Parse("2006-01", to)
	if err != nil {
		return 0
	}
	return int64((end.Year()-start.Year())*12 + int(end.Month()-start.Month()))
}

func monthNumber(month string) int {
	parsed, err := time.Parse("2006-01", month)
	if err != nil {
		return 0
	}
	return int(parsed.Month())
}

func daysInMonth(month string) int {
	parsed, err := time.Parse("2006-01", month)
	if err != nil {
		return 30
	}
	return time.Date(parsed.Year(), parsed.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func ceilDivide(amount money.Amount, divisor int64) money.Amount {
	if amount <= 0 || divisor <= 0 {
		return 0
	}
	return money.FromMinor((amount.Minor() + divisor - 1) / divisor)
}

func monthKey(month string, categoryID int64) string {
	return month + "|" + strconv.FormatInt(categoryID, 10)
}

func positive(amount money.Amount) money.Amount {
	if amount < 0 {
		return 0
	}
	return amount
}

func amountFor(rows map[int64]money.Amount, categoryID int64) money.Amount {
	if rows == nil {
		return 0
	}
	return rows[categoryID]
}

func sumAmounts(rows map[int64]money.Amount) money.Amount {
	var total money.Amount
	for _, amount := range rows {
		total = mustAdd(total, amount)
	}
	return total
}

func mustAdd(left, right money.Amount) money.Amount {
	sum, err := left.Add(right)
	if err != nil {
		panic(err)
	}
	return sum
}

func mustSub(left, right money.Amount) money.Amount {
	diff, err := left.Sub(right)
	if err != nil {
		panic(err)
	}
	return diff
}

func mustMul(amount money.Amount, multiplier int64) money.Amount {
	product, err := amount.MulInt(multiplier)
	if err != nil {
		panic(err)
	}
	return product
}
