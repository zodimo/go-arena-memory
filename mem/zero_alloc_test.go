package mem

import (
	"testing"
)

// TestZeroAllocations_MemArray verifies that MemArray operations don't allocate
func TestZeroAllocations_MemArray(t *testing.T) {
	// Create arena once (this allocates, which is expected)
	arena, err := NewArenaWithSize(1024 * 1024)
	if err != nil {
		t.Fatalf("failed to create arena: %v", err)
	}

	// Create array once outside the benchmark
	arr, err := NewMemArrayInArena[int](arena, 1000)
	if err != nil {
		t.Fatalf("failed to create array: %v", err)
	}

	// Test that array operations don't allocate
	allocs := testing.AllocsPerRun(1000, func() {
		arr.Reset()

		// Add elements
		for i := 0; i < 100; i++ {
			arr.Add(i)
		}

		// Get elements
		_ = arr.Get(50)
		_ = arr.GetValue(25)

		// Set elements
		arr.Set(10, 999)
	})

	if allocs > 0 {
		t.Errorf("expected 0 allocations per run, got %f", allocs)
	}
}

// TestZeroAllocations_MemArrayOperations tests individual operations
func TestZeroAllocations_MemArrayOperations(t *testing.T) {
	arena, _ := NewArenaWithSize(1024 * 1024)
	arr, _ := NewMemArrayInArena[int](arena, 100)

	// Pre-populate some data
	for i := 0; i < 50; i++ {
		arr.Add(i)
	}

	t.Run("Get", func(t *testing.T) {
		allocs := testing.AllocsPerRun(1000, func() {
			_ = arr.Get(25)
		})
		if allocs > 0 {
			t.Errorf("Get: expected 0 allocations, got %f", allocs)
		}
	})

	t.Run("Add", func(t *testing.T) {
		allocs := testing.AllocsPerRun(100, func() {
			arr.Reset()
			arr.Add(42)
		})
		if allocs > 0 {
			t.Errorf("Add: expected 0 allocations, got %f", allocs)
		}
	})

	t.Run("Set", func(t *testing.T) {
		arr.Reset()
		for i := 0; i < 10; i++ {
			arr.Add(i)
		}
		allocs := testing.AllocsPerRun(1000, func() {
			arr.Set(5, 999)
		})
		if allocs > 0 {
			t.Errorf("Set: expected 0 allocations, got %f", allocs)
		}
	})

	t.Run("Reset", func(t *testing.T) {
		allocs := testing.AllocsPerRun(1000, func() {
			arr.Reset()
		})
		if allocs > 0 {
			t.Errorf("Reset: expected 0 allocations, got %f", allocs)
		}
	})
}

// TestZeroAllocations_HashMap verifies that HashMap operations don't allocate
func TestZeroAllocations_HashMap(t *testing.T) {
	// Create arena once (this allocates, which is expected)
	arena, err := NewArenaWithSize(1024 * 1024)
	if err != nil {
		t.Fatalf("failed to create arena: %v", err)
	}

	// Create hashmap context once outside the benchmark
	htx := &HashMapContext[int]{
		HashMapInternal: *NewMemArrayInArenaUnsafe[HashMapItem[int]](arena, 1000),
		HashMap:         *NewMemArrayInArenaUnsafe[int32](arena, 100, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)),
		Generation:      0,
	}

	t.Run("AddHashMapItem", func(t *testing.T) {
		val := 42
		hash := HashNumber(1, 0)

		allocs := testing.AllocsPerRun(100, func() {
			htx.HashMapInternal.Reset()
			htx.HashMap.Reset()
			htx.Generation = 0
			_, _ = AddHashMapItem(htx, hash, &val)
		})
		if allocs > 0 {
			t.Errorf("AddHashMapItem: expected 0 allocations, got %f", allocs)
		}
	})

	t.Run("GetHashMapItem", func(t *testing.T) {
		val := 42
		hash := HashNumber(2, 0)
		_, _ = AddHashMapItem(htx, hash, &val)

		allocs := testing.AllocsPerRun(1000, func() {
			_, _ = GetHashMapItem[int](htx, hash.Id)
		})
		if allocs > 0 {
			t.Errorf("GetHashMapItem: expected 0 allocations, got %f", allocs)
		}
	})

	t.Run("DeleteHashMapItem", func(t *testing.T) {
		val := 42
		hash := HashNumber(3, 0)
		_, _ = AddHashMapItem(htx, hash, &val)

		allocs := testing.AllocsPerRun(100, func() {
			_, _ = DeleteHashMapItem[int](htx, hash.Id)
			// Re-add for next iteration
			_, _ = AddHashMapItem(htx, hash, &val)
		})
		// Note: DeleteHashMapItem allocates 1 when copying the struct (contains string)
		if allocs > 1 {
			t.Errorf("DeleteHashMapItem: expected at most 1 allocation, got %f", allocs)
		}
	})

	t.Run("IterateHashMap", func(t *testing.T) {
		htx.HashMapInternal.Reset()
		htx.HashMap.Reset()
		htx.Generation = 0

		// Add some items
		for i := uint32(0); i < 10; i++ {
			val := int(i)
			hash := HashNumber(i+100, 0)
			_, _ = AddHashMapItem(htx, hash, &val)
		}

		allocs := testing.AllocsPerRun(100, func() {
			count := 0
			for _, item := range IterateHashMap(htx) {
				count++
				_ = item
			}
		})
		if allocs > 0 {
			t.Errorf("IterateHashMap: expected 0 allocations, got %f", allocs)
		}
	})
}

// NewMemArrayInArenaUnsafe creates a MemArray in arena, panicking on error
func NewMemArrayInArenaUnsafe[T any](arena *Arena, capacity int32, options ...MemArrayOption[T]) *MemArray[T] {
	arr, err := NewMemArrayInArena[T](arena, capacity, options...)
	if err != nil {
		panic(err)
	}
	return arr
}
