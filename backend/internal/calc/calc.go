package calc

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
)

const (
	defaultFloatPrec = 256
	maxIntExponent   = 100000
)

var (
	ErrDivisionByZero   = errors.New("cannot divide by zero")
	ErrNegativeSqrt     = errors.New("cannot calculate square root of a negative number")
	ErrInvalidPower     = errors.New("cannot raise a negative base to a fractional exponent")
	ErrInvalidNumber    = errors.New("invalid numeric string")
	ErrInvalidOperation = errors.New("unsupported operation")
	ErrOverflowResult   = errors.New("calculation result exceeded supported range")
)

// ParseRat parses a decimal, integer, or rational string (e.g. "0.1", "-12.50", "1/3")
// into an exact *big.Rat without going through binary float64.
func ParseRat(raw string) (*big.Rat, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, ErrInvalidNumber
	}

	r, ok := new(big.Rat).SetString(s)
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrInvalidNumber, raw)
	}
	return r, nil
}

func FormatRat(r *big.Rat, maxDecimals int) string {
	if r == nil {
		return "0"
	}
	if r.IsInt() {
		return r.Num().String()
	}
	if maxDecimals < 0 {
		return r.RatString()
	}
	return trimTrailingZeros(r.FloatString(maxDecimals))
}

func trimTrailingZeros(s string) string {
	if !strings.Contains(s, ".") {
		return s
	}
	s = strings.TrimRight(s, "0")
	return strings.TrimRight(s, ".")
}

func Add(a, b *big.Rat) (*big.Rat, error) {
	return new(big.Rat).Add(a, b), nil
}

func Sub(a, b *big.Rat) (*big.Rat, error) {
	return new(big.Rat).Sub(a, b), nil
}

func Mul(a, b *big.Rat) (*big.Rat, error) {
	return new(big.Rat).Mul(a, b), nil
}

func Div(a, b *big.Rat) (*big.Rat, error) {
	if b.Sign() == 0 {
		return nil, ErrDivisionByZero
	}
	return new(big.Rat).Quo(a, b), nil
}

func Percent(a, b *big.Rat) (*big.Rat, error) {
	// (a * b) / 100 in exact rational arithmetic
	prod := new(big.Rat).Mul(a, b)
	hundred := big.NewRat(100, 1)
	return new(big.Rat).Quo(prod, hundred), nil
}

func Pow(base, exp *big.Rat) (*big.Rat, error) {
	// Negative base with non-integer exponent is invalid in real/rational arithmetic
	if base.Sign() < 0 && !exp.IsInt() {
		return nil, ErrInvalidPower
	}

	if exp.IsInt() {
		if !exp.Num().IsInt64() {
			return nil, ErrOverflowResult
		}
		n := exp.Num().Int64()
		if n == 0 {
			return big.NewRat(1, 1), nil
		}

		// Guard against huge exponents causing runaway memory allocation
		if n > maxIntExponent || n < -maxIntExponent {
			return nil, ErrOverflowResult
		}

		absExp := n
		if absExp < 0 {
			if base.Sign() == 0 {
				return nil, ErrDivisionByZero
			}
			absExp = -absExp
		}

		numPow := new(big.Int).Exp(base.Num(), big.NewInt(absExp), nil)
		denPow := new(big.Int).Exp(base.Denom(), big.NewInt(absExp), nil)
		res := new(big.Rat).SetFrac(numPow, denPow)
		if n < 0 {
			res.Inv(res)
		}
		return res, nil
	}

	b64, _ := base.Float64()
	e64, _ := exp.Float64()
	val := math.Pow(b64, e64)
	if math.IsNaN(val) || math.IsInf(val, 0) {
		return nil, ErrOverflowResult
	}

	// Refine via big.Float if representable
	resRat, ok := new(big.Rat).SetString(fmt.Sprintf("%.15g", val))
	if !ok {
		return nil, ErrOverflowResult
	}
	return resRat, nil
}

func Sqrt(a *big.Rat) (*big.Rat, error) {
	if a.Sign() < 0 {
		return nil, ErrNegativeSqrt
	}
	if a.Sign() == 0 {
		return big.NewRat(0, 1), nil
	}

	// Check if numerator and denominator are exact integer squares
	numSqrt, numExact := intSqrtExact(a.Num())
	denSqrt, denExact := intSqrtExact(a.Denom())
	if numExact && denExact {
		return new(big.Rat).SetFrac(numSqrt, denSqrt), nil
	}

	// High-precision big.Float Newton's method for sqrt
	f := new(big.Float).SetPrec(defaultFloatPrec).SetRat(a)
	root := new(big.Float).SetPrec(defaultFloatPrec).Sqrt(f)
	if root.IsInf() {
		return nil, ErrOverflowResult
	}

	res := new(big.Rat)
	root.Rat(res)
	return res, nil
}

func intSqrtExact(n *big.Int) (*big.Int, bool) {
	s := new(big.Int).Sqrt(n)
	sq := new(big.Int).Mul(s, s)
	return s, sq.Cmp(n) == 0
}
