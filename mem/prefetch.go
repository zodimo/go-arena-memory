package mem

import (
	"unsafe"
)

// PrefetchRead hints to the CPU that data at the given address will be read soon.
// This is a no-op on platforms that don't support prefetching.
// The locality parameter indicates cache level:
//   0 - No temporal locality (data used once)
//   1 - Low temporal locality
//   2 - Moderate temporal locality
//   3 - High temporal locality (keep in all cache levels)
func PrefetchRead(addr unsafe.Pointer, locality int) {
	if addr == nil {
		return
	}
	// Use CPU prefetch instruction via assembly
	// This is only implemented for amd64, on other platforms it's a no-op
	prefetch(addr, locality)
}

// prefetch is the platform-specific implementation.
// For non-amd64 platforms, this is a no-op.
func prefetch(addr unsafe.Pointer, locality int) {
	// No-op on unsupported platforms
}
