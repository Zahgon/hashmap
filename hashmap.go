// Package hashmap provides a lock-free and thread-safe HashMap.
package hashmap

import (
	"sync/atomic"
)

// Map implements a read optimized hash map.
type Map[Key hashable, Value any] struct {
	hasher     func(Key) uintptr
	store      atomic.Pointer[store[Key, Value]] // pointer to a map instance that gets replaced if the map resizes
	linkedList *List[Key, Value]                 // key sorted linked list of elements
	// resizing marks a resizing operation in progress.
	// this is using uintptr instead of atomic.Bool to avoid using 32 bit int on 64 bit systems
	resizing atomic.Uintptr
}

// New returns a new map instance.
func New[Key hashable, Value any]() *Map[Key, Value] { _ = "STUB: not implemented"; return nil }

// NewSized returns a new map instance with a specific initialization size.
func NewSized[Key hashable, Value any](size uintptr) *Map[Key, Value] {
	_ = "STUB: not implemented"
	return nil
}

// SetHasher sets a custom hasher.
func (m *Map[Key, Value]) SetHasher(hasher func(Key) uintptr) {
	_ = "STUB: not implemented"

	// Len returns the number of elements within the map.
	return
}

func (m *Map[Key, Value]) Len() int { _ = "STUB: not implemented"; return 0 }

// Get retrieves an element from the map under given hash key.
func (m *Map[Key, Value]) Get(key Key) (Value, bool) {
	_ = "STUB: not implemented"
	return *new(Value), false
}

// GetOrInsert returns the existing value for the key if present.
// Otherwise, it stores and returns the given value.
// The returned bool is true if the key existed, false if inserted.
func (m *Map[Key, Value]) GetOrInsert(key Key, value Value) (Value, bool) {
	_ = "STUB: not implemented"
	return *new(Value), false
}

// if retrying after insert during grow, do not add to list again

// a concurrent add did interfere, try again

// retry insert in case of insert during grow

// FillRate returns the fill rate of the map as a percentage integer.
func (m *Map[Key, Value]) FillRate() int { _ = "STUB: not implemented"; return 0 }

// Del deletes the key from the map and returns whether the key was deleted.
func (m *Map[Key, Value]) Del(key Key) bool { _ = "STUB: not implemented"; return false }

// Insert sets the value under the specified key to the map if it does not exist yet.
// If a resizing operation is happening concurrently while calling Insert, the item might show up in the map
// after the resize operation is finished.
// Returns true if the item was inserted or false if it existed.
func (m *Map[Key, Value]) Insert(key Key, value Value) bool {
	_ = "STUB: not implemented"
	return false
}

// if retrying after insert during grow, do not add to list again

// a concurrent add did interfere, try again

// retry insert in case of insert during grow

// Set sets the value under the specified key to the map. An existing item for this key will be overwritten.
// If a resizing operation is happening concurrently while calling Set, the item might show up in the map
// after the resize operation is finished.
func (m *Map[Key, Value]) Set(key Key, value Value) { _ = "STUB: not implemented"; return }

// a concurrent add did interfere, try again

// retry insert in case of insert during grow

// Grow resizes the map to a new size, the size gets rounded up to next power of 2.
// To double the size of the map use newSize 0.
// This function returns immediately, the resize operation is done in a goroutine.
// No resizing is done in case of another resize operation already being in progress.
func (m *Map[Key, Value]) Grow(newSize uintptr) { _ = "STUB: not implemented"; return }

// String returns the map as a string, only hashed keys are printed.
func (m *Map[Key, Value]) String() string { _ = "STUB: not implemented"; return "" }

// Range calls f sequentially for each key and value present in the map.
// If f returns false, range stops the iteration.
func (m *Map[Key, Value]) Range(f func(Key, Value) bool) { _ = "STUB: not implemented"; return }

func (m *Map[Key, Value]) allocate(newSize uintptr) { _ = "STUB: not implemented"; return }

func (m *Map[Key, Value]) isResizeNeeded(store *store[Key, Value], count uintptr) bool {
	_ = "STUB: not implemented"
	return false
	// l can't be 0 as it gets initialized in New()
}

// deleteElement deletes an element from index.
func (m *Map[Key, Value]) deleteElement(element *ListElement[Key, Value]) {
	_ = "STUB: not implemented"
	return
}

// do not set index to next item if it's not the same slice index

// check that no resize happened

func (m *Map[Key, Value]) grow(newSize uintptr, loop bool) { _ = "STUB: not implemented"; return }

// use address of slice data storage

// initialize new index slice with longer keys

// make sure that the new index is up-to-date with the current state of the linked list

// check if a new resize needs to be done already

// 0 means double the current size

func (m *Map[Key, Value]) fillIndexItems(store *store[Key, Value]) {
	_ = "STUB: not implemented"
	return
}

// store item with smallest hash key for every index
