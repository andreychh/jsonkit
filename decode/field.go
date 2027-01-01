/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package decode

import "github.com/andreychh/jsonkit/json"

// Required decodes a required object field. It implements [Rule]. Its zero
// value is invalid. Use [NewRequired].
type Required[T any] struct{ field Optional[T] }

// NewRequired returns a rule for the field named name. The nested rule must be
// non-nil.
func NewRequired[T any](name string, rule Rule[T]) Required[T] {
	return Required[T]{field: NewOptional(name, rule)}
}

// Decode implements [Rule.Decode]. It looks up and decodes the field as
// described by [Optional.Decode], returning the decoded value directly.
// For an absent field the error points to the object and matches
// *[MissingFieldError].
func (r Required[T]) Decode(v json.Value) (T, *Error) {
	result, err := r.field.Decode(v)
	if err != nil {
		var zero T
		return zero, err
	}
	value, present := result.Value()
	if !present {
		return value, NewError(NewMissingFieldError(r.field.name))
	}
	return value, nil
}

// Optional decodes an object field that may be absent. It implements [Rule].
// Its zero value is invalid. Use [NewOptional].
type Optional[T any] struct {
	name string
	rule Rule[T]
}

// NewOptional returns a rule for the field named name. The nested rule must be
// non-nil.
func NewOptional[T any](name string, rule Rule[T]) Optional[T] {
	return Optional[T]{name: name, rule: rule}
}

// Decode implements [Rule.Decode]. For a non-object the error
// matches *[TypeError]. It matches the decoded name exactly as in
// [json.Object.Lookup]. If the field is absent, it returns [None] without
// calling the nested rule. For a present field, including null, it applies the
// nested rule and returns [Some] of the result or prepends the field name to
// the nested failure path.
func (r Optional[T]) Decode(v json.Value) (Option[T], *Error) {
	object, ok := v.(json.Object)
	if !ok {
		return None[T](), NewError(NewTypeError(json.TypeObject, v.Type()))
	}
	field, present := object.Lookup(r.name)
	if !present {
		return None[T](), nil
	}
	result, err := r.rule.Decode(field)
	if err != nil {
		return None[T](), err.PrependKey(r.name)
	}
	return Some(result), nil
}

// Default decodes an object field with a fallback for absence. It implements
// [Rule]. Its zero value is invalid. Use [NewDefault].
type Default[T any] struct {
	field    Optional[T]
	fallback T
}

// NewDefault returns a rule for the field named name with the given fallback.
// The nested rule must be non-nil. The fallback is stored by assignment.
func NewDefault[T any](name string, rule Rule[T], fallback T) Default[T] {
	return Default[T]{field: NewOptional(name, rule), fallback: fallback}
}

// Decode implements [Rule.Decode]. It looks up and decodes the field as
// described by [Optional.Decode], returning the decoded value directly.
// It returns the fallback only when the field is absent.
func (r Default[T]) Decode(v json.Value) (T, *Error) {
	result, err := r.field.Decode(v)
	if err != nil {
		var zero T
		return zero, err
	}
	value, present := result.Value()
	if !present {
		return r.fallback, nil
	}
	return value, nil
}
