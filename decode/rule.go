/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package decode

import "github.com/andreychh/jsonkit/json"

// Rule decodes a JSON value into a Go value of type T.
type Rule[T any] interface {
	// Decode returns the decoded value and nil on success. On failure it stops
	// at the first error. Use the result of type T only on success.
	//
	// The error path is relative to v and must identify an existing value as
	// described by [Error]. When propagating a nested failure, prepend the
	// path from v to the nested input. The resulting error must match the
	// targets that the nested cause matches under [errors.Is] and [errors.As].
	Decode(v json.Value) (T, *Error)
}
