// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package heap provides a min-heap data structure.
//
// A min-heap is a collection of values organized to efficiently
// retrieve or remove its smallest value. It is useful for
// constructing priority queues, guaranteed optimal sorting (HeapSort),
// K-way merging, and finding the top K values in a stream of data.
//
// A max-heap is the same data structure optimized for the largest value.
// The two are interchangeable: a min-heap with comparison function f
// can be turned into a max-heap using the function -f.
// This package uses a min-heap for consistency with [container/heap].
package heap

import (
	"iter"
	"slices"

	"golang.org/x/exp/collection/internal"
)

// A Heap is a min-heap ordered according to a comparison function specified
// at construction.
//
// A Heap must be created with [New] or [NewIndexed]. Neither a nil pointer
// nor the zero value are valid heaps.
//
// Heap values must not be copied; use [Heap.Clone] instead.
type Heap[T any] struct {
	values  []T
	compare func(T, T) int
	index   func(T) *int

	_ internal.NoCopy
}

// New creates a new [Heap] with the given comparison function.
// The comparison function should behave like [cmp.Compare], returning:
//   - a negative value if a < b
//   - zero if a == b
//   - a positive value if a > b.
//
// Use [cmp.Compare] itself for types that implement [cmp.Ordered].
func New[T any](compare func(T, T) int) *Heap[T] {
	return &Heap[T]{compare: compare}
}

// NewIndexed creates a new [Heap] whose elements keep track of their own current
// position in the heap. Use an indexed heap when you need to remove or change the value of
// an arbitrary element, not just the minimum, using the [Heap.Delete] and [Heap.Fix]
// methods.
//
// See [New] for the specification of the comparison function.
//
// The index function returns a pointer to the int variable that holds the
// element's index in the heap. The Heap updates this variable to its new
// index whenever the element moves, or to -1 when it is removed.
// The function must always return a valid pointer, and it must return the same
// pointer each time it is called with an element while that element remains
// in the heap.
//
// The elements must be distinct from one another, so the index
// function can use its argument to determine which index to modify.
// Inserting an element with a duplicate pointer panics.
// Two heaps must not share an element's index: an element may be in more
// than one indexed heap at a time only if each heap's index function returns
// a different pointer for it.
//
// Typically, elements are pointers to structs with a field for the index.
func NewIndexed[T any](compare func(T, T) int, index func(T) *int) *Heap[T] {
	return &Heap[T]{compare: compare, index: index}
}

// Init creates a heap from the slice.
// The heap takes ownership of the slice: the caller must not use it subsequently.
// Init panics if the heap is not empty.
func (h *Heap[T]) Init(s []T) {
	if len(h.values) != 0 {
		panic("heap: Init: heap is not empty")
	}
	h.values = s
	h.heapify(0)
}

// Insert adds an element to the heap.
// If the heap has an index function and the element is a duplicate of one
// already in the heap, Insert panics.
func (h *Heap[T]) Insert(value T) {
	h.checkDuplicate(value)
	h.values = append(h.values, value)
	if h.index != nil {
		*h.index(value) = len(h.values) - 1
	}
	h.up(len(h.values) - 1)
}

// InsertAll adds all elements of the sequence to the heap,
// re-establishing the heap property at the end.
// It is more efficient to call InsertAll on a long sequence than
// it is to call [Heap.Insert] on each element of the sequence.
func (h *Heap[T]) InsertAll(seq iter.Seq[T]) {
	// Re-establishing the heap property for the whole heap takes time
	// proportional to its size, so for a sequence that is short relative to
	// the heap it is much faster to call Insert on each element.
	// The length of the sequence isn't known in advance, so call Insert until
	// the heap has grown by a tenth, then append the rest and heapify.
	start := len(h.values)
	remaining := start / 10
	for v := range seq {
		if remaining > 0 {
			h.Insert(v)
			remaining--
			start++
		} else {
			h.values = append(h.values, v)
		}
	}
	if len(h.values) == start {
		// Nothing was appended.
		return
	}
	h.heapify(start)
}

func (h *Heap[T]) checkDuplicate(el T) {
	if h.index == nil {
		return
	}
	// el's index pointer is a duplicate if and only if the index it points
	// to is in the heap, and the element there returns the identical pointer.
	if p := h.index(el); *p >= 0 && *p < len(h.values) && p == h.index(h.values[*p]) {
		panic("heap.Heap: bad index function or duplicate element")
	}
}

// checkDuplicates checks for duplicate index pointers in h.values.
// It should be called after assigning index values to the elements of h.values.
func (h *Heap[T]) checkDuplicates() {
	// If there are duplicates, then the second one will overwrite
	// the correct index for the first.
	for i, e := range h.values {
		if *h.index(e) != i {
			panic("heap.Heap: bad index function or duplicate element")
		}
	}
}

// heapify establishes the heap property for h, assuming elements before
// start already have valid indexes.
func (h *Heap[T]) heapify(start int) {
	if h.index != nil {
		for i, e := range h.values[start:] {
			*h.index(e) = start + i
		}
		h.checkDuplicates()
	}
	for i := len(h.values)/2 - 1; i >= 0; i-- {
		h.down(i)
	}
}

// Min returns the minimum element in the heap without removing it.
// It panics if the heap is empty.
func (h *Heap[T]) Min() T {
	if len(h.values) == 0 {
		panic("heap: Min called on empty heap")
	}
	return h.values[0]
}

// TakeMin removes and returns the minimum element from the heap.
// It panics if the heap is empty.
func (h *Heap[T]) TakeMin() T {
	if len(h.values) == 0 {
		panic("heap: TakeMin called on empty heap")
	}
	min := h.values[0]
	h.delete(0)
	return min
}

// Clear removes all elements from the heap.
func (h *Heap[T]) Clear() {
	if h.index != nil {
		for _, v := range h.values {
			*h.index(v) = -1
		}
	}
	clear(h.values)
	h.values = h.values[:0]
}

// Len returns the number of elements in the heap.
func (h *Heap[T]) Len() int {
	return len(h.values)
}

// Clone returns a new non-nil heap with the same values as h.
// Clone panics if h was created with [NewIndexed],
// to avoid the copy sharing index variables with h.
func (h *Heap[T]) Clone() *Heap[T] {
	if h.index != nil {
		panic("heap: Clone called on heap created with NewIndexed")
	}
	return &Heap[T]{
		values:  slices.Clone(h.values),
		compare: h.compare,
		index:   h.index,
	}
}

// All returns an iterator over all elements in the heap
// in index order.
//
// The result is undefined if the heap is changed during iteration.
func (h *Heap[T]) All() iter.Seq[T] {
	return slices.Values(h.values)
}

// Drain removes and returns the heap elements in sorted order,
// from smallest to largest.
//
// The result is undefined if the heap is changed during iteration.
func (h *Heap[T]) Drain() iter.Seq[T] {
	return func(yield func(T) bool) {
		for len(h.values) > 0 && yield(h.TakeMin()) {
		}
	}
}

// Delete removes the element at index i from the heap.
// If i is out of range, Delete panics.
func (h *Heap[T]) Delete(i int) {
	if !(0 <= i && i < len(h.values)) {
		panic("heap: Delete: index out of range")
	}
	h.delete(i)
}

func (h *Heap[T]) delete(i int) {
	n := len(h.values) - 1
	if n != i {
		h.swap(i, n)
	}
	if h.index != nil {
		*h.index(h.values[n]) = -1
	}
	var zero T
	h.values[n] = zero // allow GC
	h.values = h.values[:n]
	if n != i && !h.down(i) {
		h.up(i)
	}
}

// Fix restores the heap property after the element at index i has
// been modified.
// If i is out of range, Fix panics.
func (h *Heap[T]) Fix(i int) {
	if !(0 <= i && i < len(h.values)) {
		panic("heap: Fix: index out of range")
	}
	if !h.down(i) {
		h.up(i)
	}
}

// ChangeMin replaces the minimum value in the heap with the given value.
// The heap must not be empty.
// If the heap has an index function, the value must not be a duplicate of an
// element in the heap other than the minimum.
// Replacing the minimum with itself is allowed, and is equivalent to
// calling [Heap.Fix] with index 0.
func (h *Heap[T]) ChangeMin(v T) {
	if len(h.values) == 0 {
		panic("heap: ChangeMin called on empty heap")
	}
	if h.index != nil {
		// The minimum is being removed, so it is not a duplicate of v.
		if h.index(v) != h.index(h.values[0]) {
			h.checkDuplicate(v)
		}
		*h.index(h.values[0]) = -1
		*h.index(v) = 0
	}
	h.values[0] = v
	h.down(0)
}

// up moves the element at index i up the heap until the heap property
// is restored.
func (h *Heap[T]) up(i int) {
	for i > 0 {
		p := (i - 1) / 2 // parent
		if h.compare(h.values[i], h.values[p]) >= 0 {
			break
		}
		h.swap(p, i)
		i = p
	}
}

// down moves the element at index i down the heap until the heap property
// is restored. It returns true if the element moved.
func (h *Heap[T]) down(i int) bool {
	n := len(h.values)
	i0 := i
	for {
		lc := 2*i + 1
		if lc >= n || lc < 0 { // lc < 0 after int overflow
			break
		}
		child := lc // left child
		if rc := lc + 1; rc < n && h.compare(h.values[rc], h.values[lc]) < 0 {
			child = rc // right child is smaller
		}
		if h.compare(h.values[child], h.values[i]) >= 0 {
			break
		}
		h.swap(i, child)
		i = child
	}
	return i > i0
}

func (h *Heap[T]) swap(i, j int) {
	h.values[i], h.values[j] = h.values[j], h.values[i]
	if h.index != nil {
		*h.index(h.values[i]) = i
		*h.index(h.values[j]) = j
	}
}
