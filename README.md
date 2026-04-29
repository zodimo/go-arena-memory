# Go Arena Memory

A high-performance, zero-allocation memory management implementation in Go, inspired by the C `Clay_Arena` from the [Clay](https://github.com/nicbarker/clay) library. This implementation provides a way to bypass Go's garbage collector for transient data, ensuring fast, predictable memory operations with O(1) frame reset capabilities.

## Overview

This Go implementation translates the high-performance memory management model of the C `Clay_Arena` into idiomatic Go. It's designed for performance-critical Go libraries that need to manage transient data efficiently, especially in immediate-mode UI frameworks where data is rebuilt every frame.

## Key Features

- **Zero Allocations**: MemArray operations perform no heap allocations after initial arena setup
- **Bump-Pointer Allocation**: Fast, O(1) allocation from a pre-allocated memory block
- **Automatic Memory Alignment**: 64-byte cache-line alignment for optimal CPU performance
- **Configurable Options**: Customizable cache line alignment via functional options pattern
- **Dual Memory Regions**: Supports both persistent and ephemeral memory regions
- **O(1) Frame Reset**: Instantly "free" all ephemeral memory with a single pointer assignment
- **Type Safety**: Generic API provides type-safe allocation with compile-time type checking
- **Race Detector Safe**: All unsafe operations maintain pointer provenance for Go's race detector
- **Build Tags**: Debug builds with bounds checking, release builds for maximum performance

## Installation

```bash
go get github.com/zodimo/go-arena-memory/mem
```

## Quick Start

```go
package main

import (
    "fmt"
    "github.com/zodimo/go-arena-memory/mem"
)

func main() {
    // Create an arena with 1MB of memory
    arena, err := mem.NewArenaWithSize(1024 * 1024)
    if err != nil {
        panic(err)
    }

    // Create a zero-allocation array
    arr, err := mem.NewMemArrayInArena[int](arena, 1000)
    if err != nil {
        panic(err)
    }

    // Add elements (zero allocations!)
    for i := 0; i < 100; i++ {
        arr.Add(i)
    }

    // Access elements
    ptr := arr.Get(50)
    fmt.Println(*ptr) // 50

    // Reset for reuse (O(1), zero allocations)
    arr.Reset()
}
```

## The Arena Structure

The `Arena` struct manages a contiguous block of memory using a bump-pointer allocator:

```go
type Arena struct {
    NextAllocation   uintptr  // Offset where the next allocation will begin
    Capacity         uintptr  // Total size of the memory block
    Memory           uintptr  // Base address of the memory block
    basePtr          *byte    // Base pointer for race detector safety
    ArenaResetOffset uintptr  // Boundary between persistent and ephemeral memory
    CacheLineSize    uintptr  // Alignment size (default: 64 bytes)
}
```

## Usage

### Creating an Arena

```go
// Allocate a memory block (e.g., 1MB)
memory := make([]byte, 1024*1024)

// Create a new arena with default options (64-byte cache line alignment)
arena, err := mem.NewArena(memory)
if err != nil {
    log.Fatal(err)
}

// Or create an arena with custom cache line size
arena, err := mem.NewArena(memory, mem.ArenaWithCacheLineSize(128))
if err != nil {
    log.Fatal(err)
}

// Convenience function that allocates the memory for you
arena, err := mem.NewArenaWithSize(1024 * 1024)
```

### Using MemArray (Zero-Allocation Arrays)

The `MemArray` type provides a generic, zero-allocation dynamic array backed by arena memory:

```go
// Create a MemArray in the arena
arr, err := mem.NewMemArrayInArena[int](arena, 1000)
if err != nil {
    log.Fatal(err)
}

// Add elements (zero allocations!)
ptr := arr.Add(42)

// Access elements
val := arr.Get(0)
fmt.Println(*val) // 42

// Set elements
arr.Set(0, 100)

// Get value directly
v := arr.GetValue(0)
fmt.Println(v) // 100

// Remove with swapback (O(1))
removed := arr.RemoveSwapback(0)

// Reset array for reuse (O(1), no allocations)
arr.Reset()
```

### Allocating Structs

```go
type MyStruct struct {
    ID    int64
    Value float64
}

// Allocate a struct from the arena
myStruct, err := mem.AllocateStruct[MyStruct](arena)
if err != nil {
    log.Fatal(err)
}

// Use the allocated struct
myStruct.ID = 42
myStruct.Value = 3.14
```

### Persistent and Ephemeral Memory

The arena supports two memory regions for efficient frame-based allocation:

**Persistent Memory**: Data that persists across frames (e.g., hash maps, caches)

```go
// Allocate persistent structures
hashmap, _ := mem.NewMemArrayInArena[HashEntry](arena, 1000, 
    mem.MemArrayWithIsHashmap[HashEntry]())

// Mark the boundary - allocations before this are persistent
arena.InitializePersistentMemory()
```

**Ephemeral Memory**: Transient data rebuilt every frame (e.g., layout buffers, render commands)

```go
// At the start of each frame, reset ephemeral memory (O(1) operation)
arena.ResetEphemeralMemory()

// Now allocate frame-specific data
frameData, _ := mem.NewMemArrayInArena[RenderCommand](arena, 1000)
```

### Using HashMaps

The package provides a zero-allocation hashmap implementation using separate chaining:

**Creating a HashMap**

```go
// Create hashmap context with arena-backed arrays
htx := &mem.HashMapContext[string]{
    // Internal storage for hash items
    HashMapInternal: *mem.NewMemArrayInArenaUnsafe[mem.HashMapItem[string]](arena, 1000),
    // Bucket array initialized with -1 (empty bucket marker)
    HashMap: *mem.NewMemArrayInArenaUnsafe[int32](arena, 100,
        mem.MemArrayWithIsHashmap[int32](),
        mem.MemArrayWithZeroValue[int32](-1)),
    Generation: 0,
}
```

**Adding Items**

```go
// Hash your key
elementId := mem.HashString("my-key", 0)

// Add to hashmap
value := "my-value"
item, err := mem.AddHashMapItem(htx, elementId, &value)
if err != nil {
    log.Fatal(err)
}
```

**Retrieving Items**

```go
// Get by ID
item, found := mem.GetHashMapItem[string](htx, elementId.Id)
if found {
    fmt.Println(*item.Element) // "my-value"
}
```

**Deleting Items**

```go
// Remove an item
deleted, found := mem.DeleteHashMapItem[string](htx, elementId.Id)
if found {
    fmt.Printf("Deleted: %s\n", *deleted.Element)
}
```

**Iterating Over Items**

```go
// Iterate all items (Go 1.23+ range-over-func)
for idx, item := range mem.IterateHashMap(htx) {
    fmt.Printf("%d: %s = %s\n", idx, item.ElementId.StringId, *item.Element)
}
```

**Generation Tracking**

HashMaps support generation-based updates for frame-coherent caching:

```go
// First generation - add items
htx.Generation = 0
item1, _ := mem.AddHashMapItem(htx, hash1, &val1)
// item1.Generation == 1

// Same-generation update is rejected (prevents double-update)
_, err := mem.AddHashMapItem(htx, hash1, &val2)
// err != nil - "multiple collisions this frame"

// New generation - update allowed
htx.Generation = 1
item2, _ := mem.AddHashMapItem(htx, hash1, &val2)
// item2.Generation == 2
```

### Low-Level Allocation Helpers

For more control over memory layout, use the low-level allocation helpers:

**AllocateSlice**: Creates a Go slice backed by arena memory

```go
// Allocate a slice with length 100 and capacity 1000
slice, err := mem.AllocateSlice[int](arena, 100, 1000)
if err != nil {
    log.Fatal(err)
}

// Use like a normal slice
slice[0] = 42
slice = append(slice, 100) // Note: append may allocate if capacity exceeded
```

**AllocateArray**: Allocates a fixed-size array

```go
// Allocate array of 1000 ints
ptr, err := mem.AllocateArray[int](arena, 1000)
if err != nil {
    log.Fatal(err)
}

// Access as array via pointer
arr := (*[1000]int)(ptr)
arr[0] = 42
```

**AllocateStruct**: Allocates a single struct with proper alignment

```go
type Config struct {
    Width  int
    Height int
    Title  string
}

config, err := mem.AllocateStruct[Config](arena)
if err != nil {
    log.Fatal(err)
}

config.Width = 1920
config.Height = 1080
```

## Build Modes

### Debug Build (Default)

Full bounds checking and safety checks enabled:

```bash
go build
go test ./...
```

### Release Build

Bounds checking disabled for maximum performance:

```bash
go build -tags=release
```

### Race Detector

Always safe to use with Go's race detector:

```bash
go test -race ./...
```

## Performance Characteristics

| Operation | Complexity | Allocations |
|-----------|-----------|-------------|
| `NewArenaWithSize` | O(1) | 1 (initial) |
| `NewMemArrayInArena` | O(1) | 0 |
| `Add` | O(1) | 0 |
| `Get` | O(1) | 0 |
| `Set` | O(1) | 0 |
| `Reset` | O(1) | 0 |
| `RemoveSwapback` | O(1) | 0 |

### Benchmark Results

Example benchmark results on Intel Core Ultra 9 185H:

```
goos: linux
goarch: amd64
pkg: github.com/zodimo/go-arena-memory/mem
cpu: Intel(R) Core(TM) Ultra 9 185H
BenchmarkMemArray_Add-22                          785568              1447 ns/op               0 B/op          0 allocs/op
BenchmarkMemArray_Get-22                        930247946                1.229 ns/op           0 B/op          0 allocs/op
BenchmarkMemArray_Set-22                        801746882                1.412 ns/op           0 B/op          0 allocs/op
BenchmarkMemArray_Reset-22                      1000000000               0.2845 ns/op          0 B/op          0 allocs/op
BenchmarkArena_Allocate-22                      286258008                4.177 ns/op           0 B/op          0 allocs/op
BenchmarkArena_AllocateStruct-22                266928526                4.458 ns/op           0 B/op          0 allocs/op
BenchmarkAllocateSlice-22                       235937142                4.978 ns/op           0 B/op          0 allocs/op
BenchmarkAllocateArray-22                       239979508                5.017 ns/op           0 B/op          0 allocs/op
BenchmarkComparison_StandardSlice/StandardSlice-22               4703487               240.4 ns/op             0 B/op          0 allocs/op
BenchmarkComparison_StandardSlice/MemArray-22                     798170              1407 ns/op               0 B/op          0 allocs/op
BenchmarkMemArray_SequentialAccess-22                             104893             11434 ns/op               0 B/op          0 allocs/op
BenchmarkMemArray_RandomAccess-22                                 984949              1234 ns/op               0 B/op          0 allocs/op
BenchmarkArena_ResetEphemeral-22                                1000000000               0.1947 ns/op          0 B/op          0 allocs/op
BenchmarkMemArray_RemoveSwapback/RemoveSwapback-22                535393              2259 ns/op               0 B/op          0 allocs/op
BenchmarkMemArray_GrowShrink/Grow-22                            1000000000               1.138 ns/op           0 B/op          0 allocs/op
BenchmarkMemArray_GrowShrink/Shrink-22                          775909017                1.461 ns/op           0 B/op          0 allocs/op
BenchmarkAllocationOverhead/ArenaAllocation-22                   8027527               149.7 ns/op           152 B/op          4 allocs/op
BenchmarkAllocationOverhead/StandardAllocation-22               1000000000               0.1152 ns/op          0 B/op          0 allocs/op
PASS
ok      github.com/zodimo/go-arena-memory/mem   22.256s
```

Run benchmarks yourself:

```bash
go test -bench=. -benchmem ./mem/
```

## Memory Layout

The arena uses 64-byte cache-line alignment by default to ensure:
- No false sharing between concurrent goroutines
- Optimal cache utilization
- SIMD-friendly memory layout

Allocations are padded to the next 64-byte boundary:

```
Offset 0:    [Allocation 1] (64 bytes)
Offset 64:   [Allocation 2] (64 bytes)
Offset 128:  [Allocation 3] (padded to next boundary)
...
```

## Safety and Unsafe Usage

This package uses Go's `unsafe` package to achieve zero-allocation performance. Key safety measures:

- All pointer arithmetic uses `unsafe.Add()` to maintain pointer provenance
- The `basePtr` field keeps the backing memory alive for the race detector
- Bounds checking is performed in debug builds
- Arena memory must outlive all references to allocated data

See [SAFETY.md](SAFETY.md) for detailed safety documentation.

## API Reference

### Arena Functions

- `NewArena(memory []byte, options...) (*Arena, error)` - Create arena from existing memory
- `NewArenaWithSize(size int) (*Arena, error)` - Create arena with auto-allocated memory
- `NewArenaWithSizeUnsafe(size int) *Arena` - Create arena (panics on error)
- `Allocate(size uintptr) (uintptr, error)` - Allocate raw bytes
- `AllocateStruct[T](arena) (*T, error)` - Allocate typed struct
- `AllocateSlice[T](arena, length, capacity) ([]T, error)` - Allocate slice backed by arena
- `AllocateArray[T](arena, size) (unsafe.Pointer, error)` - Allocate fixed-size array
- `InitializePersistentMemory()` - Mark persistent/ephemeral boundary
- `ResetEphemeralMemory()` - Reset ephemeral region (O(1))

### MemArray Functions

- `NewMemArrayInArena[T](arena, capacity, options...) (*MemArray[T], error)` - Create array
- `Add(item T) *T` - Append element
- `Get(index int32) *T` - Get pointer to element
- `GetValue(index int32) T` - Get element value
- `Set(index int32, item T)` - Set element
- `RemoveSwapback(index int32) T` - Remove element (O(1))
- `Reset()` - Reset array (O(1))
- `Length() int32` - Get current length
- `Capacity() int32` - Get maximum capacity
- `Prefetch(index int32)` - Prefetch element for cache optimization

### MemArray Options

- `MemArrayWithIsHashmap[T]()` - Initialize as hashmap (pre-filled with zero values)
- `MemArrayWithZeroValue[T](value T)` - Set custom zero value
- `MemArrayWithInitialLength[T](length int32)` - Set initial length

## Why Use This?

- **Zero Allocations**: No GC pressure during hot paths
- **Predictable Performance**: O(1) operations with no hidden allocations
- **Cache Friendly**: 64-byte alignment optimizes CPU cache usage
- **Frame-Based**: Perfect for immediate-mode UI, games, and simulations
- **Type Safe**: Generic API maintains compile-time type safety
- **Well Tested**: Comprehensive tests including race detector verification

## Comparison with Standard Go

| Aspect | Standard Go | go-arena-memory |
|--------|-------------|-----------------|
| Allocations | Per-operation | Zero after setup |
| GC Pressure | High | Minimal |
| Bounds Checking | Always | Debug only (optional) |
| Reset Complexity | O(n) GC | O(1) pointer reset |
| Cache Alignment | No | 64-byte default |

## Attribution

This project is inspired by and based on the [Clay](https://github.com/nicbarker/clay) library's `Clay_Arena` implementation. The original C implementation provides the foundation for the memory management concepts used here.

**Original Repository**: [nicbarker/clay](https://github.com/nicbarker/clay)

## License

This project is licensed under the zlib/libpng License, matching the license of the original [Clay](https://github.com/nicbarker/clay) library that inspired this implementation.

See the [LICENSE](LICENSE) file for the full license text.
