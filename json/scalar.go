/*
SPDX-FileCopyrightText: 2026 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package json

import (
	"errors"
	"strconv"
	"unicode/utf8"
)

// Null represents JSON null, including in its zero value. It implements
// [Value].
type Null struct{}

// NewNull returns the JSON null value.
func NewNull() Null { return Null{} }

// Type implements [Value.Type] and returns [TypeNull].
func (Null) Type() Type { return TypeNull }

// String implements [Value.String] and returns "null".
func (Null) String() string { return "null" }

func (Null) isValue() {}

// Bool represents a JSON boolean. Its zero value is false. It implements
// [Value].
type Bool struct {
	value bool
}

// NewBool returns the JSON boolean corresponding to value.
func NewBool(value bool) Bool { return Bool{value: value} }

// Type implements [Value.Type] and returns [TypeBool].
func (Bool) Type() Type { return TypeBool }

// Value returns the underlying boolean.
func (b Bool) Value() bool { return b.value }

// String implements [Value.String] and returns "true" or "false".
func (b Bool) String() string { return strconv.FormatBool(b.value) }

func (Bool) isValue() {}

// String holds decoded UTF-8 text without Unicode noncharacters. Its zero
// value is the empty string. It implements [Value].
type String struct {
	s string
}

// NewString accepts decoded text without interpreting JSON escapes. It returns
// an error if text contains invalid UTF-8 or Unicode noncharacters.
func NewString(text string) (String, error) {
	if !utf8.ValidString(text) {
		return String{}, errors.New("string must be valid UTF-8")
	}
	for _, r := range text {
		if (0xFDD0 <= r && r <= 0xFDEF) || r&0xFFFF >= 0xFFFE {
			return String{}, errors.New("string must not contain Unicode noncharacters")
		}
	}
	return String{s: text}, nil
}

// Type implements [Value.Type] and returns [TypeString].
func (String) Type() Type { return TypeString }

// Value returns the decoded text without quotes.
func (s String) Value() string { return s.s }

// String implements [Value.String] using [strconv.Quote].
func (s String) String() string { return strconv.Quote(s.s) }

func (String) isValue() {}
