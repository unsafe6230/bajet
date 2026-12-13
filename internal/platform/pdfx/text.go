//go:build !pdf_oxide_stub

package pdfx

import (
	"sort"
	"strings"
)

// textRowTolerance matches pdfplumber's default text y-tolerance (3), which is
// looser than the 2pt the row partition uses for statement columns. Label and
// value cells of a header often sit 2-3pt apart and belong on one printed line.
const textRowTolerance = 3.0

// PageText returns one page's lines joined by newlines, which is the form the
// rule packs' detection rules are written against.
//
// index is zero-based and out of range yields the empty string rather than an
// error: detection asks "what does this page say", and a document with fewer
// pages than expected is a fact about the document, not a failure of the caller.
func PageText(doc *Result, index int) string {
	if doc == nil || index < 0 || index >= len(doc.Pages) {
		return ""
	}
	return pageLines(doc.Pages[index])
}

// FirstPageText returns the first page's text.
//
// It exists because that is where the detect rules look: a bank statement names
// its bank and product on page 1, so a rule that had to search later pages would
// be relying on incidental text - a transaction description that happens to
// contain a bank's name.
func FirstPageText(doc *Result) string {
	return PageText(doc, 0)
}

// DocumentText returns every page's lines joined by newlines.
func DocumentText(doc *Result) string {
	if doc == nil {
		return ""
	}
	var b strings.Builder
	for _, p := range doc.Pages {
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(pageLines(p))
	}
	return b.String()
}

// pageLines joins the rows that belong to one printed line. The row partition
// groups by a rounded top so a parser can compare columns; that rounding can
// put two cells of the same visual line in different buckets. For text output
// the rows are chained instead, the way pdfplumber chains characters: a row
// joins the current line while its top is within textRowTolerance of the line's
// first row.
func pageLines(page Page) string {
	if len(page.Rows) == 0 {
		return ""
	}
	rows := append([]Row(nil), page.Rows...)
	sort.SliceStable(rows, func(i, j int) bool { return rowTop(rows[i]) < rowTop(rows[j]) })

	lines := [][]Row{{}}
	lineTop := rowTop(rows[0])
	for i, row := range rows {
		if i > 0 && rowTop(row)-lineTop > textRowTolerance {
			lines = append(lines, nil)
			lineTop = rowTop(row)
		}
		lines[len(lines)-1] = append(lines[len(lines)-1], row)
	}

	var b strings.Builder
	for i, line := range lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		// pdfplumber orders the whole line by x, so a cell that sits a point
		// lower still reads in its printed position rather than last.
		words := make([]Word, 0, 8*len(line))
		for _, row := range line {
			words = append(words, row.OracleWords()...)
		}
		sort.SliceStable(words, func(a, b int) bool { return words[a].X0 < words[b].X0 })
		for j, w := range words {
			if j > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(w.Text)
		}
	}
	return b.String()
}

func rowTop(r Row) float64 {
	if len(r.Words) == 0 {
		return 0
	}
	return r.Words[0].Top
}
