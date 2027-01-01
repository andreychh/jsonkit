/*
SPDX-FileCopyrightText: 2026 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package json

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"io"
)

// Parse reads exactly one UTF-8 JSON value from data. It preserves member
// order and number spelling. The caller may reuse data after Parse returns.
//
// Parse rejects a leading BOM, invalid UTF-8, unpaired surrogate escapes
// and Unicode noncharacters in any string, including member names.
// Each object must have unique decoded names as described by [NewObject].
// The current nesting limit is 10,000 arrays and objects combined. On failure,
// Parse returns nil and an error.
func Parse(data []byte) (Value, error) {
	// Building the object index already checks for duplicate names.
	dec := jsontext.NewDecoder(bytes.NewReader(data), jsontext.AllowDuplicateNames(true))
	token, err := dec.ReadToken()
	if errors.Is(err, io.EOF) {
		return nil, errors.New("document must contain a JSON value")
	}
	if err != nil {
		return nil, err
	}
	value, err := parseValue(dec, token)
	if err != nil {
		return nil, err
	}
	_, err = dec.ReadToken()
	if errors.Is(err, io.EOF) {
		return value, nil
	}
	if err != nil {
		return nil, err
	}
	return nil, errors.New("document must contain only one JSON value")
}

func parseValue(dec *jsontext.Decoder, token jsontext.Token) (Value, error) {
	switch token.Kind() {
	case jsontext.KindNull:
		return NewNull(), nil
	case jsontext.KindTrue, jsontext.KindFalse:
		return NewBool(token.Bool()), nil
	case jsontext.KindNumber:
		return Number{raw: token.String()}, nil
	case jsontext.KindString:
		return NewString(token.String())
	case jsontext.KindBeginArray:
		return parseArray(dec)
	case jsontext.KindBeginObject:
		return parseObject(dec)
	case jsontext.KindInvalid, jsontext.KindEndArray, jsontext.KindEndObject:
		panic("json: expected a value token")
	default:
		panic("json: unknown token kind")
	}
}

func parseArray(dec *jsontext.Decoder) (Array, error) {
	var values []Value
	for {
		token, err := dec.ReadToken()
		if err != nil {
			return Array{}, err
		}
		if token.Kind() == jsontext.KindEndArray {
			return Array{values: values}, nil
		}
		value, err := parseValue(dec, token)
		if err != nil {
			return Array{}, err
		}
		values = append(values, value)
	}
}

func parseObject(dec *jsontext.Decoder) (Object, error) {
	var members []Member
	for {
		token, err := dec.ReadToken()
		if err != nil {
			return Object{}, err
		}
		if token.Kind() == jsontext.KindEndObject {
			return newObject(members)
		}
		name, err := NewString(token.String())
		if err != nil {
			return Object{}, err
		}
		token, err = dec.ReadToken()
		if err != nil {
			return Object{}, err
		}
		value, err := parseValue(dec, token)
		if err != nil {
			return Object{}, err
		}
		members = append(members, NewMember(name, value))
	}
}
