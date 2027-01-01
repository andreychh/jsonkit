/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package decode_test

import (
	"strings"
	"testing"

	"github.com/andreychh/jsonkit/decode"
	"github.com/andreychh/jsonkit/json"
)

func TestTypeError_Error(t *testing.T) {
	t.Parallel()

	t.Run("names the required type and omits the actual type", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name     string
			expected json.Type
			actual   json.Type
			want     string
			omit     string
		}{
			{name: "object", expected: json.TypeObject, actual: json.TypeNull, want: "object", omit: "null"},
			{name: "array", expected: json.TypeArray, actual: json.TypeNull, want: "array", omit: "null"},
			{name: "string", expected: json.TypeString, actual: json.TypeNull, want: "string", omit: "null"},
			{name: "number", expected: json.TypeNumber, actual: json.TypeNull, want: "number", omit: "null"},
			{name: "bool", expected: json.TypeBool, actual: json.TypeNull, want: "boolean", omit: "null"},
			{name: "null", expected: json.TypeNull, actual: json.TypeBool, want: "null", omit: "boolean"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				got := decode.NewTypeError(c.expected, c.actual).Error()
				if !strings.Contains(got, c.want) || strings.Contains(got, c.omit) {
					t.Errorf("message must include %q and omit %q, got %q", c.want, c.omit, got)
				}
			})
		}
	})
}

func TestMissingFieldError_Error(t *testing.T) {
	t.Parallel()

	t.Run("quotes the missing name", func(t *testing.T) {
		t.Parallel()
		got := decode.NewMissingFieldError("a\"b\n").Error()
		if !strings.Contains(got, `"a\"b\n"`) {
			t.Errorf("message must contain the quoted field name, got %q", got)
		}
	})
}

func TestMissingFieldError_Name(t *testing.T) {
	t.Parallel()

	t.Run("returns the empty name for the zero value", func(t *testing.T) {
		t.Parallel()
		var missing decode.MissingFieldError
		if got := missing.Name(); got != "" {
			t.Errorf("name must be empty, got %q", got)
		}
	})
}
