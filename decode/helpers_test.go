/*
SPDX-FileCopyrightText: 2027 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package decode_test

import (
	"errors"
	"testing"

	"github.com/andreychh/jsonkit/decode"
	"github.com/andreychh/jsonkit/json"
)

func parse(t *testing.T, raw string) json.Value {
	t.Helper()
	v, err := json.Parse([]byte(raw))
	if err != nil {
		t.Fatalf("Parse(%q) must succeed, got error %v", raw, err)
	}
	return v
}

func assertPath(t *testing.T, err *decode.Error, path string) {
	t.Helper()
	if err == nil {
		t.Fatalf("decoding must fail at %s, got nil", path)
	}
	if got := err.Path().JSONPath(); got != path {
		t.Errorf("error path must equal %q, got %q", path, got)
	}
}

func assertFailure(t *testing.T, err *decode.Error, path string, cause error) {
	t.Helper()
	assertPath(t, err, path)
	//nolint:errorlint // Unwrap must return the original cause directly.
	if got := err.Unwrap(); got != cause {
		t.Errorf("cause must be the original error %p, got %p", cause, got)
	}
}

func assertMatchingFailure(t *testing.T, err *decode.Error, path string, cause error) {
	t.Helper()
	assertPath(t, err, path)
	if !errors.Is(err, cause) {
		t.Errorf("error must match %v, got %v", cause, err)
	}
}

func assertTypeError(t *testing.T, err *decode.Error, path string, expected, actual json.Type) {
	t.Helper()
	assertPath(t, err, path)
	mismatch, ok := errors.AsType[*decode.TypeError](err)
	if !ok {
		t.Fatalf("error must match *decode.TypeError, got %v", err)
	}
	if got := mismatch.Expected(); got != expected {
		t.Errorf("expected type must equal %v, got %v", expected, got)
	}
	if got := mismatch.Actual(); got != actual {
		t.Errorf("actual type must equal %v, got %v", actual, got)
	}
}
