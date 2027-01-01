/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package decode_test

import (
	"testing"

	"github.com/andreychh/jsonkit/decode"
)

func TestOption_Value(t *testing.T) {
	t.Parallel()

	t.Run("reports absence with the zero value", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name   string
			option decode.Option[int]
		}{
			{name: "zero option", option: decode.Option[int]{}},
			{name: "explicit absence", option: decode.None[int]()},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				if got, ok := c.option.Value(); ok || got != 0 {
					t.Errorf("absent value must equal (0, false), got (%d, %t)", got, ok)
				}
			})
		}
	})

	t.Run("reports a present zero value", func(t *testing.T) {
		t.Parallel()
		if got, ok := decode.Some(0).Value(); !ok || got != 0 {
			t.Errorf("present value must equal (0, true), got (%d, %t)", got, ok)
		}
	})
}

func TestOption_Pointer(t *testing.T) {
	t.Parallel()

	t.Run("returns nil for absence", func(t *testing.T) {
		t.Parallel()
		if got := decode.None[int]().Pointer(); got != nil {
			t.Errorf("absent pointer must be nil, got %p", got)
		}
	})

	t.Run("returns a shallow copy for a present value", func(t *testing.T) {
		t.Parallel()
		value := 7
		option := decode.Some(&value)
		got := option.Pointer()
		if got == nil || *got != &value {
			t.Fatalf("copy must point to the original value %p, got %v", &value, got)
		}
		*got = nil
		if original, _ := option.Value(); original != &value {
			t.Errorf("stored pointer must remain %p, got %p", &value, original)
		}
	})
}
