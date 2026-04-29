package mem

import (
	"fmt"
	"unsafe"
)

// MemArray is a generic array backed by arena memory.
// It uses raw pointer arithmetic for zero-allocation operations.
type MemArray[T any] struct {
	capacity      int32          // Maximum number of elements
	length        int32          // Current number of elements
	data          unsafe.Pointer // Raw pointer into arena memory
	elemSize      uintptr        // Sizeof(T) for pointer arithmetic
	elemAlign     uintptr        // Alignof(T) for safety
	arena         *Arena         // Reference to backing arena (optional, for debugging)
	isHashmap     bool           // True if this is a hashmap (pre-initialized)
	zeroValue     T              // Zero value for uninitialized access
	zeroValuePtr  *T             // Pointer to zero value
	hashInitialised bool
}

// Length returns the current number of elements in the array.
func (m *MemArray[T]) Length() int32 {
	return m.length
}

// Capacity returns the maximum number of elements the array can hold.
func (m *MemArray[T]) Capacity() int32 {
	return m.capacity
}

// Add appends an item to the end of the array and returns a pointer to it.
func (m *MemArray[T]) Add(item T) *T {
	if m.length >= m.capacity {
		panic(fmt.Sprintf("MemArray.Add capacity exceeded: %d >= %d", m.length, m.capacity))
	}
	ptr := m.getUnchecked(m.length)
	*ptr = item
	m.length++
	return ptr
}

// Get returns a pointer to the element at the given index.
// Panics if the index is out of bounds.
func (m *MemArray[T]) Get(index int32) *T {
	if index < 0 || index >= m.length {
		panic(fmt.Sprintf("MemArray.Get index out of bounds: %d, length: %d", index, m.length))
	}
	return m.getUnchecked(index)
}

// GetUnsafe returns a pointer to the element at the given index without bounds checking.
// If the index is beyond the current length but within capacity, returns a pointer to zero value.
func (m *MemArray[T]) GetUnsafe(index int32) *T {
	if index < 0 || index >= m.capacity {
		panic(fmt.Sprintf("MemArray.GetUnsafe index out of bounds: %d, capacity: %d", index, m.capacity))
	}
	if index >= m.length {
		return m.zeroValuePtr
	}
	return m.getUnchecked(index)
}

// GetValueUnsafe returns the value at the given index without bounds checking.
func (m *MemArray[T]) GetValueUnsafe(index int32) T {
	if index < 0 || index >= m.capacity {
		panic(fmt.Sprintf("MemArray.GetValueUnsafe index out of bounds: %d, capacity: %d", index, m.capacity))
	}
	if index >= m.length {
		return m.zeroValue
	}
	return *m.getUnchecked(index)
}

// Set sets the element at the given index to the provided value.
// Panics if the index is out of bounds.
func (m *MemArray[T]) Set(index int32, item T) {
	if index < 0 || index >= m.length {
		panic(fmt.Sprintf("MemArray.Set index out of bounds: %d, length: %d", index, m.length))
	}
	*m.getUnchecked(index) = item
}

// GetValue returns the value at the given index.
// Panics if the index is out of bounds.
func (m *MemArray[T]) GetValue(index int32) T {
	if index < 0 || index >= m.length {
		panic(fmt.Sprintf("MemArray.GetValue index out of bounds: %d, length: %d", index, m.length))
	}
	return *m.getUnchecked(index)
}

// RemoveSwapback removes the element at the given index by swapping it with the last element.
// Returns the removed element. Panics if the index is out of bounds.
func (m *MemArray[T]) RemoveSwapback(index int32) T {
	if index < 0 || index >= m.length {
		panic(fmt.Sprintf("MemArray.RemoveSwapback index out of bounds: %d, length: %d", index, m.length))
	}

	removed := *m.getUnchecked(index)
	lastIndex := m.length - 1

	if index != lastIndex {
		*m.getUnchecked(index) = *m.getUnchecked(lastIndex)
	}

	m.length--
	return removed
}

// Reset resets the array length to 0.
// For hashmaps, it also zeroes out all elements.
func (m *MemArray[T]) Reset() {
	if m.isHashmap {
		for i := int32(0); i < m.capacity; i++ {
			*m.getUnchecked(i) = m.zeroValue
		}
		m.length = m.capacity
	} else {
		m.length = 0
	}
}

// Shrink reduces the length by the given amount.
func (m *MemArray[T]) Shrink(amount int32) {
	if m.length < amount {
		panic(fmt.Sprintf("MemArray.Shrink length %d is less than shrink amount %d", m.length, amount))
	}
	m.length -= amount
}

// Grow increases the length by the given amount.
func (m *MemArray[T]) Grow(amount int32) {
	if m.length+amount > m.capacity {
		panic(fmt.Sprintf("MemArray.Grow capacity exceeded: %d + %d > %d", m.length, amount, m.capacity))
	}
	m.length += amount
}

// Prefetch hints to the CPU that the element at the given index will be accessed soon.
// This can improve performance for sequential access patterns.
func (m *MemArray[T]) Prefetch(index int32) {
	if index >= 0 && index < m.capacity {
		ptr := unsafe.Add(m.data, uintptr(index)*m.elemSize)
		PrefetchRead(ptr, 3)
	}
}

// isFull returns true if the array is at capacity.
func (m *MemArray[T]) isFull() bool {
	return m.length >= m.capacity
}

// InternalArray returns the internal unsafe.Pointer.
// This is provided for compatibility with existing code.
func (m *MemArray[T]) InternalArray() unsafe.Pointer {
	return m.data
}

// getUnchecked returns a pointer to the element at the given index without bounds checking.
func (m *MemArray[T]) getUnchecked(index int32) *T {
	offset := uintptr(index) * m.elemSize
	ptr := unsafe.Add(m.data, offset)
	return (*T)(ptr)
}

// initHashMap initializes the hashmap by filling it with zero values.
func (m *MemArray[T]) initHashMap() {
	if m.hashInitialised {
		return
	}
	m.hashInitialised = true
	for i := int32(0); i < m.capacity; i++ {
		*m.getUnchecked(i) = m.zeroValue
	}
	m.length = m.capacity
}

// MemArrayOptions holds options for creating a MemArray.
type MemArrayOptions[T any] struct {
	IsHashmap     bool
	ZeroValue     T
	ZeroValuePtr  *T
	InitialLength int32
}

// MemArrayOption is a functional option for MemArray creation.
type MemArrayOption[T any] func(*MemArrayOptions[T])

func MemArrayWithIsHashmap[T any]() MemArrayOption[T] {
	return func(o *MemArrayOptions[T]) {
		o.IsHashmap = true
	}
}

func MemArrayWithZeroValue[T any](value T) MemArrayOption[T] {
	return func(o *MemArrayOptions[T]) {
		o.ZeroValue = value
	}
}

func MemArrayWithZeroValuePtr[T any](value *T) MemArrayOption[T] {
	return func(o *MemArrayOptions[T]) {
		o.ZeroValuePtr = value
	}
}

func MemArrayWithInitialLength[T any](length int32) MemArrayOption[T] {
	return func(o *MemArrayOptions[T]) {
		o.InitialLength = length
	}
}

// NewMemArrayInArena creates a new MemArray backed by the given arena.
// This is the zero-allocation constructor that allocates raw memory from the arena.
func NewMemArrayInArena[T any](arena *Arena, capacity int32, options ...MemArrayOption[T]) (*MemArray[T], error) {
	if capacity <= 0 {
		return nil, fmt.Errorf("capacity must be positive, got %d", capacity)
	}

	var zero T
	elemSize := unsafe.Sizeof(zero)
	elemAlign := unsafe.Alignof(zero)

	totalSize := elemSize * uintptr(capacity)

	// Allocate extra space for alignment padding
	ptr, err := arena.AllocatePointer(totalSize + elemAlign)
	if err != nil {
		return nil, fmt.Errorf("failed to allocate array memory: %w", err)
	}

	alignmentPadding := (elemAlign - (uintptr(ptr) % elemAlign)) & (elemAlign - 1)
	alignedPtr := unsafe.Add(ptr, alignmentPadding)

	opts := MemArrayOptions[T]{
		ZeroValue:    zero,
		ZeroValuePtr: &zero,
	}
	for _, option := range options {
		option(&opts)
	}

	m := &MemArray[T]{
		capacity:      capacity,
		length:        opts.InitialLength,
		data:          alignedPtr,
		elemSize:      elemSize,
		elemAlign:     elemAlign,
		arena:         arena,
		isHashmap:     opts.IsHashmap,
		zeroValue:     opts.ZeroValue,
		zeroValuePtr:  opts.ZeroValuePtr,
	}

	if m.zeroValuePtr == nil {
		m.zeroValuePtr = &m.zeroValue
	}

	if opts.IsHashmap {
		m.initHashMap()
	}

	return m, nil
}

// rangeCheck verifies that index is within [0, length)
func rangeCheck(index int32, length int32) bool {
	return index >= 0 && index < length
}

// MArray_Get is a convenience function to get an element from the array.
func MArray_Get[T any](array *MemArray[T], index int32) *T {
	return array.Get(index)
}

// MArray_GetUnsafe is a convenience function to get an element without bounds checking.
func MArray_GetUnsafe[T any](array *MemArray[T], index int32) *T {
	return array.GetUnsafe(index)
}

// MArray_GetValue is a convenience function to get a value from the array.
func MArray_GetValue[T any](array *MemArray[T], index int32) T {
	return array.GetValue(index)
}

// MArray_Add is a convenience function to add an element to the array.
func MArray_Add[T any](array *MemArray[T], item T) *T {
	return array.Add(item)
}

// MArray_Set is a convenience function to set an element in the array.
func MArray_Set[T any](array *MemArray[T], index int32, item T) {
	array.Set(index, item)
}

// MArray_RemoveSwapback is a convenience function to remove an element from the array.
func MArray_RemoveSwapback[T any](array *MemArray[T], index int32) T {
	return array.RemoveSwapback(index)
}

// MArray_Reset is a convenience function to reset the array.
func MArray_Reset[T any](array *MemArray[T]) {
	array.Reset()
}

// MArray_GetAll is a convenience function that returns a slice of all elements.
// Note: This creates a slice header but does not allocate new memory.
func MArray_GetAll[T any](array *MemArray[T]) []T {
	// Create slice header pointing to arena memory
	slice := struct {
		ptr unsafe.Pointer
		len int
		cap int
	}{
		ptr: array.data,
		len: int(array.length),
		cap: int(array.capacity),
	}
	return *(*[]T)(unsafe.Pointer(&slice))
}

// MArray_Shrink is a convenience function to shrink the array.
func MArray_Shrink[T any](array *MemArray[T], length int32) {
	array.Shrink(length)
}

// MArray_Grow is a convenience function to grow the array.
func MArray_Grow[T any](array *MemArray[T], length int32) {
	array.Grow(length)
}

// MArray_IndexOf returns the index of the given item pointer in the array.
// Panics if the pointer is not found in the array.
func MArray_IndexOf[T any](array *MemArray[T], item *T) int32 {
	itemAddr := uintptr(unsafe.Pointer(item))
	baseAddr := uintptr(array.data)

	if itemAddr < baseAddr || itemAddr >= baseAddr+uintptr(array.length)*array.elemSize {
		panic(fmt.Sprintf("MemArray.IndexOf pointer not in array range: %v", item))
	}

	offset := itemAddr - baseAddr
	index := int32(offset / array.elemSize)
	return index
}

// NewMemArray creates a MemArray backed by a new arena allocated with the given capacity.
// This is a convenience function for backward compatibility.
func NewMemArray[T any](capacity int32, options ...MemArrayOption[T]) MemArray[T] {
	var zero T
	elemSize := unsafe.Sizeof(zero)
	elemAlign := unsafe.Alignof(zero)
	sizeOfArray := int(uintptr(capacity) * elemSize)
	// Allocate extra space for alignment padding
	arena := NewArenaWithSizeUnsafe(sizeOfArray + int(elemAlign))
	arr, err := NewMemArrayInArena[T](arena, capacity, options...)
	if err != nil {
		panic(err)
	}
	return *arr
}

// MemArrayWithArena is a no-op option for backward compatibility.
// The arena is now always required and passed as the first argument to NewMemArrayInArena.
func MemArrayWithArena[T any](arena *Arena) MemArrayOption[T] {
	return func(o *MemArrayOptions[T]) {}
}
