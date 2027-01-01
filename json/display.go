/*
SPDX-FileCopyrightText: 2026 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package json

import (
	"strconv"
	"strings"
)

// display uses one buffer for the entire tree.
func display(v Value) string {
	var buf strings.Builder
	writeValue(&buf, v)
	return buf.String()
}

func writeValue(buf *strings.Builder, v Value) {
	switch value := v.(type) {
	case Object:
		writeSize(buf, value.Len())
		buf.WriteByte('{')
		for i, member := range value.members {
			if i > 0 {
				buf.WriteString(", ")
			}
			buf.WriteString(member.name.String())
			buf.WriteString(": ")
			writeValue(buf, member.value)
		}
		buf.WriteByte('}')
	case Array:
		writeSize(buf, value.Len())
		buf.WriteByte('[')
		for i, item := range value.values {
			if i > 0 {
				buf.WriteString(", ")
			}
			writeValue(buf, item)
		}
		buf.WriteByte(']')
	case String, Number, Bool, Null:
		buf.WriteString(value.String())
	default:
		panic("json: unexpected value type")
	}
}

func writeSize(buf *strings.Builder, n int) {
	buf.WriteByte('(')
	buf.WriteString(strconv.Itoa(n))
	buf.WriteByte(')')
}
