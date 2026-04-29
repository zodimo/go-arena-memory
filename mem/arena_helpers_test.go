package mem

import (
	"testing"
	"unsafe"
)

func TestAllocateSlice(t *testing.T) {
	t.Run("allocates slice successfully", func(t *testing.T) {
		arena, _ := NewArenaWithSize(1024)
		slice, err := AllocateSlice[int](arena, 10, 100)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(slice) != 10 {
			t.Errorf("expected length 10, got %d", len(slice))
		}
		if cap(slice) != 100 {
			t.Errorf("expected capacity 100, got %d", cap(slice))
		}
	})

	t.Run("slice is writable", func(t *testing.T) {
		arena, _ := NewArenaWithSize(1024)
		slice, _ := AllocateSlice[int](arena, 10, 100)
		
		slice[0] = 42
		if slice[0] != 42 {
			t.Errorf("expected slice[0] = 42, got %d", slice[0])
		}
	})

	t.Run("rejects length > capacity", func(t *testing.T) {
		arena, _ := NewArenaWithSize(1024)
		_, err := AllocateSlice[int](arena, 100, 10)
		if err == nil {
			t.Fatal("expected error when length > capacity")
		}
	})

	t.Run("rejects zero capacity", func(t *testing.T) {
		arena, _ := NewArenaWithSize(1024)
		_, err := AllocateSlice[int](arena, 0, 0)
		if err == nil {
			t.Fatal("expected error when capacity is zero")
		}
	})

	t.Run("rejects negative capacity", func(t *testing.T) {
		arena, _ := NewArenaWithSize(1024)
		_, err := AllocateSlice[int](arena, -10, -100)
		if err == nil {
			t.Fatal("expected error when capacity is negative")
		}
	})
}

func TestAllocateArray(t *testing.T) {
	t.Run("allocates array successfully", func(t *testing.T) {
		arena, _ := NewArenaWithSize(1024)
		ptr, err := AllocateArray[int](arena, 100)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ptr == nil {
			t.Fatal("expected non-nil pointer")
		}
	})

	t.Run("array is accessible", func(t *testing.T) {
		arena, _ := NewArenaWithSize(1024)
		ptr, _ := AllocateArray[int](arena, 100)
		
		// Convert to slice for easier access in test
		arr := (*[100]int)(ptr)
		arr[0] = 42
		arr[99] = 100
		
		if arr[0] != 42 {
			t.Errorf("expected arr[0] = 42, got %d", arr[0])
		}
		if arr[99] != 100 {
			t.Errorf("expected arr[99] = 100, got %d", arr[99])
		}
	})

	t.Run("rejects zero size", func(t *testing.T) {
		arena, _ := NewArenaWithSize(1024)
		_, err := AllocateArray[int](arena, 0)
		if err == nil {
			t.Fatal("expected error when size is zero")
		}
	})

	t.Run("rejects negative size", func(t *testing.T) {
		arena, _ := NewArenaWithSize(1024)
		_, err := AllocateArray[int](arena, -100)
		if err == nil {
			t.Fatal("expected error when size is negative")
		}
	})

	t.Run("allocation respects alignment", func(t *testing.T) {
		type AlignedStruct struct {
			A int64
			B float64
		}
		
		arena, _ := NewArenaWithSize(1024)
		ptr, _ := AllocateArray[AlignedStruct](arena, 10)
		
		// Check alignment
		addr := uintptr(ptr)
		align := unsafe.Alignof(AlignedStruct{})
		if addr%uintptr(align) != 0 {
			t.Errorf("array not properly aligned: address %d, alignment %d", addr, align)
		}
	})
}

func TestAllocateSliceZeroAllocations(t *testing.T) {
	arena, _ := NewArenaWithSize(1024 * 1024)

	allocs := testing.AllocsPerRun(1000, func() {
		_, err := AllocateSlice[int](arena, 10, 100)
		if err != nil {
			// Reset and retry
			arena.ResetEphemeralMemory()
			_, _ = AllocateSlice[int](arena, 10, 100)
		}
	})

	if allocs > 0 {
		t.Errorf("expected 0 allocations, got %f", allocs)
	}
}

func TestAllocateArrayZeroAllocations(t *testing.T) {
	arena, _ := NewArenaWithSize(1024 * 1024)

	allocs := testing.AllocsPerRun(1000, func() {
		_, err := AllocateArray[int](arena, 100)
		if err != nil {
			arena.ResetEphemeralMemory()
			_, _ = AllocateArray[int](arena, 100)
		}
	})

	if allocs > 0 {
		t.Errorf("expected 0 allocations, got %f", allocs)
	}
}
