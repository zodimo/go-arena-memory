package mem

import (
	"errors"
	"fmt"
	"unsafe"
)

// MemSlice represents a non-owning reference to a sub-range of a MemArray.
type MemSlice[T any] struct {
	data     unsafe.Pointer
	length   int32
	capacity int32
	elemSize uintptr
}

// InternalArray returns a Go slice view of the MemSlice.
// This creates a slice header but does not allocate new memory.
func (s *MemSlice[T]) InternalArray() []T {
	if s.data == nil || s.length == 0 {
		return nil
	}
	slice := struct {
		ptr unsafe.Pointer
		len int
		cap int
	}{
		ptr: s.data,
		len: int(s.length),
		cap: int(s.capacity),
	}
	return *(*[]T)(unsafe.Pointer(&slice))
}

func (s *MemSlice[T]) Capacity() int32 {
	return s.capacity
}

func (s *MemSlice[T]) Grow(length int32) {
	if s.length+length > s.capacity {
		panic(fmt.Sprintf("MemSlice.Grow capacity exceeded: %d + %d > %d", s.length, length, s.capacity))
	}
	s.length += length
}

func (s *MemSlice[T]) Shrink(length int32) {
	if s.length < length {
		panic(fmt.Sprintf("MemSlice.Shrink length is greater than the slice length: %d < %d", s.length, length))
	}
	s.length -= length
}

func (s *MemSlice[T]) Length() int32 {
	return s.length
}

func NewMemSlice[T any](length int32) MemSlice[T] {
	var zero T
	elemSize := unsafe.Sizeof(zero)
	data := make([]T, length)
	return MemSlice[T]{
		data:     unsafe.Pointer(&data[0]),
		length:   length,
		capacity: length,
		elemSize: elemSize,
	}
}

func NewMemSliceWithData[T any](array []T) MemSlice[T] {
	var zero T
	elemSize := unsafe.Sizeof(zero)
	if len(array) == 0 {
		return MemSlice[T]{
			data:     nil,
			length:   0,
			capacity: 0,
			elemSize: elemSize,
		}
	}
	return MemSlice[T]{
		data:     unsafe.Pointer(&array[0]),
		length:   int32(len(array)),
		capacity: int32(cap(array)),
		elemSize: elemSize,
	}
}

func MSlice_Set[T any](slice *MemSlice[T], index int32, item T) {
	if !rangeCheck(index, slice.length) {
		panic(fmt.Sprintf("MemSlice.MSlice_Set index: %d, length: %d", index, slice.length))
	}
	offset := uintptr(index) * slice.elemSize
	ptr := (*T)(unsafe.Add(slice.data, offset))
	*ptr = item
}

func MSlice_Get[T any](slice *MemSlice[T], index int32) *T {
	if !rangeCheck(index, slice.length) {
		panic(fmt.Sprintf("MemSlice.MSlice_Get index: %d, length: %d", index, slice.length))
	}
	offset := uintptr(index) * slice.elemSize
	return (*T)(unsafe.Add(slice.data, offset))
}

func MSlice_GetValue[T any](slice *MemSlice[T], index int32) T {
	if !rangeCheck(index, slice.length) {
		panic(fmt.Sprintf("MemSlice.MSlice_GetValue index: %d, length: %d", index, slice.length))
	}
	offset := uintptr(index) * slice.elemSize
	return *(*T)(unsafe.Add(slice.data, offset))
}

func MArray_GetSlice[T any](array *MemArray[T], start int32, end int32) []T {
	segmentLength := end - start
	slice, err := CreateSliceFromRange[T](array, start, segmentLength)
	if err != nil {
		panic(err)
	}
	return slice.InternalArray()
}

// CreateSliceFromRange creates a non-owning slice reference from a MemArray.
// startOffset: the starting index in the base array
// segmentLength: the length of the slice to create (not an end index)
func CreateSliceFromRange[T any](baseArray *MemArray[T], startOffset int32, segmentLength int32) (MemSlice[T], error) {
	if segmentLength < 0 {
		return MemSlice[T]{}, errors.New("segmentLength cannot be negative")
	}
	if startOffset < 0 {
		return MemSlice[T]{}, errors.New("startOffset cannot be negative")
	}
	if startOffset+segmentLength > baseArray.Capacity() {
		return MemSlice[T]{}, fmt.Errorf("slice range exceeds bounds: startOffset %d + segmentLength %d > capacity %d", startOffset, segmentLength, baseArray.Capacity())
	}

	var zero T
	elemSize := unsafe.Sizeof(zero)
	baseData := baseArray.InternalArray()
	startPtr := unsafe.Add(baseData, uintptr(startOffset)*elemSize)

	return MemSlice[T]{
		data:     startPtr,
		length:   segmentLength,
		capacity: baseArray.Capacity() - startOffset,
		elemSize: elemSize,
	}, nil
}

func (slice MemSlice[T]) Get(index int32) T {
	if !rangeCheck(index, slice.length) {
		var zero T
		return zero
	}
	offset := uintptr(index) * slice.elemSize
	return *(*T)(unsafe.Add(slice.data, offset))
}

func MSlice_Grow[T any](slice *MemSlice[T], length int32) {
	slice.Grow(length)
}

func MSlice_Shrink[T any](slice *MemSlice[T], length int32) {
	slice.Shrink(length)
}
