//go:build !pdf_oxide_stub

package pdfx

import (
	"sort"
	"strings"

	"bajet/internal/platform/pdfdoc"
)

// Table geometry constants mirror pdfplumber's defaults, because the expected
// parses in testdata/corpus were produced by pdfplumber's table finder. They are
// not tuning knobs: changing one changes which rules form a cell.
const (
	// ruleThickness is how thin a drawn path must be to count as a rule. A
	// stroked line is a few tenths of a point wide; a filled block is not.
	ruleThickness = 2.0
	// ruleMinLength is pdfplumber's edge_min_length: shorter marks are
	// decoration (dashes, bullet squares), not table borders.
	ruleMinLength = 3.0
	// snapTolerance merges coordinates that belong to the same rule. Two
	// segments drawn at 120.0 and 120.4 are one column, not two.
	snapTolerance = 3.0
	// joinSlack lets a horizontal rule that ends a hair short still close the
	// cell, the same way pdfplumber's join/intersection tolerances do.
	joinSlack = 3.0
)

// BuildTables reconstructs the bordered-table grid from the drawn rules and the
// characters inside each cell.
//
// The sidecar used pdfplumber's default line strategy for this, and the bank
// parsers were tuned against its output: cells that a spanning row covers are
// nil, and a cell's text is what a crop to that rectangle would extract. The
// reconstruction keeps both properties.
func BuildTables(result *Result) *pdfdoc.Tables {
	if result == nil {
		return nil
	}
	tables := &pdfdoc.Tables{PageCount: result.TotalPages}
	for _, page := range result.Pages {
		rows := buildPageTable(page)
		if len(rows) == 0 {
			continue
		}
		tables.Pages = append(tables.Pages, pdfdoc.TablePage{Page: page.PageNumber, Rows: rows})
	}
	return tables
}

type rule struct {
	pos   float64
	start float64
	end   float64
}

func buildPageTable(page Page) []pdfdoc.TableRow {
	horizontals, verticals := pageRules(page.Paths)
	if len(horizontals) < 2 || len(verticals) < 2 {
		return nil
	}

	bands := snapPositions(horizontals)
	if len(bands) < 2 {
		return nil
	}

	type cell struct {
		band int
		left float64
		text string
	}
	cells := make([]cell, 0, 64)
	frequency := map[float64]int{}
	bandsWithCells := 0
	columns := make([]float64, 0, 8)

	for band := 0; band+1 < len(bands); band++ {
		top, bottom := bands[band], bands[band+1]
		if bottom-top < 1 {
			continue
		}
		connected := connectedRules(verticals, top, bottom)
		if len(connected) < 2 {
			continue
		}
		seen := map[float64]bool{}
		for index := 0; index+1 < len(connected); index++ {
			left, right := connected[index], connected[index+1]
			if right-left < 1 {
				continue
			}
			if !covered(horizontals, top, left, right) ||
				!covered(horizontals, bottom, left, right) {
				continue
			}
			text := CellText(page.Rows, left, right, top, bottom, WordYTolerance)
			if text == "" {
				continue
			}
			cells = append(cells, cell{band: band, left: left, text: text})
			if !seen[left] {
				seen[left] = true
				frequency[roundKey(left)]++
			}
		}
		if len(seen) > 0 {
			bandsWithCells++
		}
	}
	if len(cells) == 0 {
		return nil
	}

	// A column is a boundary that most bands share. A rule that exists only in
	// a header box (a merged title, a signature block) is not a data column and
	// keeping it would shift every positional read.
	minimum := bandsWithCells / 3
	if minimum < 2 {
		minimum = 2
	}
	for position, count := range frequency {
		if count >= minimum {
			columns = append(columns, position)
		}
	}
	// The table's outer edges are drawn as horizontal rules, not as columns:
	// the last data column has no rule on its right side to start it.
	left, right := ruleExtent(horizontals)
	if len(columns) > 0 {
		if left < minFloat(columns)-2*snapTolerance {
			columns = append(columns, left)
		}
		if right > maxFloat(columns)+2*snapTolerance {
			columns = append(columns, right)
		}
	}
	sort.Float64s(columns)
	if len(columns) < 2 {
		return nil
	}
	pruned := make([]float64, 0, len(columns))
	for _, position := range columns {
		if len(pruned) > 0 && position-pruned[len(pruned)-1] <= snapTolerance {
			continue
		}
		pruned = append(pruned, position)
	}
	columns = pruned

	rows := make([]pdfdoc.TableRow, 0, bandsWithCells)
	for band := 0; band+1 < len(bands); band++ {
		row := make(pdfdoc.TableRow, len(columns)-1)
		filled := false
		for _, c := range cells {
			if c.band != band {
				continue
			}
			column := columnIndex(columns, c.left)
			if column < 0 || column >= len(row) {
				continue
			}
			value := c.text
			row[column] = &value
			filled = true
		}
		if filled {
			rows = append(rows, row)
		}
	}
	return rows
}

func ruleExtent(rules []rule) (float64, float64) {
	if len(rules) == 0 {
		return 0, 0
	}
	left, right := rules[0].start, rules[0].end
	for _, r := range rules[1:] {
		if r.start < left {
			left = r.start
		}
		if r.end > right {
			right = r.end
		}
	}
	return left, right
}

func minFloat(values []float64) float64 {
	out := values[0]
	for _, value := range values[1:] {
		if value < out {
			out = value
		}
	}
	return out
}

func maxFloat(values []float64) float64 {
	out := values[0]
	for _, value := range values[1:] {
		if value > out {
			out = value
		}
	}
	return out
}

// roundKey normalises a coordinate for frequency counting.
func roundKey(value float64) float64 {
	return float64(int(value/snapTolerance+0.5)) * snapTolerance
}

// connectedRules returns the x positions whose vertical rule spans the band,
// sorted left to right.
func connectedRules(verticals []rule, top, bottom float64) []float64 {
	positions := make([]float64, 0, len(verticals))
	for _, vertical := range verticals {
		if vertical.start <= top+joinSlack && vertical.end >= bottom-joinSlack {
			positions = append(positions, vertical.pos)
		}
	}
	sort.Float64s(positions)
	out := make([]float64, 0, len(positions))
	for _, position := range positions {
		if len(out) > 0 && position-out[len(out)-1] <= snapTolerance {
			continue
		}
		out = append(out, position)
	}
	return out
}

// columnIndex maps an x position to the band it starts.
func columnIndex(columns []float64, x float64) int {
	for index := 0; index+1 < len(columns); index++ {
		if x >= columns[index]-snapTolerance && x < columns[index+1]-snapTolerance {
			return index
		}
	}
	for index := 0; index+1 < len(columns); index++ {
		if x >= columns[index]-snapTolerance && x <= columns[index+1]+snapTolerance {
			return index
		}
	}
	return -1
}

// pruneEmptyColumns drops grid columns that carry no text anywhere on the page.
// Decorative rectangles (shaded headers, page frames) contribute edges that
// pdfplumber did not turn into columns; keeping them would shift every
// positional read by one.
func pruneEmptyColumns(rows []pdfdoc.TableRow) []pdfdoc.TableRow {
	if len(rows) == 0 {
		return rows
	}
	keep := make([]bool, len(rows[0]))
	for _, row := range rows {
		for index, cell := range row {
			if cell != nil && strings.TrimSpace(*cell) != "" {
				keep[index] = true
			}
		}
	}
	out := make([]pdfdoc.TableRow, 0, len(rows))
	for _, row := range rows {
		pruned := make(pdfdoc.TableRow, 0, len(row))
		for index, cell := range row {
			if keep[index] {
				pruned = append(pruned, cell)
			}
		}
		out = append(out, pruned)
	}
	return out
}

// pageRules reduces drawn paths to horizontal and vertical rules. pdfplumber
// reads lines and the four edges of rectangles; pdf_oxide hands back bounding
// boxes, so a thin wide box is a horizontal rule and a thin tall box is a
// vertical one.
func pageRules(paths []Path) ([]rule, []rule) {
	horizontals := make([]rule, 0, len(paths))
	verticals := make([]rule, 0, len(paths))
	for _, path := range paths {
		width := path.X1 - path.X0
		height := path.Bottom - path.Top
		switch {
		case height <= ruleThickness && width >= ruleMinLength:
			horizontals = append(
				horizontals,
				rule{pos: (path.Top + path.Bottom) / 2, start: path.X0, end: path.X1},
			)
		case width <= ruleThickness && height >= ruleMinLength:
			verticals = append(
				verticals,
				rule{pos: (path.X0 + path.X1) / 2, start: path.Top, end: path.Bottom},
			)
		case width >= ruleMinLength && height >= ruleMinLength:
			// A closed rectangle is four edges, not one box: the OJK reports
			// shade one column with a filled rectangle per row, and those fills
			// are the only borders the middle column has. pdfplumber counts
			// every rect's four sides, which is why the column exists at all.
			horizontals = append(horizontals,
				rule{pos: path.Top, start: path.X0, end: path.X1},
				rule{pos: path.Bottom, start: path.X0, end: path.X1})
			verticals = append(verticals,
				rule{pos: path.X0, start: path.Top, end: path.Bottom},
				rule{pos: path.X1, start: path.Top, end: path.Bottom})
		}
	}
	return horizontals, verticals
}

// snapPositions returns the sorted, de-duplicated rule coordinates, merging
// anything inside snapTolerance into one line.
func snapPositions(rules []rule) []float64 {
	positions := make([]float64, 0, len(rules))
	for _, r := range rules {
		positions = append(positions, r.pos)
	}
	sort.Float64s(positions)
	out := make([]float64, 0, len(positions))
	for _, position := range positions {
		if len(out) > 0 && position-out[len(out)-1] <= snapTolerance {
			continue
		}
		out = append(out, position)
	}
	return out
}

// covered reports whether some rule at pos spans [start, end].
func covered(rules []rule, pos, start, end float64) bool {
	for _, r := range rules {
		if abs(r.pos-pos) > snapTolerance {
			continue
		}
		if r.start <= start+joinSlack && r.end >= end-joinSlack {
			return true
		}
	}
	return false
}

func abs(value float64) float64 {
	if value < 0 {
		return -value
	}
	return value
}

// BuildRowTables reconstructs a report as one row per printed line.
//
// It is the right shape for the OJK and APOLO forms: those grids shade a column
// with per-row rectangles instead of ruling every line, so a cell-based grid
// loses the values. Columns still come from the drawn vertical rules; rows come
// from the words themselves, which is what the readers actually index.
func BuildRowTables(result *Result) *pdfdoc.Tables {
	if result == nil {
		return nil
	}
	tables := &pdfdoc.Tables{PageCount: result.TotalPages}
	for _, page := range result.Pages {
		rows := buildRowTable(page)
		if len(rows) == 0 {
			continue
		}
		tables.Pages = append(tables.Pages, pdfdoc.TablePage{Page: page.PageNumber, Rows: rows})
	}
	return tables
}

func buildRowTable(page Page) []pdfdoc.TableRow {
	horizontals, verticals := pageRules(page.Paths)
	xs := snapPositions(verticals)
	if len(xs) < 2 {
		return nil
	}
	// Keep only the rules that enclose text: a page frame or a logo box outside
	// the report must not widen the grid.
	top, bottom := pageBounds(page.Rows, horizontals)
	if bottom <= top {
		return nil
	}

	rows := make([]pdfdoc.TableRow, 0, len(page.Rows))
	for _, row := range page.Rows {
		if len(row.Words) == 0 {
			continue
		}
		middle := (row.Words[0].Top + row.Words[len(row.Words)-1].Bottom) / 2
		if middle < top || middle > bottom {
			continue
		}
		cells := make(pdfdoc.TableRow, len(xs)-1)
		for _, word := range row.Words {
			center := (word.X0 + word.X1) / 2
			column := columnAt(xs, center)
			if column < 0 {
				continue
			}
			if cells[column] == nil {
				text := word.Text
				cells[column] = &text
				continue
			}
			joined := *cells[column] + " " + word.Text
			cells[column] = &joined
		}
		rows = append(rows, cells)
	}
	return pruneEmptyColumns(rows)
}

// pageBounds returns the vertical extent of the drawn report, using the outer
// horizontal rules. When there are none, every line is kept.
func pageBounds(rows []Row, horizontals []rule) (float64, float64) {
	if len(horizontals) == 0 || len(rows) == 0 {
		top, bottom := 0.0, 0.0
		for index, row := range rows {
			for _, word := range row.Words {
				if index == 0 || word.Top < top {
					top = word.Top
				}
				if word.Bottom > bottom {
					bottom = word.Bottom
				}
			}
		}
		return top, bottom
	}
	top, bottom := horizontals[0].pos, horizontals[0].pos
	for _, h := range horizontals[1:] {
		if h.pos < top {
			top = h.pos
		}
		if h.pos > bottom {
			bottom = h.pos
		}
	}
	return top, bottom
}

// columnAt returns the band a coordinate falls in, or -1 outside the grid.
func columnAt(xs []float64, x float64) int {
	for index := 0; index+1 < len(xs); index++ {
		if x >= xs[index] && x < xs[index+1] {
			return index
		}
	}
	return -1
}
