package decimal

import (
	"errors"
	"math"
	"testing"
)

func TestDecimal_IntPart(t *testing.T) {
	tests := []struct {
		name string
		d    Decimal
		want int64
	}{
		{
			name: "zero value",
			d:    Decimal{},
			want: 0,
		},
		{
			name: "parsed zero",
			d:    MustFromString("-0.00"),
			want: 0,
		},
		{
			name: "integer",
			d:    MustFromString("42"),
			want: 42,
		},
		{
			name: "negative integer",
			d:    MustFromString("-42"),
			want: -42,
		},
		{
			name: "fraction truncates toward zero",
			d:    MustFromString("6.5"),
			want: 6,
		},
		{
			name: "negative fraction truncates toward zero",
			d:    MustFromString("-6.5"),
			want: -6,
		},
		{
			name: "below one",
			d:    MustFromString("0.9"),
			want: 0,
		},
		{
			name: "negative below one",
			d:    MustFromString("-0.9"),
			want: 0,
		},
		{
			name: "nineteen fraction digits",
			d:    MustFromString("1.9999999999999999999"),
			want: 1,
		},
		{
			name: "smallest nonzero",
			d:    MustFromString("0.0000000000000000001"),
			want: 0,
		},
		{
			name: "coefficient past 64 bits",
			d:    MustFromString("1234567890123456789.0123456789"),
			want: 1234567890123456789,
		},
		{
			name: "int64 ceiling",
			d:    MustFromString("9223372036854775807"),
			want: math.MaxInt64,
		},
		{
			name: "int64 ceiling with a fraction",
			d:    MustFromString("9223372036854775807.9"),
			want: math.MaxInt64,
		},
		{
			name: "int64 floor",
			d:    MustFromString("-9223372036854775808"),
			want: math.MinInt64,
		},
		{
			name: "int64 floor with a fraction",
			d:    MustFromString("-9223372036854775808.9"),
			want: math.MinInt64,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.d.IntPart(); got != tt.want {
				t.Errorf("Decimal.IntPart(%s) = %d, want %d", tt.d, got, tt.want)
			}
		})
	}
}

func TestDecimal_IntPart_Panics(t *testing.T) {
	tests := []struct {
		name string
		v    string
	}{
		{
			name: "one past the int64 ceiling",
			v:    "9223372036854775808",
		},
		{
			name: "one past the int64 ceiling with a fraction",
			v:    "9223372036854775808.9",
		},
		{
			name: "one past the int64 floor",
			v:    "-9223372036854775809",
		},
		{
			name: "one past the int64 floor with a fraction",
			v:    "-9223372036854775809.9",
		},
		{
			name: "low word alone would fit",
			v:    "18446744073709551616",
		},
		{
			name: "widest coefficient",
			v:    "340282366920938463463374607431768211455",
		},
		{
			name: "negative widest coefficient",
			v:    "-340282366920938463463374607431768211455",
		},
		{
			name: "widest coefficient and fraction",
			v:    "34028236692093846346.3374607431768211455",
		},
		{
			name: "negative widest coefficient and fraction",
			v:    "-34028236692093846346.3374607431768211455",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				err, ok := recover().(error)
				if !ok || !errors.Is(err, ErrRange) {
					t.Fatalf("Decimal.IntPart(%s) panic = %v, want ErrRange", tt.v, err)
				}
				if got, want := err.Error(), "decimal.IntPart("+tt.v+"): decimal: out of range"; got != want {
					t.Errorf("Decimal.IntPart(%s) panic = %q, want %q", tt.v, got, want)
				}
			}()
			MustFromString(tt.v).IntPart()
		})
	}
}
