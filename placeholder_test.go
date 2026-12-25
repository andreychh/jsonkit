/*
SPDX-FileCopyrightText: 2026 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package jsonkit //nolint:testpackage // The temporary coverage test calls an unexported function.

import "testing"

// TestPlaceholder keeps the coverage report nonempty until real tests exist.
func TestPlaceholder(t *testing.T) {
	t.Parallel()

	if !placeholder() {
		t.Fatal("expected placeholder to return true")
	}
}
