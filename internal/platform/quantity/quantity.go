// Package quantity menyimpan besaran non-moneter — volume pekerjaan,
// koefisien bahan, jam pemakaian alat, bobot persen — sebagai bilangan bulat
// beserta skala desimalnya.
//
// Alasannya sama dengan money: nilai pecahan biner tidak dapat mewakili 0,1
// secara tepat, dan kesalahan itu berlipat ketika dikalikan volume lalu
// dikalikan harga. Dengan menyimpan (nilai, skala) sebagai bilangan bulat,
// hasil kali koefisien × harga dapat dihitung eksak dan dibulatkan sekali.
//
// Quantity sengaja BUKAN money. Menjumlahkan keduanya tidak masuk akal, dan
// tipe terpisah membuat kesalahan itu tidak dapat dikompilasi.
package quantity

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"

	"bajet/internal/platform/money"
)

// MaxScale adalah jumlah digit desimal terbesar yang didukung. Enam digit
// cukup untuk koefisien AHSP (mis. 0,0270 m³ semen per m² pasangan).
const MaxScale uint8 = 6

var (
	ErrOverflow     = errors.New("quantity: nilai melebihi batas")
	ErrScaleTooBig  = errors.New("quantity: skala melebihi batas")
	ErrMalformed    = errors.New("quantity: format tidak dikenali")
	ErrDivideByZero = errors.New("quantity: pembagi nol")
)

// Quantity adalah nilai desimal eksak: Value × 10^(−Scale).
// Contoh: 12,5 m² disimpan sebagai {Value: 125000, Scale: 4}.
type Quantity struct {
	Value int64
	Scale uint8
}

var Zero = Quantity{}

func New(value int64, scale uint8) (Quantity, error) {
	if scale > MaxScale {
		return Zero, fmt.Errorf("%w: %d > %d", ErrScaleTooBig, scale, MaxScale)
	}
	return Quantity{Value: value, Scale: scale}, nil
}

// MustNew seperti New tetapi panik saat tidak sah. Untuk konstanta dan uji.
func MustNew(value int64, scale uint8) Quantity {
	q, err := New(value, scale)
	if err != nil {
		panic(err)
	}
	return q
}

func FromInt(v int64) Quantity { return Quantity{Value: v} }

func (q Quantity) IsZero() bool { return q.Value == 0 }

func (q Quantity) IsNegative() bool { return q.Value < 0 }

// pow10 mengembalikan 10^n sebagai int64; n <= MaxScale sehingga aman.
func pow10(n uint8) int64 {
	p := int64(1)
	for i := uint8(0); i < n; i++ {
		p *= 10
	}
	return p
}

// Rescale mengubah skala. Bila skala mengecil dan ada digit yang hilang,
// hasilnya dibulatkan dengan mode yang diberikan — tidak pernah dibuang diam
// diam.
func (q Quantity) Rescale(scale uint8, m money.Rounding) (Quantity, error) {
	if scale > MaxScale {
		return Zero, fmt.Errorf("%w: %d > %d", ErrScaleTooBig, scale, MaxScale)
	}
	if scale == q.Scale {
		return q, nil
	}
	if scale > q.Scale {
		factor := pow10(scale - q.Scale)
		if q.Value > math.MaxInt64/factor || q.Value < math.MinInt64/factor {
			return Zero, ErrOverflow
		}
		return Quantity{Value: q.Value * factor, Scale: scale}, nil
	}
	return q.divScaled(pow10(q.Scale-scale), scale, m)
}

func (q Quantity) divScaled(den int64, scale uint8, m money.Rounding) (Quantity, error) {
	am := money.FromMinor(q.Value)
	res, err := am.MulRatio(1, den, m)
	if err != nil {
		return Zero, err
	}
	return Quantity{Value: res.Minor(), Scale: scale}, nil
}

// Align menyamakan skala dua nilai ke skala terbesar, sehingga penjumlahan
// dapat dilakukan tanpa kehilangan digit.
func Align(a, b Quantity) (Quantity, Quantity, error) {
	scale := a.Scale
	if b.Scale > scale {
		scale = b.Scale
	}
	aa, err := a.Rescale(scale, money.HalfUp)
	if err != nil {
		return Zero, Zero, err
	}
	bb, err := b.Rescale(scale, money.HalfUp)
	if err != nil {
		return Zero, Zero, err
	}
	return aa, bb, nil
}

func (q Quantity) Add(o Quantity) (Quantity, error) {
	a, b, err := Align(q, o)
	if err != nil {
		return Zero, err
	}
	sum := a.Value + b.Value
	if (b.Value > 0 && sum < a.Value) || (b.Value < 0 && sum > a.Value) {
		return Zero, ErrOverflow
	}
	return Quantity{Value: sum, Scale: a.Scale}, nil
}

func (q Quantity) Sub(o Quantity) (Quantity, error) {
	a, b, err := Align(q, o)
	if err != nil {
		return Zero, err
	}
	diff := a.Value - b.Value
	if (b.Value < 0 && diff < a.Value) || (b.Value > 0 && diff > a.Value) {
		return Zero, ErrOverflow
	}
	return Quantity{Value: diff, Scale: a.Scale}, nil
}

func (q Quantity) MulInt(n int64) (Quantity, error) {
	if q.Value == 0 || n == 0 {
		return Quantity{Scale: q.Scale}, nil
	}
	p := new(big.Int).Mul(big.NewInt(q.Value), big.NewInt(n))
	if !p.IsInt64() {
		return Zero, ErrOverflow
	}
	return Quantity{Value: p.Int64(), Scale: q.Scale}, nil
}

// MulRatio menghitung q × num / den secara eksak lalu membulatkan ke skala q.
func (q Quantity) MulRatio(num, den int64, m money.Rounding) (Quantity, error) {
	if den == 0 {
		return Zero, ErrDivideByZero
	}
	res, err := money.FromMinor(q.Value).MulRatio(num, den, m)
	if err != nil {
		return Zero, err
	}
	return Quantity{Value: res.Minor(), Scale: q.Scale}, nil
}

// MulQuantity mengalikan dua nilai. Skala hasil adalah jumlah skala, dibatasi
// MaxScale; bila terpaksa dipotong, pembulatan mengikuti mode yang diberikan.
func (q Quantity) MulQuantity(o Quantity, m money.Rounding) (Quantity, error) {
	p := new(big.Int).Mul(big.NewInt(q.Value), big.NewInt(o.Value))
	scale := q.Scale + o.Scale
	if scale > MaxScale {
		p.Quo(p, big.NewInt(pow10(scale-MaxScale)))
		scale = MaxScale
	}
	if !p.IsInt64() {
		return Zero, ErrOverflow
	}
	return Quantity{Value: p.Int64(), Scale: scale}, nil
}

// TimesMoney mengalikan besaran ini dengan nilai uang, menghasilkan uang:
//
//	q × m = (Value / 10^Scale) × m
//
// Ini operasi inti AHS: koefisien × harga satuan = komponen harga.
// Hasil dibulatkan sekali ke minor unit sesuai mode.
func (q Quantity) TimesMoney(m money.Amount, r money.Rounding) (money.Amount, error) {
	res, err := m.MulRatio(q.Value, pow10(q.Scale), r)
	if err != nil {
		if errors.Is(err, money.ErrDivideByZero) {
			return 0, ErrDivideByZero
		}
		return 0, err
	}
	return res, nil
}

// Compare mengembalikan -1, 0, atau 1.
func (q Quantity) Compare(o Quantity) (int, error) {
	a, b, err := Align(q, o)
	if err != nil {
		return 0, err
	}
	switch {
	case a.Value < b.Value:
		return -1, nil
	case a.Value > b.Value:
		return 1, nil
	}
	return 0, nil
}

// String mengembalikan bentuk desimal apa adanya, tanpa pemisah ribuan dan
// tanpa nol di belakang koma yang tidak perlu. Contoh: 12,5 dengan skala 4 → "12.5".
func (q Quantity) String() string {
	neg := q.Value < 0
	v := q.Value
	if neg {
		v = -v
	}
	units := v / pow10(q.Scale)
	frac := v % pow10(q.Scale)

	sign := ""
	if neg {
		sign = "-"
	}
	if frac == 0 {
		return sign + strconv.FormatInt(units, 10)
	}
	fracStr := fmt.Sprintf("%0*d", int(q.Scale), frac)
	fracStr = strings.TrimRight(fracStr, "0")
	return sign + strconv.FormatInt(units, 10) + "." + fracStr
}

// Display mengembalikan bentuk Indonesia: koma sebagai desimal, titik sebagai
// pemisah ribuan pada bagian bulat.
func (q Quantity) Display() string {
	neg := q.Value < 0
	v := q.Value
	if neg {
		v = -v
	}
	units := v / pow10(q.Scale)
	frac := v % pow10(q.Scale)

	sign := ""
	if neg {
		sign = "-"
	}
	grouped := groupThousands(strconv.FormatInt(units, 10))
	if frac == 0 {
		return sign + grouped
	}
	fracStr := strings.TrimRight(fmt.Sprintf("%0*d", int(q.Scale), frac), "0")
	return sign + grouped + "," + fracStr
}

func groupThousands(digits string) string {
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
		b.WriteByte('.')
		b.WriteString(digits[i : i+3])
	}
	return b.String()
}

// Parse membaca teks desimal polos ("12.5", "0.027", "250") menjadi Quantity.
// Skala diambil dari jumlah digit di belakang titik, sehingga tidak ada
// pembulatan yang tidak diminta.
func Parse(s string) (Quantity, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Zero, fmt.Errorf("%w: kosong", ErrMalformed)
	}
	neg := false
	if strings.HasPrefix(s, "-") {
		neg = true
		s = s[1:]
	} else if strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	if s == "" {
		return Zero, fmt.Errorf("%w: hanya tanda", ErrMalformed)
	}
	if strings.Count(s, ".") > 1 {
		return Zero, fmt.Errorf("%w: %q (pemisah desimal lebih dari satu)", ErrMalformed, s)
	}
	units, frac, _ := strings.Cut(s, ".")
	if units == "" {
		units = "0"
	}
	if !allDigits(units) || !allDigits(frac) {
		return Zero, fmt.Errorf("%w: %q", ErrMalformed, s)
	}
	if uint8(len(frac)) > MaxScale {
		return Zero, fmt.Errorf("%w: %q (lebih dari %d desimal)", ErrMalformed, s, MaxScale)
	}

	uv, err := strconv.ParseInt(units, 10, 64)
	if err != nil {
		return Zero, fmt.Errorf("%w: %q", ErrOverflow, s)
	}
	scale := uint8(len(frac))
	factor := pow10(scale)
	if uv > math.MaxInt64/factor {
		return Zero, fmt.Errorf("%w: %q", ErrOverflow, s)
	}
	total := uv * factor
	if frac != "" {
		fv, err := strconv.ParseInt(frac, 10, 64)
		if err != nil {
			return Zero, fmt.Errorf("%w: %q", ErrMalformed, frac)
		}
		total += fv
	}
	if neg {
		total = -total
	}
	return Quantity{Value: total, Scale: scale}, nil
}

func allDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
