/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package json

import (
	"strconv"
	"strings"
)

// Path represents an immutable sequence of object keys and zero-based array
// indices from the root of a JSON document. Its zero value denotes the root.
// Building a path does not check whether the location exists in a document.
//
// Indices range from 0 to 2⁵³−1 so every path can be represented as a
// normalized JSONPath (RFC 9535, Section 2.1).
type Path struct {
	segments []segment
}

// NewPath returns a path to the root of a JSON document.
func NewPath() Path { return Path{segments: nil} }

type segment struct {
	text    string
	isIndex bool
}

func keySegment(key string) segment {
	if _, err := NewString(key); err != nil {
		panic("json: invalid path key")
	}
	return segment{text: key, isIndex: false}
}

func indexSegment(index int) segment {
	const maxIndex = 1<<53 - 1
	if index < 0 || int64(index) > maxIndex {
		panic("json: path index out of range")
	}
	return segment{text: strconv.Itoa(index), isIndex: true}
}

// AppendKey returns a new path with the decoded object key added at the end.
// It panics if [NewString] rejects key.
func (p Path) AppendKey(key string) Path { return p.append(keySegment(key)) }

// AppendIndex returns a new path with the array index added at the end.
// It panics if index is outside the range supported by [Path].
func (p Path) AppendIndex(index int) Path { return p.append(indexSegment(index)) }

// PrependKey returns a new path with the decoded object key inserted before
// all existing segments. It panics if [NewString] rejects key.
func (p Path) PrependKey(key string) Path { return p.prepend(keySegment(key)) }

// PrependIndex returns a new path with the array index inserted before all
// existing segments. It panics if index is outside the range supported by
// [Path].
func (p Path) PrependIndex(index int) Path { return p.prepend(indexSegment(index)) }

// JSONPath returns p in normalized JSONPath syntax (RFC 9535, Section 2.7).
// The root is "$".
func (p Path) JSONPath() string {
	var buf strings.Builder
	buf.WriteByte('$')
	for _, s := range p.segments {
		buf.WriteByte('[')
		if s.isIndex {
			buf.WriteString(s.text)
		} else {
			writePathKey(&buf, s.text)
		}
		buf.WriteByte(']')
	}
	return buf.String()
}

//nolint:gochecknoglobals // Reuse the same concurrency-safe replacer for all pointers.
var pointerEscape = strings.NewReplacer("~", "~0", "/", "~1")

// Pointer returns p as a JSON Pointer (RFC 6901, Section 3). The root is the
// empty string. A numeric key and the corresponding array index have the same
// representation.
func (p Path) Pointer() string {
	var buf strings.Builder
	for _, s := range p.segments {
		buf.WriteByte('/')
		buf.WriteString(pointerEscape.Replace(s.text))
	}
	return buf.String()
}

func (p Path) append(s segment) Path {
	segments := make([]segment, len(p.segments)+1)
	copy(segments, p.segments)
	segments[len(p.segments)] = s
	return Path{segments: segments}
}

func (p Path) prepend(s segment) Path {
	segments := make([]segment, len(p.segments)+1)
	segments[0] = s
	copy(segments[1:], p.segments)
	return Path{segments: segments}
}

//nolint:gochecknoglobals // All paths share this read-only table of JSONPath escapes.
var shortEscapes = [32]string{
	'\b': `\b`,
	'\t': `\t`,
	'\n': `\n`,
	'\f': `\f`,
	'\r': `\r`,
}

func writePathKey(buf *strings.Builder, key string) {
	const hex = "0123456789abcdef"
	buf.WriteByte('\'')
	for _, char := range key {
		if char == '\'' || char == '\\' {
			buf.WriteByte('\\')
		} else if char < ' ' {
			if short := shortEscapes[char]; short != "" {
				buf.WriteString(short)
			} else {
				buf.WriteString(`\u00`)
				buf.WriteByte(hex[char>>4])
				buf.WriteByte(hex[char&15])
			}
			continue
		}
		buf.WriteRune(char)
	}
	buf.WriteByte('\'')
}
