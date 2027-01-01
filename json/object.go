/*
SPDX-FileCopyrightText: 2026 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package json

import (
	"errors"
	"iter"
	"slices"
	"strings"
)

// Member pairs a decoded name with a valid JSON value. Its zero value is
// invalid.
type Member struct {
	name  String
	value Value
}

// NewMember pairs name with value. The value must be a valid [Value].
func NewMember(name String, value Value) Member { return Member{name: name, value: value} }

// Object holds members with unique decoded names in document order. Its zero
// value is empty. It implements [Value].
type Object struct {
	members []Member
	// index permutes positions in members by strictly increasing name.
	index []int
}

// NewObject copies the supplied valid members in argument order. It returns
// an error if two members have the same name. Names are compared exactly,
// without case folding or Unicode normalization.
func NewObject(members ...Member) (Object, error) {
	obj, err := newObject(members)
	if err != nil {
		return Object{}, err
	}
	obj.members = slices.Clone(members)
	return obj, nil
}

// newObject takes ownership of members on success.
func newObject(members []Member) (Object, error) {
	index := make([]int, len(members))
	for i := range index {
		index[i] = i
	}
	slices.SortFunc(index, func(i, j int) int {
		return strings.Compare(members[i].name.s, members[j].name.s)
	})
	for i := 1; i < len(index); i++ {
		if members[index[i-1]].name == members[index[i]].name {
			return Object{}, errors.New("object member names must be unique")
		}
	}
	return Object{members: members, index: index}, nil
}

// Type implements [Value.Type] and returns [TypeObject].
func (Object) Type() Type { return TypeObject }

// Len returns the number of members.
func (o Object) Len() int { return len(o.members) }

// Lookup returns the value for name and reports whether the member exists.
// It compares decoded names exactly, as described by [NewObject].
func (o Object) Lookup(name string) (Value, bool) {
	position, ok := slices.BinarySearchFunc(o.index, name, func(pos int, name string) int {
		return strings.Compare(o.members[pos].name.s, name)
	})
	if !ok {
		return nil, false
	}
	return o.members[o.index[position]].value, true
}

// All yields decoded names and values in document order.
func (o Object) All() iter.Seq2[string, Value] {
	return func(yield func(string, Value) bool) {
		for _, m := range o.members {
			if !yield(m.name.s, m.value) {
				return
			}
		}
	}
}

// String implements [Value.String] for an object.
func (o Object) String() string { return display(o) }

func (Object) isValue() {}
