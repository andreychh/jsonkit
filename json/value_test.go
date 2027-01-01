/*
SPDX-FileCopyrightText: 2026 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package json_test

import (
	"testing"

	"github.com/andreychh/jsonkit/json"
)

func TestType_String(t *testing.T) {
	t.Parallel()

	t.Run("returns the JSON type name", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			kind json.Type
			want string
		}{
			{name: "object", kind: json.TypeObject, want: "object"},
			{name: "array", kind: json.TypeArray, want: "array"},
			{name: "string", kind: json.TypeString, want: "string"},
			{name: "bool", kind: json.TypeBool, want: "boolean"},
			{name: "null", kind: json.TypeNull, want: "null"},
			{name: "number", kind: json.TypeNumber, want: "number"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				if got := c.kind.String(); got != c.want {
					t.Errorf("type name must equal %q, got %q", c.want, got)
				}
			})
		}
	})
}
