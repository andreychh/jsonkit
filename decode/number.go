/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package decode

import (
	"errors"
	"strconv"

	"github.com/andreychh/jsonkit/json"
)

// ErrInt64 indicates that a JSON number cannot be decoded by [Int64].
var ErrInt64 = errors.New("value must be a decimal integer in the int64 range")

// Int64 decodes a JSON number as int64. It implements [Rule] and is ready to
// use in its zero value.
type Int64 struct{}

// NewInt64 returns an int64 rule.
func NewInt64() Int64 { return Int64{} }

// Decode implements [Rule.Decode]. It accepts a base-10 integer spelling in
// the int64 range, including -0. It rejects fractions and exponents. The error
// matches *[TypeError] for non-numbers and [ErrInt64] for rejected numbers.
func (Int64) Decode(v json.Value) (int64, *Error) {
	number, ok := v.(json.Number)
	if !ok {
		return 0, NewError(NewTypeError(json.TypeNumber, v.Type()))
	}
	value, err := strconv.ParseInt(number.Raw(), 10, 64)
	if err != nil {
		return 0, NewError(ErrInt64)
	}
	return value, nil
}

// ErrUint64 indicates that a JSON number cannot be decoded by [Uint64].
var ErrUint64 = errors.New("value must be a decimal integer without a minus sign in the uint64 range")

// Uint64 decodes a JSON number as uint64. It implements [Rule] and is ready to
// use in its zero value.
type Uint64 struct{}

// NewUint64 returns a uint64 rule.
func NewUint64() Uint64 { return Uint64{} }

// Decode implements [Rule.Decode]. It accepts a base-10 integer spelling
// in the uint64 range. It rejects a minus sign (even for -0), fractions and
// exponents. The error matches *[TypeError] for non-numbers and [ErrUint64]
// for rejected numbers.
func (Uint64) Decode(v json.Value) (uint64, *Error) {
	number, ok := v.(json.Number)
	if !ok {
		return 0, NewError(NewTypeError(json.TypeNumber, v.Type()))
	}
	value, err := strconv.ParseUint(number.Raw(), 10, 64)
	if err != nil {
		return 0, NewError(ErrUint64)
	}
	return value, nil
}

// ErrFloat64 indicates that a JSON number cannot be decoded by [Float64].
var ErrFloat64 = errors.New("value must be a number that rounds to a finite float64")

// Float64 decodes a JSON number as float64. It implements [Rule] and is ready
// to use in its zero value.
type Float64 struct{}

// NewFloat64 returns a float64 rule.
func NewFloat64() Float64 { return Float64{} }

// Decode implements [Rule.Decode]. It accepts a JSON number in any notation
// using [strconv.ParseFloat] with bit size 64, including its rounding and
// signed zero behavior. The error matches *[TypeError] for non-numbers and
// [ErrFloat64] for a conversion error.
func (Float64) Decode(v json.Value) (float64, *Error) {
	number, ok := v.(json.Number)
	if !ok {
		return 0, NewError(NewTypeError(json.TypeNumber, v.Type()))
	}
	value, err := strconv.ParseFloat(number.Raw(), 64)
	if err != nil {
		return 0, NewError(ErrFloat64)
	}
	return value, nil
}
