//go:build !pdf_oxide_stub

// Package pdfx turns a PDF into rows of words with coordinates.
//
// It reproduces the geometry the Python oracle (pdfplumber + an overlap
// resolver) produced when the statement corpus was frozen, so the parsers and
// their expected outputs did not have to be rewritten for the native reader.
// The corpus in testdata/corpus is the proof: parse results are byte-identical
// for every fixture the oracle could read.
//
// Coordinate contract (measured against pdfplumber across the corpus):
//
//	pdf_oxide  Word.Y  is the text BASELINE in raw PDF space (origin bottom-left)
//	pdf_oxide  Word.Height == FontSize (it is not a tight bbox)
//	pdfplumber Word.top is the bbox TOP measured from the top of the page
//
// The two are related by a per-font descent ratio:
//
//	top = pageHeight - Y - Height + descent(font) * fontSize
//
// With the measured descent table the row partition matches the oracle on
// 159/159 pages across BCA, BRI, Permata and Mandiri. Without it, only 71.7%.
package pdfx

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"unicode"

	pdfcpuapi "github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"

	pdfoxide "github.com/yfedoseev/pdf_oxide/go"
)

// Word is a single word together with its position in oracle coordinates.
type Word struct {
	Text     string
	X0       float64
	X1       float64
	Top      float64
	Bottom   float64
	FontName string
	FontSize float64
	// Sequence is the content-stream emission order, used to break ties when
	// two words occupy the same position (stacked text) or the same x0.
	Sequence int64
}

// Row is a set of words grouped onto the same visual line.
type Row struct {
	Content string
	Words   []Word

	// Chars are the characters the Words were built from, kept because cell
	// extraction has to re-cut text at a cell boundary and a word can straddle
	// one. pdfplumber crops the page to the cell (keeping only characters
	// entirely inside it) and extracts words again from what is left, so a word
	// split by a column rule really does become two shorter words. Filtering
	// Words instead would drop the straddling word whole and lose text the
	// oracle kept.
	Chars []Char
}

// OracleContent rebuilds the row text the way the oracle's page.content did,
// which is NOT always the same string as Content.
//
// pdfplumber merged characters whose boxes touch into a single token even when
// the font changed mid-token: "Nama/" in Bold immediately followed by "Name" in
// Italic at the same x became one word "Nama/Name". pdf_oxide reports those as
// two words, so joining them with a space yields "Nama/ Name" and a header
// regex written against the oracle text silently misses.
//
// Measured on the Mandiri header rows: a gap of 0.000 must be joined, while gaps
// of 1.76-1.84 must keep their space. Hence: a space exactly when the boxes do
// not touch. This is used for text matching only. Word-level column logic must
// keep using Words, whose positions already reproduce the oracle exactly.
func (r Row) OracleContent() string {
	var b strings.Builder
	for i, w := range r.OracleWords() {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(w.Text)
	}
	return b.String()
}

// OracleWords returns the row's words as the oracle would have seen them:
// adjacent words whose boxes touch are merged into one.
//
// This exists because some oracle code paths test individual words rather than
// the joined row text — for example BNI builds a customer name by walking words
// and filtering them. Feeding such a loop pdf_oxide's finer-grained words would
// reproduce the same class of silent divergence that OracleContent was written
// to fix, just one level lower.
func (r Row) OracleWords() []Word {
	if len(r.Words) == 0 {
		return nil
	}
	out := make([]Word, 0, len(r.Words))
	out = append(out, r.Words[0])
	for _, w := range r.Words[1:] {
		prev := &out[len(out)-1]
		if w.X0 > prev.X1 {
			out = append(out, w)
			continue
		}
		// Touching boxes: the oracle saw one token.
		prev.Text += w.Text
		if w.X1 > prev.X1 {
			prev.X1 = w.X1
		}
	}
	return out
}

// Page is one page of a document, numbered from 1.
type Page struct {
	PageNumber int
	Rows       []Row
	// Paths carries every drawn primitive on the page, in the same coordinate
	// frame as Row.Top. It costs one extra call per page and is kept on the page
	// rather than fetched on demand so that a parser which needs rules (BNI's
	// bordered corporate table) stays a pure function of Result.
	Paths []Path
}

// Result is a fully extracted document.
type Result struct {
	Pages      []Page
	TotalPages int
	// Version is the PDF header version ("1.7"); Encrypted says whether the
	// document needed a password at all. Both are part of the metadata block the
	// statement responses carry.
	Version   string
	Encrypted bool
	// Fonts is the document-level union of the fonts used on any page, which is
	// what the legacy metadata block listed.
	Fonts []Font
	// Info holds the document information dictionary. pdf_oxide exposes it on
	// the editor rather than the reader, and not every key has a getter, so
	// Creator and ModificationDate are absent by construction.
	Info Info
}

// Info is the subset of the /Info dictionary pdf_oxide can read back.
type Info struct {
	Title        string
	Author       string
	Producer     string
	CreationDate string
}

// Font is one font used by a page. The legacy block existed so a client could
// tell an embedded font from a substituted one.
type Font struct {
	Name       string
	Type       string
	Encoding   string
	IsEmbedded bool
}

// DefaultDescent is used when a font is not in the measured table. It is the
// value for the most common BCA font; using it is a guess, so callers may want
// to surface UnmappedFonts as a warning.
const DefaultDescent = 0.26000

// FontDescents holds the descent ratio per font family, measured by comparing
// pdfplumber word boxes against pdf_oxide word boxes across the corpus
// (qa/measure_descent.py: 818 pages, 26 families, every family unanimous).
//
// The ratio is constant within a family across all font sizes, which is why a
// flat table is sufficient.
//
// This table is a rule pack member, not an implementation detail (PRD §7.1e):
// without it the row partition matches the oracle on only 71.7% of pages.
var FontDescents = map[string]float64{
	"BCASans-Regular":         0.26000,
	"BCASans-Bold":            0.26000,
	"BCASans-Italic":          0.26000,
	"BBLSans05-Regular":       0.25000,
	"BBLSans05-Medium":        0.25000,
	"BBLSans05-RegularItalic": 0.25000,
	"TTInterphases-Regular":   0.24000,
	"TTInterphases-Bold":      0.24000,
	"TTInterphases-Italic":    0.24000,
	"Arial":                   0.21000,
	"ArialMT":                 0.21000,
	"Arial-BoldMT":            0.21000,
	"Arial-BoldItalicMT":      0.21000,
	"Arial-ItalicMT":          0.20700,
	"Helvetica":               0.20700,
	"Helvetica-Bold":          0.20700,
	"Helvetica-BoldOblique":   0.20700,
	"Tahoma":                  0.20700,
	"Tahoma,Bold":             0.20700,
	"Microsoft Sans Serif":    0.21000,
	"Times-Roman":             0.21700,
	"Times-Bold":              0.21700,
	"LucidaSans-Typewriter":   0.20500,
	"DejaVuSans":              0.23500,
	"DejaVuSans-Bold":         0.23500,
	"DejaVuSans-Oblique":      0.23500,
	// The Inter family, used by BNI's standard statement. Both faces measure the
	// same ratio on 1,781 unanimous samples, which is the per-family constancy
	// Phase 0.2 established. The value is not a round number, but neither is any
	// other explanation: the spread after outlier rejection is zero.
	"Inter18pt-Bold":    0.24121,
	"Inter24pt-Regular": 0.24121,
}

// Deliberately NOT measured into the table:
//
//   - "CIDFont+F1" (0.30 on 298 unanimous samples). A CID font's name is
//     assigned by whichever producer wrote the file, so the same name can mean
//     different faces in different documents. Recording it would turn a warning
//     into a silent wrong answer; leaving it unmapped keeps it visible in
//     Extraction.UnmappedFonts. Verified against pdfminer: for
//     "TABUNGAN I MADE REKAYANA.pdf" it resolves to the same name, so this is
//     a fact about the document, not a limitation of the reader.
//
// Separately, pdf_oxide reports the *resource key* (not the BaseFont) for a
// handful of characters: the four Mandiri fixtures each carry 9 characters
// named "F2" and 10 named "F4", where pdfminer resolves the true face
// "HKAUJV+TTInterphases-Italic". The objects are the same (x0 70.956 vs 71.000
// on page 11, width 1.760 vs 1.805) and all 19 are *spaces*, so the only
// consequence is the unmapped-font warning: the descent error is
// (0.26 - 0.24) * 8.0 = 0.16pt against a 2.0pt row tolerance. They are not
// added to the table because "F2" is a per-document resource name that would
// be just as ambiguous as "CIDFont+F1", only harder to recognise as such.

// Result carries the extraction outcome plus diagnostics that the product needs
// in order to be honest about what it could not interpret.
type Extraction struct {
	Result *Result
	// UnmappedFonts lists font families seen while extracting that had no
	// measured descent. Their rows may be grouped slightly differently than
	// the oracle would have grouped them.
	UnmappedFonts []string
}

// Extract opens path, extracts every page, and groups words into rows.
//
// rowYTolerance mirrors the oracle's row_y_tolerance (2.0 for every fixture in
// the corpus).
func Extract(path, password string, rowYTolerance float64) (*Extraction, error) {
	// Read the file and reuse the byte path: pdf_oxide's path constructor and
	// its byte constructor disagree about an owner-password-only document, and
	// the service always has bytes. One path means one behaviour.
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("pdfx: read: %w", err)
	}
	return ExtractBytes(data, password, rowYTolerance)
}

// ExtractBytes reads an upload that is already in memory, which is the shape
// the HTTP service has: no temporary file is written for the common case.
//
// An encrypted upload is opened first and then authenticated, because pdf_oxide
// only exposes a password-taking constructor for paths. An owner-password-only
// file (the customer can print but not copy) authenticates with the empty
// password, exactly as pdfplumber did.
func ExtractBytes(data []byte, password string, rowYTolerance float64) (*Extraction, error) {
	if len(data) == 0 {
		return nil, errors.New("pdfx: pdf is empty")
	}
	out, err := extractBytes(data, password, rowYTolerance)
	if err != nil {
		return nil, err
	}
	if out.Result != nil {
		out.Result.Info = readInfo(data)
	}
	return out, nil
}

// extractBytes opens the bytes and reads every page.
//
// An encrypted document whose owner password is empty (a bank statement the
// holder can print but not copy) reaches here after pdf_oxide authenticates it,
// and some of those still fail to count pages: pdf_oxide answers "internal
// error (code 5)" instead of a page count. Decrypting first fixes it, because
// the reader handles the plain form, so an encrypted document that fails to
// parse is decrypted and read again. The password contract is unchanged: a file
// that genuinely needs a user password fails in authenticate, before this.
func extractBytes(data []byte, password string, rowYTolerance float64) (*Extraction, error) {
	doc, err := pdfoxide.OpenFromBytes(data)
	if err != nil {
		return nil, fmt.Errorf("pdfx: open: %w", err)
	}
	encrypted := doc.IsEncrypted()
	out, err := extractDocument(doc, password, rowYTolerance)
	_ = doc.Close()
	if err == nil {
		return out, nil
	}
	if !encrypted || errors.Is(err, ErrPasswordRequired) || errors.Is(err, ErrPasswordIncorrect) {
		return nil, err
	}

	plain, decryptErr := decrypt(data, password)
	if decryptErr != nil {
		return nil, err
	}
	retried, retryErr := extractBytes(plain, password, rowYTolerance)
	if retryErr != nil {
		return nil, err
	}
	retried.Result.Encrypted = true
	return retried, nil
}

// decrypt rewrites the document without its encryption, which is what lets the
// reader handle statements it otherwise refuses. pdfcpu needs the user password
// to strip it; for an owner-password-only file that password is empty.
func decrypt(data []byte, password string) ([]byte, error) {
	conf := model.NewDefaultConfiguration()
	conf.UserPW = password
	conf.OwnerPW = password
	var out bytes.Buffer
	if err := pdfcpuapi.Decrypt(
		context.Background(),
		bytes.NewReader(data),
		&out,
		conf,
	); err != nil {
		return nil, fmt.Errorf("pdfx: decrypt: %w", err)
	}
	return out.Bytes(), nil
}

// readInfo reads the /Info dictionary. It is best effort: the editor refuses a
// user-password file it cannot authenticate, and a missing producer is not a
// reason to fail a statement.
func readInfo(data []byte) Info {
	editor, err := pdfoxide.OpenEditorFromBytes(data)
	if err != nil {
		return Info{}
	}
	defer editor.Close()

	var info Info
	if value, err := editor.Title(); err == nil {
		info.Title = value
	}
	if value, err := editor.Author(); err == nil {
		info.Author = value
	}
	if value, err := editor.Producer(); err == nil {
		info.Producer = value
	}
	if value, err := editor.CreationDate(); err == nil {
		info.CreationDate = value
	}
	return info
}

// CheckPassword authenticates a document without extracting it. Upload uses it
// so a wrong or missing password is a 422 before a job starts, while a document
// that opens cleanly still parses in the background.
func CheckPassword(data []byte, password string) error {
	if len(data) == 0 {
		return errors.New("pdfx: pdf is empty")
	}
	doc, err := pdfoxide.OpenFromBytes(data)
	if err != nil {
		return fmt.Errorf("pdfx: open: %w", err)
	}
	defer func() { _ = doc.Close() }()
	return authenticate(doc, password)
}

// open reads a file and authenticates it the same way an upload is opened, so
// a path-based caller and the service cannot disagree about encrypted files.
func open(path, password string) (*pdfoxide.PdfDocument, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("pdfx: read: %w", err)
	}
	doc, err := pdfoxide.OpenFromBytes(data)
	if err != nil {
		return nil, fmt.Errorf("pdfx: open: %w", err)
	}
	if err := authenticate(doc, password); err != nil {
		_ = doc.Close()
		return nil, err
	}
	return doc, nil
}

// authenticate enforces the password contract: ErrPasswordRequired when the
// file is locked and no password was supplied, ErrPasswordIncorrect when one
// was supplied and did not open it. An owner-password-only file opens with "".
func authenticate(doc *pdfoxide.PdfDocument, password string) error {
	if !doc.IsEncrypted() {
		return nil
	}
	ok, err := doc.Authenticate(password)
	if err != nil {
		return fmt.Errorf("pdfx: authenticate: %w", err)
	}
	if ok {
		return nil
	}
	if password == "" {
		return ErrPasswordRequired
	}
	return ErrPasswordIncorrect
}

// extractDocument is the shared body of Extract and ExtractBytes.
func extractDocument(
	doc *pdfoxide.PdfDocument,
	password string,
	rowYTolerance float64,
) (*Extraction, error) {
	if err := authenticate(doc, password); err != nil {
		return nil, err
	}

	count, err := doc.PageCount()
	if err != nil {
		return nil, fmt.Errorf("pdfx: page count: %w", err)
	}

	out := &Extraction{Result: &Result{TotalPages: count, Encrypted: doc.IsEncrypted()}}
	if major, minor, err := doc.Version(); err == nil {
		out.Result.Version = fmt.Sprintf("%d.%d", major, minor)
	}
	seen := map[string]bool{}
	fontSeen := map[string]bool{}

	for i := 0; i < count; i++ {
		info, err := doc.PageInfo(i)
		if err != nil {
			return nil, fmt.Errorf("pdfx: page %d info: %w", i+1, err)
		}
		raw, err := doc.ExtractChars(i)
		if err != nil {
			return nil, fmt.Errorf("pdfx: page %d chars: %w", i+1, err)
		}

		if fonts, err := doc.Fonts(i); err == nil {
			for _, font := range fonts {
				if font.Name == "" || fontSeen[font.Name] {
					continue
				}
				fontSeen[font.Name] = true
				out.Result.Fonts = append(out.Result.Fonts, Font{
					Name:       font.Name,
					Type:       font.Type,
					Encoding:   font.Encoding,
					IsEmbedded: font.IsEmbedded,
				})
			}
		}

		chars := make([]Char, 0, len(raw))
		for _, c := range raw {
			if c.Char == 0 {
				continue
			}
			descent, mapped := Descent(c.FontName)
			if !mapped && !isSpace(string(c.Char)) {
				// Whitespace is excluded on purpose. The unnamed fonts seen in
				// practice are pdf_oxide reporting a positional space's font
				// *resource key* ("F2", "F4") instead of its BaseFont, and a
				// space has no outline: its descent cannot move ink. Measured
				// cost against the oracle is 0.16pt against a 2.0pt row
				// tolerance. Reporting these turned a harmless fact into a
				// warning that read like a correctness risk on four Mandiri
				// fixtures that were, in fact, byte-identical to the oracle.
				family := stripSubsetPrefix(c.FontName)
				if !seen[family] {
					seen[family] = true
					out.UnmappedFonts = append(out.UnmappedFonts, family)
				}
			}
			top := float64(
				info.Height,
			) - float64(
				c.Y,
			) - float64(
				c.Height,
			) + descent*float64(
				c.FontSize,
			)
			chars = append(chars, Char{
				Text:     string(c.Char),
				X0:       float64(c.X),
				X1:       float64(c.X) + float64(c.Width),
				Top:      top,
				Bottom:   top + float64(c.Height),
				FontName: c.FontName,
				FontSize: float64(c.FontSize),
			})
		}

		words := assembleWords(resolveOverlappingChars(chars), WordXTolerance, WordYTolerance)

		paths, err := doc.ExtractPaths(i)
		if err != nil {
			return nil, fmt.Errorf("pdfx: page %d paths: %w", i+1, err)
		}
		converted := make([]Path, 0, len(paths))
		for _, p := range paths {
			top := float64(info.Height) - float64(p.Y) - float64(p.H)
			converted = append(converted, Path{
				X0:          float64(p.X),
				X1:          float64(p.X) + float64(p.W),
				Top:         top,
				Bottom:      top + float64(p.H),
				StrokeWidth: float64(p.StrokeWidth),
				HasStroke:   p.HasStroke,
				HasFill:     p.HasFill,
				Operations:  p.OperationCount,
			})
		}

		out.Result.Pages = append(out.Result.Pages, Page{
			PageNumber: i + 1,
			Rows:       groupRows(words, rowYTolerance),
			Paths:      converted,
		})
	}

	return out, nil
}

// Path is one drawn primitive reduced to its bounding box.
//
// pdf_oxide does not expose the individual segments of a path, but for ruled
// tables the bounding box is enough: a horizontal rule is a path that is wide and
// not tall, a vertical rule is the opposite. Columns of a drawing are therefore
// recoverable from bounding boxes alone.
type Path struct {
	X0, X1      float64
	Top, Bottom float64
	StrokeWidth float64
	HasStroke   bool
	HasFill     bool
	Operations  int
}

// PagePaths carries the drawn paths of a single page.
type PagePaths struct {
	PageNumber int
	Width      float64
	Height     float64
	Paths      []Path
}

// ExtractPagePaths returns every drawn path on one page (0-based), in the same
// coordinate frame as Word.Top.
//
// This exists because pdf_oxide.ExtractTables finds no table at all in the one
// bordered table the corpus contains (BNI corporate), even though the PDF is
// full of rules. The rules are plainly present as paths, and their measured
// positions match the oracle's line positions exactly — so the table can be
// reconstructed rather than guessed at.
func ExtractPagePaths(path, password string, pageIndex int) (*PagePaths, error) {
	doc, err := open(path, password)
	if err != nil {
		return nil, err
	}
	defer func() { _ = doc.Close() }()

	info, err := doc.PageInfo(pageIndex)
	if err != nil {
		return nil, fmt.Errorf("pdfx: page %d info: %w", pageIndex+1, err)
	}
	raw, err := doc.ExtractPaths(pageIndex)
	if err != nil {
		return nil, fmt.Errorf("pdfx: page %d paths: %w", pageIndex+1, err)
	}

	h := float64(info.Height)
	out := &PagePaths{
		PageNumber: pageIndex + 1,
		Width:      float64(info.Width),
		Height:     h,
		Paths:      make([]Path, 0, len(raw)),
	}
	for _, p := range raw {
		top := h - float64(p.Y) - float64(p.H)
		out.Paths = append(out.Paths, Path{
			X0:          float64(p.X),
			X1:          float64(p.X) + float64(p.W),
			Top:         top,
			Bottom:      top + float64(p.H),
			StrokeWidth: float64(p.StrokeWidth),
			HasStroke:   p.HasStroke,
			HasFill:     p.HasFill,
			Operations:  p.OperationCount,
		})
	}
	return out, nil
}

// Descent returns the measured descent ratio for a font name, tolerating the
// "ABCDEF+Family-Weight" subset prefix that embedded fonts carry.
func Descent(fontName string) (float64, bool) {
	if d, ok := FontDescents[fontName]; ok {
		return d, true
	}
	if d, ok := FontDescents[stripSubsetPrefix(fontName)]; ok {
		return d, true
	}
	return DefaultDescent, false
}

func stripSubsetPrefix(fontName string) string {
	if len(fontName) > 7 && fontName[6] == '+' {
		return fontName[7:]
	}
	return fontName
}

// Char is one character with its box and font, in oracle coordinates.
//
// Words are built from these rather than taken from pdf_oxide's ExtractWords,
// for two reasons that are both about faithfulness to the oracle:
//
//  1. pdf_oxide's word splitter breaks at text-showing operation boundaries,
//     which pdfplumber never did. "POS00005" comes back as "POS" + "00005"
//     even though the characters are contiguous with no whitespace between
//     them, so joining pdf_oxide's words with a space invents a space the
//     oracle never saw.
//  2. Its word text can be longer than its own box. On the BNI corporate
//     statement a word reads "17,560,700.000.00" (17 characters) while its
//     width is 63.940 — exactly the width of the 13-character amount beside it
//     ("25,000,000.00"). ExtractChars holds no matching characters for the
//     extra four. Trusting that text put the stale digits into the description
//     and pushed the amount to the Balance column.
//
// Since ExtractChars agrees with pdf_oxide's own geometry, the characters are
// the trustworthy half, and the words are rebuilt from them the way pdfplumber
// did: cluster by top, then split at real whitespace or at a gap wider than
// x_tolerance.
type Char struct {
	Text     string
	X0       float64
	X1       float64
	Top      float64
	Bottom   float64
	FontName string
	FontSize float64
}

// Word tolerances, copied from pdfplumber's defaults because the oracle called
// extract_words() with no arguments. They are not tuning knobs: changing either
// changes where words begin, which changes what every parser reads.
const (
	WordXTolerance = 3.0
	WordYTolerance = 3.0
)

// resolveOverlappingChars collapses characters stacked at the same position,
// keeping the one drawn last. This is the Go port of the oracle's
// _resolve_overlapping_chars, and it has to run on characters rather than on
// words: by the time pdf_oxide has merged a stale glyph into a word, the two
// are one token and the duplicate can no longer be told apart from real text.
func resolveOverlappingChars(chars []Char) []Char {
	type key struct{ x, top float64 }

	index := make(map[key]int, len(chars))
	out := make([]Char, 0, len(chars))
	for _, c := range chars {
		k := key{pyRoundN(c.X0, 1), pyRoundN(c.Top, 1)}
		if at, ok := index[k]; ok {
			out[at] = c
			continue
		}
		index[k] = len(out)
		out = append(out, c)
	}
	return out
}

// wordWithChars is a word, the characters it was assembled from, and any
// whitespace that preceded it. All three are carried because rows need the
// characters (see Row.Chars) and a word cannot be taken apart again afterwards.
//
// Whitespace matters as much as the glyphs: dropping it turns "Posting Date"
// into "PostingDate" once the characters are re-cut inside a cell, and a header
// keyword that no longer matches silently ends the table.
type wordWithChars struct {
	word  Word
	chars []Char
	lead  []Char
}

// assembleWords rebuilds words from characters the way pdfplumber's
// extract_words() does, which is what the oracle used.
func assembleWords(chars []Char, xTolerance, yTolerance float64) []wordWithChars {
	if len(chars) == 0 {
		return nil
	}

	var out []wordWithChars
	seq := int64(0)
	// pending holds the whitespace seen since the last word; it is handed to the
	// next word rather than kept here, because a space is not part of any word.
	var pending []Char
	emit := func(group []Char) {
		if len(group) == 0 {
			return
		}
		w := mergeChars(group)
		w.Sequence = seq
		seq++
		out = append(out, wordWithChars{
			word:  w,
			chars: append([]Char(nil), group...),
			lead:  pending,
		})
		pending = nil
	}

	for _, line := range clusterByTop(chars, yTolerance) {
		sort.SliceStable(line, func(a, b int) bool { return line[a].X0 < line[b].X0 })

		var current []Char
		for _, c := range line {
			if isSpace(c.Text) {
				// pdfplumber ends the word at whitespace and does not keep the
				// character, so a space can never appear inside a word. It is
				// still recorded, at row level, because cell extraction re-cuts
				// the row and needs to know where the word boundaries were.
				emit(current)
				current = nil
				pending = append(pending, c)
				continue
			}
			if len(current) > 0 {
				prev := current[len(current)-1]
				if beginsNewWord(prev, c, xTolerance, yTolerance) {
					emit(current)
					current = nil
				}
			}
			current = append(current, c)
		}
		emit(current)
	}

	return out
}

// beginsNewWord ports pdfplumber's char_begins_new_word for upright text.
func beginsNewWord(prev, curr Char, xTolerance, yTolerance float64) bool {
	return curr.X0 < prev.X0 ||
		curr.X0 > prev.X1+xTolerance ||
		math.Abs(curr.Top-prev.Top) > yTolerance
}

// clusterByTop ports pdfplumber's cluster_objects with a "top" key: distinct
// top values are grouped when each is within tolerance of the previous one, so
// a chain of near-equal tops lands in one line even if the ends are far apart.
func clusterByTop(chars []Char, tolerance float64) [][]Char {
	seen := make(map[float64]bool, len(chars))
	values := make([]float64, 0, len(chars))
	for _, c := range chars {
		if !seen[c.Top] {
			seen[c.Top] = true
			values = append(values, c.Top)
		}
	}
	sort.Float64s(values)

	clusterOf := make(map[float64]int, len(values))
	last := 0
	for i, v := range values {
		if i > 0 && v > values[i-1]+tolerance {
			last++
		}
		clusterOf[v] = last
	}

	lines := make([][]Char, last+1)
	for _, c := range chars {
		k := clusterOf[c.Top]
		lines[k] = append(lines[k], c)
	}
	return lines
}

// mergeChars ports pdfplumber's merge_chars: the word's box is the union of its
// characters' boxes and its text is their concatenation.
func mergeChars(group []Char) Word {
	w := Word{
		Text:     group[0].Text,
		X0:       group[0].X0,
		X1:       group[0].X1,
		Top:      group[0].Top,
		Bottom:   group[0].Bottom,
		FontName: group[0].FontName,
		FontSize: group[0].FontSize,
	}
	for _, c := range group[1:] {
		w.Text += c.Text
		if c.X0 < w.X0 {
			w.X0 = c.X0
		}
		if c.X1 > w.X1 {
			w.X1 = c.X1
		}
		if c.Top < w.Top {
			w.Top = c.Top
		}
		if c.Bottom > w.Bottom {
			w.Bottom = c.Bottom
		}
	}
	return w
}

// isSpace mirrors Python's str.isspace(), which is what pdfplumber tested.
func isSpace(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

// CellText returns the text a pdfplumber crop to the given box would yield.
//
// The oracle read corporate cells by cropping the page to the cell rectangle
// and extracting text from what remained, and pdfplumber's within_bbox keeps
// only objects lying *entirely* inside the box. The unit of filtering is
// therefore the CHARACTER, not the word: a word straddling a column rule is cut
// and its halves are re-assembled into shorter words. Filtering whole words
// instead gets it wrong either way — keeping the word invents text the oracle
// dropped, dropping it loses text the oracle kept.
//
// Measured cost of getting this wrong: one character ('Fo' vs 'Fox') on
// one BNI fixture, where 'x' runs from 493.55 to 498.55 across a rule at 496.0.
func CellText(rows []Row, x0, x1, top, bottom, lineTolerance float64) string {
	if lineTolerance <= 0 {
		lineTolerance = WordYTolerance
	}

	var chars []Char
	for _, row := range rows {
		for _, c := range row.Chars {
			cx := (c.X0 + c.X1) / 2
			cy := (c.Top + c.Bottom) / 2
			if cx >= x0 && cx <= x1 && cy >= top && cy <= bottom {
				chars = append(chars, c)
			}
		}
	}
	if len(chars) == 0 {
		return ""
	}

	sort.SliceStable(chars, func(a, b int) bool {
		if chars[a].Top != chars[b].Top {
			return chars[a].Top < chars[b].Top
		}
		return chars[a].X0 < chars[b].X0
	})

	var lines []string
	var words []string
	var current []Char
	emit := func() {
		if len(current) > 0 {
			words = append(words, mergeChars(current).Text)
			current = nil
		}
	}
	flushLine := func() {
		emit()
		if len(words) > 0 {
			lines = append(lines, strings.Join(words, " "))
			words = nil
		}
	}

	lineTop := chars[0].Top
	for _, c := range chars {
		if c.Top-lineTop > lineTolerance {
			flushLine()
			lineTop = c.Top
		}
		if isSpace(c.Text) {
			emit()
			continue
		}
		if len(current) > 0 &&
			beginsNewWord(current[len(current)-1], c, WordXTolerance, WordYTolerance) {
			emit()
		}
		current = append(current, c)
	}
	flushLine()

	return strings.Join(lines, "\n")
}

// groupRows partitions words into visual lines using the oracle's key. Each row
// also carries the characters of its words, for cell-level re-extraction.
func groupRows(words []wordWithChars, tolerance float64) []Row {
	if tolerance <= 0 {
		tolerance = 2.0
	}

	order := make([]float64, 0, len(words))
	buckets := make(map[float64][]wordWithChars, len(words))
	for _, w := range words {
		k := pyRound(w.word.Top/tolerance) * tolerance
		if _, ok := buckets[k]; !ok {
			order = append(order, k)
		}
		buckets[k] = append(buckets[k], w)
	}
	sort.Float64s(order)

	rows := make([]Row, 0, len(order))
	for _, k := range order {
		ws := buckets[k]
		sort.SliceStable(ws, func(a, b int) bool { return ws[a].word.X0 < ws[b].word.X0 })

		parts := make([]string, len(ws))
		var chars []Char
		for i := range ws {
			parts[i] = ws[i].word.Text
			chars = append(chars, ws[i].lead...)
			chars = append(chars, ws[i].chars...)
		}
		sort.SliceStable(chars, func(a, b int) bool { return chars[a].X0 < chars[b].X0 })
		rows = append(
			rows,
			Row{Content: strings.Join(parts, " "), Words: wordSlice(ws), Chars: chars},
		)
	}
	return rows
}

// wordSlice drops the character groups from a row's assembled words.
func wordSlice(ws []wordWithChars) []Word {
	out := make([]Word, len(ws))
	for i := range ws {
		out[i] = ws[i].word
	}
	return out
}

// testWordGroups wraps bare words so tests can drive groupRows, whose real
// input carries the characters each word was built from.
func testWordGroups(ws []Word) []wordWithChars {
	out := make([]wordWithChars, len(ws))
	for i, w := range ws {
		out[i] = wordWithChars{word: w}
	}
	return out
}

// pyRound reproduces Python's round() for a float with no ndigits: round half
// to even. Go's math.Round rounds half away from zero, which would silently
// shift row boundaries whenever top/tolerance lands exactly on .5.
func pyRound(x float64) float64 {
	floor := math.Floor(x)
	frac := x - floor
	switch {
	case frac > 0.5:
		return floor + 1
	case frac < 0.5:
		return floor
	default:
		if math.Mod(floor, 2) == 0 {
			return floor
		}
		return floor + 1
	}
}

// pyRoundN reproduces Python's round(x, n). It is applied to a dedupe key only,
// so the rare disagreement with Python's correctly-rounded decimal path is
// inconsequential.
func pyRoundN(x float64, n int) float64 {
	p := math.Pow(10, float64(n))
	return pyRound(x*p) / p
}
