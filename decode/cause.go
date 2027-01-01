/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package decode

import (
	"strconv"

	"github.com/andreychh/jsonkit/json"
)

// TypeError reports a mismatch between the required and actual JSON types.
// Its zero value is invalid. Use [NewTypeError].
type TypeError struct {
	expected json.Type
	actual   json.Type
}

// NewTypeError returns a type mismatch for the given valid JSON types.
func NewTypeError(expected, actual json.Type) *TypeError {
	return &TypeError{expected: expected, actual: actual}
}

// Expected returns the type required by the rule.
func (e *TypeError) Expected() json.Type { return e.expected }

// Actual returns the type of the input value.
func (e *TypeError) Actual() json.Type { return e.actual }

// Error states the required JSON type without including the actual type.
func (e *TypeError) Error() string {
	switch e.expected {
	case json.TypeObject, json.TypeArray:
		return "value must be an " + e.expected.String()
	case json.TypeString, json.TypeNumber, json.TypeBool:
		return "value must be a " + e.expected.String()
	case json.TypeNull:
		return "value must be null"
	default:
		panic("decode: invalid expected type")
	}
}

// MissingFieldError reports a required field missing from an object. Its zero
// value refers to the empty field name.
type MissingFieldError struct{ name string }

// NewMissingFieldError returns an error for the missing field named name.
func NewMissingFieldError(name string) *MissingFieldError { return &MissingFieldError{name: name} }

// Name returns the missing field's decoded name.
func (e *MissingFieldError) Name() string { return e.name }

// Error states which field the object must contain, quoting its name with
// [strconv.Quote].
func (e *MissingFieldError) Error() string {
	return "object must contain field " + strconv.Quote(e.name)
}
