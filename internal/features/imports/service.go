package imports

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"bajet/internal/features/audit"
	estatement "bajet/internal/features/import"
	"bajet/internal/features/import/parsers"
	"bajet/internal/features/transactions"
	"bajet/internal/pkg/log"
	"bajet/internal/pkg/publicid"
	"bajet/internal/pkg/sqltime"
	"bajet/internal/platform/clock"
	"bajet/internal/platform/money"
	"bajet/internal/platform/pdfx"
	"bajet/internal/platform/scanpipe"
)

type Options struct {
	DataDir  string
	MaxBytes int64
	Workers  int
}

type job struct {
	importID int64
	bank     string
	password string
}

// Recorder is the audit sink; a failed record never fails an import.
type Recorder interface {
	Record(ctx context.Context, event audit.Event)
}

type Service struct {
	repo   Repository
	db     *sql.DB
	ledger *transactions.Service
	audit  Recorder
	log    *log.Logger
	now    func() time.Time

	dataDir  string
	maxBytes int64

	queue   chan job
	cancel  context.CancelFunc
	wg      sync.WaitGroup
	storeMu sync.Mutex
}

func NewService(
	repo Repository,
	db *sql.DB,
	ledger *transactions.Service,
	options Options,
	logger *log.Logger,
	now func() time.Time,
) *Service {
	if now == nil {
		now = clock.System
	}
	if options.Workers < 1 {
		options.Workers = 2
	}
	if options.MaxBytes < 1 {
		options.MaxBytes = 16 * 1024 * 1024
	}
	ctx, cancel := context.WithCancel(context.Background())
	service := &Service{
		repo: repo, db: db, ledger: ledger, log: logger.Scope("imports"), now: now,
		dataDir: options.DataDir, maxBytes: options.MaxBytes,
		queue: make(chan job, workerQueueDepth), cancel: cancel,
	}
	if count, err := repo.RecoverParsing(ctx, now().UTC()); err != nil {
		service.log.Errorw("recover parsing imports failed", "error", err)
	} else if count > 0 {
		service.log.Infow("parsing imports marked interrupted", "count", count)
	}
	for index := 0; index < options.Workers; index++ {
		service.wg.Add(1)
		go service.work(ctx)
	}
	return service
}

func (s *Service) WithAudit(recorder Recorder) *Service {
	s.audit = recorder
	return s
}

func (s *Service) Close() {
	s.cancel()
	s.wg.Wait()
}

// Recover marks imports left in parsing by a previous process as interrupted.
// NewService calls it at boot; the test calls it to prove restart behaviour.
func (s *Service) Recover(ctx context.Context) (int64, error) {
	return s.repo.RecoverParsing(ctx, s.now().UTC())
}

func (s *Service) work(ctx context.Context) {
	defer s.wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case item := <-s.queue:
			s.process(ctx, item)
		}
	}
}

func (s *Service) enqueue(item job) bool {
	select {
	case s.queue <- item:
		return true
	default:
		return false
	}
}

func (s *Service) Upload(
	ctx context.Context,
	principalID, budgetID int64,
	input UploadInput,
) (Import, error) {
	if int64(len(input.Reader)) > s.maxBytes || input.Size > s.maxBytes {
		return Import{}, ErrFileTooLarge
	}
	if !supportedPDF(input) {
		return Import{}, ErrUnsupportedType
	}
	account, err := s.repo.AccountRef(ctx, budgetID, strings.TrimSpace(input.AccountID))
	if err != nil {
		return Import{}, ErrAccountNotFound
	}
	attachment, err := s.storeAttachment(ctx, budgetID, principalID, input)
	if err != nil {
		return Import{}, err
	}
	at := s.now().UTC()
	id, err := publicid.New()
	if err != nil {
		return Import{}, err
	}
	status := statusParsing
	var failure error
	var code, detail string
	if err := pdfx.CheckPassword(input.Reader, input.Password); err != nil &&
		!errors.Is(err, pdfx.ErrNotInstalled) {
		code, detail = classifyProcessError(err)
		status = statusFailed
		failure = passwordFailure(code)
	}
	value := Import{
		PublicID: id, BudgetID: budgetID, AccountID: account.ID,
		AttachmentID: attachment.ID, Status: status,
		PasswordUsed: input.Password != "", CreatedAt: sqltime.Format(at),
		UpdatedAt: sqltime.Format(at),
	}
	if code != "" {
		value.ErrorCode = &code
		value.ErrorDetail = &detail
	}
	created, err := s.repo.CreateImport(ctx, value)
	if err != nil {
		return Import{}, err
	}
	if failure != nil {
		item, err := s.Get(ctx, budgetID, created.PublicID)
		if err != nil {
			return Import{}, err
		}
		return item, failure
	}
	if !s.enqueue(job{importID: created.ID, password: input.Password}) {
		_ = s.repo.MarkImportFailed(ctx, created.ID, codeInterrupted,
			"antrean impor penuh", 0, s.now().UTC())
	}
	return s.Get(ctx, budgetID, created.PublicID)
}

func passwordFailure(code string) error {
	if code == codePasswordIncorrect {
		return ErrPasswordIncorrect
	}
	return ErrPasswordRequired
}

func supportedPDF(input UploadInput) bool {
	extension := strings.ToLower(filepath.Ext(input.Filename))
	detected := http.DetectContentType(input.Reader)
	if extension == ".pdf" {
		return true
	}
	return strings.Contains(detected, "application/pdf")
}

func (s *Service) storeAttachment(
	ctx context.Context,
	budgetID, principalID int64,
	input UploadInput,
) (Attachment, error) {
	s.storeMu.Lock()
	defer s.storeMu.Unlock()
	sum := sha256.Sum256(input.Reader)
	digest := hex.EncodeToString(sum[:])
	existing, err := s.repo.GetAttachmentByHash(ctx, budgetID, digest)
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, ErrAttachmentGone) {
		return Attachment{}, err
	}
	relative := filepath.Join("attachments", digest+".pdf")
	absolute := filepath.Join(s.dataDir, relative)
	if err := os.MkdirAll(filepath.Dir(absolute), 0o750); err != nil {
		return Attachment{}, err
	}
	if err := writeOnce(absolute, input.Reader); err != nil {
		return Attachment{}, err
	}
	id, err := publicid.New()
	if err != nil {
		return Attachment{}, err
	}
	contentType := "application/pdf"
	filename := filepath.Base(strings.TrimSpace(input.Filename))
	if filename == "" || filename == "." {
		filename = digest + ".pdf"
	}
	return s.repo.CreateAttachment(ctx, Attachment{
		PublicID: id, BudgetID: budgetID, SHA256: digest, ByteSize: int64(len(input.Reader)),
		Filename: truncated(filename, maxFilenameLength), ContentType: contentType,
		StoredPath: relative, CreatedAt: sqltime.Format(s.now().UTC()),
	})
}

func writeOnce(path string, data []byte) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	temp := path + ".tmp"
	if err := os.WriteFile(temp, data, 0o640); err != nil {
		return err
	}
	return os.Rename(temp, path)
}

func (s *Service) List(
	ctx context.Context,
	budgetID int64,
	status string,
	page, perPage int,
) ([]Import, Page, error) {
	page, perPage = normalizePage(page, perPage)
	if status != "" && !validStatus(status) {
		return nil, Page{}, ErrInvalid
	}
	items, total, err := s.repo.ListImports(ctx, budgetID, status, perPage, (page-1)*perPage)
	if err != nil {
		return nil, Page{}, err
	}
	for index := range items {
		counts, err := s.repo.RowCounts(ctx, items[index].ID)
		if err != nil {
			return nil, Page{}, err
		}
		items[index].Counts = counts
	}
	return items, pageOf(page, perPage, total), nil
}

func (s *Service) Get(ctx context.Context, budgetID int64, publicID string) (Import, error) {
	item, err := s.repo.GetImport(ctx, budgetID, strings.TrimSpace(publicID))
	if err != nil {
		return Import{}, err
	}
	counts, err := s.repo.RowCounts(ctx, item.ID)
	if err != nil {
		return Import{}, err
	}
	item.Counts = counts
	return item, nil
}

func (s *Service) Rows(
	ctx context.Context,
	budgetID int64,
	publicID string,
	query RowQuery,
	page, perPage int,
) ([]Row, Page, error) {
	item, err := s.repo.GetImport(ctx, budgetID, strings.TrimSpace(publicID))
	if err != nil {
		return nil, Page{}, err
	}
	page, perPage = normalizePage(page, perPage)
	items, total, err := s.repo.ListRows(ctx, item.ID, query, perPage, (page-1)*perPage)
	if err != nil {
		return nil, Page{}, err
	}
	return items, pageOf(page, perPage, total), nil
}

func (s *Service) UpdateRows(
	ctx context.Context,
	budgetID int64,
	publicID string,
	request RowUpdateRequest,
) (Import, error) {
	item, err := s.repo.GetImport(ctx, budgetID, strings.TrimSpace(publicID))
	if err != nil {
		return Import{}, err
	}
	if item.Status == statusCommitted {
		return Import{}, ErrAlreadyCommitted
	}
	byPublic, err := s.categoryIndex(ctx, budgetID)
	if err != nil {
		return Import{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Import{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := applyRowUpdates(ctx, s.repo.WithTx(tx), item.ID, request.Rows, byPublic); err != nil {
		return Import{}, err
	}
	if err := tx.Commit(); err != nil {
		return Import{}, err
	}
	return s.Get(ctx, budgetID, item.PublicID)
}

func (s *Service) categoryIndex(ctx context.Context, budgetID int64) (map[string]int64, error) {
	categories, err := s.repo.Categories(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	byPublic := make(map[string]int64, len(categories))
	for _, category := range categories {
		byPublic[category.PublicID] = category.ID
	}
	return byPublic, nil
}

func applyRowUpdates(
	ctx context.Context,
	repo Repository,
	importID int64,
	updates []RowUpdate,
	byPublic map[string]int64,
) error {
	for _, update := range updates {
		if update.Status != rowPending && update.Status != rowAccepted &&
			update.Status != rowSkipped {
			return ErrInvalidRowStatus
		}
		categoryID, err := rowCategoryID(update, byPublic)
		if err != nil {
			return err
		}
		found, err := repo.UpdateRowReview(ctx, importID, update, categoryID)
		if err != nil {
			return err
		}
		if !found {
			return ErrInvalid
		}
	}
	return nil
}

func rowCategoryID(update RowUpdate, byPublic map[string]int64) (int64, error) {
	if update.CategoryID == nil || *update.CategoryID == "" {
		return 0, nil
	}
	found, ok := byPublic[*update.CategoryID]
	if !ok {
		return 0, ErrCategoryNotFound
	}
	return found, nil
}

func (s *Service) Commit(
	ctx context.Context,
	userID, budgetID int64,
	publicID string,
	commitPending bool,
) (CommitResult, error) {
	item, err := s.repo.GetImport(ctx, budgetID, strings.TrimSpace(publicID))
	if err != nil {
		return CommitResult{}, err
	}
	if item.Status == statusCommitted {
		return CommitResult{}, ErrAlreadyCommitted
	}
	if item.Status != statusNeedsReview {
		return CommitResult{}, ErrNotReady
	}
	counts, err := s.repo.RowCounts(ctx, item.ID)
	if err != nil {
		return CommitResult{}, err
	}
	at := s.now().UTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return CommitResult{}, err
	}
	defer func() { _ = tx.Rollback() }()
	repo := s.repo.WithTx(tx)
	rows, err := repo.RowsForCommit(ctx, item.ID, commitPending)
	if err != nil {
		return CommitResult{}, err
	}
	ledger := s.ledger.WithRepository(transactions.NewSQLRepositoryWithTx(s.db, tx))
	if err := s.startingBalance(ctx, repo, item, at); err != nil {
		return CommitResult{}, err
	}
	imported, err := commitRows(ctx, repo, ledger, item, userID, budgetID, rows, at)
	if err != nil {
		return CommitResult{}, err
	}
	if err := repo.MarkImportCommitted(ctx, item.ID, at); err != nil {
		return CommitResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return CommitResult{}, err
	}
	s.record(ctx, budgetID, item.PublicID, audit.ActionImportCommitted, map[string]any{
		"imported": imported, "skipped": counts.Skipped, "duplicates": counts.Duplicates,
	})
	return CommitResult{
		Imported: imported, Skipped: int(counts.Skipped), Duplicates: int(counts.Duplicates),
	}, nil
}

func (s *Service) record(
	ctx context.Context,
	budgetID int64,
	target, action string,
	detail map[string]any,
) {
	if s.audit == nil {
		return
	}
	id := budgetID
	s.audit.Record(ctx, audit.Event{
		BudgetID: &id, Action: action, Target: target, Detail: detail,
	})
}

func commitRows(
	ctx context.Context,
	repo Repository,
	ledger *transactions.Service,
	item Import,
	userID, budgetID int64,
	rows []CommitRow,
	at time.Time,
) (int, error) {
	imported := 0
	for _, row := range rows {
		if err := commitRow(ctx, repo, ledger, item, userID, budgetID, row, at); err != nil {
			return 0, err
		}
		imported++
	}
	return imported, nil
}

func commitRow(
	ctx context.Context,
	repo Repository,
	ledger *transactions.Service,
	item Import,
	userID, budgetID int64,
	row CommitRow,
	at time.Time,
) error {
	payee, err := repo.FindOrCreatePayee(
		ctx, budgetID, NormalizePayee(row.PayeeText), row.CategoryID, at,
	)
	if err != nil {
		return err
	}
	created, err := ledger.CreateFromImport(ctx, budgetID, userID, transactions.CreateRequest{
		AccountPublicID:  item.AccountPublicIDValue(),
		PayeePublicID:    payee.PublicID,
		CategoryPublicID: row.CategoryPublic,
		OccurredOn:       row.PostedAt,
		Amount:           money.FromMinor(row.Amount).String(),
		Memo:             row.Description,
		State:            "uncleared",
	})
	if err != nil {
		return err
	}
	return repo.SetRowTransaction(ctx, row.ID, created.ID)
}

func (s *Service) startingBalance(
	ctx context.Context,
	repo Repository,
	item Import,
	at time.Time,
) error {
	if item.AccountID == 0 || item.OpeningMinor == nil {
		return nil
	}
	balance, count, err := repo.AccountBalance(ctx, item.AccountID)
	if err != nil {
		return err
	}
	if balance != 0 || count != 0 {
		return nil
	}
	return repo.SetAccountOpening(ctx, item.AccountID, item.OpeningMinor.Minor(), at)
}

func (s *Service) Retry(
	ctx context.Context,
	budgetID int64,
	publicID, bank, password string,
) (Import, error) {
	item, err := s.repo.GetImport(ctx, budgetID, strings.TrimSpace(publicID))
	if err != nil {
		return Import{}, err
	}
	if item.Status != statusFailed {
		return Import{}, ErrNotReady
	}
	if bank != "" && !knownBank(bank) {
		return Import{}, ErrInvalid
	}
	changed, err := s.repo.MarkImportParsing(ctx, item.ID, bank, password != "", s.now().UTC())
	if err != nil {
		return Import{}, err
	}
	if !changed {
		return Import{}, ErrNotReady
	}
	if !s.enqueue(job{importID: item.ID, bank: bank, password: password}) {
		_ = s.repo.MarkImportFailed(ctx, item.ID, codeInterrupted,
			"antrean impor penuh", 0, s.now().UTC())
		return Import{}, ErrInvalid
	}
	return s.Get(ctx, budgetID, item.PublicID)
}

func knownBank(bank string) bool {
	for _, candidate := range parsers.Banks() {
		if candidate == bank {
			return true
		}
	}
	return false
}

func (s *Service) Delete(
	ctx context.Context,
	budgetID int64,
	publicID string,
) error {
	item, err := s.repo.GetImport(ctx, budgetID, strings.TrimSpace(publicID))
	if err != nil {
		return err
	}
	if item.AttachmentID > 0 {
		if attachment, err := s.repo.GetAttachmentByID(ctx, item.AttachmentID); err == nil {
			_ = os.Remove(filepath.Join(s.dataDir, attachment.StoredPath))
			if _, err := s.repo.DeleteAttachment(ctx, budgetID, attachment.PublicID); err != nil &&
				!errors.Is(err, ErrAttachmentGone) {
				return err
			}
		}
	}
	return s.repo.DeleteImport(ctx, budgetID, item.PublicID)
}

func (s *Service) Attachments(
	ctx context.Context,
	budgetID int64,
	page, perPage int,
) ([]Attachment, Page, error) {
	page, perPage = normalizePage(page, perPage)
	items, total, err := s.repo.ListAttachments(ctx, budgetID, perPage, (page-1)*perPage)
	if err != nil {
		return nil, Page{}, err
	}
	return items, pageOf(page, perPage, total), nil
}

func (s *Service) Attachment(
	ctx context.Context,
	budgetID int64,
	publicID string,
) (Attachment, error) {
	return s.repo.GetAttachment(ctx, budgetID, strings.TrimSpace(publicID))
}

func (s *Service) DeleteAttachment(
	ctx context.Context,
	budgetID int64,
	publicID string,
) error {
	attachment, err := s.repo.DeleteAttachment(ctx, budgetID, strings.TrimSpace(publicID))
	if err != nil {
		return err
	}
	_ = os.Remove(filepath.Join(s.dataDir, attachment.StoredPath))
	return nil
}

func (s *Service) DeleteAttachments(
	ctx context.Context,
	budgetID int64,
	publicIDs []string,
) error {
	for _, publicID := range publicIDs {
		if err := s.DeleteAttachment(ctx, budgetID, publicID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) DeleteAllAttachments(ctx context.Context, budgetID int64) error {
	items, total, err := s.repo.ListAttachments(ctx, budgetID, maxPerPage, 0)
	if err != nil {
		return err
	}
	for int64(len(items)) < total {
		next, _, err := s.repo.ListAttachments(
			ctx, budgetID, maxPerPage, len(items),
		)
		if err != nil {
			return err
		}
		items = append(items, next...)
	}
	for _, item := range items {
		if err := s.DeleteAttachment(ctx, budgetID, item.PublicID); err != nil &&
			!errors.Is(err, ErrAttachmentGone) {
			return err
		}
	}
	return nil
}

func (s *Service) FilePath(ctx context.Context, budgetID int64, publicID string) (string, error) {
	attachment, err := s.Attachment(ctx, budgetID, publicID)
	if err != nil {
		return "", err
	}
	path := filepath.Join(s.dataDir, attachment.StoredPath)
	if _, err := os.Stat(path); err != nil {
		return "", ErrFileGone
	}
	return path, nil
}

func (s *Service) process(ctx context.Context, item job) {
	if err := s.Parse(ctx, item.importID, item.bank, item.password); err != nil {
		s.log.Errorw("import parse failed", "import_id", item.importID, "error", err)
	}
}

func (s *Service) Parse(
	ctx context.Context,
	importID int64,
	bank, password string,
) error {
	item, err := s.repo.GetImportByID(ctx, importID)
	if err != nil {
		return err
	}
	fail := func(code, detail string) error {
		return s.failImport(ctx, item, importID, code, detail)
	}
	attachment, err := s.repo.GetAttachmentByID(ctx, item.AttachmentID)
	if err != nil {
		return fail(codeParseFailed, "lampiran tidak ditemukan")
	}
	data, err := os.ReadFile(filepath.Join(s.dataDir, attachment.StoredPath))
	if err != nil {
		return fail(codeParseFailed, "berkas lampiran tidak dapat dibaca")
	}
	extraction, err := pdfx.ExtractBytes(data, password, 2.0)
	if err != nil {
		code, detail := classifyProcessError(err)
		return fail(code, detail)
	}
	if bank == "" {
		bank, _, err = parsers.Detect(pdfx.FirstPageText(extraction.Result))
		if err != nil {
			code, detail := classifyProcessError(err)
			return fail(code, detail)
		}
	}
	statement, err := parsers.Parse(
		bank,
		parsers.Text(extraction, scanpipe.Input{
			ID: attachment.SHA256, Filename: attachment.Filename, Size: attachment.ByteSize,
		}),
		scanpipe.Input{
			ID: attachment.SHA256, Filename: attachment.Filename, Size: attachment.ByteSize,
		},
	)
	if err != nil {
		code, detail := classifyProcessError(err)
		return fail(code, detail)
	}
	if err := statement.Validate(); err != nil {
		code, detail := classifyProcessError(err)
		return fail(code, detail)
	}
	rows, err := s.buildRows(ctx, item.BudgetID, item.AccountID, statement)
	if err != nil {
		return fail(codeParseFailed, err.Error())
	}
	at := s.now().UTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	repo := s.repo.WithTx(tx)
	if err := repo.ReplaceRows(ctx, importID, rows); err != nil {
		return err
	}
	if err := s.dedupe(ctx, repo, item, at); err != nil {
		return err
	}
	if err := repo.MarkImportParsed(
		ctx,
		importID,
		parsedFrom(statement, int64(len(rows))),
		at,
	); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) failImport(
	ctx context.Context,
	item Import,
	importID int64,
	code, detail string,
) error {
	err := s.repo.MarkImportFailed(ctx, importID, code, detail, 0, s.now().UTC())
	if err != nil {
		return err
	}
	s.record(ctx, item.BudgetID, item.PublicID, audit.ActionImportFailed, map[string]any{
		"code": code,
	})
	return nil
}

func parsedFrom(statement estatement.Statement, rowCount int64) ParsedImport {
	parsed := ParsedImport{
		Bank: statement.Bank, RowCount: rowCount,
		Opening: moneyPtrFrom(statement.OpeningMinor),
		Closing: moneyPtrFrom(statement.ClosingMinor),
	}
	if number := strings.TrimSpace(statement.AccountNumber); number != "" {
		parsed.AccountNumber = &number
	}
	if statement.PeriodStart != nil {
		value := statement.PeriodStart.UTC().Format("2006-01-02")
		parsed.PeriodStart = &value
	}
	if statement.PeriodEnd != nil {
		value := statement.PeriodEnd.UTC().Format("2006-01-02")
		parsed.PeriodEnd = &value
	}
	if statement.OpeningMinor != nil {
		minor := *statement.OpeningMinor
		for _, row := range statement.Rows {
			minor += row.AmountMinor
		}
		computed := money.FromMinor(minor)
		parsed.ComputedClosing = &computed
	}
	return parsed
}

func (s *Service) buildRows(
	ctx context.Context,
	budgetID, accountID int64,
	statement estatement.Statement,
) ([]NewRow, error) {
	payees, err := s.repo.Payees(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	byName := make(map[string]int64, len(payees))
	for _, payee := range payees {
		byName[strings.ToLower(payee.Name)] = payee.LastCategoryID
	}
	rows := make([]NewRow, 0, len(statement.Rows))
	seen := make(map[string]bool, len(statement.Rows))
	for _, statementRow := range statement.Rows {
		if statementRow.AmountMinor == 0 {
			continue
		}
		description := strings.TrimSpace(statementRow.Description)
		if description == "" {
			description = strings.TrimSpace(statementRow.PayeeRaw)
		}
		payee := estatement.DerivePayee(description)
		amount := money.FromMinor(statementRow.AmountMinor)
		balance := balancePtrFrom(statementRow.BalanceAfterMinor)
		suggested := byName[strings.ToLower(payee)]
		if suggested == 0 {
			suggested = suggestionForPayee(statementRow.PayeeRaw, byName)
		}
		lineNo := int64(len(rows) + 1)
		status := rowPending
		hash := dedupeHash(accountID, statementRow.PostedAt, amount, description, balance)
		if seen[hash] {
			status = rowSkipped
		}
		seen[hash] = true
		rows = append(rows, NewRow{
			LineNo: lineNo, PostedAt: statementRow.PostedAt.UTC().Format("2006-01-02"),
			PayeeText: payee, Description: description, Amount: amount,
			BalanceAfter: balance, SuggestedCategory: suggested, Category: suggested,
			Status: status,
		})
	}
	return rows, nil
}

func suggestionForPayee(raw string, byName map[string]int64) int64 {
	return byName[strings.ToLower(NormalizePayee(raw))]
}

func (s *Service) dedupe(
	ctx context.Context,
	repo Repository,
	item Import,
	at time.Time,
) error {
	if item.AccountID == 0 {
		return nil
	}
	rows, err := repo.AllRows(ctx, item.ID)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if duplicate, err := s.duplicateOf(ctx, repo, item, row); err != nil {
			return err
		} else if duplicate > 0 {
			if err := repo.SetRowDuplicate(ctx, row.ID, duplicate); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) duplicateOf(
	ctx context.Context,
	repo Repository,
	item Import,
	row DedupeRow,
) (int64, error) {
	posted, err := time.Parse("2006-01-02", row.PostedAt)
	if err != nil {
		return 0, nil
	}
	from := posted.AddDate(0, 0, -3).Format("2006-01-02")
	to := posted.AddDate(0, 0, 3).Format("2006-01-02")
	amount := amountAbs(money.FromMinor(row.Amount)).Minor()
	existing, err := repo.ExistingCandidates(ctx, item.BudgetID, item.AccountID, amount, from, to)
	if err != nil {
		return 0, err
	}
	if id := bestCandidate(row, existing); id > 0 {
		return id, nil
	}
	previous, err := repo.PreviousCandidates(
		ctx, item.BudgetID, item.ID, item.AccountID, amount, from, to,
	)
	if err != nil {
		return 0, err
	}
	return bestCandidate(row, previous), nil
}

func bestCandidate(row DedupeRow, candidates []Candidate) int64 {
	for _, candidate := range candidates {
		if similarity(row, candidate) >= 80 {
			return candidate.ID
		}
	}
	return 0
}

func similarity(row DedupeRow, candidate Candidate) int {
	description := row.Description
	if strings.TrimSpace(description) == "" {
		description = row.PayeeText
	}
	left := BigramDice(description, candidate.Memo)
	right := BigramDice(description, candidate.Memo+" "+candidate.Payee)
	payee := BigramDice(row.PayeeText, candidate.Payee)
	return maxInt(left, maxInt(right, payee))
}

func classifyProcessError(err error) (string, string) {
	switch {
	case errors.Is(err, pdfx.ErrPasswordRequired):
		return codePasswordRequired, err.Error()
	case errors.Is(err, pdfx.ErrPasswordIncorrect):
		return codePasswordIncorrect, err.Error()
	case errors.Is(err, parsers.ErrUnknownBank):
		return codeUnknownBank, err.Error()
	case errors.Is(err, parsers.ErrAmbiguousBank):
		return codeAmbiguousBank, err.Error()
	case errors.Is(err, estatement.ErrDateUnparsable),
		errors.Is(err, estatement.ErrDateMissing):
		return codeDateUnparsable, err.Error()
	case errors.Is(err, estatement.ErrBalanceMismatch):
		var mismatch *estatement.BalanceMismatchError
		if errors.As(err, &mismatch) {
			raw, _ := json.Marshal(map[string]int64{
				"opening":  mismatch.Opening,
				"closing":  mismatch.Closing,
				"computed": mismatch.Computed,
			})
			return codeBalanceMismatch, string(raw)
		}
		return codeBalanceMismatch, err.Error()
	}
	return codeParseFailed, err.Error()
}

func normalizePage(page, perPage int) (int, int) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = defaultPerPage
	}
	if perPage > maxPerPage {
		perPage = maxPerPage
	}
	return page, perPage
}

func pageOf(page, perPage int, total int64) Page {
	return Page{
		Page: page, PerPage: perPage, Total: total,
		HasNext: int64(page*perPage) < total,
	}
}

func balancePtrFrom(value *int64) *money.Amount {
	if value == nil || *value == 0 {
		return nil
	}
	return moneyPtrFrom(value)
}

func moneyPtrFrom(value *int64) *money.Amount {
	if value == nil {
		return nil
	}
	amount := money.FromMinor(*value)
	return &amount
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (i Import) AccountPublicIDValue() string {
	if i.AccountPublicID == nil {
		return ""
	}
	return *i.AccountPublicID
}
