/*
SPDX-FileCopyrightText: 2026 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package json_test

import (
	"testing"

	"github.com/andreychh/jsonkit/json"
)

func TestNewArray(t *testing.T) {
	t.Parallel()

	t.Run("copies the input values", func(t *testing.T) {
		t.Parallel()
		input := []json.Value{json.NewBool(true), json.NewNull()}
		a := json.NewArray(input...)
		input[1] = json.NewBool(false)
		got, ok := a.At(1)
		if !ok || got != json.NewNull() {
			t.Errorf("second element must remain null, got (%v, %t)", got, ok)
		}
	})
}

func TestArray_Len(t *testing.T) {
	t.Parallel()

	t.Run("returns the number of entries", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name  string
			input json.Array
			want  int
		}{
			{
				name:  "zero value",
				input: json.Array{},
				want:  0,
			},
			{
				name:  "empty input",
				input: json.NewArray(),
				want:  0,
			},
			{
				name:  "three entries",
				input: json.NewArray(json.NewBool(true), json.NewNull(), json.NewInt64(8)),
				want:  3,
			},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				if got := c.input.Len(); got != c.want {
					t.Errorf("length must equal %d, got %d", c.want, got)
				}
			})
		}
	})
}

func TestArray_At(t *testing.T) {
	t.Parallel()

	t.Run("returns the element at each zero-based index", func(t *testing.T) {
		t.Parallel()
		input := json.NewArray(json.NewBool(true), json.NewNull(), json.NewInt64(8))
		cases := []struct {
			name string
			key  int
			want json.Value
		}{
			{name: "first", key: 0, want: json.NewBool(true)},
			{name: "explicit null", key: 1, want: json.NewNull()},
			{name: "last", key: 2, want: json.NewInt64(8)},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				got, ok := input.At(c.key)
				if !ok || got != c.want {
					t.Errorf("At(%v) must return (%v, true), got (%v, %t)", c.key, c.want, got, ok)
				}
			})
		}
	})

	t.Run("reports absence for out-of-range indices", func(t *testing.T) {
		t.Parallel()
		input := json.NewArray(json.NewBool(true), json.NewNull(), json.NewInt64(8))
		cases := []struct {
			name  string
			input json.Array
			key   int
		}{
			{name: "empty collection", input: json.Array{}, key: 0},
			{name: "negative index", input: input, key: -1},
			{name: "at length", input: input, key: 3},
			{name: "past length", input: input, key: 4},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				if _, ok := c.input.At(c.key); ok {
					t.Errorf("At(%v) must report absence, got true", c.key)
				}
			})
		}
	})
}

func TestArray_All(t *testing.T) {
	t.Parallel()

	t.Run("yields every entry in document order", func(t *testing.T) {
		t.Parallel()
		type entry struct {
			key   int
			value json.Value
		}
		cases := []struct {
			name  string
			input json.Array
			want  []entry
		}{
			{
				name:  "empty",
				input: json.Array{},
				want:  []entry{},
			},
			{
				name:  "three entries",
				input: json.NewArray(json.NewBool(true), json.NewNull(), json.NewInt64(8)),
				want: []entry{
					{key: 0, value: json.NewBool(true)},
					{key: 1, value: json.NewNull()},
					{key: 2, value: json.NewInt64(8)},
				},
			},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				count := 0
				for key, value := range c.input.All() {
					if count >= len(c.want) {
						t.Fatalf("iteration must stop after %d entries, got another key %v", len(c.want), key)
					}
					want := c.want[count]
					if key != want.key || value != want.value {
						t.Errorf("entry %d must equal (%v, %v), got (%v, %v)", count, want.key, want.value, key, value)
					}
					count++
				}
				if count != len(c.want) {
					t.Errorf("entry count must equal %d, got %d", len(c.want), count)
				}
			})
		}
	})

	t.Run("stops when the caller breaks", func(t *testing.T) {
		t.Parallel()
		input := json.NewArray(json.NewBool(true), json.NewNull(), json.NewInt64(8))
		count := 0
		for range input.All() {
			count++
			break
		}
		if count != 1 {
			t.Errorf("entry count before stopping must equal 1, got %d", count)
		}
	})
}

func TestArray_Type(t *testing.T) {
	t.Parallel()

	t.Run("identifies the array variant", func(t *testing.T) {
		t.Parallel()
		var value json.Value = json.Array{}
		if got := value.Type(); got != json.TypeArray {
			t.Errorf("type must equal TypeArray, got %d", got)
		}
	})
}

func TestArray_String(t *testing.T) {
	t.Parallel()

	t.Run("shows the size and contents in document order", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name  string
			input json.Array
			want  string
		}{
			{name: "empty", input: json.Array{}, want: "(0)[]"},
			{
				name: "nested object",
				input: json.NewArray(json.NewBool(true), newObject(t, []json.Member{
					json.NewMember(newString(t, "a"), json.NewNull()),
				})),
				want: "(2)[true, (1){\"a\": null}]",
			},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				if got := c.input.String(); got != c.want {
					t.Errorf("display must equal %q, got %q", c.want, got)
				}
			})
		}
	})
}
