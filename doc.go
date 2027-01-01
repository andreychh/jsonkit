/*
SPDX-FileCopyrightText: 2026 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

// Package jsonkit provides tools for parsing JSON documents and decoding their
// contents into Go values.
//
// Use [github.com/andreychh/jsonkit/json] to build and inspect immutable JSON
// trees. [github.com/andreychh/jsonkit/json.Parse] reads a single document and
// preserves object member order and the spelling of numbers.
//
// Use [github.com/andreychh/jsonkit/decode] to compose rules and apply
// them to the root or any subtree. Decoding stops at the first failure.
// [github.com/andreychh/jsonkit/decode.Error] reports the cause and the path
// relative to the value passed to the rule.
package jsonkit
