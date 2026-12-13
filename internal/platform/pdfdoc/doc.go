// Package pdfdoc holds the document shapes a PDF reader hands to a parser:
// words with coordinates, rows of words, and bordered tables as a grid.
//
// They live apart from the reader so the reader can change (the sidecar's
// pdfplumber first, then the native pdfx) without the statement parsers
// noticing. Nothing here knows how a document was read or where it came from.
package pdfdoc

// Word is one token with its position on the page. Bank statement parsers read
// credit from debit by the x position of the amount, so coordinates are the
// whole point of this shape.
type Word struct {
	Text   string  `json:"text"`
	X0     float64 `json:"x0"`
	X1     float64 `json:"x1"`
	Top    float64 `json:"top"`
	Bottom float64 `json:"bottom"`
}

// Row is the words that share a baseline, sorted left to right.
type Row struct {
	Content string `json:"content"`
	Words   []Word `json:"words"`
}

// Page is one page's rows, top to bottom.
type Page struct {
	Page int   `json:"page"`
	Rows []Row `json:"rows"`
}

// Font is one embedded or referenced font, for integrity verification.
type Font struct {
	Name       string  `json:"name"`
	Type       *string `json:"type"`
	Encoding   *string `json:"encoding"`
	IsEmbedded bool    `json:"is_embedded"`
}

// Meta is the document-level metadata the legacy response carried.
type Meta struct {
	PDFVersion       string  `json:"pdf_version"`
	PageCount        int     `json:"page_count"`
	Encrypted        bool    `json:"encrypted"`
	Title            *string `json:"title"`
	Author           *string `json:"author"`
	Producer         *string `json:"producer"`
	Creator          *string `json:"creator"`
	CreationDate     *string `json:"creation_date"`
	ModificationDate *string `json:"modification_date"`
	Fonts            []Font  `json:"fonts"`
}

// Layout is a document read as rows of words with coordinates.
type Layout struct {
	Pages     []Page `json:"pages"`
	PageCount int    `json:"page_count"`
	ElapsedMS int64  `json:"elapsed_ms"`
	Meta      *Meta  `json:"meta"`
}

// TableRow is one extracted row of cells. A cell is nil when the grid has no
// content there, and a cell can contain newlines when its column wrapped.
type TableRow []*string

// TablePage holds the tables found on one page.
type TablePage struct {
	Page int        `json:"page"`
	Rows []TableRow `json:"rows"`
}

// Tables is the bordered-table extraction result.
type Tables struct {
	Pages     []TablePage `json:"pages"`
	PageCount int         `json:"page_count"`
	ElapsedMS int64       `json:"elapsed_ms"`
}
