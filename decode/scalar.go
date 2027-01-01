/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package decode

import "github.com/andreychh/jsonkit/json"

// String decodes a JSON string. It implements [Rule] and is ready to use in
// its zero value.
type String struct{}

// NewString returns a string rule.
func NewString() String { return String{} }

// Decode implements [Rule.Decode]. It returns the decoded text. For any other
// JSON type, the error matches *[TypeError].
func (String) Decode(v json.Value) (string, *Error) {
	value, ok := v.(json.String)
	if !ok {
		return "", NewError(NewTypeError(json.TypeString, v.Type()))
	}
	return value.Value(), nil
}

// Bool decodes a JSON boolean. It implements [Rule] and is ready to use in its
// zero value.
type Bool struct{}

// NewBool returns a boolean rule.
func NewBool() Bool { return Bool{} }

// Decode implements [Rule.Decode]. It returns the boolean value. For any other
// JSON type, the error matches *[TypeError].
func (Bool) Decode(v json.Value) (bool, *Error) {
	value, ok := v.(json.Bool)
	if !ok {
		return false, NewError(NewTypeError(json.TypeBool, v.Type()))
	}
	return value.Value(), nil
}
