// Package permata reads PermataBank statements: the "Rekening Koran" and the
// "Transaction History" export. The money is exact, so the parser is
// deterministic and never asks the model.
package permata

// DocumentType is stored in scan_history.type and names the storage directory.
const DocumentType = "permata"

// BankInfo is the account header. Permata prints the customer block on page 1
// and the account block on page 2, which is why the parser reads both.
type BankInfo struct {
	Product         *string `json:"product"`
	AccountNumber   *string `json:"account_number"`
	CIFNumber       *string `json:"cif_number"`
	Periode         *string `json:"periode"`
	Currency        *string `json:"currency"`
	Branch          *string `json:"branch"`
	Cabang          *string `json:"cabang"`
	ReportDate      *string `json:"report_date"`
	CustomerName    *string `json:"customer_name"`
	CustomerAddress *string `json:"customer_address"`
}

// Transaction is one statement line. Permata prints the transaction date and
// the value date as two separate dd/mm columns, both without a year.
type Transaction struct {
	TransactionDate *string `json:"transaction_date"`
	ValutaDate      *string `json:"valuta_date"`
	Description     string  `json:"description"`
	DebitAmount     float64 `json:"debit_amount"`
	CreditAmount    float64 `json:"credit_amount"`
	RunningBalance  float64 `json:"running_balance"`
}

// Security mirrors the legacy permission block. pikepdf reported only the first
// two; the rest stayed at their permissive defaults.
type Security struct {
	IsEncrypted        bool `json:"is_encrypted"`
	HasPassword        bool `json:"has_password"`
	AllowsPrinting     bool `json:"allows_printing"`
	AllowsCopying      bool `json:"allows_copying"`
	AllowsModification bool `json:"allows_modification"`
}

// Font is one font referenced by the document.
type Font struct {
	Name       string  `json:"name"`
	Type       *string `json:"type"`
	Encoding   *string `json:"encoding"`
	IsEmbedded bool    `json:"is_embedded"`
}

// PDFMetadata is the document identity the client uses for integrity checks.
type PDFMetadata struct {
	FileSizeBytes    *int64    `json:"file_size_bytes"`
	FileHashSHA1     *string   `json:"file_hash_sha1"`
	PDFVersion       *string   `json:"pdf_version"`
	PageCount        *int      `json:"page_count"`
	Title            *string   `json:"title"`
	Author           *string   `json:"author"`
	Producer         *string   `json:"producer"`
	Creator          *string   `json:"creator"`
	CreationDate     *string   `json:"creation_date"`
	ModificationDate *string   `json:"modification_date"`
	Security         *Security `json:"security"`
	Fonts            []Font    `json:"fonts"`
}

// Statement is the result stored and returned to the client.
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
