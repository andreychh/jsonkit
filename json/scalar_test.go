/*
SPDX-FileCopyrightText: 2026 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package json_test

import (
	"testing"

	"github.com/andreychh/jsonkit/json"
)

func TestNewString(t *testing.T) {
	t.Parallel()

	t.Run("preserves decoded text without interpreting escapes", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name  string
			input string
		}{
			{name: "empty", input: ""},
			{name: "literal escapes", input: "\\n\\u0041"},
			{name: "control characters", input: "\n\t"},
			{name: "decomposed character", input: "é"},
			{name: "before noncharacter block", input: "﷏"},
			{name: "after noncharacter block", input: "ﷰ"},
			{name: "replacement character", input: "�"},
			{name: "last permitted scalar", input: "􏿽"},
			{name: "supplementary character", input: "😀"},
			{name: "embedded null", input: "a\x00b"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				got, err := json.NewString(c.input)
				if err != nil {
					t.Fatalf("NewString(%q) must succeed, got error %v", c.input, err)
				}
				if got.Value() != c.input {
					t.Errorf("text must equal %q, got %q", c.input, got.Value())
				}
			})
		}
	})

	t.Run("rejects invalid UTF-8", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name  string
			input string
		}{
			{name: "invalid byte", input: "\xff"},
			{name: "incomplete sequence", input: "\xe2\x82"},
			{name: "encoded surrogate", input: "\xed\xa0\x80"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				if _, err := json.NewString(c.input); err == nil {
					t.Errorf("NewString(%q) must return an error, got nil", c.input)
				}
			})
		}
	})

	t.Run("rejects Unicode noncharacters", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name  string
			input string
		}{
			{name: "start of block", input: "\ufdd0"},
			{name: "end of block", input: "\ufdef"},
			{name: "penultimate in basic plane", input: "\ufffe"},
			{name: "last in basic plane", input: "\uffff"},
			{name: "another plane", input: "a\U0001fffez"},
			{name: "last plane", input: "\U0010ffff"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				if _, err := json.NewString(c.input); err == nil {
					t.Errorf("NewString(%q) must return an error, got nil", c.input)
				}
			})
		}
	})
}

func TestString_Value(t *testing.T) {
	t.Parallel()

	t.Run("returns empty text for the zero value", func(t *testing.T) {
		t.Parallel()
		var s json.String
		if got := s.Value(); got != "" {
			t.Errorf("text must be empty, got %q", got)
		}
	})
}

func TestBool_Value(t *testing.T) {
	t.Parallel()

	t.Run("returns false for the zero value", func(t *testing.T) {
		t.Parallel()
		var b json.Bool
		if got := b.Value(); got {
			t.Errorf("value must be false, got %t", got)
		}
	})
}

func TestString_String(t *testing.T) {
	t.Parallel()

	t.Run("quotes text as a Go string literal", func(t *testing.T) {
		t.Parallel()
		s := newString(t, "a\n\"\\\x00Я")
		const want = `"a\n\"\\\x00Я"`
		if got := s.String(); got != want {
			t.Errorf("quoted text must equal %q, got %q", want, got)
		}
	})
}

func TestBool_String(t *testing.T) {
	t.Parallel()

	t.Run("returns the JSON boolean literal", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name  string
			input bool
			want  string
		}{
			{name: "true", input: true, want: "true"},
			{name: "false", input: false, want: "false"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				if got := json.NewBool(c.input).String(); got != c.want {
					t.Errorf("literal must equal %q, got %q", c.want, got)
				}
			})
		}
	})
}

func TestNull_String(t *testing.T) {
	t.Parallel()

	t.Run("returns the null literal for the zero value", func(t *testing.T) {
		t.Parallel()
		var n json.Null
		if got := n.String(); got != "null" {
			t.Errorf("literal must equal null, got %q", got)
		}
	})
}

func TestString_Type(t *testing.T) {
	t.Parallel()

	t.Run("identifies the string variant", func(t *testing.T) {
		t.Parallel()
		var value json.Value = json.String{}
		if got := value.Type(); got != json.TypeString {
			t.Errorf("type must equal TypeString, got %d", got)
		}
	})
}

func TestBool_Type(t *testing.T) {
	t.Parallel()

	t.Run("identifies the bool variant", func(t *testing.T) {
		t.Parallel()
		var value json.Value = json.Bool{}
		if got := value.Type(); got != json.TypeBool {
			t.Errorf("type must equal TypeBool, got %d", got)
		}
	})
}

func TestNull_Type(t *testing.T) {
	t.Parallel()

	t.Run("identifies the null variant", func(t *testing.T) {
		t.Parallel()
		var value json.Value = json.Null{}
		if got := value.Type(); got != json.TypeNull {
			t.Errorf("type must equal TypeNull, got %d", got)
		}
	})
}
