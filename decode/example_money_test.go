/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package decode_test

import (
	"errors"
	"fmt"

	"github.com/andreychh/jsonkit/decode"
	"github.com/andreychh/jsonkit/json"
)

// Money holds an amount in the smallest unit of USD or EUR.
type Money struct {
	Amount   int64
	Currency string
}

// NewMoney returns an amount in a supported currency.
func NewMoney(amount int64, currency string) (Money, error) {
	if currency != "USD" && currency != "EUR" {
		return Money{}, errors.New("currency must be USD or EUR")
	}
	return Money{Amount: amount, Currency: currency}, nil
}

// MoneyRule decodes an amount and defaults the currency to USD.
type MoneyRule struct{}

// Decode implements [decode.Rule.Decode].
func (MoneyRule) Decode(v json.Value) (Money, *decode.Error) {
	amount, failure := decode.NewRequired("amount", decode.NewInt64()).Decode(v)
	if failure != nil {
		return Money{}, failure
	}
	currency, failure := decode.NewDefault("currency", decode.NewString(), "USD").Decode(v)
	if failure != nil {
		return Money{}, failure
	}
	money, err := NewMoney(amount, currency)
	if err != nil {
		return Money{}, decode.NewError(err).PrependKey("currency")
	}
	return money, nil
}

func Example() {
	value, err := json.Parse([]byte(`[{"amount":250},{"amount":100,"currency":"EUR"}]`))
	if err != nil {
		panic(err)
	}
	amounts, failure := decode.NewArray(MoneyRule{}).Decode(value)
	if failure != nil {
		panic(failure)
	}
	for _, money := range amounts {
		fmt.Printf("%d %s ", money.Amount, money.Currency)
	}
	// Output: 250 USD 100 EUR
}
