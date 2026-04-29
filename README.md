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
