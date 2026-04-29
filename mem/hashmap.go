package mem

import (
	"errors"
	"iter"
)

type HashMapContext[T any] struct {
	HashMapInternal MemArray[HashMapItem[T]]
	HashMap         MemArray[int32]
	Generation      uint32
}

func AddHashMapItem[T any](htx *HashMapContext[T], elementId HashElementId, element *T) (*HashMapItem[T], error) {
	if htx.HashMapInternal.Length() == htx.HashMapInternal.Capacity()-1 {
		return nil, errors.New("hashmap is full")
	}
	item := HashMapItem[T]{
		ElementId:  elementId,
		Element:    element,
		NextIndex:  -1,
		Generation: htx.Generation + 1,
	}

	// Perform modulo with uint32 first to avoid negative results, then cast to int32
	hashBucket := int32(elementId.Id % uint32(htx.HashMap.Capacity()))
	hashItemPrevious := int32(-1)
	hashItemIndex := MArray_GetValue(&htx.HashMap, hashBucket)

	// This loop is blocking
	for hashItemIndex != -1 { // Just replace collision, not a big deal - leave it up to the end user
		hashItem := MArray_Get[HashMapItem[T]](&htx.HashMapInternal, hashItemIndex)
		if hashItem.ElementId.Id == elementId.Id { // Collision - resolve based on generation
			item.NextIndex = hashItem.NextIndex
			if hashItem.Generation <= htx.Generation { // First collision - assume this is the "same" element
				hashItem.ElementId = elementId // Make sure to copy this across. If the stringId reference has changed, we should update the hash item to use the new one.
				hashItem.Generation = htx.Generation + 1
				hashItem.Element = element
			} else { // Multiple collisions this frame - two elements have the same ID
				return nil, errors.New("multiple collisions this frame - two elements have the same ID")
			}
			return hashItem, nil
		}
		hashItemPrevious = hashItemIndex
		hashItemIndex = hashItem.NextIndex
	}

	hashItem := MArray_Add(&htx.HashMapInternal, item)
	if hashItemPrevious != -1 {
		MArray_Get[HashMapItem[T]](&htx.HashMapInternal, hashItemPrevious).NextIndex = htx.HashMapInternal.Length() - 1
	} else {
		MArray_Set(&htx.HashMap, hashBucket, htx.HashMapInternal.Length()-1)
	}
	return hashItem, nil
}

type HashMapItem[T any] struct {
	ElementId  HashElementId
	Element    *T
	NextIndex  int32
	Generation uint32
}

func GetHashMapItem[T any](htx *HashMapContext[T], id uint32) (*HashMapItem[T], bool) {
	// Perform modulo with uint32 first to avoid negative results, then cast to int32
	hashBucket := int32(id % uint32(htx.HashMap.Capacity()))

	boundsCheck(hashBucket, htx.HashMap.Capacity())

	elementIndex := MArray_GetValue(&htx.HashMap, hashBucket)
	for elementIndex != -1 {
		hashEntry := MArray_Get[HashMapItem[T]](&htx.HashMapInternal, elementIndex)
		if hashEntry.ElementId.Id == id {
			return hashEntry, true
		}
		elementIndex = hashEntry.NextIndex
	}

	return nil, false
}

// DeleteHashMapItem removes an item from the hashmap by its ID.
// Returns the deleted item and true if found, nil and false otherwise.
func DeleteHashMapItem[T any](htx *HashMapContext[T], id uint32) (*HashMapItem[T], bool) {
	hashBucket := int32(id % uint32(htx.HashMap.Capacity()))

	boundsCheck(hashBucket, htx.HashMap.Capacity())

	var previousIndex int32 = -1
	elementIndex := MArray_GetValue(&htx.HashMap, hashBucket)

	for elementIndex != -1 {
		hashEntry := MArray_Get[HashMapItem[T]](&htx.HashMapInternal, elementIndex)

		if hashEntry.ElementId.Id == id {
			if previousIndex == -1 {
				// Item is at the head of the chain, update bucket pointer
				MArray_Set(&htx.HashMap, hashBucket, hashEntry.NextIndex)
			} else {
				// Item is in the middle/end of chain, bypass it
				previousEntry := MArray_Get[HashMapItem[T]](&htx.HashMapInternal, previousIndex)
				previousEntry.NextIndex = hashEntry.NextIndex
			}

			// Return the entry before clearing it
			removed := *hashEntry

			// Mark the entry as deleted by setting ElementId to 0
			hashEntry.ElementId = HashElementId{}
			hashEntry.Element = nil

			return &removed, true
		}

		previousIndex = elementIndex
		elementIndex = hashEntry.NextIndex
	}

	return nil, false
}

// IterateHashMap returns an iterator over all items in the hashmap.
// The iterator yields index-item pairs, skipping deleted items.
// Compatible with Go 1.23+ range-over-func syntax.
func IterateHashMap[T any](htx *HashMapContext[T]) iter.Seq2[int32, *HashMapItem[T]] {
	return func(yield func(int32, *HashMapItem[T]) bool) {
		for i := int32(0); i < htx.HashMapInternal.Length(); i++ {
			item := MArray_Get[HashMapItem[T]](&htx.HashMapInternal, i)

			if item.ElementId.Id == 0 {
				continue
			}

			if !yield(i, item) {
				return
			}
		}
	}
}
