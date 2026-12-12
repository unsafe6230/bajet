package money

import (
	"errors"
	"math"
	"testing"
)

func TestFromUnits(t *testing.T) {
	cases := []struct {
		units int64
		want  int64
	}{
		{0, 0},
		{1, 100},
		{510, 51000},
		{58000, 5800000},
		{-2500, -250000},
		{math.MaxInt64 / 100, math.MaxInt64 / 100 * 100},
	}
	for _, c := range cases {
		got, err := FromUnits(c.units)
		if err != nil {
			t.Fatalf("FromUnits(%d): %v", c.units, err)
		}
		if got.Minor() != c.want {
			t.Errorf("FromUnits(%d) = %d, mau %d", c.units, got.Minor(), c.want)
		}
	}
}

func TestFromUnitsOverflow(t *testing.T) {
	if _, err := FromUnits(math.MaxInt64/100 + 1); !errors.Is(err, ErrOverflow) {
		t.Fatalf("harap ErrOverflow, dapat %v", err)
	}
}

func TestAddSubOverflow(t *testing.T) {
	max := Amount(math.MaxInt64)
	min := Amount(math.MinInt64)

	if _, err := max.Add(1); !errors.Is(err, ErrOverflow) {
		t.Errorf("max+1 harus ErrOverflow, dapat %v", err)
	}
	if _, err := min.Add(-1); !errors.Is(err, ErrOverflow) {
		t.Errorf("min-1 harus ErrOverflow, dapat %v", err)
	}
	if _, err := min.Sub(1); !errors.Is(err, ErrOverflow) {
		t.Errorf("min-1 harus ErrOverflow lewat Sub, dapat %v", err)
	}
	// Penjumlahan tanda berlawanan tidak pernah meluap.
	if got, err := max.Add(-1); err != nil || got != max-1 {
		t.Errorf("max + (-1) = %d, %v", got, err)
	}
	if got, err := FromMinor(-5).Add(FromMinor(3)); err != nil || got.Minor() != -2 {
		t.Errorf("-5+3 = %d, %v", got.Minor(), err)
	}
}

func TestMulInt(t *testing.T) {
	price := MustFromUnits(184575) // 184.575,00
	got, err := price.MulInt(250)
	if err != nil {
		t.Fatal(err)
	}
	// 184575 × 250 = 46.143.750
	if got != MustFromUnits(46143750) {
		t.Errorf("dapat %s, mau Rp 46.143.750,00", got.Display())
	}
}

// Contoh acuan dari aturan domain: pasangan bata 1:4, 250 m², RAP 160.500,
// markup 15%.
func TestMarkupMatchesDomainExample(t *testing.T) {
	rap := MustFromUnits(160500) // harga satuan RAP

	rab, err := rap.Markup(150_000, HalfUp) // 15% = 150.000 ppm
	if err != nil {
		t.Fatal(err)
	}
	if rab != MustFromUnits(184575) {
		t.Errorf("RAB = %s, mau Rp 184.575,00", rab.Display())
	}

	// Margin per pekerjaan = (RAB − RAP) × volume
	diff, err := rab.Sub(rap)
	if err != nil {
		t.Fatal(err)
	}
	margin, err := diff.MulInt(250)
	if err != nil {
		t.Fatal(err)
	}
	if margin != MustFromUnits(6018750) {
		t.Errorf("margin = %s, mau Rp 6.018.750,00", margin.Display())
	}

	// Total RAB = 184.575 × 250 = 46.143.750
	totalRAB, err := rab.MulInt(250)
	if err != nil {
		t.Fatal(err)
	}
	if totalRAB != MustFromUnits(46143750) {
		t.Errorf("total RAB = %s, mau Rp 46.143.750,00", totalRAB.Display())
	}

	// Margin terhadap harga jual BUKAN 15%. Markup 15% atas biaya setara
	// 13,043478% terhadap harga jual — inilah beda yang sering tertukar.
	// 24.075 / 184.575 = 0,13043478…
	if got, want := diff.Minor()*1_000_000/rab.Minor(), int64(130_434); got != want {
		t.Errorf("margin terhadap harga jual = %d ppm, mau %d ppm", got, want)
	}
}

func TestMarkupVsMarginBeda(t *testing.T) {
	cost := MustFromUnits(100)

	// Markup 15% di atas biaya → harga jual 115
	markup, err := cost.Markup(150_000, HalfUp)
	if err != nil {
		t.Fatal(err)
	}
	if markup != MustFromUnits(115) {
		t.Errorf("markup 15%% = %s, mau 115", markup.Display())
	}

	// Margin 15% terhadap harga jual → harga jual 100/0,85 = 117,647059 → 117,65
	margin, err := cost.MarginFactor(150_000, HalfUp)
	if err != nil {
		t.Fatal(err)
	}
	if margin != FromMinor(11765) {
		t.Errorf("margin 15%% = %s, mau 117,65", margin.Display())
	}

	if markup == margin {
		t.Fatal("markup 15% dan margin 15% tidak boleh menghasilkan angka yang sama")
	}
}

func TestPercentPPM(t *testing.T) {
	base := MustFromUnits(1_000_000) // 1 juta

	// PPN 11%
	ppn, err := base.Percent(11, HalfUp)
	if err != nil {
		t.Fatal(err)
	}
	if ppn != MustFromUnits(110_000) {
		t.Errorf("PPN 11%% = %s", ppn.Display())
	}

	// PPN konstruksi 1,1% — 1,1% = 11.000 ppm
	ppn11, err := base.PercentPPM(11_000, HalfUp)
	if err != nil {
		t.Fatal(err)
	}
	if ppn11 != MustFromUnits(11_000) {
		t.Errorf("PPN 1,1%% = %s, mau Rp 11.000,00", ppn11.Display())
	}

	// PPh final konstruksi 1,75% = 17.500 ppm
	pph, err := base.PercentPPM(17_500, HalfUp)
	if err != nil {
		t.Fatal(err)
	}
	if pph != MustFromUnits(17_500) {
		t.Errorf("PPh 1,75%% = %s, mau Rp 17.500,00", pph.Display())
	}
}

// Pembulatan harus eksplisit dan hasilnya berbeda per mode. Inilah yang
// membedakan sistem yang bisa diaudit dengan yang tidak.
func TestRoundingModes(t *testing.T) {
	// Nilai yang tepat setengah: 1 sen dibagi dua = 0,5 sen
	half := FromMinor(1)
	halfNeg := FromMinor(-1)

	cases := []struct {
		mode Rounding
		in   Amount
		want int64
	}{
		{HalfUp, half, 1},
		{HalfUp, halfNeg, -1},
		{TowardZero, half, 0},
		{TowardZero, halfNeg, 0},
		{AwayFromZero, half, 1},
		{AwayFromZero, halfNeg, -1},
		{HalfEven, half, 0},         // 0,5 → 0 (genar)
		{HalfEven, FromMinor(3), 2}, // 1,5 → 2 (genar)
	}
	for _, c := range cases {
		got, err := c.in.MulRatio(1, 2, c.mode)
		if err != nil {
			t.Fatalf("%s: %v", c.mode, err)
		}
		if got.Minor() != c.want {
			t.Errorf("%s dari %d/2 = %d, mau %d", c.mode, c.in.Minor(), got.Minor(), c.want)
		}
	}
}

func TestDivByZero(t *testing.T) {
	if _, err := MustFromUnits(1).MulRatio(1, 0, HalfUp); !errors.Is(err, ErrDivideByZero) {
		t.Fatalf("harap ErrDivideByZero, dapat %v", err)
	}
	if _, err := MustFromUnits(
		1,
	).MulRatio(1, 1000, Rounding(99)); !errors.Is(
		err,
		ErrRoundingMode,
	) {
		t.Fatalf("harap ErrRoundingMode, dapat %v", err)
	}
}

// Allocate tidak boleh kehilangan atau menciptakan satu sen pun.
func TestAllocateMenjagaJumlah(t *testing.T) {
	for _, total := range []int64{0, 1, 7, 100, 12345, -12345, -7} {
		for n := 1; n <= 7; n++ {
			parts, err := FromMinor(total).Allocate(n)
			if err != nil {
				t.Fatalf("Allocate(%d,%d): %v", total, n, err)
			}
			var sum int64
			for _, p := range parts {
				sum += p.Minor()
			}
			if sum != total {
				t.Fatalf("Allocate(%d,%d) jumlah %d, mau %d", total, n, sum, total)
			}
			// Selisih antar bagian tidak boleh lebih dari satu minor unit.
			min, max := parts[0], parts[0]
			for _, p := range parts {
				if p < min {
					min = p
				}
				if p > max {
					max = p
				}
			}
			if max.Minor()-min.Minor() > 1 {
				t.Fatalf(
					"Allocate(%d,%d) terlalu tidak rata: %d..%d",
					total,
					n,
					min.Minor(),
					max.Minor(),
				)
			}
		}
	}
}

// Penjumlahan nilai hasil Allocate harus sama dengan mengalikan langsung.
// Ini invarian yang mencegah selisih sen pada laporan termin.
func TestAllocateKonsistenDenganTotal(t *testing.T) {
	total := MustFromUnits(1_000_000) // 1 juta
	termins, err := total.Allocate(3)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := Sum(termins...)
	if a != total {
		t.Fatalf("jumlah termin %s != total %s", a.Display(), total.Display())
	}
}

// Pembulatan pada desimal berulang tidak boleh menggeser nilai.
func TestManualDivisionExact(t *testing.T) {
	// 1/3 dari 100 rupiah, dibulatkan setengah ke atas:
	// 100,00 / 3 = 33,3333 → 33,33
	third, err := MustFromUnits(100).MulRatio(1, 3, HalfUp)
	if err != nil {
		t.Fatal(err)
	}
	if third != FromMinor(3333) {
		t.Errorf("100/3 = %s, mau 33,33", third.Display())
	}

	// Tiga bagian masing-masing 33,33 = 99,99; Allocate menutup selisihnya.
	parts, _ := MustFromUnits(100).Allocate(3)
	sum, _ := Sum(parts...)
	if sum != MustFromUnits(100) {
		t.Errorf("tiga bagian = %s, mau 100,00", sum.Display())
	}
	if parts[0] != FromMinor(3334) {
		t.Errorf("bagian pertama %s, mau 33,34 (pembagi sisa)", parts[0].Display())
	}
}

func TestStringDanDisplay(t *testing.T) {
	cases := []struct {
		minor   int64
		wire    string
		display string
		rupiah  string
	}{
		{0, "0.00", "0,00", "Rp 0,00"},
		{100, "1.00", "1,00", "Rp 1,00"},
		{51000, "510.00", "510,00", "Rp 510,00"},
		{5800000, "58000.00", "58.000,00", "Rp 58.000,00"},
		{104391250, "1043912.50", "1.043.912,50", "Rp 1.043.912,50"},
		{-2500, "-25.00", "-25,00", "Rp -25,00"},
		{1, "0.01", "0,01", "Rp 0,01"},
	}
	for _, c := range cases {
		a := FromMinor(c.minor)
		if got := a.String(); got != c.wire {
			t.Errorf("String(%d) = %q, mau %q", c.minor, got, c.wire)
		}
		if got := a.Display(); got != c.display {
			t.Errorf("Display(%d) = %q, mau %q", c.minor, got, c.display)
		}
		if got := a.DisplayRupiah(); got != c.rupiah {
			t.Errorf("DisplayRupiah(%d) = %q, mau %q", c.minor, got, c.rupiah)
		}
	}
}

// bolak-balik: setiap Amount harus bertahan melalui String → ParsePlain.
func TestRoundTripString(t *testing.T) {
	values := []int64{
		0, 1, -1, 99, 100, 101, 5800000, -5800000,
		104391250, math.MaxInt64, math.MinInt64 + 1,
	}
	for _, v := range values {
		a := FromMinor(v)
		back, err := ParsePlain(a.String())
		if err != nil {
			t.Fatalf("ParsePlain(%q): %v", a.String(), err)
		}
		if back != a {
			t.Fatalf("%d → %q → %d", v, a.String(), back.Minor())
		}
	}
}

func TestParseIDWithThousandsAndDecimals(t *testing.T) {
	cases := map[string]int64{
		"1.043.912,50":  104391250,
		"160.500,00":    16050000,
		"160.500":       16050000,
		"Rp 160.500,00": 16050000,
		"500":           50000,
	}
	for raw, want := range cases {
		amount, err := ParseID(raw)
		if err != nil {
			t.Fatalf("ParseID(%q): %v", raw, err)
		}
		if amount.Minor() != want {
			t.Fatalf("ParseID(%q)=%d, want %d", raw, amount.Minor(), want)
		}
	}
}
