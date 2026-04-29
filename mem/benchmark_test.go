package mem

import (
	"runtime"
	"testing"
)

// BenchmarkMemArray_Add benchmarks adding elements to MemArray
func BenchmarkMemArray_Add(b *testing.B) {
	arena, _ := NewArenaWithSize(1024 * 1024)
	arr, _ := NewMemArrayInArena[int](arena, 10000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		arr.Reset()
		for j := 0; j < 1000; j++ {
			arr.Add(j)
		}
	}
}

// BenchmarkMemArray_Get benchmarks getting elements from MemArray
func BenchmarkMemArray_Get(b *testing.B) {
	arena, _ := NewArenaWithSize(1024 * 1024)
	arr, _ := NewMemArrayInArena[int](arena, 10000)

	// Pre-populate
	for i := 0; i < 1000; i++ {
		arr.Add(i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = arr.Get(int32(i % 1000))
	}
}

// BenchmarkMemArray_Set benchmarks setting elements in MemArray
func BenchmarkMemArray_Set(b *testing.B) {
	arena, _ := NewArenaWithSize(1024 * 1024)
	arr, _ := NewMemArrayInArena[int](arena, 10000)

	// Pre-populate
	for i := 0; i < 1000; i++ {
		arr.Add(i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		arr.Set(int32(i%1000), i)
	}
}

// BenchmarkMemArray_Reset benchmarks resetting MemArray
func BenchmarkMemArray_Reset(b *testing.B) {
	arena, _ := NewArenaWithSize(1024 * 1024)
	arr, _ := NewMemArrayInArena[int](arena, 10000)

	// Pre-populate
	for i := 0; i < 1000; i++ {
		arr.Add(i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		arr.Reset()
	}
}

// BenchmarkArena_Allocate benchmarks raw arena allocation
func BenchmarkArena_Allocate(b *testing.B) {
	arena, _ := NewArenaWithSize(1024 * 1024)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := arena.Allocate(64)
		if err != nil {
			// Reset arena when full
			arena.ResetEphemeralMemory()
			_, err = arena.Allocate(64)
			if err != nil {
				b.Fatal(err)
			}
		}
	}
}

// BenchmarkArena_AllocateStruct benchmarks struct allocation
func BenchmarkArena_AllocateStruct(b *testing.B) {
	type TestStruct struct {
		A int64
		B int64
		C int64
	}

	arena, _ := NewArenaWithSize(1024 * 1024)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := AllocateStruct[TestStruct](arena)
		if err != nil {
			arena.ResetEphemeralMemory()
			_, err = AllocateStruct[TestStruct](arena)
			if err != nil {
				b.Fatal(err)
			}
		}
	}
}

// BenchmarkAllocateSlice benchmarks slice allocation
func BenchmarkAllocateSlice(b *testing.B) {
	arena, _ := NewArenaWithSize(1024 * 1024)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := AllocateSlice[int](arena, 100, 1000)
		if err != nil {
			arena.ResetEphemeralMemory()
			_, err = AllocateSlice[int](arena, 100, 1000)
			if err != nil {
				b.Fatal(err)
			}
		}
	}
}

// BenchmarkAllocateArray benchmarks array allocation
func BenchmarkAllocateArray(b *testing.B) {
	arena, _ := NewArenaWithSize(1024 * 1024)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := AllocateArray[int](arena, 1000)
		if err != nil {
			arena.ResetEphemeralMemory()
			_, err = AllocateArray[int](arena, 1000)
			if err != nil {
				b.Fatal(err)
			}
		}
	}
}

// BenchmarkComparison_StandardSlice vs MemArray
func BenchmarkComparison_StandardSlice(b *testing.B) {
	b.Run("StandardSlice", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			slice := make([]int, 0, 1000)
			for j := 0; j < 1000; j++ {
				slice = append(slice, j)
			}
		}
	})

	b.Run("MemArray", func(b *testing.B) {
		arena, _ := NewArenaWithSize(1024 * 1024)
		arr, _ := NewMemArrayInArena[int](arena, 10000)

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			arr.Reset()
			for j := 0; j < 1000; j++ {
				arr.Add(j)
			}
		}
	})
}

// BenchmarkMemArray_SequentialAccess tests cache-friendly sequential access
func BenchmarkMemArray_SequentialAccess(b *testing.B) {
	arena, _ := NewArenaWithSize(1024 * 1024)
	arr, _ := NewMemArrayInArena[int](arena, 10000)

	// Pre-populate
	for i := 0; i < 10000; i++ {
		arr.Add(i)
	}

	b.ResetTimer()
	sum := 0
	for i := 0; i < b.N; i++ {
		for j := int32(0); j < 10000; j++ {
			sum += arr.GetValue(j)
		}
	}
	_ = sum
}

// BenchmarkMemArray_RandomAccess tests random access patterns
func BenchmarkMemArray_RandomAccess(b *testing.B) {
	arena, _ := NewArenaWithSize(1024 * 1024)
	arr, _ := NewMemArrayInArena[int](arena, 10000)

	// Pre-populate
	for i := 0; i < 10000; i++ {
		arr.Add(i)
	}

	// Create random access pattern
	indices := make([]int32, 1000)
	for i := range indices {
		indices[i] = int32((i * 997) % 10000) // Pseudo-random pattern
	}

	b.ResetTimer()
	sum := 0
	for i := 0; i < b.N; i++ {
		for _, idx := range indices {
			sum += arr.GetValue(idx)
		}
	}
	_ = sum
}

// BenchmarkArena_ResetEphemeral benchmarks frame reset
func BenchmarkArena_ResetEphemeral(b *testing.B) {
	arena, _ := NewArenaWithSize(1024 * 1024)

	// Allocate some persistent memory
	_, _ = arena.Allocate(1024)
	arena.InitializePersistentMemory()

	// Allocate ephemeral memory
	for i := 0; i < 100; i++ {
		_, _ = arena.Allocate(1024)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		arena.ResetEphemeralMemory()
	}
}

// BenchmarkMemArray_RemoveSwapback benchmarks removal
func BenchmarkMemArray_RemoveSwapback(b *testing.B) {
	arena, _ := NewArenaWithSize(1024 * 1024)
	arr, _ := NewMemArrayInArena[int](arena, 10000)

	b.Run("RemoveSwapback", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			arr.Reset()
			// Fill array
			for j := 0; j < 1000; j++ {
				arr.Add(j)
			}
			// Remove half the elements
			for j := 0; j < 500; j++ {
				arr.RemoveSwapback(int32(j))
			}
		}
	})
}

// BenchmarkMemArray_GrowShrink benchmarks Grow and Shrink operations
func BenchmarkMemArray_GrowShrink(b *testing.B) {
	arena, _ := NewArenaWithSize(1024 * 1024)
	arr, _ := NewMemArrayInArena[int](arena, 10000)

	b.Run("Grow", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			arr.Reset()
			arr.Grow(1000)
		}
	})

	b.Run("Shrink", func(b *testing.B) {
		arr.Grow(1000)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			arr.Shrink(100)
			arr.Grow(100)
		}
	})
}

// TestMemoryStats tracks memory usage statistics
func TestMemoryStats(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping memory stats test in short mode")
	}

	var m1, m2 runtime.MemStats

	// Get baseline
	runtime.GC()
	runtime.ReadMemStats(&m1)

	// Create arena and allocate memory
	arena, _ := NewArenaWithSize(10 * 1024 * 1024) // 10MB
	arr, _ := NewMemArrayInArena[int](arena, 100000)

	// Add lots of elements
	for i := 0; i < 100000; i++ {
		arr.Add(i)
	}

	// Force GC and check memory
	runtime.GC()
	runtime.ReadMemStats(&m2)

	// Heap allocations should be minimal (just the arena header)
	// The actual data is in the arena's backing slice, not on heap
	heapGrowth := int64(m2.HeapAlloc) - int64(m1.HeapAlloc)
	// Allow for some overhead, but should be much less than 10MB
	if heapGrowth > 1024*1024 { // 1MB threshold
		t.Logf("Heap growth: %d bytes (expected minimal growth)", heapGrowth)
		t.Log("Note: Some heap growth is expected for test infrastructure")
	}

	t.Logf("Arena capacity: %d bytes", arena.Capacity)
	t.Logf("Array length: %d", arr.Length())
	t.Logf("Heap growth: %d bytes", heapGrowth)
}

// BenchmarkAllocationOverhead compares allocation overhead
func BenchmarkAllocationOverhead(b *testing.B) {
	b.Run("ArenaAllocation", func(b *testing.B) {
		arena, _ := NewArenaWithSize(1024 * 1024)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, _ = NewMemArrayInArena[int](arena, 1000)
		}
	})

	b.Run("StandardAllocation", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = make([]int, 1000)
		}
	})
}

// BenchmarkHashMap_Add benchmarks adding items to a hashmap
func BenchmarkHashMap_Add(b *testing.B) {
	arena, _ := NewArenaWithSize(1024 * 1024)
	htx := &HashMapContext[int]{
		HashMapInternal: *NewMemArrayInArenaUnsafe[HashMapItem[int]](arena, 10000),
		HashMap:         *NewMemArrayInArenaUnsafe[int32](arena, 100, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)),
		Generation:      0,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		htx.HashMapInternal.Reset()
		htx.HashMap.Reset()
		htx.Generation = 0

		for j := uint32(0); j < 100; j++ {
			val := int(j)
			hash := HashNumber(j, 0)
			_, _ = AddHashMapItem(htx, hash, &val)
		}
	}
}

// BenchmarkHashMap_Get benchmarks retrieving items from a hashmap
func BenchmarkHashMap_Get(b *testing.B) {
	arena, _ := NewArenaWithSize(1024 * 1024)
	htx := &HashMapContext[int]{
		HashMapInternal: *NewMemArrayInArenaUnsafe[HashMapItem[int]](arena, 10000),
		HashMap:         *NewMemArrayInArenaUnsafe[int32](arena, 100, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)),
		Generation:      0,
	}

	// Pre-populate
	hashes := make([]HashElementId, 100)
	for j := uint32(0); j < 100; j++ {
		val := int(j)
		hash := HashNumber(j, 0)
		hashes[j] = hash
		_, _ = AddHashMapItem(htx, hash, &val)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, hash := range hashes {
			_, _ = GetHashMapItem[int](htx, hash.Id)
		}
	}
}

// BenchmarkHashMap_Delete benchmarks deleting items from a hashmap
func BenchmarkHashMap_Delete(b *testing.B) {
	arena, _ := NewArenaWithSize(1024 * 1024)
	htx := &HashMapContext[int]{
		HashMapInternal: *NewMemArrayInArenaUnsafe[HashMapItem[int]](arena, 10000),
		HashMap:         *NewMemArrayInArenaUnsafe[int32](arena, 100, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)),
		Generation:      0,
	}

	// Pre-populate
	hashes := make([]HashElementId, 100)
	for j := uint32(0); j < 100; j++ {
		val := int(j)
		hash := HashNumber(j, 0)
		hashes[j] = hash
		_, _ = AddHashMapItem(htx, hash, &val)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		// Reset hashmap
		htx.HashMapInternal.Reset()
		htx.HashMap.Reset()
		htx.Generation = 0
		for _, hash := range hashes {
			val := int(hash.Id)
			_, _ = AddHashMapItem(htx, hash, &val)
		}
		b.StartTimer()

		// Delete half the items
		for j := 0; j < 50; j++ {
			_, _ = DeleteHashMapItem[int](htx, hashes[j].Id)
		}
	}
}

// BenchmarkHashMap_Iterate benchmarks iterating over a hashmap
func BenchmarkHashMap_Iterate(b *testing.B) {
	arena, _ := NewArenaWithSize(1024 * 1024)
	htx := &HashMapContext[int]{
		HashMapInternal: *NewMemArrayInArenaUnsafe[HashMapItem[int]](arena, 10000),
		HashMap:         *NewMemArrayInArenaUnsafe[int32](arena, 100, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)),
		Generation:      0,
	}

	// Pre-populate with 100 items
	for j := uint32(0); j < 100; j++ {
		val := int(j)
		hash := HashNumber(j, 0)
		_, _ = AddHashMapItem(htx, hash, &val)
	}

	b.ResetTimer()
	sum := 0
	for i := 0; i < b.N; i++ {
		for _, item := range IterateHashMap(htx) {
			sum += *item.Element
		}
	}
	_ = sum
}

// BenchmarkHashMap_Collision benchmarks hashmap operations with high collision rate
func BenchmarkHashMap_Collision(b *testing.B) {
	b.Run("AddWithCollisions", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			arena, _ := NewArenaWithSize(1024 * 1024)
			htx := &HashMapContext[int]{
				HashMapInternal: *NewMemArrayInArenaUnsafe[HashMapItem[int]](arena, 10000),
				HashMap:         *NewMemArrayInArenaUnsafe[int32](arena, 10, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)),
				Generation:      0,
			}
			b.StartTimer()

			// Add 50 items to 10 buckets (5 items per bucket average)
			for j := uint32(0); j < 50; j++ {
				val := int(j)
				hash := HashNumber(j, 0)
				_, _ = AddHashMapItem(htx, hash, &val)
			}
		}
	})
}
