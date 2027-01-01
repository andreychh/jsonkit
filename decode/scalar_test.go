/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package decode_test

import (
	"testing"

	"github.com/andreychh/jsonkit/decode"
	"github.com/andreychh/jsonkit/json"
)

func TestString_Decode(t *testing.T) {
	t.Parallel()

	t.Run("decodes a JSON string", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			raw  string
			want string
		}{
			{name: "empty", raw: `""`, want: ""},
			{name: "escaped text", raw: `"a\nb"`, want: "a\nb"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				var rule decode.Rule[string] = decode.String{}
				got, err := rule.Decode(parse(t, c.raw))
				if err != nil {
					t.Fatalf("Decode must succeed, got error %v", err)
				}
				if got != c.want {
					t.Errorf("decoded value must equal %v, got %v", c.want, got)
				}
			})
		}
	})

	t.Run("reports a type mismatch for a different JSON type", func(t *testing.T) {
		t.Parallel()
		_, err := decode.NewString().Decode(json.NewBool(true))
		assertTypeError(t, err, "$", json.TypeString, json.TypeBool)
	})
}

func TestBool_Decode(t *testing.T) {
	t.Parallel()

	t.Run("decodes a JSON boolean", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			raw  string
			want bool
		}{
			{name: "false", raw: `false`, want: false},
			{name: "true", raw: `true`, want: true},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				var rule decode.Rule[bool] = decode.Bool{}
				got, err := rule.Decode(parse(t, c.raw))
				if err != nil {
					t.Fatalf("Decode must succeed, got error %v", err)
				}
				if got != c.want {
					t.Errorf("decoded value must equal %v, got %v", c.want, got)
				}
			})
		}
	})

	t.Run("reports a type mismatch for a different JSON type", func(t *testing.T) {
		t.Parallel()
		_, err := decode.NewBool().Decode(parse(t, `"1"`))
		assertTypeError(t, err, "$", json.TypeBool, json.TypeString)
	})
}
