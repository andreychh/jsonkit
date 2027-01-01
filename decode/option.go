/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package decode

// Option represents a value that may be absent. Its zero value is absent.
type Option[T any] struct {
	value   T
	present bool
}

// Some returns a present value, even if value is the zero value of T.
func Some[T any](value T) Option[T] { return Option[T]{value: value, present: true} }

// None returns an absent value of type T.
func None[T any]() Option[T] {
	var zero T
	return Option[T]{
		value:   zero,
		present: false,
	}
}

// Value returns the value and reports whether it is present. If absent,
// it returns the zero value of T and false.
func (o Option[T]) Value() (T, bool) { return o.value, o.present }

// Pointer returns a pointer to a shallow copy of the value, or nil if absent.
func (o Option[T]) Pointer() *T {
	if !o.present {
		return nil
	}
	return &o.value
}
