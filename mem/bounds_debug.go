//go:build !release
// +build !release

package mem

// boundsCheckEnabled controls whether bounds checking is performed.
// In debug builds (default), bounds checking is enabled for safety.
const boundsCheckEnabled = true

// boundsCheck panics if index is out of bounds [0, length).
func boundsCheck(index, length int32) {
	if index < 0 || index >= length {
		panic("index out of bounds")
	}
}
