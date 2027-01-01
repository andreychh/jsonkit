/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package decode

import "github.com/andreychh/jsonkit/json"

// Transform converts a decoded value of type T to U. It implements [Rule].
// Its zero value is invalid. Use [NewTransform].
type Transform[T, U any] struct {
	rule    Rule[T]
	convert func(T) (U, error)
}

// NewTransform returns a rule that applies convert after rule succeeds.
// Both rule and convert must be non-nil.
func NewTransform[T, U any](rule Rule[T], convert func(T) (U, error)) Transform[T, U] {
	return Transform[T, U]{rule: rule, convert: convert}
}

// Decode implements [Rule.Decode]. If the nested rule fails, Decode preserves
// the error path and skips convert. Otherwise Decode returns the converted
// value or returns an error at the root of v that matches the conversion
// error.
func (r Transform[T, U]) Decode(v json.Value) (U, *Error) {
	value, err := r.rule.Decode(v)
	if err != nil {
		var zero U
		return zero, err
	}
	result, cause := r.convert(value)
	if cause != nil {
		var zero U
		return zero, NewError(cause)
	}
	return result, nil
}
