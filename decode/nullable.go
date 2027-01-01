/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package decode

import "github.com/andreychh/jsonkit/json"

// Nullable decodes JSON null as absence. It implements [Rule]. Its zero value
// is invalid. Use [NewNullable].
type Nullable[T any] struct{ rule Rule[T] }

// NewNullable returns a rule that uses rule for non-null values. The supplied
// rule must be non-nil.
func NewNullable[T any](rule Rule[T]) Nullable[T] { return Nullable[T]{rule: rule} }

// Decode implements [Rule.Decode]. It returns [None] for null without calling
// the nested rule. Otherwise it returns [Some] of the decoded value or
// propagates the nested failure with the same path.
func (r Nullable[T]) Decode(v json.Value) (Option[T], *Error) {
	if _, ok := v.(json.Null); ok {
		return None[T](), nil
	}
	result, err := r.rule.Decode(v)
	if err != nil {
		return None[T](), err
	}
	return Some(result), nil
}
