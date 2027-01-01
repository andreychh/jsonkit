/*
SPDX-FileCopyrightText: 2026 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package json_test

import (
	"math"
	"strconv"
	"testing"

	"github.com/andreychh/jsonkit/json"
)

func TestNewNumber(t *testing.T) {
	t.Parallel()

	t.Run("preserves the spelling of a JSON number", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			raw  string
		}{
			{name: "zero", raw: "0"},
			{name: "negative zero", raw: "-0"},
			{name: "integer beyond uint64", raw: "18446744073709551616"},
			{name: "fraction", raw: "-0.0100"},
			{name: "positive exponent", raw: "4.20E+001"},
			{name: "negative exponent", raw: "2e-7"},
			{name: "overflowing float", raw: "1e400"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				n, err := json.NewNumber(c.raw)
				if err != nil {
					t.Fatalf("NewNumber(%q) must succeed, got error %v", c.raw, err)
				}
				if got := n.Raw(); got != c.raw {
					t.Errorf("raw spelling must equal %q, got %q", c.raw, got)
				}
			})
		}
	})

	t.Run("rejects input outside the JSON number grammar", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			raw  string
		}{
			{name: "empty", raw: ""},
			{name: "minus only", raw: "-"},
			{name: "leading plus", raw: "+1"},
			{name: "leading zero", raw: "01"},
			{name: "negative leading zero", raw: "-01"},
			{name: "missing integer", raw: ".5"},
			{name: "missing fraction", raw: "1."},
			{name: "empty fraction before exponent", raw: "1.e2"},
			{name: "missing exponent", raw: "1e"},
			{name: "sign without exponent", raw: "1E-"},
			{name: "repeated exponent", raw: "1e2e3"},
			{name: "initial space", raw: " 1"},
			{name: "final newline", raw: "1\n"},
			{name: "non-ASCII digit", raw: "１"},
			{name: "hexadecimal", raw: "0x10"},
			{name: "nonfinite", raw: "NaN"},
			{name: "multiple values", raw: "1 2"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				if _, err := json.NewNumber(c.raw); err == nil {
					t.Errorf("NewNumber(%q) must return an error, got nil", c.raw)
				}
			})
		}
	})
}

func TestNewInt64(t *testing.T) {
	t.Parallel()

	t.Run("uses decimal integer notation", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name  string
			input int64
			want  string
		}{
			{name: "minimum", input: math.MinInt64, want: "-9223372036854775808"},
			{name: "zero", input: 0, want: "0"},
			{name: "maximum", input: math.MaxInt64, want: "9223372036854775807"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				got := json.NewInt64(c.input).Raw()
				if got != c.want {
					t.Errorf("integer spelling must equal %q, got %q", c.want, got)
				}
			})
		}
	})
}

func TestNewUint64(t *testing.T) {
	t.Parallel()

	t.Run("uses decimal integer notation", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name  string
			input uint64
			want  string
		}{
			{name: "zero", input: 0, want: "0"},
			{name: "positive", input: 123, want: "123"},
			{name: "maximum", input: math.MaxUint64, want: "18446744073709551615"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				got := json.NewUint64(c.input).Raw()
				if got != c.want {
					t.Errorf("integer spelling must equal %q, got %q", c.want, got)
				}
			})
		}
	})
}

func TestNewFloat64(t *testing.T) {
	t.Parallel()

	t.Run("round-trips finite values including the sign of zero", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name  string
			input float64
		}{
			{name: "zero", input: 0},
			{name: "negative zero", input: math.Copysign(0, -1)},
			{name: "fraction", input: -0.125},
			{name: "next value above one", input: math.Nextafter(1, 2)},
			{name: "smallest positive", input: math.SmallestNonzeroFloat64},
			{name: "maximum", input: math.MaxFloat64},
			{name: "minimum", input: -math.MaxFloat64},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				number, err := json.NewFloat64(c.input)
				if err != nil {
					t.Fatalf("NewFloat64(%g) must succeed, got error %v", c.input, err)
				}
				if _, err := json.NewNumber(number.Raw()); err != nil {
					t.Fatalf("spelling %q must be a JSON number, got error %v", number.Raw(), err)
				}
				got, err := strconv.ParseFloat(number.Raw(), 64)
				if err != nil {
					t.Fatalf("parsing %q must succeed, got error %v", number.Raw(), err)
				}
				if math.Float64bits(got) != math.Float64bits(c.input) {
					t.Errorf("parsed value must equal %g, got %g", c.input, got)
				}
			})
		}
	})

	t.Run("rejects nonfinite values", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name  string
			input float64
		}{
			{name: "positive infinity", input: math.Inf(1)},
			{name: "negative infinity", input: math.Inf(-1)},
			{name: "not a number", input: math.NaN()},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				if _, err := json.NewFloat64(c.input); err == nil {
					t.Errorf("NewFloat64(%g) must return an error, got nil", c.input)
				}
			})
		}
	})
}

func TestNumber_String(t *testing.T) {
	t.Parallel()

	t.Run("returns the original spelling", func(t *testing.T) {
		t.Parallel()
		n, err := json.NewNumber("1.00E+02")
		if err != nil {
			t.Fatalf("NewNumber must succeed, got error %v", err)
		}
		if got := n.String(); got != "1.00E+02" {
			t.Errorf("spelling must equal 1.00E+02, got %q", got)
		}
	})
}

func TestNumber_Type(t *testing.T) {
	t.Parallel()

	t.Run("identifies the number variant", func(t *testing.T) {
		t.Parallel()
		var value json.Value = json.NewInt64(1)
		if got := value.Type(); got != json.TypeNumber {
			t.Errorf("type must equal TypeNumber, got %d", got)
		}
	})
}
