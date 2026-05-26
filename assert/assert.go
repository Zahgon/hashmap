// Package assert contains test assertion helpers.
package assert

import (
	"testing"
)

func equal(expected, actual any) bool { _ = "STUB: not implemented"; return false }

func fail(t *testing.T, message string, errorMessage ...string) { _ = "STUB: not implemented"; return }

// Equal asserts that two objects are equal.
func Equal(t *testing.T, expected, actual any, errorMessage ...string) {
	_ = "STUB: not implemented"
	return
}

// True asserts that the specified value is true.
func True(t *testing.T, value bool, errorMessage ...string) { _ = "STUB: not implemented"; return }

// False asserts that the specified value is false.
func False(t *testing.T, value bool, errorMessage ...string) { _ = "STUB: not implemented"; return }
