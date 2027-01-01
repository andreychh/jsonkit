/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package json_test

import (
	"testing"

	"github.com/andreychh/jsonkit/json"
)

func TestPath_AppendKey(t *testing.T) {
	t.Parallel()

	t.Run("adds the key at the end without changing the original path", func(t *testing.T) {
		t.Parallel()
		path := json.NewPath().AppendIndex(3)
		result := path.AppendKey("0")
		assertJSONPath(t, path, "$[3]")
		assertJSONPath(t, result, "$[3]['0']")
	})

	t.Run("keeps paths with a common prefix independent", func(t *testing.T) {
		t.Parallel()
		base := json.NewPath().AppendKey("orders").AppendIndex(0).AppendKey("customer")
		name := base.AppendKey("name")
		email := base.AppendKey("email")
		assertJSONPath(t, base, "$['orders'][0]['customer']")
		assertJSONPath(t, name, "$['orders'][0]['customer']['name']")
		assertJSONPath(t, email, "$['orders'][0]['customer']['email']")
	})

	t.Run("panics for keys rejected by NewString", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			key  string
		}{
			{name: "invalid UTF-8", key: "\xff"},
			{name: "noncharacter", key: "\ufdd0"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				defer assertPathPanic(t)
				json.NewPath().AppendKey(c.key)
			})
		}
	})
}

func TestPath_AppendIndex(t *testing.T) {
	t.Parallel()

	t.Run("adds the index at the end without changing the original path", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name  string
			index int64
			want  string
		}{
			{name: "first element", index: 0, want: "$['a'][0]"},
			{name: "later element", index: 1, want: "$['a'][1]"},
			{name: "largest index", index: 1<<53 - 1, want: "$['a'][9007199254740991]"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				path := json.NewPath().AppendKey("a")
				result := path.AppendIndex(pathIndex(t, c.index))
				assertJSONPath(t, path, "$['a']")
				assertJSONPath(t, result, c.want)
			})
		}
	})

	t.Run("panics for indices outside the JSONPath range", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name  string
			index int64
		}{
			{name: "negative index", index: -1},
			{name: "above the maximum", index: 1 << 53},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				index := pathIndex(t, c.index)
				defer assertPathPanic(t)
				json.NewPath().AppendIndex(index)
			})
		}
	})
}

func TestPath_PrependKey(t *testing.T) {
	t.Parallel()

	t.Run("adds the key at the start without changing the original path", func(t *testing.T) {
		t.Parallel()
		path := json.NewPath().AppendIndex(3)
		result := path.PrependKey("0")
		assertJSONPath(t, path, "$[3]")
		assertJSONPath(t, result, "$['0'][3]")
	})

	t.Run("panics for keys rejected by NewString", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			key  string
		}{
			{name: "invalid UTF-8", key: "\xff"},
			{name: "noncharacter", key: "\ufdd0"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				defer assertPathPanic(t)
				json.NewPath().PrependKey(c.key)
			})
		}
	})
}

func TestPath_PrependIndex(t *testing.T) {
	t.Parallel()

	t.Run("adds the index at the start without changing the original path", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name  string
			index int64
			want  string
		}{
			{name: "first element", index: 0, want: "$[0]['a']"},
			{name: "later element", index: 1, want: "$[1]['a']"},
			{name: "largest index", index: 1<<53 - 1, want: "$[9007199254740991]['a']"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				path := json.NewPath().AppendKey("a")
				result := path.PrependIndex(pathIndex(t, c.index))
				assertJSONPath(t, path, "$['a']")
				assertJSONPath(t, result, c.want)
			})
		}
	})

	t.Run("panics for indices outside the JSONPath range", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name  string
			index int64
		}{
			{name: "negative index", index: -1},
			{name: "above the maximum", index: 1 << 53},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				index := pathIndex(t, c.index)
				defer assertPathPanic(t)
				json.NewPath().PrependIndex(index)
			})
		}
	})
}

func TestPath_JSONPath(t *testing.T) {
	t.Parallel()

	t.Run("uses normalized JSONPath syntax", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			path json.Path
			want string
		}{
			{
				name: "root",
				path: json.NewPath(),
				want: "$",
			},
			{
				name: "zero value",
				path: json.Path{},
				want: "$",
			},
			{
				name: "nested value",
				path: json.NewPath().AppendIndex(12).PrependKey("items").AppendKey("price"),
				want: "$['items'][12]['price']",
			},
			{
				name: "empty key",
				path: json.NewPath().AppendKey(""),
				want: "$['']",
			},
			{
				name: "key resembling an index",
				path: json.NewPath().AppendKey("[0]"),
				want: "$['[0]']",
			},
			{
				name: "key resembling a nested path",
				path: json.NewPath().AppendKey("a.b"),
				want: "$['a.b']",
			},
			{
				name: "quotes and slashes",
				path: json.NewPath().AppendKey("'\"\\/"),
				want: "$['\\'\"\\\\/']",
			},
			{
				name: "short escapes",
				path: json.NewPath().AppendKey("\b\t\n\f\r"),
				want: "$['\\b\\t\\n\\f\\r']",
			},
			{
				name: "other controls",
				path: json.NewPath().AppendKey("\x00\x07\x0b\x0e\x1f"),
				want: "$['\\u0000\\u0007\\u000b\\u000e\\u001f']",
			},
			{
				name: "literal characters",
				path: json.NewPath().AppendKey(" Я.😀[]~\x7f"),
				want: "$[' Я.😀[]~\x7f']",
			},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				if got := c.path.JSONPath(); got != c.want {
					t.Errorf("JSONPath must equal %q, got %q", c.want, got)
				}
			})
		}
	})
}

func TestPath_Pointer(t *testing.T) {
	t.Parallel()

	t.Run("uses JSON Pointer syntax", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			path json.Path
			want string
		}{
			{
				name: "root",
				path: json.NewPath(),
				want: "",
			},
			{
				name: "zero value",
				path: json.Path{},
				want: "",
			},
			{
				name: "empty key",
				path: json.NewPath().AppendKey(""),
				want: "/",
			},
			{
				name: "nested value",
				path: json.NewPath().PrependKey("price").PrependIndex(12).PrependKey("items"),
				want: "/items/12/price",
			},
			{
				name: "numeric key and index",
				path: json.NewPath().AppendKey("0").AppendIndex(0),
				want: "/0/0",
			},
			{
				name: "slashes and tildes",
				path: json.NewPath().AppendKey("a/~1~/"),
				want: "/a~1~01~0~1",
			},
			{
				name: "literal characters",
				path: json.NewPath().AppendKey(" Я😀\n\x00%#'\\"),
				want: "/ Я😀\n\x00%#'\\",
			},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				if got := c.path.Pointer(); got != c.want {
					t.Errorf("pointer must equal %q, got %q", c.want, got)
				}
			})
		}
	})
}
