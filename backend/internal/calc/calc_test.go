package calc

import (
	"errors"
	"math/big"
	"strings"
	"testing"
)

func mustRat(t *testing.T, s string) *big.Rat {
	t.Helper()
	r, err := ParseRat(s)
	if err != nil {
		t.Fatalf("failed to parse %q as *big.Rat: %v", s, err)
	}
	return r
}

func TestBinaryOperations(t *testing.T) {
	tests := []struct {
		name    string
		fn      func(*big.Rat, *big.Rat) (*big.Rat, error)
		a       string
		b       string
		want    string
		wantErr error
	}{
		{name: "add positive", fn: Add, a: "3", b: "4", want: "7"},
		{name: "add negative", fn: Add, a: "-5", b: "2", want: "-3"},
		{name: "add exact decimal 0.1 + 0.2", fn: Add, a: "0.1", b: "0.2", want: "0.3"},
		{name: "sub positive", fn: Sub, a: "10", b: "3", want: "7"},
		{name: "sub negative result", fn: Sub, a: "3", b: "10", want: "-7"},
		{name: "mul positive", fn: Mul, a: "6", b: "7", want: "42"},
		{name: "mul by zero", fn: Mul, a: "-5", b: "0", want: "0"},
		{name: "div exact", fn: Div, a: "10", b: "4", want: "2.5"},
		{name: "div by zero", fn: Div, a: "10", b: "0", wantErr: ErrDivisionByZero},
		{name: "pow integer", fn: Pow, a: "2", b: "5", want: "32"},
		{name: "pow fractional positive base", fn: Pow, a: "9", b: "0.5", want: "3"},
		{name: "pow negative base fractional exponent", fn: Pow, a: "-4", b: "0.5", wantErr: ErrInvalidPower},
		{name: "pow exponent overflow", fn: Pow, a: "2", b: "100001", wantErr: ErrOverflowResult},
		{name: "percent standard", fn: Percent, a: "200", b: "10", want: "20"},
		{name: "percent decimal", fn: Percent, a: "50", b: "2.5", want: "1.25"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			aRat := mustRat(t, tc.a)
			bRat := mustRat(t, tc.b)

			got, err := tc.fn(aRat, bRat)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			wantRat := mustRat(t, tc.want)
			if got.Cmp(wantRat) != 0 {
				t.Fatalf("got %s (%s), want %s (%s)", got.RatString(), FormatRat(got, 18), wantRat.RatString(), tc.want)
			}
		})
	}
}

func TestParseRatInvalidInputs(t *testing.T) {
	invalid := []string{"", "   ", "abc", "NaN", "Inf", "+Inf", "-Inf", "1/0"}
	for _, raw := range invalid {
		t.Run("invalid_"+raw, func(t *testing.T) {
			if _, err := ParseRat(raw); err == nil {
				t.Fatalf("expected error for invalid input %q, got nil", raw)
			}
		})
	}
}

func TestSqrt(t *testing.T) {
	got, err := Sqrt(mustRat(t, "81"))
	if err != nil || got.Cmp(big.NewRat(9, 1)) != 0 {
		t.Fatalf("Sqrt(81) = (%v, %v), want (9, nil)", got, err)
	}

	zero, err := Sqrt(mustRat(t, "0"))
	if err != nil || zero.Cmp(big.NewRat(0, 1)) != 0 {
		t.Fatalf("Sqrt(0) = (%v, %v), want (0, nil)", zero, err)
	}

	_, err = Sqrt(mustRat(t, "-4"))
	if !errors.Is(err, ErrNegativeSqrt) {
		t.Fatalf("Sqrt(-4) error = %v, want %v", err, ErrNegativeSqrt)
	}
}

func TestRepeatingDecimalsAndExactRationals(t *testing.T) {
	oneThird, err := Div(mustRat(t, "1"), mustRat(t, "3"))
	if err != nil {
		t.Fatalf("Div(1, 3) unexpected error: %v", err)
	}
	if oneThird.RatString() != "1/3" {
		t.Fatalf("expected exact rational 1/3, got %s", oneThird.RatString())
	}

	tenThirds, err := Div(mustRat(t, "10"), mustRat(t, "3"))
	if err != nil {
		t.Fatalf("Div(10, 3) unexpected error: %v", err)
	}
	if tenThirds.RatString() != "10/3" {
		t.Fatalf("expected exact rational 10/3, got %s", tenThirds.RatString())
	}
	if formatted := FormatRat(tenThirds, 4); !strings.HasPrefix(formatted, "3.3333") && formatted != "10/3" {
		t.Fatalf("unexpected formatting for 10/3: %s", formatted)
	}

	// Multiplying exact rational 1/3 back by 3 recovers 1 with zero loss
	recovered, err := Mul(oneThird, mustRat(t, "3"))
	if err != nil {
		t.Fatalf("Mul(1/3, 3) unexpected error: %v", err)
	}
	if recovered.Cmp(big.NewRat(1, 1)) != 0 {
		t.Fatalf("expected exact 1 after multiplying 1/3 by 3, got %s", recovered.RatString())
	}
}
