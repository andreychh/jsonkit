/*
SPDX-FileCopyrightText: 2026 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package json_test

import (
	"testing"

	"github.com/andreychh/jsonkit/json"
)

func TestNewObject(t *testing.T) {
	t.Parallel()

	t.Run("copies the input members", func(t *testing.T) {
		t.Parallel()
		input := []json.Member{
			json.NewMember(newString(t, "z"), json.NewBool(true)),
			json.NewMember(newString(t, "a"), json.NewNull()),
		}
		o, err := json.NewObject(input...)
		if err != nil {
			t.Fatalf("NewObject must succeed, got error %v", err)
		}
		input[1] = input[0]
		got, ok := o.Lookup("a")
		if !ok || got != json.NewNull() {
			t.Errorf("member a must remain null, got (%v, %t)", got, ok)
		}
	})

	t.Run("rejects duplicate names", func(t *testing.T) {
		t.Parallel()
		first := json.NewMember(newString(t, "a"), json.NewNull())
		other := json.NewMember(newString(t, "z"), json.NewNull())
		last := json.NewMember(newString(t, "a"), json.NewBool(true))
		if _, err := json.NewObject(first, other, last); err == nil {
			t.Error("duplicate names must produce an error, got nil")
		}
	})

	t.Run("keeps names distinct without folding or normalization", func(t *testing.T) {
		t.Parallel()
		members := []json.Member{
			json.NewMember(newString(t, "é"), json.NewInt64(1)),
			json.NewMember(newString(t, "É"), json.NewInt64(2)),
			json.NewMember(newString(t, "e\u0301"), json.NewInt64(3)),
			json.NewMember(newString(t, ""), json.NewInt64(4)),
		}
		object, err := json.NewObject(members...)
		if err != nil {
			t.Fatalf("distinct names must be accepted, got error %v", err)
		}
		for i, name := range []string{"é", "É", "e\u0301", ""} {
			want := json.NewInt64(int64(i + 1))
			if got, ok := object.Lookup(name); !ok || got != want {
				t.Errorf("member %q must equal %v, got (%v, %t)", name, want, got, ok)
			}
		}
	})
}

func TestObject_Len(t *testing.T) {
	t.Parallel()

	t.Run("returns the number of entries", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name  string
			input json.Object
			want  int
		}{
			{name: "zero value", input: json.Object{}, want: 0},
			{name: "empty input", input: newObject(t, []json.Member{}), want: 0},
			{
				name: "three entries",
				input: newObject(t, []json.Member{
					json.NewMember(newString(t, "z"), json.NewBool(true)),
					json.NewMember(newString(t, "a"), json.NewNull()),
					json.NewMember(newString(t, "k"), json.NewInt64(8)),
				}),
				want: 3,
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

func TestObject_Lookup(t *testing.T) {
	t.Parallel()

	t.Run("returns the value for each exact name", func(t *testing.T) {
		t.Parallel()
		input := newObject(t, []json.Member{
			json.NewMember(newString(t, "z"), json.NewBool(true)),
			json.NewMember(newString(t, "a"), json.NewNull()),
			json.NewMember(newString(t, "k"), json.NewInt64(8)),
		})
		cases := []struct {
			name string
			key  string
			want json.Value
		}{
			{name: "first", key: "z", want: json.NewBool(true)},
			{name: "explicit null", key: "a", want: json.NewNull()},
			{name: "last", key: "k", want: json.NewInt64(8)},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				got, ok := input.Lookup(c.key)
				if !ok || got != c.want {
					t.Errorf("Lookup(%v) must return (%v, true), got (%v, %t)", c.key, c.want, got, ok)
				}
			})
		}
	})

	t.Run("reports absence for missing names", func(t *testing.T) {
		t.Parallel()
		input := newObject(t, []json.Member{
			json.NewMember(newString(t, "z"), json.NewBool(true)),
			json.NewMember(newString(t, "a"), json.NewNull()),
			json.NewMember(newString(t, "k"), json.NewInt64(8)),
		})
		cases := []struct {
			name  string
			input json.Object
			key   string
		}{
			{name: "empty collection", input: json.Object{}, key: "z"},
			{name: "different case", input: input, key: "Z"},
			{name: "between names", input: input, key: "j"},
			{name: "after names", input: input, key: "zz"},
			{name: "empty name", input: input, key: ""},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				if _, ok := c.input.Lookup(c.key); ok {
					t.Errorf("Lookup(%v) must report absence, got true", c.key)
				}
			})
		}
	})
}

func TestObject_All(t *testing.T) {
	t.Parallel()

	t.Run("yields every entry in document order", func(t *testing.T) {
		t.Parallel()
		type entry struct {
			key   string
			value json.Value
		}
		cases := []struct {
			name  string
			input json.Object
			want  []entry
		}{
			{name: "empty", input: json.Object{}, want: []entry{}},
			{
				name: "three entries",
				input: newObject(t, []json.Member{
					json.NewMember(newString(t, "z"), json.NewBool(true)),
					json.NewMember(newString(t, "a"), json.NewNull()),
					json.NewMember(newString(t, "k"), json.NewInt64(8)),
				}),
				want: []entry{
					{key: "z", value: json.NewBool(true)},
					{key: "a", value: json.NewNull()},
					{key: "k", value: json.NewInt64(8)},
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
		input := newObject(t, []json.Member{
			json.NewMember(newString(t, "z"), json.NewBool(true)),
			json.NewMember(newString(t, "a"), json.NewNull()),
			json.NewMember(newString(t, "k"), json.NewInt64(8)),
		})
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

func TestObject_Type(t *testing.T) {
	t.Parallel()

	t.Run("identifies the object variant", func(t *testing.T) {
		t.Parallel()
		var value json.Value = json.Object{}
		if got := value.Type(); got != json.TypeObject {
			t.Errorf("type must equal TypeObject, got %d", got)
		}
	})
}

func TestObject_String(t *testing.T) {
	t.Parallel()

	t.Run("shows the size and contents in document order", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name  string
			input json.Object
			want  string
		}{
			{name: "empty", input: json.Object{}, want: "(0){}"},
			{
				name: "quoted name and nested array",
				input: newObject(t, []json.Member{
					json.NewMember(newString(t, "z\n"), json.NewArray(json.NewInt64(-3))),
					json.NewMember(newString(t, "a"), newString(t, "text")),
				}),
				want: "(2){\"z\\n\": (1)[-3], \"a\": \"text\"}",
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
