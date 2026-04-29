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
