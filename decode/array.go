/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package decode

import "github.com/andreychh/jsonkit/json"

// Array decodes the elements of a JSON array. It implements [Rule]. Its zero
// value is invalid. Use [NewArray].
type Array[T any] struct{ rule Rule[T] }

// NewArray returns an array rule that applies rule to each element. The
// supplied rule must be non-nil.
func NewArray[T any](rule Rule[T]) Array[T] { return Array[T]{rule: rule} }

// Decode implements [Rule.Decode]. It returns the decoded elements in document
// order. For a non-array the error matches *[TypeError]. It visits elements
// in order and stops at the first failure, prepending the failing index to the
// nested error path.
func (r Array[T]) Decode(v json.Value) ([]T, *Error) {
	array, ok := v.(json.Array)
	if !ok {
		return nil, NewError(NewTypeError(json.TypeArray, v.Type()))
	}
	result := make([]T, array.Len())
	for index, element := range array.All() {
		value, err := r.rule.Decode(element)
		if err != nil {
			return nil, err.PrependIndex(index)
		}
		result[index] = value
	}
	return result, nil
}
