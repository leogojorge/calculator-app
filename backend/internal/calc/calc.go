package calc

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
)

const defaultFloatPrec = 256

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

// FormatRat formats a *big.Rat cleanly for JSON output:
//   - If it can be represented as a finite decimal with up to maxDecimals places without losing precision,
//     it returns the trimmed decimal string (e.g. "0.3", "10.25", "10").
//   - Otherwise (e.g. repeating decimals like 1/3), it returns the exact fraction string (e.g. "1/3").
func FormatRat(r *big.Rat, maxDecimals int) string {
	if r == nil {
		return "0"
	}
	if r.IsInt() {
		return r.Num().String()
	}
	if maxDecimals >= 0 {
		if exactStr, ok := formatExactDecimal(r, maxDecimals); ok {
			return exactStr
		}
	}
	return r.RatString()
}

// formatExactDecimal attempts to format a *big.Rat as a decimal string with up to maxDecimals places.
// the pow2 and pow5 are the exponents of 2 and 5 in the prime factorization of the denominator.
// it is a way to determine if the rational number can be exactly represented as a finite decimal.
// In a nutshell, it tries to determine if the rational number can be represented as a finite decimal with the given number of decimal places.
// if yes, it returns the fraction number as a decimal string, otherwise it returns false
// meaning the number cannot be exactly represented as a finite decimal within the given decimal places.
func formatExactDecimal(r *big.Rat, maxDecimals int) (string, bool) {
	// Check if denominator is of the form 2^k * 5^m
	den := new(big.Int).Set(r.Denom())
	pow2 := 0
	pow5 := 0

	two := big.NewInt(2)
	five := big.NewInt(5)
	zero := big.NewInt(0)
	mod := new(big.Int)

	for {
		new(big.Int).QuoRem(den, two, mod)
		if mod.Cmp(zero) != 0 {
			break
		}
		den.Quo(den, two)
		pow2++
	}
	for {
		new(big.Int).QuoRem(den, five, mod)
		if mod.Cmp(zero) != 0 {
			break
		}
		den.Quo(den, five)
		pow5++
	}

	if den.Cmp(big.NewInt(1)) != 0 {
		return "", false
	}

	neededDecimals := pow2
	if pow5 > neededDecimals {
		neededDecimals = pow5
	}
	if neededDecimals > maxDecimals {
		return "", false
	}

	s := r.FloatString(neededDecimals)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(s, "0")
		s = strings.TrimRight(s, ".")
	}
	return s, true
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
		if n > 100000 || n < -100000 {
			return nil, ErrOverflowResult
		}

		absExp := n
		if absExp < 0 {
			if base.Sign() == 0 {
				return nil, ErrDivisionByZero
			}
			absExp = -absExp
		}

		// Compute separately the power of Numerator and Denominator to keep the result exact when exponent is an integer.
		numPow := new(big.Int).Exp(base.Num(), big.NewInt(absExp), nil)
		denPow := new(big.Int).Exp(base.Denom(), big.NewInt(absExp), nil)
		res := new(big.Rat).SetFrac(numPow, denPow)
		if n < 0 {
			res.Inv(res)
		}
		return res, nil
	}

	// Non-negative base with non-integer exponent: use high-precision big.Float
	fBase := new(big.Float).SetPrec(defaultFloatPrec).SetRat(base)
	fExp := new(big.Float).SetPrec(defaultFloatPrec).SetRat(exp)

	b64, _ := fBase.Float64()
	e64, _ := fExp.Float64()
	val := math.Pow(b64, e64)
	if math.IsNaN(val) || math.IsInf(val, 0) {
		return nil, ErrOverflowResult
	}

	// try to convert the float64 result back to a rational number with limited precision
	// could be done more accurately using big.Float, but for simplicity we use float64 conversion here.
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
