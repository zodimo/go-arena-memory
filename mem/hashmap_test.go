package mem

import (
	"testing"
)

// TestHashMapBasicOperations tests basic insert and get operations
func TestHashMapBasicOperations(t *testing.T) {
	arena, err := NewArenaWithSize(1024 * 1024)
	if err != nil {
		t.Fatalf("Failed to create arena: %v", err)
	}

	// Create hashmap context - bucket array needs -1 as zero value (empty bucket indicator)
	htx := &HashMapContext[string]{
		HashMapInternal: NewMemArray[HashMapItem[string]](1000),
		HashMap:         NewMemArray[int32](100, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)),
		Generation:      0,
	}

	// Add some items
	elem1 := "element1"
	elem2 := "element2"
	elem3 := "element3"

	hash1 := HashString("key1", 0)
	hash2 := HashString("key2", 0)
	hash3 := HashString("key3", 0)

	_, err = AddHashMapItem(htx, hash1, &elem1)
	if err != nil {
		t.Fatalf("Failed to add item 1: %v", err)
	}

	_, err = AddHashMapItem(htx, hash2, &elem2)
	if err != nil {
		t.Fatalf("Failed to add item 2: %v", err)
	}

	_, err = AddHashMapItem(htx, hash3, &elem3)
	if err != nil {
		t.Fatalf("Failed to add item 3: %v", err)
	}

	// Retrieve items
	item1, found1 := GetHashMapItem[string](htx, hash1.Id)
	if !found1 {
		t.Error("Failed to find item 1")
	}
	if *item1.Element != elem1 {
		t.Errorf("Item 1 mismatch: got %s, want %s", *item1.Element, elem1)
	}

	item2, found2 := GetHashMapItem[string](htx, hash2.Id)
	if !found2 {
		t.Error("Failed to find item 2")
	}
	if *item2.Element != elem2 {
		t.Errorf("Item 2 mismatch: got %s, want %s", *item2.Element, elem2)
	}

	item3, found3 := GetHashMapItem[string](htx, hash3.Id)
	if !found3 {
		t.Error("Failed to find item 3")
	}
	if *item3.Element != elem3 {
		t.Errorf("Item 3 mismatch: got %s, want %s", *item3.Element, elem3)
	}

	// Try to get non-existent item
	_, found4 := GetHashMapItem[string](htx, 999999)
	if found4 {
		t.Error("Should not find non-existent item")
	}

	t.Logf("Arena usage: %d bytes", arena.NextAllocation)
}

// TestHashMapCollisions tests collision handling
func TestHashMapCollisions(t *testing.T) {
	arena, err := NewArenaWithSize(1024 * 1024)
	if err != nil {
		t.Fatalf("Failed to create arena: %v", err)
	}

	htx := &HashMapContext[int]{
		HashMapInternal: NewMemArray[HashMapItem[int]](1000),
		HashMap:         NewMemArray[int32](10, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)), // Small bucket count to force collisions
		Generation:      0,
	}

	// Add multiple items that will likely collide with small bucket count
	items := []int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}
	for i, val := range items {
		hash := HashNumber(uint32(i), 0)
		_, err := AddHashMapItem(htx, hash, &val)
		if err != nil {
			t.Fatalf("Failed to add item %d: %v", i, err)
		}
	}

	// Verify all items can be retrieved
	for i, expectedVal := range items {
		hash := HashNumber(uint32(i), 0)
		item, found := GetHashMapItem[int](htx, hash.Id)
		if !found {
			t.Errorf("Failed to find item %d", i)
			continue
		}
		if *item.Element != expectedVal {
			t.Errorf("Item %d mismatch: got %d, want %d", i, *item.Element, expectedVal)
		}
	}

	t.Logf("Successfully handled %d items with collision-prone hashmap", len(items))
	t.Logf("Arena usage: %d bytes", arena.NextAllocation)
}

// TestHashMapGenerationTracking tests generation-based updates
func TestHashMapGenerationTracking(t *testing.T) {
	arena, err := NewArenaWithSize(1024 * 1024)
	if err != nil {
		t.Fatalf("Failed to create arena: %v", err)
	}

	htx := &HashMapContext[string]{
		HashMapInternal: NewMemArray[HashMapItem[string]](100),
		HashMap:         NewMemArray[int32](10, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)),
		Generation:      0,
	}

	elem1 := "first"
	hash := HashString("testkey", 0)

	// First insert (generation becomes htx.Generation + 1 = 1)
	item1, err := AddHashMapItem(htx, hash, &elem1)
	if err != nil {
		t.Fatalf("Failed to add first item: %v", err)
	}
	if item1.Generation != 1 {
		t.Errorf("First generation should be 1, got %d", item1.Generation)
	}

	// Second insert with same key in same generation should fail
	// (hashItem.Generation=1 > htx.Generation=0, so "multiple collisions")
	elem2 := "second"
	_, err = AddHashMapItem(htx, hash, &elem2)
	if err == nil {
		t.Fatal("Expected error when adding same key twice in same generation")
	}

	// Increment generation and add again (now hashItem.Generation=1 <= htx.Generation=1)
	htx.Generation = 1
	elem3 := "third"
	item3, err := AddHashMapItem(htx, hash, &elem3)
	if err != nil {
		t.Fatalf("Failed to add third item: %v", err)
	}
	if item3.Generation != 2 {
		t.Errorf("Third generation should be 2, got %d", item3.Generation)
	}

	// Verify we can retrieve the updated item
	retrieved, found := GetHashMapItem[string](htx, hash.Id)
	if !found {
		t.Fatal("Failed to retrieve item after generation update")
	}
	if *retrieved.Element != elem3 {
		t.Errorf("Retrieved element should be 'third', got %s", *retrieved.Element)
	}

	t.Logf("Arena usage: %d bytes", arena.NextAllocation)
}

// TestHashMapEmpty tests operations on empty hashmap
func TestHashMapEmpty(t *testing.T) {
	arena, err := NewArenaWithSize(1024 * 1024)
	if err != nil {
		t.Fatalf("Failed to create arena: %v", err)
	}

	htx := &HashMapContext[int]{
		HashMapInternal: NewMemArray[HashMapItem[int]](100),
		HashMap:         NewMemArray[int32](10, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)),
		Generation:      0,
	}

	// Try to get from empty hashmap
	_, found := GetHashMapItem[int](htx, 12345)
	if found {
		t.Error("Should not find item in empty hashmap")
	}

	// Add one item and verify it's the only one
	val := 42
	hash := HashNumber(1, 0)
	_, err = AddHashMapItem(htx, hash, &val)
	if err != nil {
		t.Fatalf("Failed to add item: %v", err)
	}

	// Verify we can find it
	item, found := GetHashMapItem[int](htx, hash.Id)
	if !found {
		t.Error("Should find the added item")
	}
	if *item.Element != val {
		t.Errorf("Element mismatch: got %d, want %d", *item.Element, val)
	}

	// Verify other keys are not found
	_, found = GetHashMapItem[int](htx, 99999)
	if found {
		t.Error("Should not find non-existent key")
	}

	t.Logf("Arena usage: %d bytes", arena.NextAllocation)
}

// TestHashMapFull tests behavior when hashmap is full
func TestHashMapFull(t *testing.T) {
	arena, err := NewArenaWithSize(1024 * 1024)
	if err != nil {
		t.Fatalf("Failed to create arena: %v", err)
	}

	htx := &HashMapContext[int]{
		HashMapInternal: NewMemArray[HashMapItem[int]](5), // Very small capacity
		HashMap:         NewMemArray[int32](10, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)),
		Generation:      0,
	}

	// Fill the hashmap
	for i := 0; i < 4; i++ { // Leave 1 slot for safety margin
		val := i * 10
		hash := HashNumber(uint32(i), 0)
		_, err := AddHashMapItem(htx, hash, &val)
		if err != nil {
			t.Fatalf("Failed to add item %d: %v", i, err)
		}
	}

	// Try to add one more (should fail due to capacity - 1 margin)
	val := 999
	hash := HashNumber(uint32(100), 0)
	_, err = AddHashMapItem(htx, hash, &val)
	if err == nil {
		t.Error("Should fail when hashmap is at capacity")
	}

	t.Logf("Arena usage: %d bytes", arena.NextAllocation)
}

// TestHashMapStringHashing tests string hashing functionality
func TestHashMapStringHashing(t *testing.T) {
	arena, err := NewArenaWithSize(1024 * 1024)
	if err != nil {
		t.Fatalf("Failed to create arena: %v", err)
	}

	htx := &HashMapContext[string]{
		HashMapInternal: NewMemArray[HashMapItem[string]](100),
		HashMap:         NewMemArray[int32](20, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)),
		Generation:      0,
	}

	// Test with various string keys
	testCases := []struct {
		key   string
		value string
	}{
		{"hello", "world"},
		{"foo", "bar"},
		{"test", "value"},
		{"", "empty"},
		{"very long key with lots of characters", "long value"},
		{"unicode: 你好", "世界"},
	}

	for _, tc := range testCases {
		hash := HashString(tc.key, 0)
		_, err := AddHashMapItem(htx, hash, &tc.value)
		if err != nil {
			t.Fatalf("Failed to add item with key '%s': %v", tc.key, err)
		}

		// Retrieve and verify
		item, found := GetHashMapItem[string](htx, hash.Id)
		if !found {
			t.Errorf("Failed to find item with key '%s'", tc.key)
			continue
		}
		if *item.Element != tc.value {
			t.Errorf("Value mismatch for key '%s': got %s, want %s", tc.key, *item.Element, tc.value)
		}
	}

	t.Logf("Arena usage: %d bytes", arena.NextAllocation)
}

// TestHashMapNumberHashing tests number hashing functionality
func TestHashMapNumberHashing(t *testing.T) {
	arena, err := NewArenaWithSize(1024 * 1024)
	if err != nil {
		t.Fatalf("Failed to create arena: %v", err)
	}

	htx := &HashMapContext[int]{
		HashMapInternal: NewMemArray[HashMapItem[int]](100),
		HashMap:         NewMemArray[int32](20, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)),
		Generation:      0,
	}

	// Test with various numbers
	for i := uint32(0); i < 50; i++ {
		val := int(i * 100)
		hash := HashNumber(i, 0)
		_, err := AddHashMapItem(htx, hash, &val)
		if err != nil {
			t.Fatalf("Failed to add item with number %d: %v", i, err)
		}

		// Retrieve and verify
		item, found := GetHashMapItem[int](htx, hash.Id)
		if !found {
			t.Errorf("Failed to find item with number %d", i)
			continue
		}
		if *item.Element != val {
			t.Errorf("Value mismatch for number %d: got %d, want %d", i, *item.Element, val)
		}
	}

	t.Logf("Arena usage: %d bytes", arena.NextAllocation)
}

// TestHashMapUpdateExisting tests updating existing entries
func TestHashMapUpdateExisting(t *testing.T) {
	arena, err := NewArenaWithSize(1024 * 1024)
	if err != nil {
		t.Fatalf("Failed to create arena: %v", err)
	}

	htx := &HashMapContext[int]{
		HashMapInternal: NewMemArray[HashMapItem[int]](100),
		HashMap:         NewMemArray[int32](10, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)),
		Generation:      0,
	}

	// Add initial value (generation becomes 1)
	val1 := 100
	hash := HashNumber(1, 0)
	_, err = AddHashMapItem(htx, hash, &val1)
	if err != nil {
		t.Fatalf("Failed to add initial item: %v", err)
	}

	// Same-generation update should fail
	val2 := 200
	_, err = AddHashMapItem(htx, hash, &val2)
	if err == nil {
		t.Fatal("Expected error when updating same key in same generation")
	}

	// Increment generation and update (now allowed)
	htx.Generation = 1
	_, err = AddHashMapItem(htx, hash, &val2)
	if err != nil {
		t.Fatalf("Failed to update item after generation increment: %v", err)
	}

	// Verify update
	item, found := GetHashMapItem[int](htx, hash.Id)
	if !found {
		t.Fatal("Failed to find updated item")
	}
	if *item.Element != val2 {
		t.Errorf("Update failed: got %d, want %d", *item.Element, val2)
	}

	// Verify no duplicate entries were created
	if htx.HashMapInternal.Length() != 1 {
		t.Errorf("Should have exactly 1 item, got %d", htx.HashMapInternal.Length())
	}

	t.Logf("Arena usage: %d bytes", arena.NextAllocation)
}

// TestHashMapLargeDataset tests with a larger dataset
func TestHashMapLargeDataset(t *testing.T) {
	arena, err := NewArenaWithSize(10 * 1024 * 1024) // 10MB
	if err != nil {
		t.Fatalf("Failed to create arena: %v", err)
	}

	const numItems = 1000
	htx := &HashMapContext[int]{
		HashMapInternal: NewMemArray[HashMapItem[int]](numItems + 100),
		HashMap:         NewMemArray[int32](100, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)),
		Generation:      0,
	}

	// Add many items
	for i := 0; i < numItems; i++ {
		val := i * 10
		hash := HashNumber(uint32(i), 0)
		_, err := AddHashMapItem(htx, hash, &val)
		if err != nil {
			t.Fatalf("Failed to add item %d: %v", i, err)
		}
	}

	// Retrieve all items
	for i := 0; i < numItems; i++ {
		expectedVal := i * 10
		hash := HashNumber(uint32(i), 0)
		item, found := GetHashMapItem[int](htx, hash.Id)
		if !found {
			t.Errorf("Failed to find item %d", i)
			continue
		}
		if *item.Element != expectedVal {
			t.Errorf("Value mismatch for item %d: got %d, want %d", i, *item.Element, expectedVal)
		}
	}

	t.Logf("Successfully handled %d items", numItems)
	t.Logf("Arena usage: %d bytes", arena.NextAllocation)
}

// TestHashMapWithArena tests using arena-backed MemArrays for hashmap
func TestHashMapWithArena(t *testing.T) {
	arena, err := NewArenaWithSize(1024 * 1024)
	if err != nil {
		t.Fatalf("Failed to create arena: %v", err)
	}

	// Create arena-backed arrays for hashmap
	internalArray, err := NewMemArrayInArena[HashMapItem[string]](arena, 1000)
	if err != nil {
		t.Fatalf("Failed to create internal array: %v", err)
	}

	bucketArray, err := NewMemArrayInArena[int32](arena, 100, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1))
	if err != nil {
		t.Fatalf("Failed to create bucket array: %v", err)
	}

	htx := &HashMapContext[string]{
		HashMapInternal: *internalArray,
		HashMap:         *bucketArray,
		Generation:      0,
	}

	// Add items
	elem1 := "arena-backed-1"
	elem2 := "arena-backed-2"
	hash1 := HashString("key1", 0)
	hash2 := HashString("key2", 0)

	_, err = AddHashMapItem(htx, hash1, &elem1)
	if err != nil {
		t.Fatalf("Failed to add item 1: %v", err)
	}

	_, err = AddHashMapItem(htx, hash2, &elem2)
	if err != nil {
		t.Fatalf("Failed to add item 2: %v", err)
	}

	// Verify retrieval
	item1, found1 := GetHashMapItem[string](htx, hash1.Id)
	if !found1 {
		t.Error("Failed to find item 1")
	}
	if *item1.Element != elem1 {
		t.Errorf("Item 1 mismatch: got %s, want %s", *item1.Element, elem1)
	}

	item2, found2 := GetHashMapItem[string](htx, hash2.Id)
	if !found2 {
		t.Error("Failed to find item 2")
	}
	if *item2.Element != elem2 {
		t.Errorf("Item 2 mismatch: got %s, want %s", *item2.Element, elem2)
	}

	t.Logf("Arena usage: %d bytes", arena.NextAllocation)
}

// TestHashMapHashBuilder tests the hash builder functionality
func TestHashMapHashBuilder(t *testing.T) {
	arena, err := NewArenaWithSize(1024 * 1024)
	if err != nil {
		t.Fatalf("Failed to create arena: %v", err)
	}

	htx := &HashMapContext[string]{
		HashMapInternal: NewMemArray[HashMapItem[string]](100),
		HashMap:         NewMemArray[int32](20, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)),
		Generation:      0,
	}

	// Build a hash from multiple components
	builder := NewHashBuilder(0)
	hash := builder.AddString("prefix_").AddNumber(42).AddString("_suffix").build()

	val := "composite-key-value"
	_, err = AddHashMapItem(htx, hash, &val)
	if err != nil {
		t.Fatalf("Failed to add item: %v", err)
	}

	// Retrieve using the same hash
	item, found := GetHashMapItem[string](htx, hash.Id)
	if !found {
		t.Fatal("Failed to find item with composite key")
	}
	if *item.Element != val {
		t.Errorf("Value mismatch: got %s, want %s", *item.Element, val)
	}

	// Verify StringId was built correctly
	if hash.StringId != "prefix_42_suffix" {
		t.Errorf("StringId mismatch: got %s, want %s", hash.StringId, "prefix_42_suffix")
	}

	t.Logf("Arena usage: %d bytes", arena.NextAllocation)
}

// TestHashMapDelete tests the DeleteHashMapItem function
func TestHashMapDelete(t *testing.T) {
	arena, err := NewArenaWithSize(1024 * 1024)
	if err != nil {
		t.Fatalf("Failed to create arena: %v", err)
	}

	htx := &HashMapContext[string]{
		HashMapInternal: NewMemArray[HashMapItem[string]](100),
		HashMap:         NewMemArray[int32](20, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)),
		Generation:      0,
	}

	// Add items
	elem1 := "value1"
	elem2 := "value2"
	elem3 := "value3"
	hash1 := HashString("key1", 0)
	hash2 := HashString("key2", 0)
	hash3 := HashString("key3", 0)

	_, err = AddHashMapItem(htx, hash1, &elem1)
	if err != nil {
		t.Fatalf("Failed to add item 1: %v", err)
	}
	_, err = AddHashMapItem(htx, hash2, &elem2)
	if err != nil {
		t.Fatalf("Failed to add item 2: %v", err)
	}
	_, err = AddHashMapItem(htx, hash3, &elem3)
	if err != nil {
		t.Fatalf("Failed to add item 3: %v", err)
	}

	// Verify all items exist
	_, found := GetHashMapItem[string](htx, hash1.Id)
	if !found {
		t.Fatal("Item 1 should exist before deletion")
	}

	// Delete middle item
	deleted, found := DeleteHashMapItem[string](htx, hash1.Id)
	if !found {
		t.Fatal("Failed to delete item 1")
	}
	if *deleted.Element != elem1 {
		t.Errorf("Deleted element mismatch: got %s, want %s", *deleted.Element, elem1)
	}

	// Verify item is gone
	_, found = GetHashMapItem[string](htx, hash1.Id)
	if found {
		t.Error("Item 1 should not exist after deletion")
	}

	// Verify other items still exist
	item2, found2 := GetHashMapItem[string](htx, hash2.Id)
	if !found2 {
		t.Error("Item 2 should still exist")
	}
	if *item2.Element != elem2 {
		t.Errorf("Item 2 mismatch after delete: got %s, want %s", *item2.Element, elem2)
	}

	item3, found3 := GetHashMapItem[string](htx, hash3.Id)
	if !found3 {
		t.Error("Item 3 should still exist")
	}
	if *item3.Element != elem3 {
		t.Errorf("Item 3 mismatch after delete: got %s, want %s", *item3.Element, elem3)
	}

	t.Logf("Arena usage: %d bytes", arena.NextAllocation)
}

// TestHashMapDeleteCollision tests deleting items that are in collision chains
func TestHashMapDeleteCollision(t *testing.T) {
	arena, err := NewArenaWithSize(1024 * 1024)
	if err != nil {
		t.Fatalf("Failed to create arena: %v", err)
	}

	// Use small bucket count to force collisions
	htx := &HashMapContext[int]{
		HashMapInternal: NewMemArray[HashMapItem[int]](100),
		HashMap:         NewMemArray[int32](5, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)),
		Generation:      0,
	}

	// Add multiple items
	items := []int{10, 20, 30, 40, 50}
	for i, val := range items {
		hash := HashNumber(uint32(i), 0)
		_, err := AddHashMapItem(htx, hash, &val)
		if err != nil {
			t.Fatalf("Failed to add item %d: %v", i, err)
		}
	}

	// Delete middle item
	hashToDelete := HashNumber(uint32(2), 0)
	_, found := DeleteHashMapItem[int](htx, hashToDelete.Id)
	if !found {
		t.Fatal("Failed to delete item")
	}

	// Verify deleted item is gone
	_, found = GetHashMapItem[int](htx, hashToDelete.Id)
	if found {
		t.Error("Deleted item should not exist")
	}

	// Verify all other items are still accessible
	for i, expectedVal := range items {
		if i == 2 {
			continue // Skip deleted item
		}
		hash := HashNumber(uint32(i), 0)
		item, found := GetHashMapItem[int](htx, hash.Id)
		if !found {
			t.Errorf("Item %d should still exist after deletion", i)
			continue
		}
		if *item.Element != expectedVal {
			t.Errorf("Item %d mismatch: got %d, want %d", i, *item.Element, expectedVal)
		}
	}

	t.Logf("Arena usage: %d bytes", arena.NextAllocation)
}

// TestHashMapIterate tests the IterateHashMap function
func TestHashMapIterate(t *testing.T) {
	arena, err := NewArenaWithSize(1024 * 1024)
	if err != nil {
		t.Fatalf("Failed to create arena: %v", err)
	}

	htx := &HashMapContext[int]{
		HashMapInternal: NewMemArray[HashMapItem[int]](100),
		HashMap:         NewMemArray[int32](20, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)),
		Generation:      0,
	}

	// Add items with different hash IDs
	items := map[uint32]int{
		100: 10,
		200: 20,
		300: 30,
		400: 40,
		500: 50,
	}

	expectedHashes := make(map[uint32]int)
	for id, val := range items {
		hash := HashNumber(id, 0)
		expectedHashes[hash.Id] = val
		_, err := AddHashMapItem(htx, hash, &val)
		if err != nil {
			t.Fatalf("Failed to add item %d: %v", id, err)
		}
	}

	// Iterate and collect all items using range-over-func
	foundItems := make(map[uint32]int)
	for _, item := range IterateHashMap(htx) {
		foundItems[item.ElementId.Id] = *item.Element
	}

	// Verify we found all items
	if len(foundItems) != len(items) {
		t.Errorf("Iteration found %d items, expected %d", len(foundItems), len(items))
	}

	for hashId, expectedVal := range expectedHashes {
		foundVal, exists := foundItems[hashId]
		if !exists {
			t.Errorf("Item with hash id %d not found during iteration", hashId)
			continue
		}
		if foundVal != expectedVal {
			t.Errorf("Item %d mismatch: got %d, want %d", hashId, foundVal, expectedVal)
		}
	}

	t.Logf("Arena usage: %d bytes", arena.NextAllocation)
}

// TestHashMapIterateEarlyExit tests iteration with early exit
func TestHashMapIterateEarlyExit(t *testing.T) {
	arena, err := NewArenaWithSize(1024 * 1024)
	if err != nil {
		t.Fatalf("Failed to create arena: %v", err)
	}

	htx := &HashMapContext[int]{
		HashMapInternal: NewMemArray[HashMapItem[int]](100),
		HashMap:         NewMemArray[int32](20, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)),
		Generation:      0,
	}

	// Add items
	for i := uint32(1); i <= 10; i++ {
		val := int(i * 10)
		hash := HashNumber(i, 0)
		_, err := AddHashMapItem(htx, hash, &val)
		if err != nil {
			t.Fatalf("Failed to add item %d: %v", i, err)
		}
	}

	// Iterate but stop after finding 3 items using break
	count := 0
	for _, item := range IterateHashMap(htx) {
		count++
		_ = item
		if count >= 3 {
			break
		}
	}

	if count != 3 {
		t.Errorf("Expected to stop after 3 items, but processed %d", count)
	}

	t.Logf("Arena usage: %d bytes", arena.NextAllocation)
}

// TestHashMapIterateEmpty tests iterating over empty hashmap
func TestHashMapIterateEmpty(t *testing.T) {
	arena, err := NewArenaWithSize(1024 * 1024)
	if err != nil {
		t.Fatalf("Failed to create arena: %v", err)
	}

	htx := &HashMapContext[int]{
		HashMapInternal: NewMemArray[HashMapItem[int]](100),
		HashMap:         NewMemArray[int32](20, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)),
		Generation:      0,
	}

	// Iterate over empty hashmap
	count := 0
	for _, item := range IterateHashMap(htx) {
		count++
		_ = item
	}

	if count != 0 {
		t.Errorf("Expected 0 items in empty hashmap, got %d", count)
	}

	t.Logf("Arena usage: %d bytes", arena.NextAllocation)
}

// TestHashMapDeleteNonExistent tests deleting non-existent items
func TestHashMapDeleteNonExistent(t *testing.T) {
	arena, err := NewArenaWithSize(1024 * 1024)
	if err != nil {
		t.Fatalf("Failed to create arena: %v", err)
	}

	htx := &HashMapContext[int]{
		HashMapInternal: NewMemArray[HashMapItem[int]](100),
		HashMap:         NewMemArray[int32](20, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)),
		Generation:      0,
	}

	// Try to delete non-existent item
	_, found := DeleteHashMapItem[int](htx, 99999)
	if found {
		t.Error("Should not find non-existent item to delete")
	}

	t.Logf("Arena usage: %d bytes", arena.NextAllocation)
}

// TestHashMapDeleteThenReAdd tests deleting and re-adding items
func TestHashMapDeleteThenReAdd(t *testing.T) {
	arena, err := NewArenaWithSize(1024 * 1024)
	if err != nil {
		t.Fatalf("Failed to create arena: %v", err)
	}

	htx := &HashMapContext[int]{
		HashMapInternal: NewMemArray[HashMapItem[int]](100),
		HashMap:         NewMemArray[int32](20, MemArrayWithIsHashmap[int32](), MemArrayWithZeroValue[int32](-1)),
		Generation:      0,
	}

	// Add item
	val1 := 100
	hash := HashNumber(1, 0)
	_, err = AddHashMapItem(htx, hash, &val1)
	if err != nil {
		t.Fatalf("Failed to add item: %v", err)
	}

	// Delete item
	_, found := DeleteHashMapItem[int](htx, hash.Id)
	if !found {
		t.Fatal("Failed to delete item")
	}

	// Re-add with different value
	val2 := 200
	_, err = AddHashMapItem(htx, hash, &val2)
	if err != nil {
		t.Fatalf("Failed to re-add item: %v", err)
	}

	// Verify new value
	item, found := GetHashMapItem[int](htx, hash.Id)
	if !found {
		t.Fatal("Failed to find re-added item")
	}
	if *item.Element != val2 {
		t.Errorf("Re-added item mismatch: got %d, want %d", *item.Element, val2)
	}

	t.Logf("Arena usage: %d bytes", arena.NextAllocation)
}
