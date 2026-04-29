//go:build release
// +build release

package mem

const boundsCheckEnabled = false

func boundsCheck(index, length int32) {}
