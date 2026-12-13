// Package stmt holds the geometry and arithmetic every e-statement parser
// shares. A statement column is printed at a fixed x position, so position is
// what separates an amount from a running balance.
package stmt

import "math"

// Column is an x range with an optional tolerance. The tolerance is per bank:
// BCA needs ±2 points because two exports place the date column differently,
// Danamon prints tighter and is compared without one.
type Column struct {
	Start     float64
	End       float64
	Tolerance float64
}

// InPosition reports whether an x coordinate falls inside the column.
func (c Column) InPosition(value float64) bool {
	return value >= c.Start-c.Tolerance && value <= c.End+c.Tolerance
}

// Band is a y range, used only for header blocks that are laid out vertically.
type Band struct {
	Start     float64
	End       float64
	Tolerance float64
}

// InPosition reports whether a y coordinate falls inside the band.
func (b Band) InPosition(value float64) bool {
	return value >= b.Start-b.Tolerance && value <= b.End+b.Tolerance
}

// SumCompensated adds in Neumaier order. CPython's sum() has done this since
// 3.12, so plain accumulation in Go drifts from the legacy totals: on a
// 1.400-transaction statement the difference showed up as Rp0.002, and a
// statement total that is off by two thousandths is still a different number.
func SumCompensated(values []float64) float64 {
	sum := 0.0
	compensation := 0.0
	for _, value := range values {
		total := sum + value
		if math.Abs(sum) >= math.Abs(value) {
			compensation += (sum - total) + value
		} else {
			compensation += (value - total) + sum
		}
		sum = total
	}
	return sum + compensation
}
