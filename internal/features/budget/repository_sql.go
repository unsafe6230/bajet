package budget

import (
	"context"
	"database/sql"
	"errors"
	"time"

	budgetsqlc "bajet/internal/features/budget/sqlc"
	"bajet/internal/pkg/sqltime"
	"bajet/internal/platform/money"
)

type SQLRepository struct {
	db      *sql.DB
	queries *budgetsqlc.Queries
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db, queries: budgetsqlc.New(db)}
}

func (r *SQLRepository) ListForMember(ctx context.Context, userID int64) ([]Budget, error) {
	rows, err := r.queries.ListBudgetsForMember(ctx, userID)
	if err != nil {
		return nil, err
	}
	result := make([]Budget, 0, len(rows))
	for _, row := range rows {
		result = append(result, Budget{
			ID:         row.ID,
			PublicID:   row.PublicID,
			Name:       row.Name,
			Currency:   row.Currency,
			Timezone:   row.Timezone,
			FirstMonth: row.FirstMonth,
			Role:       row.Role,
		})
	}
	return result, nil
}

func (r *SQLRepository) Membership(
	ctx context.Context,
	budgetPublicID string,
	userID int64,
) (Membership, error) {
	row, err := r.queries.GetMembership(ctx, budgetsqlc.GetMembershipParams{
		BudgetPublicID: budgetPublicID,
		UserID:         userID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Membership{}, ErrNotFound
	}
	if err != nil {
		return Membership{}, err
	}
	return Membership{ID: row.ID, PublicID: row.PublicID, Role: row.Role}, nil
}

func (r *SQLRepository) Get(ctx context.Context, publicID string) (Budget, error) {
	row, err := r.queries.GetBudgetByPublicID(ctx, publicID)
	if errors.Is(err, sql.ErrNoRows) {
		return Budget{}, ErrNotFound
	}
	if err != nil {
		return Budget{}, err
	}
	return Budget{
		ID:         row.ID,
		PublicID:   row.PublicID,
		Name:       row.Name,
		Currency:   row.Currency,
		Timezone:   row.Timezone,
		FirstMonth: row.FirstMonth,
	}, nil
}

// Create inserts the budget and its owner membership in one transaction.
func (r *SQLRepository) Create(
	ctx context.Context,
	budget Budget,
	ownerUserID int64,
	at time.Time,
) (Budget, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Budget{}, err
	}
	defer func() { _ = tx.Rollback() }()

	queries := r.queries.WithTx(tx)
	row, err := queries.CreateBudget(ctx, budgetsqlc.CreateBudgetParams{
		PublicID:   budget.PublicID,
		Name:       budget.Name,
		Currency:   budget.Currency,
		Timezone:   budget.Timezone,
		FirstMonth: budget.FirstMonth,
		CreatedBy:  ownerUserID,
		CreatedAt:  sqltime.Format(at),
		UpdatedAt:  sqltime.Format(at),
	})
	if err != nil {
		return Budget{}, err
	}
	if err := queries.AddBudgetMemberByUserID(ctx, budgetsqlc.AddBudgetMemberByUserIDParams{
		BudgetID:  row.ID,
		UserID:    ownerUserID,
		Role:      roleOwner,
		CreatedAt: sqltime.Format(at),
	}); err != nil {
		return Budget{}, err
	}
	if err := tx.Commit(); err != nil {
		return Budget{}, err
	}
	budget.ID = row.ID
	budget.Role = roleOwner
	return budget, nil
}

func (r *SQLRepository) Update(
	ctx context.Context,
	publicID, name, timezone string,
	at time.Time,
) error {
	affected, err := r.queries.UpdateBudget(ctx, budgetsqlc.UpdateBudgetParams{
		Name:      name,
		Timezone:  timezone,
		UpdatedAt: sqltime.Format(at),
		PublicID:  publicID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SQLRepository) AddMember(
	ctx context.Context,
	budgetID int64,
	userPublicID, role string,
	at time.Time,
) error {
	affected, err := r.queries.AddBudgetMember(ctx, budgetsqlc.AddBudgetMemberParams{
		BudgetID:     budgetID,
		Role:         role,
		CreatedAt:    sqltime.Format(at),
		UserPublicID: userPublicID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrMemberTaken
	}
	return nil
}

func (r *SQLRepository) RemoveMember(
	ctx context.Context,
	budgetID int64,
	userPublicID string,
) error {
	affected, err := r.queries.RemoveBudgetMember(ctx, budgetsqlc.RemoveBudgetMemberParams{
		BudgetID:     budgetID,
		UserPublicID: userPublicID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrMemberTaken
	}
	return nil
}

func (r *SQLRepository) ListMembers(ctx context.Context, budgetID int64) ([]Member, error) {
	rows, err := r.queries.ListBudgetMembers(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	result := make([]Member, 0, len(rows))
	for _, row := range rows {
		result = append(result, Member{
			UserPublicID: row.PublicID,
			Username:     row.Username,
			DisplayName:  row.DisplayName,
			Role:         row.Role,
		})
	}
	return result, nil
}

func (r *SQLRepository) OwnerCount(ctx context.Context, budgetID int64) (int64, error) {
	return r.queries.CountBudgetOwners(ctx, budgetID)
}

func (r *SQLRepository) MonthInput(
	ctx context.Context,
	budgetID int64,
	firstMonth, month string,
) (MonthInput, error) {
	input := MonthInput{FirstMonth: firstMonth, Month: month}
	loaders := []func() error{
		func() error { return r.loadGroups(ctx, budgetID, &input) },
		func() error { return r.loadCategories(ctx, budgetID, &input) },
		func() error { return r.loadAccounts(ctx, budgetID, &input) },
		func() error { return r.loadAssignments(ctx, budgetID, month, &input) },
		func() error { return r.loadTargets(ctx, budgetID, &input) },
		func() error { return r.loadSnoozes(ctx, budgetID, month, &input) },
		func() error { return r.loadTransactions(ctx, budgetID, month, &input) },
	}
	for _, load := range loaders {
		if err := load(); err != nil {
			return MonthInput{}, err
		}
	}
	return input, nil
}

func (r *SQLRepository) loadGroups(
	ctx context.Context,
	budgetID int64,
	input *MonthInput,
) error {
	rows, err := r.queries.MonthGroups(ctx, budgetID)
	if err != nil {
		return err
	}
	for _, row := range rows {
		input.Groups = append(input.Groups, GroupRaw{
			ID: row.ID, PublicID: row.PublicID, Name: row.Name,
			SortOrder: int(row.SortOrder), IsHidden: row.IsHidden != 0,
		})
	}
	return nil
}

func (r *SQLRepository) loadCategories(
	ctx context.Context,
	budgetID int64,
	input *MonthInput,
) error {
	rows, err := r.queries.MonthCategories(ctx, budgetID)
	if err != nil {
		return err
	}
	for _, row := range rows {
		input.Categories = append(input.Categories, CategoryRaw{
			ID: row.ID, PublicID: row.PublicID, GroupID: row.GroupID, Name: row.Name,
			SortOrder: int(row.SortOrder), IsHidden: row.IsHidden != 0,
		})
	}
	return nil
}

func (r *SQLRepository) loadAccounts(
	ctx context.Context,
	budgetID int64,
	input *MonthInput,
) error {
	rows, err := r.queries.MonthAccounts(ctx, budgetID)
	if err != nil {
		return err
	}
	for _, row := range rows {
		input.Accounts = append(input.Accounts, AccountRaw{
			ID: row.ID, PublicID: row.PublicID, Name: row.Name, Kind: row.Kind,
			IsOnBudget: row.IsOnBudget != 0, OpeningBalance: row.OpeningBalanceMinor,
			PaymentCategoryID: nullIntPtr(row.PaymentCategoryID),
		})
	}
	return nil
}

func (r *SQLRepository) loadAssignments(
	ctx context.Context,
	budgetID int64,
	month string,
	input *MonthInput,
) error {
	rows, err := r.queries.MonthAssignments(ctx, budgetsqlc.MonthAssignmentsParams{
		BudgetID: budgetID, Month: month,
	})
	if err != nil {
		return err
	}
	for _, row := range rows {
		input.Assignments = append(input.Assignments, AssignmentRaw{
			Month: row.Month, CategoryID: row.CategoryID, Amount: row.AmountMinor,
		})
	}
	return nil
}

func (r *SQLRepository) loadTargets(
	ctx context.Context,
	budgetID int64,
	input *MonthInput,
) error {
	rows, err := r.queries.MonthTargets(ctx, budgetID)
	if err != nil {
		return err
	}
	for _, row := range rows {
		target := targetFromSQL(row)
		input.Targets = append(input.Targets, TargetRaw{
			CategoryID: target.CategoryID, Cadence: target.Cadence,
			Behavior: target.Behavior, Amount: target.Amount, DueDay: target.DueDay,
			DueMonth: target.DueMonth, DueDate: target.DueDate,
			RepeatMonths: target.RepeatMonths, StartMonth: target.StartMonth,
			EndMonth: target.EndMonth,
		})
	}
	return nil
}

func (r *SQLRepository) loadSnoozes(
	ctx context.Context,
	budgetID int64,
	month string,
	input *MonthInput,
) error {
	rows, err := r.queries.MonthSnoozes(ctx, budgetsqlc.MonthSnoozesParams{
		BudgetID: budgetID, Month: month,
	})
	if err != nil {
		return err
	}
	for _, row := range rows {
		input.Snoozes = append(input.Snoozes, SnoozeRaw{
			CategoryID: row.CategoryID, Month: row.Month,
		})
	}
	return nil
}

func (r *SQLRepository) loadTransactions(
	ctx context.Context,
	budgetID int64,
	month string,
	input *MonthInput,
) error {
	transactions, err := r.queries.MonthTransactions(ctx, budgetsqlc.MonthTransactionsParams{
		BudgetID: budgetID, Month: month,
	})
	if err != nil {
		return err
	}
	splits, err := r.queries.MonthSplits(ctx, budgetsqlc.MonthSplitsParams{
		BudgetID: budgetID, Month: month,
	})
	if err != nil {
		return err
	}
	byTransaction := make(map[int64][]SplitRaw, len(splits))
	for _, row := range splits {
		byTransaction[row.TransactionID] = append(byTransaction[row.TransactionID], SplitRaw{
			CategoryID: row.CategoryID, Amount: row.AmountMinor,
		})
	}
	for _, row := range transactions {
		input.Transactions = append(input.Transactions, TransactionRaw{
			ID: row.ID, AccountID: row.AccountID, CategoryID: nullIntPtr(row.CategoryID),
			OccurredOn: row.OccurredOn, Amount: row.AmountMinor,
			TransferGroupID: nullStringPtr(row.TransferGroupID),
			Splits:          byTransaction[row.ID],
		})
	}
	return nil
}

func (r *SQLRepository) Months(ctx context.Context, budgetID int64) ([]string, error) {
	return r.queries.MonthsWithData(ctx, budgetID)
}

func (r *SQLRepository) UpsertAssignments(
	ctx context.Context,
	budgetID int64,
	month string,
	items []assignmentInput,
	at time.Time,
) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	queries := r.queries.WithTx(tx)
	for _, item := range items {
		if err := setAssignment(ctx, queries, budgetID, month, item.CategoryID,
			item.Amount, at); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *SQLRepository) MoveAssignment(
	ctx context.Context,
	budgetID int64,
	month string,
	fromCategoryID, toCategoryID int64,
	amount money.Amount,
	at time.Time,
) error {
	if fromCategoryID == toCategoryID {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	queries := r.queries.WithTx(tx)
	from, err := assignmentAmount(ctx, queries, budgetID, month, fromCategoryID)
	if err != nil {
		return err
	}
	to, err := assignmentAmount(ctx, queries, budgetID, month, toCategoryID)
	if err != nil {
		return err
	}
	if err := setAssignment(ctx, queries, budgetID, month, fromCategoryID,
		mustSub(from, amount), at); err != nil {
		return err
	}
	if err := setAssignment(ctx, queries, budgetID, month, toCategoryID,
		mustAdd(to, amount), at); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *SQLRepository) CategoryRef(
	ctx context.Context,
	budgetID int64,
	publicID string,
) (CategoryRef, error) {
	row, err := r.queries.CategoryRef(ctx, budgetsqlc.CategoryRefParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return CategoryRef{}, ErrCategoryNotFound
	}
	if err != nil {
		return CategoryRef{}, err
	}
	return CategoryRef{ID: row.ID, PublicID: row.PublicID}, nil
}

func (r *SQLRepository) ListTargets(
	ctx context.Context,
	budgetID int64,
) ([]CategoryTarget, error) {
	rows, err := r.queries.ListTargets(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	result := make([]CategoryTarget, 0, len(rows))
	for _, row := range rows {
		result = append(result, CategoryTarget{
			CategoryID: row.CategoryID, PublicID: row.CategoryPublicID,
			Cadence: row.Cadence, Behavior: row.Behavior, Amount: row.AmountMinor,
			DueDay: nullIntValue(row.DueDay), DueMonth: nullIntValue(row.DueMonth),
			DueDate:      nullStringValue(row.DueDate),
			RepeatMonths: nullIntValue(row.RepeatMonths),
			StartMonth:   nullStringValue(row.StartMonth),
			EndMonth:     nullStringValue(row.EndMonth),
		})
	}
	return result, nil
}

func (r *SQLRepository) UpsertTarget(
	ctx context.Context,
	budgetID int64,
	categoryID int64,
	target CategoryTarget,
	at time.Time,
) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	queries := r.queries.WithTx(tx)
	if err := queries.DeleteActiveTarget(ctx, categoryID); err != nil {
		return err
	}
	if err := queries.CreateTarget(ctx, budgetsqlc.CreateTargetParams{
		CategoryID: categoryID, Cadence: target.Cadence, Behavior: target.Behavior,
		AmountMinor: target.Amount, DueDay: nullInt(target.DueDay),
		DueMonth: nullInt(target.DueMonth), DueDate: nullString(target.DueDate),
		RepeatMonths: nullInt(target.RepeatMonths), StartMonth: nullString(target.StartMonth),
		EndMonth: nullString(target.EndMonth), CreatedAt: sqltime.Format(at),
		UpdatedAt: sqltime.Format(at),
	}); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *SQLRepository) DeleteTarget(
	ctx context.Context,
	budgetID int64,
	categoryID int64,
) error {
	return r.queries.DeleteTargets(ctx, categoryID)
}

func (r *SQLRepository) SnoozeTarget(
	ctx context.Context,
	budgetID int64,
	month string,
	categoryID int64,
	at time.Time,
) error {
	return r.queries.InsertSnooze(ctx, budgetsqlc.InsertSnoozeParams{
		CategoryID: categoryID, Month: month, CreatedAt: sqltime.Format(at),
	})
}

func (r *SQLRepository) UnsnoozeTarget(
	ctx context.Context,
	budgetID int64,
	month string,
	categoryID int64,
) error {
	return r.queries.DeleteSnooze(ctx, budgetsqlc.DeleteSnoozeParams{
		CategoryID: categoryID, Month: month,
	})
}

func setAssignment(
	ctx context.Context,
	queries *budgetsqlc.Queries,
	budgetID int64,
	month string,
	categoryID int64,
	amount money.Amount,
	at time.Time,
) error {
	if amount == 0 {
		return queries.DeleteAssignment(ctx, budgetsqlc.DeleteAssignmentParams{
			BudgetID: budgetID, Month: month, CategoryID: categoryID,
		})
	}
	return queries.UpsertAssignment(ctx, budgetsqlc.UpsertAssignmentParams{
		BudgetID: budgetID, Month: month, CategoryID: categoryID,
		AmountMinor: amount, UpdatedAt: sqltime.Format(at),
	})
}

func assignmentAmount(
	ctx context.Context,
	queries *budgetsqlc.Queries,
	budgetID int64,
	month string,
	categoryID int64,
) (money.Amount, error) {
	amount, err := queries.AssignmentAmount(ctx, budgetsqlc.AssignmentAmountParams{
		BudgetID: budgetID, Month: month, CategoryID: categoryID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return amount, err
}

func targetFromSQL(row budgetsqlc.CategoryTarget) CategoryTarget {
	return CategoryTarget{
		CategoryID: row.CategoryID, Cadence: row.Cadence, Behavior: row.Behavior,
		Amount: row.AmountMinor, DueDay: nullIntValue(row.DueDay),
		DueMonth: nullIntValue(row.DueMonth), DueDate: nullStringValue(row.DueDate),
		RepeatMonths: nullIntValue(row.RepeatMonths),
		StartMonth:   nullStringValue(row.StartMonth), EndMonth: nullStringValue(row.EndMonth),
	}
}

func nullIntPtr(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	result := value.Int64
	return &result
}

func nullStringPtr(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	result := value.String
	return &result
}

func nullIntValue(value sql.NullInt64) *int {
	if !value.Valid {
		return nil
	}
	result := int(value.Int64)
	return &result
}

func nullStringValue(value sql.NullString) *string {
	return nullStringPtr(value)
}

func nullInt(value *int) sql.NullInt64 {
	if value == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(*value), Valid: true}
}

func nullString(value *string) sql.NullString {
	return sql.NullString{String: deref(value), Valid: value != nil}
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
