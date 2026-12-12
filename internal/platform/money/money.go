// Package money menyimpan nilai uang sebagai bilangan bulat dalam satuan
// terkecil (rupiah × 100). Tidak ada tipe pecahan biner di mana pun.
//
// Dua gagasan yang menjaga ketepatan:
//
//  1. Nilai disimpan sebagai int64 minor unit, bukan desimal. Tidak ada
//     pembulatan yang tersembunyi saat menyimpan atau membaca.
//  2. Operasi yang melibatkan rasio (markup, persentase, termin, pajak)
//     dihitung lewat big.Int sehingga hasil antara eksak, lalu dibulatkan
//     SEKALI di akhir dengan mode yang dipilih pemanggil.
//
// Pembulatan tidak pernah implisit. Setiap operasi yang membuang digit
// menerima parameter Rounding secara eksplisit.
package money

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
)

// Scale adalah jumlah digit desimal yang disimpan. Rupiah memakai 2 (sen),
// sehingga nilai 1 rupiah = 100 minor unit.
const Scale = 2

const MinorPerUnit int64 = 100

// Satuannya tidak diketahui oleh tipe ini: mata uang adalah pengaturan sistem,
// bukan atribut setiap baris.
type Amount int64

var (
	ErrOverflow     = errors.New("money: nilai melebihi batas")
	ErrDivideByZero = errors.New("money: pembagi nol")
	ErrMalformed    = errors.New("money: format tidak dikenali")
	// ErrAmbiguous terjadi bila pemisah desimal tidak dapat dipastikan.
	// Sengaja dikembalikan sebagai galat, bukan ditebak: salah tebak pada
	// "1.043" berarti selisih seribu kali lipat.
	ErrAmbiguous     = errors.New("money: pemisah desimal ambigu, pakai ParsePlain atau ParseID")
	ErrNegativeScale = errors.New("money: skala di luar rentang")
	ErrRoundingMode  = errors.New("money: mode pembulatan tidak dikenal")
)

type Rounding int

const (
	// HalfUp membulatkan setengah menjauhi nol. Ini bawaan komersial:
	// 0,5 sen menjadi 1 sen. Dipakai untuk harga jual dan pajak.
	HalfUp Rounding = iota
	// HalfEven membulatkan setengah ke digit genar terdekat (banker's
	// rounding). Dipakai untuk agregasi statistik agar bias hilang.
	HalfEven
	// TowardZero memotong digit (truncate). Dipakai saat menghitung pajak
	// yang tidak boleh dibulatkan ke atas.
	TowardZero
	// AwayFromZero membulatkan menjauhi nol pada sisa berapa pun (ceil
	// untuk nilai positif). Dipakai untuk denda minimum.
	AwayFromZero
)

func (r Rounding) valid() bool {
	switch r {
	case HalfUp, HalfEven, TowardZero, AwayFromZero:
		return true
	}
	return false
}

func (r Rounding) String() string {
	switch r {
	case HalfUp:
		return "half_up"
	case HalfEven:
		return "half_even"
	case TowardZero:
		return "toward_zero"
	case AwayFromZero:
		return "away_from_zero"
	}
	return "unknown"
}

const Zero Amount = 0

func FromMinor(minor int64) Amount { return Amount(minor) }

func FromUnits(units int64) (Amount, error) {
	if units > math.MaxInt64/MinorPerUnit || units < math.MinInt64/MinorPerUnit {
		return 0, ErrOverflow
	}
	return Amount(units * MinorPerUnit), nil
}

// MustFromUnits seperti FromUnits tetapi panik saat meluap. Hanya untuk
// penyambungan, konstanta, dan uji.
func MustFromUnits(units int64) Amount {
	a, err := FromUnits(units)
	if err != nil {
		panic(err)
	}
	return a
}

func (a Amount) Minor() int64 { return int64(a) }

func (a Amount) IsZero() bool { return a == 0 }

func (a Amount) IsNegative() bool { return a < 0 }

func (a Amount) Neg() Amount { return -a }

// Abs mengembalikan nilai mutlak. Nilai terkecil int64 tidak dapat
// dinegasikan; dalam kasus itu hasilnya dikembalikan apa adanya.
func (a Amount) Abs() Amount {
	if a < 0 && a != math.MinInt64 {
		return -a
	}
	return a
}

func (a Amount) Add(b Amount) (Amount, error) {
	sum := a + b
	// Penjumlahan meluap bila tanda kedua operand sama tetapi tanda hasil
	// berbeda.
	if (b > 0 && sum < a) || (b < 0 && sum > a) {
		return 0, ErrOverflow
	}
	return sum, nil
}

func (a Amount) Sub(b Amount) (Amount, error) {
	diff := a - b
	if (b < 0 && diff < a) || (b > 0 && diff > a) {
		return 0, ErrOverflow
	}
	return diff, nil
}

func (a Amount) MulInt(n int64) (Amount, error) {
	if a == 0 || n == 0 {
		return 0, nil
	}
	p := new(big.Int).Mul(big.NewInt(int64(a)), big.NewInt(n))
	return fromBig(p)
}

// MulRatio menghitung a × num / den secara eksak lalu membulatkan sekali
// dengan mode m. Ini bentuk yang dipakai untuk markup, persentase, termin,
// PPN, dan PPh — semua perhitungan yang tidak boleh kehilangan ketepatan.
//
// den wajib positif. num boleh negatif (mis. koreksi).
func (a Amount) MulRatio(num, den int64, m Rounding) (Amount, error) {
	if den == 0 {
		return 0, ErrDivideByZero
	}
	if den < 0 {
		num, den = -num, -den
	}
	if !m.valid() {
		return 0, ErrRoundingMode
	}
	if a == 0 || num == 0 {
		return 0, nil
	}
	// Hasil antara eksak: a × num dengan presisi tak terbatas.
	p := new(big.Int).Mul(big.NewInt(int64(a)), big.NewInt(num))
	return divRounded(p, big.NewInt(den), m)
}

// MulRatioBig seperti MulRatio tetapi menerima pembilang yang sudah berupa
// big.Int, untuk perhitungan berantai yang pembilangnya sendiri hasil kali
// (mis. volume × koefisien × harga).
func (a Amount) MulRatioBig(num *big.Int, den int64, m Rounding) (Amount, error) {
	if den == 0 {
		return 0, ErrDivideByZero
	}
	if !m.valid() {
		return 0, ErrRoundingMode
	}
	d := big.NewInt(den)
	if den < 0 {
		d.Neg(d)
		num = new(big.Int).Neg(num)
	}
	p := new(big.Int).Mul(big.NewInt(int64(a)), num)
	return divRounded(p, d, m)
}

// Percent menghitung pct persen dari a. pct dinyatakan dalam persen utuh,
// mis. Percent(a, 11, HalfUp) menghitung PPN 11%.
//
// Untuk persen berpecahan (mis. 1,1%), pakai PercentPPM.
func (a Amount) Percent(pct int64, m Rounding) (Amount, error) {
	return a.MulRatio(pct, 100, m)
}

// PercentPPM menghitung persen dengan presisi 1e-6 (parts per million).
// Contoh: 1,1% = 11_000 ppm; 13,043478% = 130_434,78 ppm → dibulatkan
// pemanggil sesuai kebutuhan.
func (a Amount) PercentPPM(ppm int64, m Rounding) (Amount, error) {
	return a.MulRatio(ppm, 1_000_000, m)
}

// Markup menerapkan markup persen di atas biaya:
//
//	harga_jual = biaya × (1 + markup/100)
//
// Ini berbeda dengan Margin (lihat MarginFactor). Markup 15% menghasilkan
// margin terhadap harga jual sebesar 13,043478%, bukan 15%.
func (a Amount) Markup(pctPPM int64, m Rounding) (Amount, error) {
	return a.MulRatio(1_000_000+pctPPM, 1_000_000, m)
}

// MarginFactor membalik markup menjadi harga, memakai definisi margin
// terhadap harga jual:
//
//	harga_jual = biaya / (1 − margin/100)
//
// Margin 15% setara markup 17,647059% atas biaya.
func (a Amount) MarginFactor(pctPPM int64, m Rounding) (Amount, error) {
	den := 1_000_000 - pctPPM
	if den <= 0 {
		return 0, ErrDivideByZero
	}
	return a.MulRatio(1_000_000, den, m)
}

// Allocate membagi a menjadi n bagian yang jumlahnya TEPAT sama dengan a,
// dengan sisa pembagian dibagikan satu minor unit ke bagian awal. Ini yang
// dipakai untuk membagi nilai termin agar tidak ada sen yang hilang.
func (a Amount) Allocate(n int) ([]Amount, error) {
	if n <= 0 {
		return nil, fmt.Errorf("money: jumlah bagian harus positif, dapat %d", n)
	}
	base := int64(a) / int64(n)
	rem := int64(a) % int64(n)
	out := make([]Amount, n)
	for i := 0; i < n; i++ {
		part := base
		// Sisa dibagikan mulai dari bagian pertama, mengikuti tanda nilai
		// supaya jumlahnya tetap tepat.
		if rem > 0 && int64(i) < rem {
			part++
		} else if rem < 0 && int64(i) < -rem {
			part--
		}
		out[i] = Amount(part)
	}
	return out, nil
}

func Sum(values ...Amount) (Amount, error) {
	var total Amount
	for _, v := range values {
		next, err := total.Add(v)
		if err != nil {
			return 0, err
		}
		total = next
	}
	return total, nil
}

// divRounded membagi p/d secara eksak lalu membulatkan sesuai mode.
// d wajib positif.
func divRounded(p *big.Int, d *big.Int, m Rounding) (Amount, error) {
	q := new(big.Int)
	r := new(big.Int)
	q.QuoRem(p, d, r) // truncated; r memiliki tanda p

	if r.Sign() == 0 {
		return fromBig(q)
	}

	negatif := p.Sign() < 0
	absR := new(big.Int).Abs(r)
	twiceAbsR := new(big.Int).Lsh(absR, 1) // 2×|r|
	cmp := twiceAbsR.Cmp(d)                // bandingkan 2|r| dengan d

	bump := false // menambah satu satuan pada besaran q
	switch m {
	case TowardZero:
		bump = false
	case AwayFromZero:
		bump = true
	case HalfUp:
		bump = cmp >= 0
	case HalfEven:
		if cmp > 0 {
			bump = true
		} else if cmp == 0 {
			// Tepat setengah: pilih agar hasil akhir genar.
			bump = q.Bit(0) == 1
		}
	}

	if bump {
		if negatif {
			q.Sub(q, big.NewInt(1))
		} else {
			q.Add(q, big.NewInt(1))
		}
	}
	return fromBig(q)
}

func fromBig(v *big.Int) (Amount, error) {
	if !v.IsInt64() {
		return 0, ErrOverflow
	}
	return Amount(v.Int64()), nil
}

// String mengembalikan bentuk wire: titik desimal, selalu dua digit, tanpa
// pemisah ribuan. Contoh: "1043912.50". Nilai uang di JSON dikirim sebagai
// string, bukan angka, agar tidak melewati float di perantara.
func (a Amount) String() string {
	neg := a < 0
	v := a.Abs().Minor()
	units := v / MinorPerUnit
	frac := v % MinorPerUnit
	sign := ""
	if neg {
		sign = "-"
	}
	return fmt.Sprintf("%s%d.%02d", sign, units, frac)
}

// Display mengembalikan bentuk Indonesia untuk tampilan: titik sebagai
// pemisah ribuan, koma sebagai desimal. Contoh: "1.043.912,50".
func (a Amount) Display() string {
	neg := a < 0
	v := a.Abs().Minor()
	units := v / MinorPerUnit
	frac := v % MinorPerUnit
	sign := ""
	if neg {
		sign = "-"
	}
	grouped := groupThousands(strconv.FormatInt(units, 10), '.')
	return fmt.Sprintf("%s%s,%02d", sign, grouped, frac)
}

func (a Amount) DisplayRupiah() string { return "Rp " + a.Display() }

func groupThousands(digits string, sep byte) string {
	n := len(digits)
	if n <= 3 {
		return digits
	}
	var b strings.Builder
	lead := n % 3
	if lead == 0 {
		lead = 3
	}
	b.WriteString(digits[:lead])
	for i := lead; i < n; i += 3 {
		b.WriteByte(sep)
		b.WriteString(digits[i : i+3])
	}
	return b.String()
}
