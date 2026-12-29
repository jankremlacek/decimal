package decimal

import "math/big"

// Rat returns the exact value of d as a fraction in lowest terms.
// It never rounds and never panics.
//
// Each call returns a new [big.Rat] that shares nothing with d.
// Unlike the arithmetic it allocates, so keep it off hot paths.
func (d Decimal) Rat() *big.Rat {
	var buf [16]byte
	num := new(big.Int).SetBytes(d.coef.appendBigEndian(buf[:0]))
	if d.neg {
		num.Neg(num)
	}
	den := new(big.Int).SetUint64(pow10[d.prec])

	return new(big.Rat).SetFrac(num, den)
}
