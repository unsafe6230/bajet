package money

import (
	"math/big"
	"sort"
)

// PPMScale is the denominator for parts-per-million percentages: 100% is
// 1_000_000 ppm.
const PPMScale int64 = 1_000_000

// AllocatePPM splits 1_000_000 ppm across values in proportion to their share
// of the total, using the largest-remainder method. The returned slice sums to
// exactly PPMScale, so a BoQ weight column never drifts off 100%.
//
// Ties are broken by input position: an earlier item keeps the larger share,
// which makes the result deterministic and reproducible in tests.
func AllocatePPM(values []Amount) ([]int64, error) {
	if len(values) == 0 {
		return nil, ErrDivideByZero
	}
	var total Amount
	for _, value := range values {
		if value.IsNegative() {
			return nil, ErrOverflow
		}
		next, err := total.Add(value)
		if err != nil {
			return nil, err
		}
		total = next
	}
	if total.IsZero() {
		if len(values) == 0 {
			return nil, ErrDivideByZero
		}
		return make([]int64, len(values)), nil
	}

	type share struct {
		index     int
		remainder *big.Int
	}
	shares := make([]share, len(values))
	out := make([]int64, len(values))
	denominator := big.NewInt(total.Minor())
	allocated := int64(0)
	for index, value := range values {
		numerator := new(big.Int).Mul(big.NewInt(value.Minor()), big.NewInt(PPMScale))
		quotient := new(big.Int)
		remainder := new(big.Int)
		quotient.QuoRem(numerator, denominator, remainder)
		out[index] = quotient.Int64()
		allocated += out[index]
		shares[index] = share{index: index, remainder: remainder}
	}

	left := PPMScale - allocated
	if left <= 0 {
		return out, nil
	}
	sort.SliceStable(shares, func(i, j int) bool {
		return shares[i].remainder.Cmp(shares[j].remainder) > 0
	})
	for position := int64(0); position < left; position++ {
		out[shares[position%int64(len(shares))].index]++
	}
	return out, nil
}
