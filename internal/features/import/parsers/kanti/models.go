// Package kanti reads BPR Kanti e-statements. Unlike the other banks this
// statement prints a pipe-delimited table in the text layer, so the parser
// reads text lines rather than coordinates.
package kanti

// DocumentType is stored in scan_history.type and names the storage directory.
const DocumentType = "kanti"

// PDFMetadata is the document identity the client uses for integrity checks.
// The legacy model only ever filled page_count.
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
}

// BankInfo is the account header. Currency defaults to IDR and stays set even
// when the statement does not print it.
type BankInfo struct {
	AccountNumber   *string  `json:"account_number"`
	CustomerName    *string  `json:"customer_name"`
	CustomerAddress *string  `json:"customer_address"`
	Periode         *string  `json:"periode"`
	Currency        *string  `json:"currency"`
	Branch          *string  `json:"branch"`
	ReportDate      *string  `json:"report_date"`
	Plafond         *float64 `json:"plafond"`
}

// Transaction is one table row. "K" in the D/K column means credit; the amount
// is always positive, and the direction lives in IsCredit.
type Transaction struct {
	PostingDate     *string `json:"posting_date"`
	ValutaDate      *string `json:"valuta_date"`
	Description     string  `json:"description"`
	TransactionCode string  `json:"transaction_code"`
	Amount          float64 `json:"amount"`
	IsCredit        bool    `json:"is_credit"`
	RunningBalance  float64 `json:"running_balance"`
}

// Statement is the payload the client reads.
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
