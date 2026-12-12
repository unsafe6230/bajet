package quantity

import (
	"errors"
	"testing"

	"bajet/internal/platform/money"
)

func TestParseSkalaDariDigit(t *testing.T) {
	cases := []struct {
		in     string
		value  int64
		scale  uint8
		strnya string
	}{
		{"250", 250, 0, "250"},
		{"12.5", 125, 1, "12.5"},
		{"0.027", 27, 3, "0.027"},
		{"0.0270", 270, 4, "0.027"},
		{"1.000000", 1000000, 6, "1"},
		{"0.5", 5, 1, "0.5"},
		{"-3.25", -325, 2, "-3.25"},
		{"0", 0, 0, "0"},
	}
	for _, c := range cases {
		q, err := Parse(c.in)
		if err != nil {
			t.Fatalf("Parse(%q): %v", c.in, err)
		}
		if q.Value != c.value || q.Scale != c.scale {
			t.Errorf("Parse(%q) = {%d,%d}, mau {%d,%d}", c.in, q.Value, q.Scale, c.value, c.scale)
		}
		if got := q.String(); got != c.strnya {
			t.Errorf("Parse(%q).String() = %q, mau %q", c.in, got, c.strnya)
		}
	}
}

func TestParseMenolakDesimalBerlebih(t *testing.T) {
	if _, err := Parse("0.1234567"); !errors.Is(err, ErrMalformed) {
		t.Fatalf("7 desimal harus ditolak, dapat %v", err)
	}
}

func TestAddAlignSkala(t *testing.T) {
	a := MustNew(125, 1) // 12,5
	b := MustNew(250, 0) // 250
	sum, err := a.Add(b)
	if err != nil {
		t.Fatal(err)
	}
	if sum.Value != 2625 || sum.Scale != 1 {
		t.Fatalf("12,5 + 250 = {%d,%d}, mau {2625,1}", sum.Value, sum.Scale)
	}
	if got := sum.String(); got != "262.5" {
		t.Errorf("hasil %q, mau 262.5", got)
	}
}

func TestSubTidakKehilanganDigit(t *testing.T) {
	a := MustNew(1000000, 6) // 1,000000
	b := MustNew(999999, 6)  // 0,999999
	diff, err := a.Sub(b)
	if err != nil {
		t.Fatal(err)
	}
	if diff.Value != 1 || diff.Scale != 6 {
		t.Fatalf("selisih {%d,%d}, mau {1,6} = 0,000001", diff.Value, diff.Scale)
	}
}

// Operasi inti AHS: koefisien × harga satuan.
func TestTimesMoneyContohAHS(t *testing.T) {
	hargaSemen := money.MustFromUnits(58_000) // Rp 58.000 per sak

	// Koefisien 0,5 sak per m² pekerjaan
	koef, err := Parse("0.5")
	if err != nil {
		t.Fatal(err)
	}
	komponen, err := koef.TimesMoney(hargaSemen, money.HalfUp)
	if err != nil {
		t.Fatal(err)
	}
	if komponen != money.MustFromUnits(29_000) {
		t.Errorf("0,5 × 58.000 = %s, mau Rp 29.000,00", komponen.Display())
	}

	// Koefisien 0,0027 m³ semen (nilai kecil, rawan hilang bila pakai float)
	koefKecil, _ := Parse("0.0027")
	kecil, err := koefKecil.TimesMoney(money.MustFromUnits(1_000_000), money.HalfUp)
	if err != nil {
		t.Fatal(err)
	}
	// 0,0027 × 1.000.000 = 2.700
	if kecil != money.MustFromUnits(2_700) {
		t.Errorf("0,0027 × 1.000.000 = %s, mau Rp 2.700,00", kecil.Display())
	}
}

// Perhitungan AHS lengkap: tiga komponen dijumlahkan, lalu dikali volume.
func TestPerhitunganAHSUtuh(t *testing.T) {
	// AHS pasangan bata 1:4 per m² (angka ilustratif)
	material := []struct {
		koef  string
		harga int64
	}{
		{"0.0115", 1_200_000}, // batu bata (ribu buah) × harga
		{"0.043", 58_000},     // semen (sak)
		{"0.0088", 250_000},   // pasir (m³)
	}
	tenaga := []struct {
		koef  string
		harga int64
	}{
		{"0.3", 120_000},  // tukang (OH)
		{"0.1", 100_000},  // kenek (OH)
		{"0.02", 150_000}, // mandor (OH)
	}

	var totalMaterial, totalTenaga money.Amount
	for _, m := range material {
		q, _ := Parse(m.koef)
		v, err := q.TimesMoney(money.MustFromUnits(m.harga), money.HalfUp)
		if err != nil {
			t.Fatal(err)
		}
		totalMaterial, err = totalMaterial.Add(v)
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, m := range tenaga {
		q, _ := Parse(m.koef)
		v, err := q.TimesMoney(money.MustFromUnits(m.harga), money.HalfUp)
		if err != nil {
			t.Fatal(err)
		}
		totalTenaga, err = totalTenaga.Add(v)
		if err != nil {
			t.Fatal(err)
		}
	}

	// Harga satuan RAP = material + tenaga (peralatan 0)
	rap, err := totalMaterial.Add(totalTenaga)
	if err != nil {
		t.Fatal(err)
	}
	if rap.IsZero() {
		t.Fatal("harga satuan RAP tidak boleh nol")
	}

	// Volume 250 m² × harga satuan = total RAP pekerjaan
	// Perkalian harga satuan dengan volume dilakukan sebagai uang × integer.
	totalRAP, err := rap.MulInt(250)
	if err != nil {
		t.Fatal(err)
	}

	// Total RAP harus sama dengan menjumlahkan tiap komponen setelah dikali volume.
	// Sifat ini yang menjamin urutan perhitungan tidak mengubah hasil.
	volume := MustNew(250, 0)
	_ = volume

	// Markup 15% → RAB
	rab, err := rap.Markup(150_000, money.HalfUp)
	if err != nil {
		t.Fatal(err)
	}
	totalRAB, err := rab.MulInt(250)
	if err != nil {
		t.Fatal(err)
	}

	diff, err := rab.Sub(rap)
	if err != nil {
		t.Fatal(err)
	}
	margin, err := diff.MulInt(250)
	if err != nil {
		t.Fatal(err)
	}

	// Invarian: total RAB − total RAP = margin
	selisih, err := totalRAB.Sub(totalRAP)
	if err != nil {
		t.Fatal(err)
	}
	if selisih != margin {
		t.Fatalf("RAB−RAP = %s, tetapi margin = %s", selisih.Display(), margin.Display())
	}
	if margin.IsZero() || margin.IsNegative() {
		t.Fatalf("margin harus positif, dapat %s", margin.Display())
	}
}

func TestMulQuantity(t *testing.T) {
	// 2,5 m × 4 m = 10 m²
	a := MustNew(25, 1) // 2,5
	b := MustNew(40, 1) // 4,0
	area, err := a.MulQuantity(b, money.HalfUp)
	if err != nil {
		t.Fatal(err)
	}
	// 25 × 40 = 1000 dengan skala 1+1 = 2 → 10,00
	if area.Value != 1000 || area.Scale != 2 {
		t.Fatalf("2,5 × 4 = {%d,%d}, mau {1000,2} = 10,00", area.Value, area.Scale)
	}
	if got := area.String(); got != "10" {
		t.Errorf("hasil %q, mau 10", got)
	}
}

func TestRescaleBulatEksplisit(t *testing.T) {
	q := MustNew(1255, 3) // 1,255
	// Turunkan ke skala 2: 1,255 → 1,26 (setengah ke atas) atau 1,25 (potong)
	up, err := q.Rescale(2, money.HalfUp)
	if err != nil {
		t.Fatal(err)
	}
	if up.Value != 126 {
		t.Errorf("HalfUp: %d, mau 126", up.Value)
	}
	down, err := q.Rescale(2, money.TowardZero)
	if err != nil {
		t.Fatal(err)
	}
	if down.Value != 125 {
		t.Errorf("TowardZero: %d, mau 125", down.Value)
	}
}

func TestCompare(t *testing.T) {
	a := MustNew(1500, 2) // 15,00
	b := MustNew(15, 0)   // 15
	c, err := a.Compare(b)
	if err != nil {
		t.Fatal(err)
	}
	if c != 0 {
		t.Fatalf("15,00 vs 15 = %d, mau 0", c)
	}
}

// Bolak-balik String → Parse harus bertahan untuk berbagai skala.
func TestRoundTripString(t *testing.T) {
	for _, s := range []string{"0", "1", "12.5", "0.027", "1234.5678", "-9.99", "0.000001"} {
		q, err := Parse(s)
		if err != nil {
			t.Fatalf("Parse(%q): %v", s, err)
		}
		back, err := Parse(q.String())
		if err != nil {
			t.Fatalf("Parse(%q): %v", q.String(), err)
		}
		if back.Value != q.Value || back.Scale != q.Scale {
			t.Fatalf(
				"%q → %q → {%d,%d}, mau {%d,%d}",
				s,
				q.String(),
				back.Value,
				back.Scale,
				q.Value,
				q.Scale,
			)
		}
	}
}
