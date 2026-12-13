package parsers

import (
	"bajet/internal/platform/pdfdoc"
	"bajet/internal/platform/pdfx"
	"bajet/internal/platform/scanpipe"
)

// Text turns a native extraction into the shape the bank parsers read. Tables
// are always built: BNI's corporate template refuses to parse without them, and
// the reconstruction is cheap next to reading the pages.
func Text(extraction *pdfx.Extraction, in scanpipe.Input) scanpipe.Text {
	result := extraction.Result
	return scanpipe.Text{
		Body:      pdfx.DocumentText(result),
		Pages:     result.TotalPages,
		Layout:    layout(result),
		Tables:    pdfx.BuildTables(result),
		ElapsedMS: 0,
	}
}

func layout(result *pdfx.Result) *pdfdoc.Layout {
	meta := &pdfdoc.Meta{
		PDFVersion:   result.Version,
		PageCount:    result.TotalPages,
		Encrypted:    result.Encrypted,
		Title:        optional(result.Info.Title),
		Author:       optional(result.Info.Author),
		Producer:     optional(result.Info.Producer),
		CreationDate: optional(result.Info.CreationDate),
	}
	for _, font := range result.Fonts {
		meta.Fonts = append(meta.Fonts, pdfdoc.Font{
			Name:       font.Name,
			Type:       optional(font.Type),
			Encoding:   optional(font.Encoding),
			IsEmbedded: font.IsEmbedded,
		})
	}
	pages := make([]pdfdoc.Page, 0, len(result.Pages))
	for _, page := range result.Pages {
		rows := make([]pdfdoc.Row, 0, len(page.Rows))
		for _, row := range page.Rows {
			words := make([]pdfdoc.Word, 0, len(row.Words))
			for _, word := range row.Words {
				words = append(words, pdfdoc.Word{
					Text:   word.Text,
					X0:     word.X0,
					X1:     word.X1,
					Top:    word.Top,
					Bottom: word.Bottom,
				})
			}
			rows = append(rows, pdfdoc.Row{Content: row.Content, Words: words})
		}
		pages = append(pages, pdfdoc.Page{Page: page.PageNumber, Rows: rows})
	}
	return &pdfdoc.Layout{Pages: pages, PageCount: result.TotalPages, Meta: meta}
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
