package decimal

import (
	"math/big"
	"testing"
)

func TestDecimal_Rat(t *testing.T) {
	tests := []struct {
		name string
		d    Decimal
		want string
	}{
		{
			name: "zero value",
			d:    Decimal{},
			want: "0/1",
		},
		{
			name: "parsed zero",
			d:    MustFromString("-0.00"),
			want: "0/1",
		},
		{
			name: "integer",
			d:    MustFromString("42"),
			want: "42/1",
		},
		{
			name: "negative integer",
			d:    MustFromString("-42"),
			want: "-42/1",
		},
		{
			name: "integer with trailing zeros",
			d:    MustFromString("1200"),
			want: "1200/1",
		},
		{
			name: "fraction already in lowest terms",
			d:    MustFromString("0.3"),
			want: "3/10",
		},
		{
			name: "fraction reduces",
			d:    MustFromString("6.5"),
			want: "13/2",
		},
		{
			name: "negative fraction",
			d:    MustFromString("-6.5"),
			want: "-13/2",
		},
		{
			name: "coefficient past 64 bits",
			d:    MustFromString("18446744073709551617"),
			want: "18446744073709551617/1",
		},
		{
			name: "nineteen fraction digits",
			d:    MustFromString("1.0000000000000000001"),
			want: "10000000000000000001/10000000000000000000",
		},
		{
			name: "smallest nonzero",
			d:    MustFromString("0.0000000000000000001"),
			want: "1/10000000000000000000",
		},
		{
			name: "negative smallest nonzero",
			d:    MustFromString("-0.0000000000000000001"),
			want: "-1/10000000000000000000",
		},
		{
			name: "widest coefficient",
			d:    MustFromString("340282366920938463463374607431768211455"),
			want: "340282366920938463463374607431768211455/1",
		},
		{
			name: "negative widest coefficient",
			d:    MustFromString("-340282366920938463463374607431768211455"),
			want: "-340282366920938463463374607431768211455/1",
		},
		{
			name: "widest coefficient and fraction",
			d:    MustFromString("34028236692093846346.3374607431768211455"),
			want: "68056473384187692692674921486353642291/2000000000000000000",
		},
		{
			name: "negative widest coefficient and fraction",
			d:    MustFromString("-34028236692093846346.3374607431768211455"),
			want: "-68056473384187692692674921486353642291/2000000000000000000",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.d.Rat().String(); got != tt.want {
				t.Errorf("Decimal.Rat(%s) = %s, want %s", tt.d, got, tt.want)
			}
		})
	}
}

func TestDecimal_Rat_Independent(t *testing.T) {
	// The values cover a shared power-of-ten denominator, a denominator of one and zero.
	for _, v := range []string{"6.5", "-0.0000000000000000001", "42", "0"} {
		t.Run(v, func(t *testing.T) {
			d := MustFromString(v)
			before, want := d, d.Rat().String()

			// Num and Denom expose the fraction's own integers, so
			// writing through them reaches any storage it shares.
			r := d.Rat()
			r.Num().SetInt64(7)
			r.Denom().SetInt64(9)
			r.Add(r, big.NewRat(1, 3))

			if d != before {
				t.Errorf("mutating Decimal.Rat(%s) changed the decimal to %s", before, d)
			}
			if got := d.Rat().String(); got != want {
				t.Errorf("second Decimal.Rat(%s) = %s, want %s", d, got, want)
			}
		})
	}
}
