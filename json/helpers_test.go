/*
SPDX-FileCopyrightText: 2026 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package json_test

import (
	"testing"

	"github.com/andreychh/jsonkit/json"
)

func newString(t *testing.T, s string) json.String {
	t.Helper()
	v, err := json.NewString(s)
	if err != nil {
		t.Fatalf("NewString(%q) must succeed, got error %v", s, err)
	}
	return v
}

func newObject(t *testing.T, members []json.Member) json.Object {
	t.Helper()
	v, err := json.NewObject(members...)
	if err != nil {
		t.Fatalf("NewObject must succeed, got error %v", err)
	}
	return v
}

func assertParseFailure(t *testing.T, got json.Value, err error) {
	t.Helper()
	if err == nil || got != nil {
		t.Errorf("Parse must return nil and an error, got (%T, %v)", got, err)
	}
}
