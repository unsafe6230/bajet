package export

import (
	"archive/zip"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"time"
)

type csvTable[T any] struct {
	name   string
	header []string
	fetch  func(context.Context, int64, int64) ([]T, error)
	row    func(T) []string
}

// WriteCSV writes one zip entry per table plus a README that names the format
// and the export instant.
func (s *Service) WriteCSV(ctx context.Context, ref string, writer io.Writer) error {
	budgetID, budget, err := s.budgetID(ctx, ref)
	if err != nil {
		return err
	}
	archive := zip.NewWriter(writer)
	created := s.now().UTC()
	if err := writeCSVReadme(archive, budget, created); err != nil {
		_ = archive.Close()
		return err
	}
	if err := s.writeCSVTables(ctx, budgetID, archive, created); err != nil {
		_ = archive.Close()
		return err
	}
	return archive.Close()
}

func createEntry(archive *zip.Writer, name string, created time.Time) (io.Writer, error) {
	return archive.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: created})
}

func writeCSVReadme(archive *zip.Writer, budget Budget, created time.Time) error {
	file, err := createEntry(archive, "README.txt", created)
	if err != nil {
		return fmt.Errorf("export: buat README: %w", err)
	}
	_, err = fmt.Fprintf(file,
		"bajet export\nformat: %s\ncreated_at: %s\nbudget: %s (%s)\n\n"+
			"accounts.csv       satu baris per rekening\n"+
			"categories.csv     satu baris per pos\n"+
			"payees.csv         satu baris per penerima\n"+
			"transactions.csv   satu baris per transaksi\n"+
			"splits.csv         satu baris per split\n"+
			"assignments.csv    satu baris per alokasi bulan\n"+
			"targets.csv        satu baris per target\n"+
			"imports.csv        satu baris per impor\n"+
			"import_rows.csv    satu baris per baris impor\n"+
			"\nUang selalu string desimal, tanggal YYYY-MM-DD, waktu RFC3339.\n",
		Version, created.Format(time.RFC3339), budget.Name, budget.PublicID)
	if err != nil {
		return fmt.Errorf("export: tulis README: %w", err)
	}
	return nil
}

func (s *Service) writeCSVTables(
	ctx context.Context,
	budgetID int64,
	archive *zip.Writer,
	created time.Time,
) error {
	if err := writeCSVTable(ctx, archive, created, csvTable[Account]{
		"accounts.csv", []string{
			"public_id", "name", "kind", "opening_balance", "is_on_budget",
			"is_closed", "sort_order", "payment_category_public_id", "created_at", "updated_at",
		}, func(ctx context.Context, limit, offset int64) ([]Account, error) {
			return s.repo.Accounts(ctx, budgetID, limit, offset)
		}, accountRow,
	}); err != nil {
		return err
	}
	if err := writeCSVTable(ctx, archive, created, csvTable[Category]{
		"categories.csv", []string{
			"public_id", "group_public_id", "group_name", "name", "sort_order",
			"is_hidden", "is_deleted", "created_at", "updated_at",
		}, func(ctx context.Context, limit, offset int64) ([]Category, error) {
			return s.repo.Categories(ctx, budgetID, limit, offset)
		}, categoryRow,
	}); err != nil {
		return err
	}
	if err := writeCSVTable(ctx, archive, created, csvTable[Payee]{
		"payees.csv", []string{
			"public_id", "name", "last_category_public_id", "ignored", "created_at", "updated_at",
		}, func(ctx context.Context, limit, offset int64) ([]Payee, error) {
			return s.repo.Payees(ctx, budgetID, limit, offset)
		}, payeeRow,
	}); err != nil {
		return err
	}
	if err := writeCSVTable(ctx, archive, created, csvTable[Transaction]{
		"transactions.csv", []string{
			"public_id", "account_public_id", "payee_public_id", "category_public_id",
			"occurred_on", "amount", "memo", "state", "source", "transfer_group_id",
			"parent_public_id", "import_row_id", "created_at", "updated_at", "deleted_at",
		}, func(ctx context.Context, limit, offset int64) ([]Transaction, error) {
			return s.repo.Transactions(ctx, budgetID, limit, offset)
		}, transactionRow,
	}); err != nil {
		return err
	}
	if err := writeCSVTable(ctx, archive, created, csvTable[Split]{
		"splits.csv", []string{
			"transaction_public_id", "category_public_id", "amount", "memo", "created_at",
		}, func(ctx context.Context, limit, offset int64) ([]Split, error) {
			return s.repo.Splits(ctx, budgetID, limit, offset)
		}, splitRow,
	}); err != nil {
		return err
	}
	if err := writeCSVTable(ctx, archive, created, csvTable[Assignment]{
		"assignments.csv",
		[]string{"month", "category_public_id", "amount", "updated_at"},
		func(ctx context.Context, limit, offset int64) ([]Assignment, error) {
			return s.repo.Assignments(ctx, budgetID, limit, offset)
		}, assignmentRow,
	}); err != nil {
		return err
	}
	if err := writeCSVTable(ctx, archive, created, csvTable[Target]{
		"targets.csv", []string{
			"category_public_id", "cadence", "behavior", "amount", "due_day", "due_month",
			"due_date", "repeat_months", "start_month", "end_month", "created_at", "updated_at",
		}, func(ctx context.Context, limit, offset int64) ([]Target, error) {
			return s.repo.Targets(ctx, budgetID, limit, offset)
		}, targetRow,
	}); err != nil {
		return err
	}
	if err := writeCSVTable(ctx, archive, created, csvTable[Import]{
		"imports.csv", []string{
			"public_id", "account_public_id", "bank", "account_number", "status",
			"error_code", "error_detail", "password_used", "period_start", "period_end",
			"opening", "closing", "computed_closing", "row_count", "created_at", "updated_at",
		}, func(ctx context.Context, limit, offset int64) ([]Import, error) {
			return s.repo.Imports(ctx, budgetID, limit, offset)
		}, importRowCSV,
	}); err != nil {
		return err
	}
	return writeCSVTable(ctx, archive, created, csvTable[ImportRow]{
		"import_rows.csv", []string{
			"import_public_id", "line_no", "posted_at", "payee_text", "description",
			"amount", "balance_after", "status", "transaction_public_id",
			"category_public_id", "suggested_category_public_id", "duplicate_of_public_id",
		}, func(ctx context.Context, limit, offset int64) ([]ImportRow, error) {
			return s.repo.ImportRows(ctx, budgetID, limit, offset)
		}, importRowRow,
	})
}

func writeCSVTable[T any](
	ctx context.Context,
	archive *zip.Writer,
	created time.Time,
	table csvTable[T],
) error {
	file, err := createEntry(archive, table.name, created)
	if err != nil {
		return fmt.Errorf("export: buat %s: %w", table.name, err)
	}
	writer := csv.NewWriter(file)
	if err := writer.Write(table.header); err != nil {
		return fmt.Errorf("export: header %s: %w", table.name, err)
	}
	err = eachPage(ctx, table.fetch, func(item T) error {
		return writer.Write(table.row(item))
	})
	if err != nil {
		return fmt.Errorf("export: isi %s: %w", table.name, err)
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return fmt.Errorf("export: tulis %s: %w", table.name, err)
	}
	return nil
}

func accountRow(row Account) []string {
	return []string{
		row.PublicID, row.Name, row.Kind, row.OpeningBalance, strconv.FormatBool(row.IsOnBudget),
		strconv.FormatBool(row.IsClosed), strconv.FormatInt(row.SortOrder, 10),
		optional(row.PaymentCategoryPublic), row.CreatedAt, row.UpdatedAt,
	}
}

func categoryRow(row Category) []string {
	return []string{
		row.PublicID, row.GroupPublicID, row.GroupName, row.Name,
		strconv.FormatInt(row.SortOrder, 10), strconv.FormatBool(row.IsHidden),
		strconv.FormatBool(row.IsDeleted), row.CreatedAt, row.UpdatedAt,
	}
}

func payeeRow(row Payee) []string {
	return []string{
		row.PublicID, row.Name, optional(row.LastCategoryPublicID),
		strconv.FormatBool(row.Ignored), row.CreatedAt, row.UpdatedAt,
	}
}

func transactionRow(row Transaction) []string {
	return []string{
		row.PublicID, row.AccountPublicID, optional(row.PayeePublicID),
		optional(row.CategoryPublicID), row.OccurredOn, row.Amount, row.Memo,
		row.State, row.Source, optional(row.TransferGroupID),
		optional(row.ParentPublicID), optionalInt(row.ImportRowID),
		row.CreatedAt, row.UpdatedAt, optional(row.DeletedAt),
	}
}

func splitRow(row Split) []string {
	return []string{
		row.TransactionPublicID,
		row.CategoryPublicID,
		row.Amount,
		row.Memo,
		row.CreatedAt,
	}
}

func assignmentRow(row Assignment) []string {
	return []string{row.Month, row.CategoryPublicID, row.Amount, row.UpdatedAt}
}

func targetRow(row Target) []string {
	return []string{
		row.CategoryPublicID, row.Cadence, row.Behavior, row.Amount,
		optionalInt(row.DueDay), optionalInt(row.DueMonth), optional(row.DueDate),
		optionalInt(row.RepeatMonths), optional(row.StartMonth), optional(row.EndMonth),
		row.CreatedAt, row.UpdatedAt,
	}
}

func importRowCSV(row Import) []string {
	return []string{
		row.PublicID, optional(row.AccountPublicID), optional(row.Bank),
		optional(row.AccountNumber), row.Status, optional(row.ErrorCode),
		optional(row.ErrorDetail), strconv.FormatBool(row.PasswordUsed),
		optional(row.PeriodStart), optional(row.PeriodEnd), optional(row.Opening),
		optional(row.Closing), optional(row.ComputedClosing),
		strconv.FormatInt(row.RowCount, 10), row.CreatedAt, row.UpdatedAt,
	}
}

func importRowRow(row ImportRow) []string {
	return []string{
		row.ImportPublicID, strconv.FormatInt(row.LineNo, 10), row.PostedAt,
		row.PayeeText, row.Description, row.Amount, optional(row.BalanceAfter),
		row.Status, optional(row.TransactionPublicID), optional(row.CategoryPublicID),
		optional(row.SuggestedCategoryPublicID), optional(row.DuplicateOfPublicID),
	}
}

func optional(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func optionalInt(value *int64) string {
	if value == nil {
		return ""
	}
	return strconv.FormatInt(*value, 10)
}
