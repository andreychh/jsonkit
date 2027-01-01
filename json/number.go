/*
SPDX-FileCopyrightText: 2026 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package json

import (
	"errors"
	"math"
	"regexp"
	"strconv"
)

// TODO: Compare the current raw spelling with a structured Number that
// stores the sign, integer digits, optional fractional digits and an optional
// Exponent (sign and digits). Try replacing Raw with these methods while
// keeping String for display.
//
//	HasMinusSign() bool
//	Integer() string
//	Fraction() (string, bool)
//	Exponent() (Exponent, bool)
//
// Test whether normalizing 1E+02 to 1e2 while preserving -0 and 1.00 works for
// decoders. Compare memory use, parsing, formatting and float64 conversion.

// Number preserves a single JSON number's spelling without whitespace.
// Its zero value is invalid. The spelling need not fit a Go numeric type.
// It implements [Value].
type Number struct {
	raw string
}

var numberSyntax = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)

// NewNumber preserves raw exactly. It returns an error unless raw is a single
// JSON number without surrounding whitespace.
func NewNumber(raw string) (Number, error) {
	if !numberSyntax.MatchString(raw) {
		return Number{}, errors.New("number must follow the JSON number grammar")
	}
	return Number{raw: raw}, nil
}

// NewInt64 returns n in decimal integer notation without a fraction or
// exponent.
func NewInt64(n int64) Number { return Number{raw: strconv.FormatInt(n, 10)} }

// NewUint64 returns n in decimal integer notation without a fraction or
// exponent.
func NewUint64(n uint64) Number { return Number{raw: strconv.FormatUint(n, 10)} }

// NewFloat64 returns a JSON number that rounds back to n as a float64,
// preserving the sign of zero. It returns an error for NaN and infinities.
func NewFloat64(n float64) (Number, error) {
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return Number{}, errors.New("number must be finite")
	}
	return Number{raw: strconv.FormatFloat(n, 'g', -1, 64)}, nil
}

// Type implements [Value.Type] and returns [TypeNumber].
func (Number) Type() Type { return TypeNumber }

// Raw returns the JSON number's spelling without normalization.
func (n Number) Raw() string { return n.raw }

// String implements [Value.String] and returns the original spelling.
func (n Number) String() string { return n.raw }

func (Number) isValue() {}
