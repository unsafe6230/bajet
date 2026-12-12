package money

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Pembacaan teks menjadi Amount adalah titik paling rawan di seluruh sistem
// keuangan. "1.043.912,5" berarti satu juta empat puluh tiga ribu sembilan
// ratus dua belas koma lima, sedangkan pembaca yang salah dapat membacanya
// sebagai 1,0439125. Perbedaan itu seribu kali lipat.
//
// Karena itu tersedia tiga fungsi dengan niat berbeda:
//
//	ParsePlain  untuk format mesin: "1043912.50"
//	ParseID     untuk format Indonesia: "1.043.912,50"
//	Parse       untuk masukan tak dikenal; menolak bila ambigu, tidak menebak
//
// Ketiganya menolak lebih dari dua angka desimal alih-alih membulatkan diam
// diam. Pembulatan saat membaca masukan pengguna harus keputusan sadar
// pemanggil, bukan efek samping.

// ParsePlain membaca teks dengan titik sebagai desimal dan tanpa pemisah
// ribuan. Tanda minus di depan dan tanda dalam kurung diterima.
func ParsePlain(s string) (Amount, error) {
	neg, body, err := stripDecorations(s)
	if err != nil {
		return 0, err
	}
	return assemble(body, '.', neg, "ParsePlain")
}

// ParseID membaca teks berformat Indonesia: titik sebagai pemisah ribuan,
// koma sebagai desimal. Contoh: "Rp 1.043.912,50", "-12.000", "500".
func ParseID(s string) (Amount, error) {
	neg, body, err := stripDecorations(s)
	if err != nil {
		return 0, err
	}

	// Pisahkan bagian desimal lebih dulu: titik hanya boleh menjadi pemisah
	// ribuan pada bagian bulat. Tanpa langkah ini "1.043.912,50" akan dibaca
	// sebagai kelompok ribuan yang salah.
	if strings.Count(body, ",") > 1 {
		return 0, fmt.Errorf("%w: %q (lebih dari satu koma)", ErrMalformed, s)
	}
	integerPart, fractionPart, hasFraction := strings.Cut(body, ",")
	if strings.Contains(fractionPart, ".") {
		return 0, fmt.Errorf("%w: %q (titik pada bagian desimal)", ErrMalformed, s)
	}

	// Titik harus benar benar pemisah ribuan: setiap kelompok setelah titik
	// pertama terdiri atas tepat tiga digit.
	if strings.Contains(integerPart, ".") {
		parts := strings.Split(integerPart, ".")
		if parts[0] == "" || len(parts[0]) > 3 {
			return 0, fmt.Errorf(
				"%w: %q (kelompok ribuan pertama tidak wajar)",
				ErrMalformed,
				s,
			)
		}
		for _, p := range parts[1:] {
			if len(p) != 3 {
				return 0, fmt.Errorf(
					"%w: %q (kelompok ribuan harus tiga digit)",
					ErrMalformed,
					s,
				)
			}
		}
	}
	body = strings.ReplaceAll(integerPart, ".", "")
	if hasFraction {
		body += "," + fractionPart
	}

	return assemble(body, ',', neg, "ParseID")
}

// Parse membaca teks tanpa mengetahui asalnya. Aturannya sengaja konservatif:
//
//   - ada koma            → diperlakukan sebagai format Indonesia (koma = desimal)
//   - hanya titik, 1–2 digit di belakangnya → titik = desimal
//   - hanya titik, 3 digit di belakang, tanpa titik lain → AMBIGU, ditolak
//   - hanya titik, beberapa titik dengan kelompok 3 digit → format ribuan
//   - hanya digit          → bilangan bulat
//
// "1.043" ditolak karena bisa berarti 1043 atau 1,043; pemanggil wajib memilih
// ParsePlain atau ParseID.
func Parse(s string) (Amount, error) {
	neg, body, err := stripDecorations(s)
	if err != nil {
		return 0, err
	}
	if body == "" {
		return 0, fmt.Errorf("%w: %q (kosong)", ErrMalformed, s)
	}

	hasComma := strings.Contains(body, ",")
	hasDot := strings.Contains(body, ".")

	switch {
	case hasComma && hasDot:
		return ParseID(s)
	case hasComma:
		return assemble(body, ',', neg, "Parse")
	case !hasDot:
		return assemble(body, 0, neg, "Parse")
	}

	// Hanya titik.
	parts := strings.Split(body, ".")
	last := parts[len(parts)-1]
	switch {
	case len(parts) == 2 && len(last) <= 2:
		return assemble(body, '.', neg, "Parse")
	case len(parts) == 2 && len(last) == 3:
		return 0, fmt.Errorf("%w: %q", ErrAmbiguous, s)
	case len(parts) > 2:
		// Beberapa titik: seluruh kelompok setelah titik pertama harus tiga digit.
		if len(parts[0]) == 0 || len(parts[0]) > 3 {
			return 0, fmt.Errorf("%w: %q", ErrMalformed, s)
		}
		for _, p := range parts[1:] {
			if len(p) != 3 {
				return 0, fmt.Errorf("%w: %q", ErrMalformed, s)
			}
		}
		return ParseID(s)
	}
	return 0, fmt.Errorf("%w: %q", ErrAmbiguous, s)
}

// stripDecorations membuang awalan mata uang, spasi, dan pemisah tak terlihat,
// lalu mendeteksi tanda negatif.
func stripDecorations(s string) (negatif bool, body string, err error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return false, "", fmt.Errorf("%w: kosong", ErrMalformed)
	}

	// Tanda negatif dalam kurung, gaya laporan akuntansi: (1.000,00)
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		negatif = true
		s = s[1 : len(s)-1]
	}

	// Buang awalan mata uang dan spasi, termasuk non-breaking space.
	s = strings.TrimSpace(s)
	for _, prefix := range []string{"Rp.", "Rp", "IDR", "rp.", "rp", "idr"} {
		if strings.HasPrefix(s, prefix) {
			s = strings.TrimSpace(s[len(prefix):])
			break
		}
	}

	// Buang semua spasi (termasuk U+00A0 dan U+2009 yang sering terbawa Excel).
	s = strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\t', '\u00a0', '\u2009', '\u202f':
			return -1
		}
		return r
	}, s)

	if strings.HasPrefix(s, "-") {
		negatif = !negatif
		s = s[1:]
	} else if strings.HasPrefix(s, "+") {
		s = s[1:]
	}

	if s == "" {
		return false, "", fmt.Errorf("%w: hanya tanda", ErrMalformed)
	}
	return negatif, s, nil
}

// assemble menyusun minor unit dari badan angka yang sudah bersih.
// desimal = 0 berarti tidak ada pemisah desimal; selain itu karakter tersebut
// adalah pemisah desimal.
func assemble(body string, desimal byte, negatif bool, sumber string) (Amount, error) {
	if body == "" {
		return 0, fmt.Errorf("%w: kosong", ErrMalformed)
	}

	unitPart, fracPart, err := splitDecimal(body, desimal)
	if err != nil {
		return 0, err
	}
	if unitPart == "" {
		unitPart = "0"
	}
	if !isAllDigits(unitPart) || !isAllDigits(fracPart) {
		return 0, fmt.Errorf("%w: %q (mengandung karakter bukan angka)", ErrMalformed, body)
	}

	fracPart, err = normalizeFraction(fracPart, body)
	if err != nil {
		return 0, err
	}

	units, err := strconv.ParseInt(unitPart, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %q (%s)", ErrOverflow, unitPart, sumber)
	}
	if units > math.MaxInt64/MinorPerUnit {
		return 0, fmt.Errorf("%w: %q", ErrOverflow, body)
	}

	frac, err := parseFraction(fracPart)
	if err != nil {
		return 0, err
	}
	total := units*MinorPerUnit + frac
	if total < 0 && frac > 0 {
		return 0, fmt.Errorf("%w: %q", ErrOverflow, body)
	}
	if negatif {
		total = -total
	}
	return Amount(total), nil
}

// splitDecimal separates the integer and fraction text without deciding whether
// the separator is a decimal point or a thousands marker.
func splitDecimal(body string, desimal byte) (string, string, error) {
	if desimal == 0 {
		return body, "", nil
	}
	if strings.Count(body, string(desimal)) > 1 {
		return "", "", fmt.Errorf("%w: %q (pemisah desimal lebih dari satu)", ErrMalformed, body)
	}
	idx := strings.IndexByte(body, desimal)
	if idx < 0 {
		return body, "", nil
	}
	return body[:idx], body[idx+1:], nil
}

// normalizeFraction rejects more than two decimals instead of silently
// rounding, then pads to the stored scale.
func normalizeFraction(fracPart, body string) (string, error) {
	fracPart = strings.TrimRight(fracPart, "0")
	if len(fracPart) > Scale {
		return "", fmt.Errorf(
			"%w: %q (lebih dari %d angka desimal; bulatkan secara eksplisit sebelum menyimpan)",
			ErrMalformed,
			body,
			Scale,
		)
	}
	for len(fracPart) < Scale {
		fracPart += "0"
	}
	return fracPart, nil
}

func parseFraction(fracPart string) (int64, error) {
	if fracPart == "" {
		return 0, nil
	}
	frac, err := strconv.ParseInt(fracPart, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %q", ErrMalformed, fracPart)
	}
	return frac, nil
}

func isAllDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
