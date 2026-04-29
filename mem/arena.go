// Copyright (c) 2024 Nic Barker
// Copyright (c) 2024 go-arena-memory contributors
//
// This software is provided 'as-is', without any express or implied warranty.
// See LICENSE file for full license text.
package mem

import (
	"errors"
	"unsafe"
)

// Arena represents the Arena structure for memory management.
// It acts as a bump-pointer allocator over a pre-allocated memory block.
type Arena struct {
	// NextAllocation (uintptr_t): Tracks the offset in 'Memory' where the next allocation will begin.
	NextAllocation uintptr

	// Capacity (size_t): The total size (in bytes) of the memory block.
	Capacity uintptr

	// Memory (char *): The actual contiguous memory block managed by the arena.
	Memory uintptr

	// basePtr is a pointer to the base of the memory block, used for safe pointer arithmetic
	// with the race detector. This keeps the connection to the original allocation.
	basePtr *byte

	// ArenaResetOffset is the boundary between Persistent and Ephemeral memory.
	// This field is crucial for the O(1) frame reset mechanism described in the training module.
	ArenaResetOffset uintptr

	// CacheLineSize is the size of the cache line to use for alignment.
	CacheLineSize uintptr
}
type ArenaOptions struct {
	CacheLineSize uintptr
}

type ArenaOption func(*ArenaOptions)

func ArenaWithCacheLineSize(size uintptr) ArenaOption {
	return func(o *ArenaOptions) {
		o.CacheLineSize = size
	}
}

func defaultArenaOptions() ArenaOptions {
	return ArenaOptions{
		CacheLineSize: 64,
	}
}

func NewArenaWithSize(size int) (*Arena, error) {
	memory := make([]byte, size)
	return NewArena(memory)
}

func NewArenaWithSizeUnsafe(size int) *Arena {
	memory := make([]byte, size)
	arena, err := NewArena(memory)
	if err != nil {
		panic(err)
	}
	return arena
}

// NewArena initializes the Arena structure with a pre-allocated byte slice.
func NewArena(memory []byte, options ...ArenaOption) (*Arena, error) {
	opts := defaultArenaOptions()
	for _, option := range options {
		option(&opts)
	}

	if len(memory) == 0 {
		return nil, errors.New("memory cannot be empty")
	}

	memStartPtr := uintptr(unsafe.Pointer(&memory[0]))

	a := &Arena{
		Memory:           memStartPtr,
		basePtr:          &memory[0],
		Capacity:         uintptr(len(memory)),
		NextAllocation:   0,
		ArenaResetOffset: 0,
		CacheLineSize:    opts.CacheLineSize,
	}

	return a, nil
}

// Allocate attempts to allocate a block of memory of the given size from the arena.
// It returns the address of the allocated memory and an error if the allocation fails.
func (a *Arena) Allocate(size uintptr) (uintptr, error) {
	// Calculate alignment padding to ensure cache-line alignment
	alignmentPadding := (a.CacheLineSize - (a.NextAllocation % a.CacheLineSize)) & (a.CacheLineSize - 1)
	alignedOffset := a.NextAllocation + alignmentPadding
	nextAllocOffset := alignedOffset + size

	// Check capacity against the actual end offset (including alignment padding)
	if nextAllocOffset > a.Capacity {
		return 0, errors.New("arena capacity exceeded: cannot allocate required memory")
	}

	// Return the aligned allocation address
	thisAllocationOffset := a.Memory + alignedOffset
	a.NextAllocation = nextAllocOffset
	return thisAllocationOffset, nil
}

// AllocatePointer allocates memory and returns an unsafe.Pointer derived from basePtr.
// This maintains pointer provenance for race detector safety.
func (a *Arena) AllocatePointer(size uintptr) (unsafe.Pointer, error) {
	alignmentPadding := (a.CacheLineSize - (a.NextAllocation % a.CacheLineSize)) & (a.CacheLineSize - 1)
	alignedOffset := a.NextAllocation + alignmentPadding
	nextAllocOffset := alignedOffset + size

	if nextAllocOffset > a.Capacity {
		return nil, errors.New("arena capacity exceeded: cannot allocate required memory")
	}

	// Use unsafe.Add to maintain pointer provenance for race detector
	ptr := unsafe.Add(unsafe.Pointer(a.basePtr), alignedOffset)
	a.NextAllocation = nextAllocOffset
	return ptr, nil
}

func (a *Arena) Array_Allocate_Arena(capacity int32, itemSize uint32) (uintptr, error) {
	totalSizeBytes := uintptr(capacity) * uintptr(itemSize)
	return a.Allocate(totalSizeBytes)
}

// InitializePersistentMemory marks the end of the persistent region.
// All future allocations up to this point are considered persistent (retained across frames).
func (a *Arena) InitializePersistentMemory() {
	a.ArenaResetOffset = a.NextAllocation
}

// It instantly "frees" all transient data by moving the allocation pointer back
// to the boundary, achieving O(1) performance for frame-to-frame reset.
func (a *Arena) ResetEphemeralMemory() {
	a.NextAllocation = a.ArenaResetOffset

	// In a production system, you might optionally zero out the memory from
	// the reset offset to the current end to clear stale data, though this
	// would trade speed for safety/cleanness.
}

// AllocateStruct allocates space for a single instance of type T from the arena
// and returns a pointer (*T) to that memory location.
// This method relies on Go's 'unsafe' package to type-cast the memory address.
func AllocateStruct[T any](a *Arena) (*T, error) {
	// 1. Determine the size and alignment requirements for the type T
	var zero T
	return AllocateStructObject(a, zero)

}
func AllocateStructObject[T any](a *Arena, obj T) (*T, error) {
	// 1. Determine the size and alignment requirements for the type T
	size := unsafe.Sizeof(obj)

	// b. Add the offset to get the address of the newly allocated struct's memory
	structAddress, err := a.Allocate(size)
	if err != nil {
		return nil, err
	}

	// c. Convert uintptr address to pointer using unsafe.Add to maintain connection
	// to the original allocation for race detector validation
	basePtr := uintptr(unsafe.Pointer(a.basePtr))
	offset := structAddress - basePtr
	ptr := (*T)(unsafe.Add(unsafe.Pointer(a.basePtr), offset))

	// Copy the obj data into the allocated struct
	*ptr = obj
	return ptr, nil
}

// AllocateSlice allocates a Go slice backed by arena memory.
// The slice header itself may escape, but the backing array stays in arena.
// This is useful when you need a slice-compatible interface but want arena allocation.
func AllocateSlice[T any](a *Arena, length, capacity int32) ([]T, error) {
	if length > capacity {
		return nil, errors.New("length cannot exceed capacity")
	}
	if capacity <= 0 {
		return nil, errors.New("capacity must be positive")
	}

	var zero T
	elemSize := unsafe.Sizeof(zero)
	elemAlign := unsafe.Alignof(zero)

	totalSize := elemSize * uintptr(capacity)
	ptr, err := a.AllocatePointer(totalSize + elemAlign)
	if err != nil {
		return nil, err
	}

	alignmentPadding := (elemAlign - (uintptr(ptr) % elemAlign)) & (elemAlign - 1)
	alignedPtr := unsafe.Add(ptr, alignmentPadding)

	slice := struct {
		ptr unsafe.Pointer
		len int
		cap int
	}{
		ptr: alignedPtr,
		len: int(length),
		cap: int(capacity),
	}

	return *(*[]T)(unsafe.Pointer(&slice)), nil
}

// AllocateArray allocates a fixed-size array from the arena.
// Returns a pointer to the array (not a slice).
// This is more efficient than AllocateSlice when you know the size at compile time.
func AllocateArray[T any](a *Arena, size int32) (unsafe.Pointer, error) {
	if size <= 0 {
		return nil, errors.New("size must be positive")
	}

	var zero T
	elemSize := unsafe.Sizeof(zero)
	elemAlign := unsafe.Alignof(zero)

	totalSize := elemSize * uintptr(size)
	ptr, err := a.AllocatePointer(totalSize + elemAlign)
	if err != nil {
		return nil, err
	}

	alignmentPadding := (elemAlign - (uintptr(ptr) % elemAlign)) & (elemAlign - 1)
	alignedPtr := unsafe.Add(ptr, alignmentPadding)

	return alignedPtr, nil
}
