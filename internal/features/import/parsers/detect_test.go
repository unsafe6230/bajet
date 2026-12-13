package parsers_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"bajet/internal/features/import/parsers"
	"bajet/internal/platform/pdfx"
)

func TestDetectKnownPage(t *testing.T) {
	page := "REKENING TAHAPAN\nNO. REKENING : 0401596428\nMATA UANG : IDR\nCATATAN :"
	bank, confidence, err := parsers.Detect(page)
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if bank != "bca" {
		t.Errorf("bank = %s, want bca", bank)
	}
	if confidence <= 0 || confidence > 1 {
		t.Errorf("confidence = %v, want (0,1]", confidence)
	}
}

func TestDetectUnknownPage(t *testing.T) {
	page := "LAPORAN KEUANGAN TAHUNAN\nPendapatan usaha 1.000.000"
	_, _, err := parsers.Detect(page)
	if !errors.Is(err, parsers.ErrUnknownBank) {
		t.Fatalf("Detect error = %v, want ErrUnknownBank", err)
	}
	if _, _, err := parsers.Detect("   "); !errors.Is(err, parsers.ErrUnknownBank) {
		t.Fatalf("empty page error = %v, want ErrUnknownBank", err)
	}
}

func TestDetectAmbiguousPage(t *testing.T) {
	page := "MAYBANK\nOCBC\nsaldo"
	_, _, err := parsers.Detect(page)
	if !errors.Is(err, parsers.ErrAmbiguousBank) {
		t.Fatalf("Detect error = %v, want ErrAmbiguousBank", err)
	}
}

// A PDF that is not a bank statement must reach ErrUnknownBank through the real
// reader, not only through a string fixture.
func TestDetectRejectsNonStatementPDF(t *testing.T) {
	data := textPDF("FAKTUR PENJUALAN\nNomor: 12\nTotal: Rp 1.000.000")
	extraction, err := pdfx.ExtractBytes(data, "", 2.0)
	if err != nil {
		t.Fatalf("extract synthetic PDF: %v", err)
	}
	page := pdfx.FirstPageText(extraction.Result)
	if !strings.Contains(page, "FAKTUR") {
		t.Fatalf("extracted text = %q", page)
	}
	if _, _, err := parsers.Detect(page); !errors.Is(err, parsers.ErrUnknownBank) {
		t.Fatalf("Detect error = %v, want ErrUnknownBank", err)
	}
}

func textPDF(text string) []byte {
	var out strings.Builder
	out.WriteString("%PDF-1.4\n")
	var offsets []int
	add := func(body string) {
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", len(offsets), body)
	}
	add("<< /Type /Catalog /Pages 2 0 R >>")
	add("<< /Type /Pages /Kids [3 0 R] /Count 1 >>")
	add("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] " +
		"/Resources << /Font << /F1 5 0 R >> >> /Contents 4 0 R >>")
	stream := "BT /F1 12 Tf 72 720 Td (" + escapePDF(text) + ") Tj ET"
	add(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream))
	add("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")

	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, offset := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(
		&out,
		"trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n",
		len(offsets)+1,
		xref,
	)
	return []byte(out.String())
}

func escapePDF(text string) string {
	replacer := strings.NewReplacer(`\`, `\\`, "(", `\(`, ")", `\)`)
	return replacer.Replace(text)
}
