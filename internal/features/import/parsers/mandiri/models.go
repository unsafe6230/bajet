// Package mandiri reads Bank Mandiri statements. Unlike every other bank in
// this tree, Mandiri prints three unrelated templates: "Kopra by Mandiri",
// "e-Statement" and the consolidated "Rekening Koran". They share the output
// shape and nothing else, so the package classifies page 1 first and then hands
// the document to the parser that belongs to that template.
//
// All three are read from word coordinates. The legacy service could fall back
// to asking the model when the template was unknown; that path is not ported
// (see docs/porting.md): it ran three times in 105 production scans and never
// once succeed.
package mandiri

// DocumentType is stored in scan_history.type and names the storage directory.
const DocumentType = "mandiri"

// TemplateType names the layout a statement was printed with. The value is
// reported to the client, so the strings are the legacy ones.
type TemplateType string

const (
	TemplateKopra        TemplateType = "kopra"
	TemplateEStatement   TemplateType = "e-statement"
	TemplateConsolidated TemplateType = "consolidated"
	TemplateUnknown      TemplateType = "unknown"
)

// BankInfo is the account header. Mandiri prints the period, the currency and
// the branch on one line, which is why the period regex and the branch text are
// carved out of the same string.
type BankInfo struct {
	AccountNumber *string `json:"account_number"`
	CustomerName  *string `json:"customer_name"`
	Periode       *string `json:"periode"`
	Currency      *string `json:"currency"`
	Branch        *string `json:"branch"`
	ReportDate    *string `json:"report_date"`
}

// Transaction is one statement line. Mandiri keeps a single amount per row and
// a sign, so neither debit nor credit is ever negative here.
type Transaction struct {
	TransactionDate *string `json:"transaction_date"`
	Description     string  `json:"description"`
	Amount          float64 `json:"amount"`
	IsCredit        bool    `json:"is_credit"`
	RunningBalance  float64 `json:"running_balance"`
}

// PDFMetadata is the document identity the client uses for integrity checks.
// Mandiri notes carry no permission block and no font list, so neither is here.
type PDFMetadata struct {
	FileSizeBytes    *int64  `json:"file_size_bytes"`
	FileHashSHA1     *string `json:"file_hash_sha1"`
	PDFVersion       *string `json:"pdf_version"`
	PageCount        *int    `json:"page_count"`
	Title            *string `json:"title"`
	Author           *string `json:"author"`
	Producer         *string `json:"producer"`
	Creator          *string `json:"creator"`
	CreationDate     *string `json:"creation_date"`
	ModificationDate *string `json:"modification_date"`
	TemplateType     *string `json:"template_type"`
}

// Statement is the whole note. The field order matches the legacy model so the
// JSON reads the same way to a human diffing two responses.
type Statement struct {
	Info              BankInfo      `json:"info"`
	PDFMetadata       *PDFMetadata  `json:"pdf_metadata"`
	TransactionCount  int           `json:"transaction_count"`
	OpeningBalance    float64       `json:"opening_balance"`
	ClosingBalance    float64       `json:"closing_balance"`
	TotalCreditAmount float64       `json:"total_credit_amount"`
	TotalDebitAmount  float64       `json:"total_debit_amount"`
	TotalCredit       int           `json:"total_credit"`
	TotalDebit        int           `json:"total_debit"`
	Transactions      []Transaction `json:"transactions"`
}
