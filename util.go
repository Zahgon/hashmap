package hashmap

import (
	"strconv"
)

const (
	// intSizeBytes is the size in byte of an int or uint value.
	intSizeBytes = strconv.IntSize >> 3
)

// roundUpPower2 rounds a number to the next power of 2.
func roundUpPower2(i uintptr) uintptr { _ = "STUB: not implemented"; return 0 }

// log2 computes the binary logarithm of x, rounded up to the next integer.
func log2(i uintptr) uintptr { _ = "STUB: not implemented"; return 0 }
