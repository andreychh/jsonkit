/*
SPDX-FileCopyrightText: 2026 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package json

// Value represents one JSON value. Its variants are [Object], [Array],
// [String], [Number], [Bool] and [Null]. A Value must contain one of these
// concrete types. Pointers and nil are invalid.
//
//sumtype:decl
type Value interface {
	// Type returns the kind of this value.
	Type() Type

	// String returns diagnostic text. Each collection starts with its decimal
	// size in parentheses, followed by its contents in document order within
	// square brackets for arrays or braces for objects. Entries are separated
	// by a comma and a space. Each Go-quoted name is followed by a colon,
	// a space and the value. Nested values use their own String methods.
	// For example, an array containing true and an object with one member
	// appears as (2)[true, (1){"a": null}].
	String() string

	isValue()
}

// Type identifies a JSON value's kind. The zero value is invalid.
type Type int

const (
	// TypeObject identifies an [Object].
	TypeObject Type = iota + 1
	// TypeArray identifies an [Array].
	TypeArray
	// TypeString identifies a [String].
	TypeString
	// TypeNumber identifies a [Number].
	TypeNumber
	// TypeBool identifies a [Bool].
	TypeBool
	// TypeNull identifies a [Null].
	TypeNull
)

// String returns the JSON name of the type.
func (t Type) String() string {
	switch t {
	case TypeObject:
		return "object"
	case TypeArray:
		return "array"
	case TypeString:
		return "string"
	case TypeNumber:
		return "number"
	case TypeBool:
		return "boolean"
	case TypeNull:
		return "null"
	default:
		panic("json: invalid type")
	}
}
