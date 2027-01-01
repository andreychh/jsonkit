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

func TestNullable_Decode(t *testing.T) {
	t.Parallel()

	t.Run("returns absence for null without invoking the nested rule", func(t *testing.T) {
		t.Parallel()
		rule := decode.NewNullable(
			decode.NewTransform(decode.NewNullable(decode.NewBool()), func(decode.Option[bool]) (bool, error) {
				t.Fatal("nested rule must be skipped for null, got a call")
				return false, nil
			}),
		)
		got, err := rule.Decode(json.NewNull())
		if err != nil {
			t.Fatalf("Decode must succeed, got error %v", err)
		}
		if _, ok := got.Value(); ok {
			t.Error("null must decode as absence, got a present value")
		}
	})

	t.Run("returns a present value for non-null input", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name  string
			input bool
		}{
			{name: "false", input: false},
			{name: "true", input: true},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				got, err := decode.NewNullable(decode.NewBool()).Decode(json.NewBool(c.input))
				if err != nil {
					t.Fatalf("Decode must succeed, got error %v", err)
				}
				if value, ok := got.Value(); !ok || value != c.input {
					t.Errorf("result must equal (%t, true), got (%t, %t)", c.input, value, ok)
				}
			})
		}
	})

	t.Run("preserves a nested failure path and cause", func(t *testing.T) {
		t.Parallel()
		rule := decode.NewNullable(decode.NewRequired("price", decode.NewInt64()))
		_, err := rule.Decode(parse(t, `{"price":0.0}`))
		assertMatchingFailure(t, err, "$['price']", decode.ErrInt64)
	})
}
