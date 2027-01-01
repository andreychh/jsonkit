/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package decode_test

import (
	"errors"
	"testing"

	"github.com/andreychh/jsonkit/decode"
	"github.com/andreychh/jsonkit/json"
)

type unexpectedRule struct{ t *testing.T }

func (r unexpectedRule) Decode(json.Value) (int64, *decode.Error) {
	r.t.Error("nested rule must be skipped for a missing field, got a call")
	return 0, nil
}

type failingBool struct{ cause error }

func (r failingBool) Decode(v json.Value) (bool, *decode.Error) {
	if value, ok := v.(json.Bool); ok {
		return value.Value(), nil
	}
	return false, decode.NewError(r.cause)
}

func TestRequired_Decode(t *testing.T) {
	t.Parallel()

	t.Run("decodes the field with the exact name", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			raw  string
			want int64
		}{
			{name: "zero", raw: `{"price":0,"Price":1}`, want: 0},
			{name: "nonzero", raw: `{"Price":1,"price":42}`, want: 42},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				var rule decode.Rule[int64] = decode.NewRequired("price", decode.NewInt64())
				got, err := rule.Decode(parse(t, c.raw))
				if err != nil {
					t.Fatalf("Decode must succeed, got error %v", err)
				}
				if got != c.want {
					t.Errorf("field must equal %d, got %d", c.want, got)
				}
			})
		}
	})

	t.Run("reports a type mismatch for a non-object", func(t *testing.T) {
		t.Parallel()
		_, err := decode.NewRequired("price", decode.NewInt64()).Decode(json.NewNull())
		assertTypeError(t, err, "$", json.TypeObject, json.TypeNull)
	})

	t.Run("passes explicit null to the nested rule", func(t *testing.T) {
		t.Parallel()
		_, err := decode.NewRequired("price", decode.NewInt64()).Decode(parse(t, `{"price":null}`))
		assertTypeError(t, err, "$['price']", json.TypeNumber, json.TypeNull)
	})

	t.Run("prepends the field name and preserves the nested cause", func(t *testing.T) {
		t.Parallel()
		cause := decode.NewTypeError(json.TypeBool, json.TypeNumber)
		enabled := failingBool{cause: cause}
		rule := decode.NewRequired("items", decode.NewArray(enabled))
		_, err := rule.Decode(parse(t, `{"items":[true,1]}`))
		assertMatchingFailure(t, err, "$['items'][1]", cause)
	})

	t.Run("reports the missing name at the containing object", func(t *testing.T) {
		t.Parallel()
		rule := decode.NewRequired("order", decode.NewRequired("price", unexpectedRule{t: t}))
		_, err := rule.Decode(parse(t, `{"order":{"Price":1}}`))
		assertPath(t, err, "$['order']")
		missing, ok := errors.AsType[*decode.MissingFieldError](err)
		if !ok {
			t.Fatalf("error must match *decode.MissingFieldError, got %v", err)
		}
		if got := missing.Name(); got != "price" {
			t.Errorf("missing name must equal price, got %q", got)
		}
	})
}

func TestOptional_Decode(t *testing.T) {
	t.Parallel()

	t.Run("decodes the field with the exact name", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			raw  string
			want int64
		}{
			{name: "zero", raw: `{"price":0,"Price":1}`, want: 0},
			{name: "nonzero", raw: `{"Price":1,"price":42}`, want: 42},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				var rule decode.Rule[decode.Option[int64]] = decode.NewOptional("price", decode.NewInt64())
				got, err := rule.Decode(parse(t, c.raw))
				if err != nil {
					t.Fatalf("Decode must succeed, got error %v", err)
				}
				if value, ok := got.Value(); !ok || value != c.want {
					t.Errorf("field must equal (%d, true), got (%d, %t)", c.want, value, ok)
				}
			})
		}
	})

	t.Run("reports a type mismatch for a non-object", func(t *testing.T) {
		t.Parallel()
		_, err := decode.NewOptional("price", decode.NewInt64()).Decode(json.NewNull())
		assertTypeError(t, err, "$", json.TypeObject, json.TypeNull)
	})

	t.Run("passes explicit null to the nested rule", func(t *testing.T) {
		t.Parallel()
		_, err := decode.NewOptional("price", decode.NewInt64()).Decode(parse(t, `{"price":null}`))
		assertTypeError(t, err, "$['price']", json.TypeNumber, json.TypeNull)
	})

	t.Run("prepends the field name and preserves the nested cause", func(t *testing.T) {
		t.Parallel()
		cause := decode.NewTypeError(json.TypeBool, json.TypeNumber)
		enabled := failingBool{cause: cause}
		rule := decode.NewOptional("items", decode.NewArray(enabled))
		_, err := rule.Decode(parse(t, `{"items":[true,1]}`))
		assertMatchingFailure(t, err, "$['items'][1]", cause)
	})

	t.Run("returns absence when the exact name is missing", func(t *testing.T) {
		t.Parallel()
		got, err := decode.NewOptional("price", unexpectedRule{t: t}).Decode(parse(t, `{"Price":1}`))
		if err != nil {
			t.Fatalf("Decode must succeed, got error %v", err)
		}
		if _, ok := got.Value(); ok {
			t.Error("field must be absent, got a present value")
		}
	})

	t.Run("distinguishes absence from a present nullable field", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name    string
			raw     string
			present bool
			nonNull bool
		}{
			{name: "missing", raw: `{}`, present: false, nonNull: false},
			{name: "explicit null", raw: `{"price":null}`, present: true, nonNull: false},
			{name: "zero", raw: `{"price":0}`, present: true, nonNull: true},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				rule := decode.NewOptional("price", decode.NewNullable(decode.NewInt64()))
				got, err := rule.Decode(parse(t, c.raw))
				if err != nil {
					t.Fatalf("Decode must succeed, got error %v", err)
				}
				inner, present := got.Value()
				if present != c.present {
					t.Fatalf("presence must equal %t, got %t", c.present, present)
				}
				if present {
					if _, ok := inner.Value(); ok != c.nonNull {
						t.Errorf("non-null status must equal %t, got %t", c.nonNull, ok)
					}
				}
			})
		}
	})
}

func TestNewDefault(t *testing.T) {
	t.Parallel()

	t.Run("stores the fallback slice by assignment", func(t *testing.T) {
		t.Parallel()
		fallback := []int64{7}
		rule := decode.NewDefault("prices", decode.NewArray(decode.NewInt64()), fallback)
		fallback[0] = 42
		got, err := rule.Decode(json.Object{})
		if err != nil {
			t.Fatalf("Decode must succeed, got error %v", err)
		}
		if len(got) != 1 || got[0] != 42 {
			t.Errorf("fallback must reflect the updated element [42], got %v", got)
		}
	})
}

func TestDefault_Decode(t *testing.T) {
	t.Parallel()

	t.Run("decodes the field with the exact name", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			raw  string
			want int64
		}{
			{name: "zero", raw: `{"price":0,"Price":1}`, want: 0},
			{name: "nonzero", raw: `{"Price":1,"price":42}`, want: 42},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				var rule decode.Rule[int64] = decode.NewDefault("price", decode.NewInt64(), int64(7))
				got, err := rule.Decode(parse(t, c.raw))
				if err != nil {
					t.Fatalf("Decode must succeed, got error %v", err)
				}
				if got != c.want {
					t.Errorf("field must equal %d, got %d", c.want, got)
				}
			})
		}
	})

	t.Run("reports a type mismatch for a non-object", func(t *testing.T) {
		t.Parallel()
		_, err := decode.NewDefault("price", decode.NewInt64(), int64(7)).Decode(json.NewNull())
		assertTypeError(t, err, "$", json.TypeObject, json.TypeNull)
	})

	t.Run("passes explicit null to the nested rule", func(t *testing.T) {
		t.Parallel()
		_, err := decode.NewDefault("price", decode.NewInt64(), int64(7)).Decode(parse(t, `{"price":null}`))
		assertTypeError(t, err, "$['price']", json.TypeNumber, json.TypeNull)
	})

	t.Run("prepends the field name and preserves the nested cause", func(t *testing.T) {
		t.Parallel()
		cause := decode.NewTypeError(json.TypeBool, json.TypeNumber)
		enabled := failingBool{cause: cause}
		rule := decode.NewDefault("items", decode.NewArray(enabled), []bool{})
		_, err := rule.Decode(parse(t, `{"items":[true,1]}`))
		assertMatchingFailure(t, err, "$['items'][1]", cause)
	})

	t.Run("returns the fallback when the exact name is missing", func(t *testing.T) {
		t.Parallel()
		got, err := decode.NewDefault("price", unexpectedRule{t: t}, int64(7)).Decode(parse(t, `{"Price":1}`))
		if err != nil {
			t.Fatalf("Decode must succeed, got error %v", err)
		}
		if got != 7 {
			t.Errorf("fallback must equal 7, got %d", got)
		}
	})
}
