package hashmap

import (
	"sync/atomic"
)

// List is a sorted linked list.
type List[Key comparable, Value any] struct {
	count atomic.Uintptr
	head  *ListElement[Key, Value]
}

// NewList returns an initialized list.
func NewList[Key comparable, Value any]() *List[Key, Value] { _ = "STUB: not implemented"; return nil }

// Len returns the number of elements within the list.
func (l *List[Key, Value]) Len() int { _ = "STUB: not implemented"; return 0 }

// First returns the first item of the list.
func (l *List[Key, Value]) First() *ListElement[Key, Value] { _ = "STUB: not implemented"; return nil }

// Add adds an item to the list and returns false if an item for the hash existed.
// searchStart = nil will start to search at the head item.
func (l *List[Key, Value]) Add(searchStart *ListElement[Key, Value], hash uintptr, key Key, value Value) (element *ListElement[Key, Value], existed bool, inserted bool) {
	_ = "STUB: not implemented"
	return nil, false, false
}

// existing item found

// AddOrUpdate adds or updates an item to the list.
func (l *List[Key, Value]) AddOrUpdate(searchStart *ListElement[Key, Value], hash uintptr, key Key, value Value) (*ListElement[Key, Value], bool) {
	_ = "STUB: not implemented"
	return nil, false
}

// existing item found
// update the value

// Delete deletes an element from the list.
func (l *List[Key, Value]) Delete(element *ListElement[Key, Value]) {
	_ = "STUB: not implemented"
	return
}

// concurrent delete of the item is in progress

// point head to next element if element to delete was head

// element left from the deleted element will replace its next
// pointer to the next valid element on call of Next().

// decrease counter

func (l *List[Key, Value]) search(searchStart *ListElement[Key, Value], hash uintptr, key Key) (left, found, right *ListElement[Key, Value]) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

// key would remain left from item? {
// start search at head

// start search at head?

// no items beside head?

// key hash already exists, compare keys

// new item needs to be inserted before the found value

// go to next element in sorted linked list

// no more items on the right

func (l *List[Key, Value]) insertAt(element, left, right *ListElement[Key, Value]) bool {
	_ = "STUB: not implemented"
	return false
}

// item was modified concurrently
