# Safety and Unsafe Usage Documentation

## Overview

This package uses Go's `unsafe` package to achieve zero-allocation memory management similar to C's arena allocators. This document explains the safety invariants, assumptions, and potential pitfalls.

## Unsafe Usage Locations

### 1. Arena Memory Management (`arena.go`)

**Usage:** `unsafe.Pointer` for memory address calculations

```go
memStartPtr := uintptr(unsafe.Pointer(&memory[0]))
```

**Safety Invariants:**
- The `memory` slice must remain valid (not garbage collected) while the arena is in use
- `basePtr` is stored to maintain pointer provenance for race detector safety
- All pointer arithmetic uses `unsafe.Add()` with the base pointer to ensure valid pointer derivation

**Potential Pitfalls:**
- If the backing memory slice is garbage collected while pointers into the arena are still in use, accessing those pointers will cause undefined behavior
- Always keep a reference to the arena (or its backing memory) alive while using arena-allocated pointers

### 2. MemArray (`array.go`)

**Usage:** Raw pointer arithmetic for element access

```go
func (m *MemArray[T]) getUnchecked(index int32) *T {
    offset := uintptr(index) * m.elemSize
    ptr := unsafe.Add(m.data, offset)
    return (*T)(ptr)
}
```

**Safety Invariants:**
- `m.data` points to valid, aligned memory within the arena
- `index * elemSize` must not overflow
- The arena must outlive all references to MemArray elements
- `elemSize` and `elemAlign` are calculated at construction time from type T

**Alignment Guarantees:**
- Memory is aligned to `max(CacheLineSize, elemAlign)`
- Type T's alignment requirements are respected
- All elements are properly spaced by `elemSize`

### 3. MemSlice (`slice.go`)

**Usage:** Slice header construction

```go
slice := struct {
    ptr unsafe.Pointer
    len int
    cap int
}{ptr, int(length), int(capacity)}
return *(*[]T)(unsafe.Pointer(&slice))
```

**Safety Invariants:**
- The backing memory must remain valid while the slice is in use
- Length and capacity must accurately reflect the available memory
- The returned slice is a view into arena memory, not an owned allocation

## Memory Lifetime Rules

### Arena Lifetime

```go
// CORRECT: Arena outlives all references
func process() {
    arena, _ := NewArenaWithSize(1024)
    arr, _ := NewMemArrayInArena[int](arena, 100)
    
    ptr := arr.Add(42)
    // ... use ptr ...
    _ = *ptr // Safe, arena still alive
}

// INCORRECT: Arena can be GC'd while references exist
func badProcess() *int {
    arena, _ := NewArenaWithSize(1024)
    arr, _ := NewMemArrayInArena[int](arena, 100)
    ptr := arr.Add(42)
    return ptr // DANGER: arena may be GC'd!
}
```

### Pointer Escape Rules

Arena-allocated pointers must not escape beyond the arena's lifetime:

```go
// CORRECT: Clone to heap if escaping
func New() *MyStruct {
    arena := NewArenaWithSize(1024)
    arr, _ := NewMemArrayInArena[MyStruct](arena, 1)
    obj := arr.Add(MyStruct{})
    return obj // DANGER: arena may be GC'd
}

// CORRECT: Use arena from higher scope
func (p *Processor) Process() {
    // p.arena is a field, lives as long as p
    arr, _ := NewMemArrayInArena[int](p.arena, 100)
    // ... safe to use arr ...
}
```

## Build Tags

### Debug vs Release Builds

The package supports two build modes:

**Debug build (default):** `go build`
- Full bounds checking on all operations
- Detailed panic messages
- Safe for development and testing

**Release build:** `go build -tags=release`
- Bounds checking disabled
- Maximum performance
- Use only after thorough testing

### Race Detector

The code is designed to work with Go's race detector (`-race` flag):

- All unsafe pointer operations derive from `basePtr` using `unsafe.Add()`
- This maintains pointer provenance required by the race detector
- Always test with `-race` during development

## Alignment

### Cache Line Alignment

All allocations are aligned to 64-byte cache lines by default:

```go
alignmentPadding := (a.CacheLineSize - (a.NextAllocation % a.CacheLineSize)) & (a.CacheLineSize - 1)
```

This ensures:
- No false sharing between concurrent goroutines
- Optimal cache utilization
- SIMD-friendly memory layout

### Type Alignment

Element type alignment is respected:

```go
elemAlign := unsafe.Alignof(zero)
alignmentPadding := (elemAlign - (uintptr(ptr) % elemAlign)) & (elemAlign - 1)
```

## Best Practices

### 1. Always Test with Race Detector

```bash
go test -race ./...
```

### 2. Use Debug Builds During Development

```bash
go build  # Debug build with bounds checking
```

### 3. Profile Before Optimizing

```bash
go test -bench=. -benchmem
```

### 4. Keep Arenas Alive

```go
type Processor struct {
    arena *Arena  // Keep arena as field
}

func (p *Processor) Process() {
    // Use p.arena, it won't be GC'd while p is alive
}
```

### 5. Avoid Pointer Escape

```go
// Bad: pointer may outlive arena
func getPtr() *int {
    arena, _ := NewArenaWithSize(1024)
    arr, _ := NewMemArrayInArena[int](arena, 1)
    return arr.Add(42)
}

// Good: arena outlives pointer
func (p *Processor) getPtr() *int {
    arr, _ := NewMemArrayInArena[int](p.arena, 1)
    return arr.Add(42)
}
```

## Known Limitations

1. **No Automatic Bounds Checking in Release Mode**: Use `-tags=release` only after thorough testing
2. **No Type Safety at Runtime**: The `unsafe` package bypasses Go's type system
3. **Platform-Specific**: Prefetch hints are no-ops on unsupported platforms
4. **Manual Memory Management**: No garbage collection of individual elements

## Debugging Tips

### Check for Use-After-Free

```bash
go test -asan ./...
```

### Verify Pointer Provenance

If you see race detector warnings about invalid pointers:
- Ensure all pointers are derived from `basePtr` using `unsafe.Add()`
- Check that the arena hasn't been garbage collected
- Verify the backing memory slice is still valid

### Memory Layout Inspection

```go
arr, _ := NewMemArrayInArena[MyStruct](arena, 10)
fmt.Printf("Element size: %d\n", unsafe.Sizeof(MyStruct{}))
fmt.Printf("Element align: %d\n", unsafe.Alignof(MyStruct{}))
fmt.Printf("Data pointer: %p\n", arr.InternalArray())
```

## References

- [Go unsafe Package](https://golang.org/pkg/unsafe/)
- [Go Race Detector](https://golang.org/doc/articles/race_detector.html)
- [Clay Arena Implementation](https://github.com/nicbarker/clay)
- [Data-Oriented Design](https://www.dataorienteddesign.com/dodbook/)
