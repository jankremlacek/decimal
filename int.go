package decimal

import (
	"fmt"
	"math"
)

// IntPart returns the integer part of d, truncated toward zero:
// 6.5 is 6 and -6.5 is -6. It panics with [ErrRange] when the
// integer part does not fit an int64, where shopspring wraps
// around; check the range of untrusted input before the call.
func (d Decimal) IntPart() int64 {
	quo, _ := d.coef.divMod(pow10[d.prec])

	limit := uint64(math.MaxInt64)
	if d.neg {
		limit++ // the int64 floor sits one further from zero
	}
	if quo.hi != 0 || quo.lo > limit {
		panic(fmt.Errorf("decimal.IntPart(%s): %w", d, ErrRange))
	}
	if d.neg {
		// Negating in uint64 keeps the int64 floor exact.
		return int64(-quo.lo)
	}

	return int64(quo.lo)
}
