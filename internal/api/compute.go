package api

import (
	"math"
)

// compute() function ...
// mult is a multiplier of type integer
// Note: tune the multiplier so 1 unit ≈ 20-100ms.
func compute(mult int) {
	if mult <= 0 {
		return
	}
	c := mult * 5_000_000
	x := 0.0
	for i := range c {
		x += math.Sin(float64(i)) + math.Sqrt(float64(i%1000))
	}
	_ = x
}
