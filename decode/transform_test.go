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

func TestTransform_Decode(t *testing.T) {
	t.Parallel()

	t.Run("converts the decoded value", func(t *testing.T) {
		t.Parallel()
		rule := decode.NewTransform(decode.NewString(), func(value string) (int, error) { return len(value), nil })
		got, err := rule.Decode(parse(t, `"abc"`))
		if err != nil {
			t.Fatalf("Decode must succeed, got error %v", err)
		}
		if got != 3 {
			t.Errorf("length must equal 3, got %d", got)
		}
	})

	t.Run("skips conversion and preserves the nested failure", func(t *testing.T) {
		t.Parallel()
		rule := decode.NewTransform(decode.NewArray(decode.NewUint64()), func([]uint64) (int, error) {
			t.Fatal("conversion must be skipped after a failure, got a call")
			return 0, nil
		})
		_, err := rule.Decode(parse(t, "[1,-1]"))
		assertMatchingFailure(t, err, "$[1]", decode.ErrUint64)
	})

	t.Run("reports a conversion failure at the input root", func(t *testing.T) {
		t.Parallel()
		cause := errors.New("name must contain a letter")
		rule := decode.NewTransform(
			decode.NewRequired("name", decode.NewString()),
			func(string) (int, error) { return 0, cause },
		)
		_, err := rule.Decode(parse(t, `{"name":""}`))
		assertMatchingFailure(t, err, "$", cause)
	})
}
