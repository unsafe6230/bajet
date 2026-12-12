package money

import "testing"

// The BoQ weight column is ppm and the project rollup divides by 1_000_000.
// If the parts do not sum to exactly one million, the project can never reach
// 100% — or can exceed it. Awkward thirds and primes are the point of the test.
func TestAllocatePPMSumsToExactlyOneMillion(t *testing.T) {
	cases := [][]Amount{
		{MustFromUnits(1), MustFromUnits(1), MustFromUnits(1)},
		{MustFromUnits(7), MustFromUnits(11), MustFromUnits(13), MustFromUnits(17)},
		{MustFromUnits(1), MustFromUnits(999_999)},
		{MustFromUnits(33), MustFromUnits(33), MustFromUnits(34)},
		{
			MustFromUnits(1),
			MustFromUnits(2),
			MustFromUnits(3),
			MustFromUnits(5),
			MustFromUnits(7),
			MustFromUnits(11),
		},
	}
	for _, values := range cases {
		weights, err := AllocatePPM(values)
		if err != nil {
			t.Fatalf("AllocatePPM(%v): %v", values, err)
		}
		var sum int64
		for _, weight := range weights {
			sum += weight
		}
		if sum != PPMScale {
			t.Fatalf("AllocatePPM(%v) = %v, sum %d, want %d", values, weights, sum, PPMScale)
		}
	}
}

func TestAllocatePPMKeepsProportions(t *testing.T) {
	weights, err := AllocatePPM([]Amount{MustFromUnits(1), MustFromUnits(3)})
	if err != nil {
		t.Fatalf("AllocatePPM: %v", err)
	}
	if weights[1] < 749_999 || weights[1] > 750_001 {
		t.Fatalf("weights = %v, want the larger share near 750000", weights)
	}
}

func TestAllocatePPMRejectsNegative(t *testing.T) {
	if _, err := AllocatePPM([]Amount{-1, 1}); err == nil {
		t.Fatal("negative weights must be rejected")
	}
}
