/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package decode_test

import (
	"errors"
	"testing"

	"github.com/andreychh/jsonkit/decode"
)

func TestNewError(t *testing.T) {
	t.Parallel()

	t.Run("reports the cause at the root", func(t *testing.T) {
		t.Parallel()
		cause := errors.New("value must be a string")
		err := decode.NewError(cause)
		assertFailure(t, err, "$", cause)
	})

	t.Run("panics for a nil cause", func(t *testing.T) {
		t.Parallel()
		defer func() {
			if recover() == nil {
				t.Error("NewError(nil) must panic, got a normal return")
			}
		}()
		_ = decode.NewError(nil)
	})
}

func TestError_Error(t *testing.T) {
	t.Parallel()

	t.Run("prefixes the cause message with the normalized JSONPath", func(t *testing.T) {
		t.Parallel()
		root := decode.NewError(errors.New("value must be a string"))
		cases := []struct {
			name string
			err  error
			want string
		}{
			{
				name: "root",
				err:  root,
				want: "$: value must be a string",
			},
			{
				name: "nested value",
				err:  root.PrependIndex(2).PrependKey("items"),
				want: "$['items'][2]: value must be a string",
			},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				if got := c.err.Error(); got != c.want {
					t.Errorf("message must equal %q, got %q", c.want, got)
				}
			})
		}
	})
}

func TestError_PrependKey(t *testing.T) {
	t.Parallel()

	t.Run("prepends the key with the same cause and leaves the original error unchanged", func(t *testing.T) {
		t.Parallel()
		cause := errors.New("value must be a number")
		original := decode.NewError(cause).PrependIndex(2)
		result := original.PrependKey("0")
		assertFailure(t, original, "$[2]", cause)
		assertFailure(t, result, "$['0'][2]", cause)
	})
}

func TestError_PrependIndex(t *testing.T) {
	t.Parallel()

	t.Run("prepends the index with the same cause and leaves the original error unchanged", func(t *testing.T) {
		t.Parallel()
		cause := errors.New("value must be a number")
		original := decode.NewError(cause).PrependKey("price")
		result := original.PrependIndex(3)
		assertFailure(t, original, "$['price']", cause)
		assertFailure(t, result, "$[3]['price']", cause)
	})
}
