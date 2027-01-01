/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package decode

import "github.com/andreychh/jsonkit/json"

// Error represents a decoding failure at a JSON value. Its zero value is
// invalid. Use [NewError] to construct an Error.
//
// The caller must ensure that the path identifies an existing value
// unambiguously in the part of the document examined so far. For a missing
// field, the path identifies the containing object and the cause names the
// field.
type Error struct {
	path  json.Path
	cause error
}

// NewError returns an error at the root of the value being decoded. It panics
// if cause is nil.
func NewError(cause error) *Error {
	if cause == nil {
		panic("decode: nil cause")
	}
	return &Error{path: json.NewPath(), cause: cause}
}

// Path returns the location of the value where decoding failed.
func (e *Error) Path() json.Path { return e.path }

// Unwrap returns the original cause passed to [NewError].
func (e *Error) Unwrap() error { return e.cause }

// Error returns the normalized JSONPath followed by ": " and the cause's
// message.
func (e *Error) Error() string { return e.path.JSONPath() + ": " + e.cause.Error() }

// PrependKey returns a new error with key prepended to the path and
// the same cause, leaving e unchanged. It panics as described by
// [json.Path.PrependKey].
func (e *Error) PrependKey(key string) *Error {
	return &Error{path: e.path.PrependKey(key), cause: e.cause}
}

// PrependIndex returns a new error with index prepended to the path
// and the same cause, leaving e unchanged. It panics as described by
// [json.Path.PrependIndex].
func (e *Error) PrependIndex(index int) *Error {
	return &Error{path: e.path.PrependIndex(index), cause: e.cause}
}
