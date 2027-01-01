/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package decode_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/andreychh/jsonkit/decode"
	"github.com/andreychh/jsonkit/json"
)

func TestArray_Decode(t *testing.T) {
	t.Parallel()

	t.Run("returns the decoded elements in document order", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name  string
			input string
			want  []int64
		}{
			{name: "empty", input: "[]", want: []int64{}},
			{name: "multiple elements", input: "[3,1,3,2]", want: []int64{3, 1, 3, 2}},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				got, err := decode.NewArray(decode.NewInt64()).Decode(parse(t, c.input))
				if err != nil {
					t.Fatalf("Decode must succeed, got error %v", err)
				}
				if !slices.Equal(got, c.want) {
					t.Errorf("elements must equal %v, got %v", c.want, got)
				}
			})
		}
	})

	t.Run("reports a type mismatch for a non-array", func(t *testing.T) {
		t.Parallel()
		_, err := decode.NewArray(decode.NewBool()).Decode(json.NewNull())
		assertTypeError(t, err, "$", json.TypeArray, json.TypeNull)
	})

	t.Run("stops at the first failing element and prepends its index", func(t *testing.T) {
		t.Parallel()
		var visited []int64
		cause := errors.New("quantity must be positive")
		quantity := decode.NewTransform(decode.NewInt64(), func(value int64) (int64, error) {
			visited = append(visited, value)
			if value <= 0 {
				return 0, cause
			}
			return value, nil
		})
		rule := decode.NewArray(decode.NewRequired("quantity", quantity))
		_, err := rule.Decode(parse(t, `[{"quantity":3},{"quantity":0},{"quantity":-1}]`))
		assertMatchingFailure(t, err, "$[1]['quantity']", cause)
		if want := []int64{3, 0}; !slices.Equal(visited, want) {
			t.Errorf("visited quantities must equal %v, got %v", want, visited)
		}
	})
}
