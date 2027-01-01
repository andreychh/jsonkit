/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

// Package decode converts JSON values into Go values using composable rules.
//
// Apply [Rule.Decode] to a parsed value. Combine [NewArray] with [NewString]
// to decode an array of strings. Use [NewRequired], [NewOptional] or
// [NewDefault] to decode a field. [NewNullable] handles explicit null
// independently of field presence. [NewTransform] converts a decoded value to
// another type.
//
// To implement a rule, use [NewError] at the value where decoding fails.
// As the error propagates to the root, use [Error.PrependKey] and
// [Error.PrependIndex] to describe its location.
package decode
