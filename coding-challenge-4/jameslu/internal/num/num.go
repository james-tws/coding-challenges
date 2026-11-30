// Package num reads JSON number tokens exactly and does saturating integer
// arithmetic, so no value ever goes through floating point (README 2.2.4).
package num

import "math"

// ParseWhole reads a JSON number token. whole is true when its exact value is
// an integer: "1500", "1500.0" and "1.5e3" are all 1500 (I-02). Values beyond
// int64 saturate to math.MaxInt64 or math.MinInt64.
func ParseWhole(token string) (v int64, whole bool) {
	return ParseWholeScaled(token, 0)
}

// ParseWholeScaled reads token × 10^scale exactly, for example kilograms to
// grams with scale 3. whole is false when the scaled value has a fraction.
func ParseWholeScaled(token string, scale int) (v int64, whole bool) {
	s := token
	neg := false
	if len(s) > 0 && (s[0] == '-' || s[0] == '+') {
		neg = s[0] == '-'
		s = s[1:]
	}
	mantissa, exp := s, 0
	for i := 0; i < len(s); i++ {
		if s[i] == 'e' || s[i] == 'E' {
			mantissa = s[:i]
			var ok bool
			if exp, ok = parseExponent(s[i+1:]); !ok {
				return 0, false
			}
			break
		}
	}
	intPart, frac := mantissa, ""
	for i := 0; i < len(mantissa); i++ {
		if mantissa[i] == '.' {
			intPart, frac = mantissa[:i], mantissa[i+1:]
			break
		}
	}
	digits := intPart + frac
	if digits == "" || !allDigits(digits) {
		return 0, false
	}
	shift := exp + scale - len(frac) // value = digits × 10^shift

	// Strip leading and trailing zeros.
	start := 0
	for start < len(digits) && digits[start] == '0' {
		start++
	}
	digits = digits[start:]
	if digits == "" {
		return 0, true
	}
	end := len(digits)
	for digits[end-1] == '0' {
		end--
		shift++
	}
	digits = digits[:end]
	if shift < 0 {
		return 0, false // a fraction remains
	}

	limit := uint64(math.MaxInt64)
	if neg {
		limit++ // |MinInt64|
	}
	var u uint64
	saturated := len(digits)+shift > 19
	for i := 0; i < len(digits) && !saturated; i++ {
		d := uint64(digits[i] - '0')
		if u > (limit-d)/10 {
			saturated = true
		}
		u = u*10 + d
	}
	for i := 0; i < shift && !saturated; i++ {
		if u > limit/10 {
			saturated = true
		}
		u *= 10
	}
	if saturated {
		u = limit
	}
	if neg {
		if u == uint64(math.MaxInt64)+1 {
			return math.MinInt64, true
		}
		return -int64(u), true
	}
	return int64(u), true
}

// parseExponent reads a signed decimal exponent, clamped far beyond any
// int64 so that huge exponents saturate instead of overflowing.
func parseExponent(s string) (int, bool) {
	neg := false
	if len(s) > 0 && (s[0] == '-' || s[0] == '+') {
		neg = s[0] == '-'
		s = s[1:]
	}
	if s == "" || !allDigits(s) {
		return 0, false
	}
	const clamp = 1 << 20
	e := 0
	for i := 0; i < len(s); i++ {
		e = e*10 + int(s[i]-'0')
		if e > clamp {
			e = clamp
		}
	}
	if neg {
		e = -e
	}
	return e, true
}

func allDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// SatMul multiplies two non-negative numbers, saturating at math.MaxInt64.
func SatMul(a, b int64) int64 {
	if a == 0 || b == 0 {
		return 0
	}
	if a > math.MaxInt64/b {
		return math.MaxInt64
	}
	return a * b
}

// CeilDiv divides a non-negative a by a positive b, rounding up.
func CeilDiv(a, b int64) int64 {
	q := a / b
	if a%b != 0 {
		q++
	}
	return q
}
