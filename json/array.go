/*
SPDX-FileCopyrightText: 2026 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package json

import (
	"iter"
	"slices"
)

// Array holds JSON values in document order. Its zero value is empty.
// It implements [Value].
type Array struct {
	values []Value
}

// NewArray copies the supplied valid values in argument order.
func NewArray(values ...Value) Array { return Array{values: slices.Clone(values)} }

// Type implements [Value.Type] and returns [TypeArray].
func (Array) Type() Type { return TypeArray }

// Len returns the number of elements.
func (a Array) Len() int { return len(a.values) }

// At returns the element at zero-based index i and reports whether it exists.
// It reports false for negative indices and indices at or beyond [Array.Len].
func (a Array) At(i int) (Value, bool) {
	if i < 0 || i >= len(a.values) {
		return nil, false
	}
	return a.values[i], true
}

// All yields zero-based indices and values in document order.
func (a Array) All() iter.Seq2[int, Value] { return slices.All(a.values) }

// String implements [Value.String] for an array.
func (a Array) String() string { return display(a) }

func (Array) isValue() {}
