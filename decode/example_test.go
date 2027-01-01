/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package decode_test

import (
	"errors"
	"fmt"
	"time"

	"github.com/andreychh/jsonkit/decode"
	"github.com/andreychh/jsonkit/json"
)

func ExampleString() {
	value, err := json.Parse([]byte(`"Привет\u0021"`))
	if err != nil {
		panic(err)
	}
	greeting, failure := decode.NewString().Decode(value)
	if failure != nil {
		panic(failure)
	}
	fmt.Println(greeting)
	// Output: Привет!
}

func ExampleBool() {
	active, failure := decode.NewBool().Decode(json.NewBool(true))
	if failure != nil {
		panic(failure)
	}
	fmt.Println(active)
	// Output: true
}

func ExampleInt64() {
	rule := decode.NewInt64()
	integer, err := json.Parse([]byte("42"))
	if err != nil {
		panic(err)
	}
	number, failure := rule.Decode(integer)
	if failure != nil {
		panic(failure)
	}

	decimal, err := json.Parse([]byte("42.0"))
	if err != nil {
		panic(err)
	}
	_, failure = rule.Decode(decimal)
	fmt.Println(number, failure)
	// Output: 42 $: value must be a decimal integer in the int64 range
}

func ExampleUint64() {
	value, err := json.Parse([]byte(`9223372036854775808`))
	if err != nil {
		panic(err)
	}
	id, failure := decode.NewUint64().Decode(value)
	if failure != nil {
		panic(failure)
	}
	fmt.Println(id)
	// Output: 9223372036854775808
}

func ExampleFloat64() {
	value, err := json.Parse([]byte(`4.2e1`))
	if err != nil {
		panic(err)
	}
	number, failure := decode.NewFloat64().Decode(value)
	if failure != nil {
		panic(failure)
	}
	fmt.Println(number)
	// Output: 42
}

func ExampleArray() {
	value, err := json.Parse([]byte(`["red", "green", "blue"]`))
	if err != nil {
		panic(err)
	}
	colors, failure := decode.NewArray(decode.NewString()).Decode(value)
	if failure != nil {
		panic(failure)
	}
	fmt.Println(colors)
	// Output: [red green blue]
}

func ExampleRequired() {
	value, err := json.Parse([]byte(`{"name":"Alice"}`))
	if err != nil {
		panic(err)
	}
	name, failure := decode.NewRequired("name", decode.NewString()).Decode(value)
	if failure != nil {
		panic(failure)
	}
	fmt.Println(name)
	// Output: Alice
}

func ExampleOptional() {
	value, err := json.Parse([]byte(`{"name":"Alice"}`))
	if err != nil {
		panic(err)
	}
	middleName, failure := decode.NewOptional("middleName", decode.NewString()).Decode(value)
	if failure != nil {
		panic(failure)
	}
	if name, present := middleName.Value(); present {
		fmt.Println(name)
	} else {
		fmt.Println("no middle name")
	}
	// Output: no middle name
}

func ExampleOptional_nullable() {
	value, err := json.Parse([]byte(`[{}, {"name":null}, {"name":"Alice"}]`))
	if err != nil {
		panic(err)
	}
	field := decode.NewOptional("name", decode.NewNullable(decode.NewString()))
	names, failure := decode.NewArray(field).Decode(value)
	if failure != nil {
		panic(failure)
	}
	for _, fieldValue := range names {
		name, present := fieldValue.Value()
		if !present {
			fmt.Print("absent", " ")
		} else if text, ok := name.Value(); ok {
			fmt.Print(text, " ")
		} else {
			fmt.Print("null", " ")
		}
	}
	// Output: absent null Alice
}

func ExampleDefault() {
	value, err := json.Parse([]byte(`{"amount":250}`))
	if err != nil {
		panic(err)
	}
	currency, failure := decode.NewDefault("currency", decode.NewString(), "USD").Decode(value)
	if failure != nil {
		panic(failure)
	}
	fmt.Println(currency)
	// Output: USD
}

func ExampleNullable() {
	value, err := json.Parse([]byte(`[1, null, 3]`))
	if err != nil {
		panic(err)
	}
	numbers, failure := decode.NewArray(decode.NewNullable(decode.NewInt64())).Decode(value)
	if failure != nil {
		panic(failure)
	}
	for _, number := range numbers {
		if n := number.Pointer(); n != nil {
			fmt.Print(*n, " ")
		} else {
			fmt.Print("null", " ")
		}
	}
	// Output: 1 null 3
}

func ExampleTransform() {
	value, err := json.Parse([]byte(`"2026-01-02T03:04:05+02:00"`))
	if err != nil {
		panic(err)
	}
	parseTime := func(s string) (time.Time, error) {
		return time.Parse(time.RFC3339, s)
	}
	timestamp, failure := decode.NewTransform(decode.NewString(), parseTime).Decode(value)
	if failure != nil {
		panic(failure)
	}
	fmt.Println(timestamp.UTC().Format(time.RFC3339))
	// Output: 2026-01-02T01:04:05Z
}

func ExampleError() {
	value, err := json.Parse([]byte(`{"items":[{"price":10},{"price":2.5}]}`))
	if err != nil {
		panic(err)
	}
	price := decode.NewRequired("price", decode.NewInt64())
	items := decode.NewRequired("items", decode.NewArray(price))
	_, failure := items.Decode(value)
	if failure != nil && errors.Is(failure, decode.ErrInt64) {
		fmt.Println(failure.Path().JSONPath())
	}
	// Output: $['items'][1]['price']
}

func ExampleTypeError() {
	_, failure := decode.NewString().Decode(json.NewBool(true))
	if failure == nil {
		return
	}
	if mismatch, ok := errors.AsType[*decode.TypeError](failure); ok {
		fmt.Println("expected", mismatch.Expected(), "got", mismatch.Actual())
	}
	// Output: expected string got boolean
}

func ExampleMissingFieldError() {
	value, err := json.Parse([]byte(`{"customer":{}}`))
	if err != nil {
		panic(err)
	}
	phone := decode.NewRequired("phone", decode.NewString())
	_, failure := decode.NewRequired("customer", phone).Decode(value)
	if failure == nil {
		return
	}
	if missing, ok := errors.AsType[*decode.MissingFieldError](failure); ok {
		fmt.Println(failure.Path().JSONPath(), "is missing", missing.Name())
	}
	// Output: $['customer'] is missing phone
}
