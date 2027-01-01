/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package decode_test

import (
	"errors"
	"math"
	"testing"

	"github.com/andreychh/jsonkit/decode"
	"github.com/andreychh/jsonkit/json"
)

func TestInt64_Decode(t *testing.T) {
	t.Parallel()

	t.Run("decodes accepted numbers as int64", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			raw  string
			want int64
		}{
			{name: "minimum", raw: `-9223372036854775808`, want: math.MinInt64},
			{name: "negative zero", raw: `-0`, want: 0},
			{name: "zero", raw: `0`, want: 0},
			{name: "maximum", raw: `9223372036854775807`, want: math.MaxInt64},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				var rule decode.Rule[int64] = decode.Int64{}
				got, err := rule.Decode(parse(t, c.raw))
				if err != nil {
					t.Fatalf("Decode must succeed, got error %v", err)
				}
				if got != c.want {
					t.Errorf("decoded value must equal %v, got %v", c.want, got)
				}
			})
		}
	})

	t.Run("reports a type mismatch for a different JSON type", func(t *testing.T) {
		t.Parallel()
		_, err := decode.NewInt64().Decode(parse(t, `"1"`))
		assertTypeError(t, err, "$", json.TypeNumber, json.TypeString)
	})

	t.Run("reports ErrInt64 for numbers outside the accepted syntax or range", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			raw  string
		}{
			{name: "below minimum", raw: "-9223372036854775809"},
			{name: "above maximum", raw: "9223372036854775808"},
			{name: "fraction", raw: "0.0"},
			{name: "exponent", raw: "42E0"},
			{name: "fraction and exponent", raw: "4.2e1"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				_, err := decode.NewInt64().Decode(parse(t, c.raw))
				assertPath(t, err, "$")
				if !errors.Is(err, decode.ErrInt64) {
					t.Errorf("error must match ErrInt64, got %v", err)
				}
			})
		}
	})
}

func TestUint64_Decode(t *testing.T) {
	t.Parallel()

	t.Run("decodes accepted numbers as uint64", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			raw  string
			want uint64
		}{
			{name: "zero", raw: `0`, want: 0},
			{name: "maximum", raw: `18446744073709551615`, want: math.MaxUint64},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				var rule decode.Rule[uint64] = decode.Uint64{}
				got, err := rule.Decode(parse(t, c.raw))
				if err != nil {
					t.Fatalf("Decode must succeed, got error %v", err)
				}
				if got != c.want {
					t.Errorf("decoded value must equal %v, got %v", c.want, got)
				}
			})
		}
	})

	t.Run("reports a type mismatch for a different JSON type", func(t *testing.T) {
		t.Parallel()
		_, err := decode.NewUint64().Decode(parse(t, `"1"`))
		assertTypeError(t, err, "$", json.TypeNumber, json.TypeString)
	})

	t.Run("reports ErrUint64 for numbers outside the accepted syntax or range", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			raw  string
		}{
			{name: "negative", raw: "-1"},
			{name: "negative zero", raw: "-0"},
			{name: "above maximum", raw: "18446744073709551616"},
			{name: "fraction", raw: "42.0"},
			{name: "exponent", raw: "42e0"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				_, err := decode.NewUint64().Decode(parse(t, c.raw))
				assertPath(t, err, "$")
				if !errors.Is(err, decode.ErrUint64) {
					t.Errorf("error must match ErrUint64, got %v", err)
				}
			})
		}
	})
}

func TestFloat64_Decode(t *testing.T) {
	t.Parallel()

	t.Run("decodes accepted numbers as float64", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			raw  string
			want float64
		}{
			{name: "zero", raw: `0`, want: 0},
			{name: "negative zero", raw: `-0`, want: math.Copysign(0, -1)},
			{name: "integer", raw: `42`, want: 42},
			{name: "fraction", raw: `0.1`, want: 0.1},
			{name: "exponent", raw: `4.2E+1`, want: 42},
			{name: "rounded integer", raw: `9007199254740993`, want: 9007199254740992},
			{name: "largest finite", raw: `1.7976931348623157e308`, want: math.MaxFloat64},
			{name: "smallest positive", raw: `5e-324`, want: math.SmallestNonzeroFloat64},
			{name: "underflow", raw: `1e-500`, want: 0},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				var rule decode.Rule[float64] = decode.Float64{}
				got, err := rule.Decode(parse(t, c.raw))
				if err != nil {
					t.Fatalf("Decode must succeed, got error %v", err)
				}
				if got != c.want || math.Signbit(got) != math.Signbit(c.want) {
					t.Errorf("decoded value must equal %v, got %v", c.want, got)
				}
			})
		}
	})

	t.Run("reports a type mismatch for a different JSON type", func(t *testing.T) {
		t.Parallel()
		_, err := decode.NewFloat64().Decode(parse(t, `"1"`))
		assertTypeError(t, err, "$", json.TypeNumber, json.TypeString)
	})

	t.Run("reports ErrFloat64 for numbers outside the accepted range", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			raw  string
		}{
			{name: "positive overflow", raw: "1e309"},
			{name: "negative overflow", raw: "-1e309"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				_, err := decode.NewFloat64().Decode(parse(t, c.raw))
				assertPath(t, err, "$")
				if !errors.Is(err, decode.ErrFloat64) {
					t.Errorf("error must match ErrFloat64, got %v", err)
				}
			})
		}
	})
}
