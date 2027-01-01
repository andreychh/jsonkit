/*
SPDX-FileCopyrightText: 2026 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package json_test

import (
	"strings"
	"testing"

	"github.com/andreychh/jsonkit/json"
)

func TestParse(t *testing.T) {
	t.Parallel()
	const limit = 10_000

	t.Run("accepts any JSON value at the root", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name  string
			input string
			want  json.Type
		}{
			{name: "object", input: "{}", want: json.TypeObject},
			{name: "array", input: "[]", want: json.TypeArray},
			{name: "string", input: "\"\"", want: json.TypeString},
			{name: "number", input: "-0", want: json.TypeNumber},
			{name: "boolean", input: " \tfalse\r\n", want: json.TypeBool},
			{name: "null", input: "null", want: json.TypeNull},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				got, err := json.Parse([]byte(c.input))
				if err != nil {
					t.Fatalf("Parse must succeed, got error %v", err)
				}
				if got.Type() != c.want {
					t.Errorf("root type must equal %v, got %v", c.want, got.Type())
				}
			})
		}
	})

	t.Run("preserves document order and number spelling after input reuse", func(t *testing.T) {
		t.Parallel()
		data := []byte(`{"z":[true,false,null,-0,1.00E+400],"a":{"z":42}}`)
		got, err := json.Parse(data)
		if err != nil {
			t.Fatalf("Parse must succeed, got error %v", err)
		}
		clear(data)
		const want = `(2){"z": (5)[true, false, null, -0, 1.00E+400], "a": (1){"z": 42}}`
		if got.String() != want {
			t.Errorf("tree must equal %s, got %s", want, got)
		}
	})

	t.Run("decodes escapes exactly once in names and values", func(t *testing.T) {
		t.Parallel()
		got, err := json.Parse([]byte(`{"\u0061":"\uD834\uDD1E\\u0041\uFFFD"}`))
		if err != nil {
			t.Fatalf("Parse must succeed, got error %v", err)
		}
		obj, ok := got.(json.Object)
		if !ok {
			t.Fatalf("root must be an object, got %T", got)
		}
		want := newString(t, `𝄞\u0041�`)
		if value, found := obj.Lookup("a"); !found || value != want {
			t.Errorf("member a must equal %v, got (%v, %t)", want, value, found)
		}
	})

	t.Run("rejects input other than one complete JSON value", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name  string
			input string
		}{
			{name: "empty", input: ""},
			{name: "whitespace", input: " \n"},
			{name: "leading BOM", input: "\ufeff{}"},
			{name: "second value", input: "{}[]"},
			{name: "trailing garbage", input: "true!"},
			{name: "leading zero", input: "01"},
			{name: "missing value", input: `{"a":}`},
			{name: "trailing comma", input: "[1,]"},
			{name: "unfinished object", input: `[{"a":1`},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				got, err := json.Parse([]byte(c.input))
				assertParseFailure(t, got, err)
			})
		}
	})

	t.Run("rejects invalid Unicode in strings and names", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name  string
			input string
		}{
			{name: "invalid UTF-8", input: "\"\xff\""},
			{name: "high surrogate", input: `"\uD800"`},
			{name: "low surrogate", input: `{"\uDC00":0}`},
			{name: "literal noncharacter", input: "\"\ufdd0\""},
			{name: "escaped noncharacter", input: `{"\uFFFF":0}`},
			{name: "supplementary noncharacter", input: `["\uD83F\uDFFE"]`},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				got, err := json.Parse([]byte(c.input))
				assertParseFailure(t, got, err)
			})
		}
	})

	t.Run("rejects duplicate decoded names in a nested object", func(t *testing.T) {
		t.Parallel()
		got, err := json.Parse([]byte(`[{"a":0,"\u0061":1}]`))
		assertParseFailure(t, got, err)
	})

	t.Run("accepts nesting at the limit", func(t *testing.T) {
		t.Parallel()
		data := strings.Repeat("[", limit) + strings.Repeat("]", limit)
		if _, err := json.Parse([]byte(data)); err != nil {
			t.Fatalf("Parse must succeed, got error %v", err)
		}
	})

	t.Run("rejects nesting beyond the limit", func(t *testing.T) {
		t.Parallel()
		data := strings.Repeat("[", limit) + "{}" + strings.Repeat("]", limit)
		got, err := json.Parse([]byte(data))
		assertParseFailure(t, got, err)
	})
}
