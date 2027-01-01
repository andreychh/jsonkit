/*
SPDX-FileCopyrightText: 2026 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

// Package json builds and inspects immutable trees of JSON values.
//
// Use [Parse] to read a document. Its root can be any [Value]. Use [NewArray]
// to group values by position. Use [NewString] for a decoded member name,
// [NewMember] to pair it with a value, and [NewObject] to collect members in
// document order.
//
// Values can be copied and shared. Use [Null] for JSON null. A missing
// element or member is reported separately by [Array.At] or [Object.Lookup].
// Use [Path] to describe a location as a JSONPath or JSON Pointer.
//
// Strings contain decoded text. Numbers retain their spelling so callers can
// choose how to interpret them. [Value.String] is for diagnostics. Its output
// may be invalid JSON.
package json
