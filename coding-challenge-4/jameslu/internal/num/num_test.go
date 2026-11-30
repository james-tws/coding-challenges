package num

import (
	"math"
	"testing"
)

func TestParseWhole(t *testing.T) {
	cases := []struct {
		token string
		want  int64
		whole bool
	}{
		{"1500", 1500, true},
		{"1500.0", 1500, true},
		{"1500.000", 1500, true},
		{"1.5e3", 1500, true},
		{"15E2", 1500, true},
		{"1.50e1", 15, true},
		{"100e-2", 1, true},
		{"0", 0, true},
		{"-0", 0, true},
		{"0.0", 0, true},
		{"0e-400", 0, true},
		{"-1", -1, true},
		{"-25.0", -25, true},
		{"1.5", 0, false},
		{"0.5", 0, false},
		{"1e-400", 0, false},
		{"123.456e2", 0, false},
		{"9223372036854775807", math.MaxInt64, true},
		{"9223372036854775808", math.MaxInt64, true},
		{"12345678901234567890", math.MaxInt64, true},
		{"1e400", math.MaxInt64, true},
		{"1e999999999999999999999", math.MaxInt64, true},
		{"-1e400", math.MinInt64, true},
	}
	for _, c := range cases {
		got, whole := ParseWhole(c.token)
		if whole != c.whole || (whole && got != c.want) {
			t.Errorf("ParseWhole(%q) = %d, %v; want %d, %v", c.token, got, whole, c.want, c.whole)
		}
	}
}

func TestParseWholeScaledConvertsKilogramsToGrams(t *testing.T) {
	cases := []struct {
		token string
		want  int64
		whole bool
	}{
		{"60", 60000, true},
		{"1.5", 1500, true},
		{"0.001", 1, true},
		{"0.0005", 0, false},
		{"87000", 87000000, true},
	}
	for _, c := range cases {
		got, whole := ParseWholeScaled(c.token, 3)
		if whole != c.whole || (whole && got != c.want) {
			t.Errorf("ParseWholeScaled(%q, 3) = %d, %v; want %d, %v", c.token, got, whole, c.want, c.whole)
		}
	}
}

func TestSaturatingMultiplication(t *testing.T) {
	if got := SatMul(30, 20); got != 600 {
		t.Errorf("30×20 = %d", got)
	}
	if got := SatMul(math.MaxInt64, 2); got != math.MaxInt64 {
		t.Errorf("overflow must saturate, got %d", got)
	}
	if got := SatMul(math.MaxInt64/2+1, 2); got != math.MaxInt64 {
		t.Errorf("overflow by one must saturate, got %d", got)
	}
	if got := SatMul(0, math.MaxInt64); got != 0 {
		t.Errorf("0×max = %d", got)
	}
}

func TestCeilDiv(t *testing.T) {
	cases := [][3]int64{{12000, 5, 2400}, {1100, 5, 220}, {1, 5, 1}, {0, 5, 0}, {1200, 500, 3}, {1000, 500, 2}, {math.MaxInt64, 5, math.MaxInt64/5 + 1}}
	for _, c := range cases {
		if got := CeilDiv(c[0], c[1]); got != c[2] {
			t.Errorf("CeilDiv(%d, %d) = %d, want %d", c[0], c[1], got, c[2])
		}
	}
}
