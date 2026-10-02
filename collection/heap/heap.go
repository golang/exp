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
	values   []T
	compare  func(T, T) int
	setIndex func(T, int)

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

// NewIndexed creates a new [Heap] with the given comparison function and
// index function. See [New] for the specification of the comparison function.
//
// The heap calls the index function with an element and its current index in
// the heap whenever the element's position changes, or with -1 when the
// element is removed.
// It follows that the elements must be distinct from one another, so the index
// function can use its first argument to determine which index to modify.
// Typically, elements are pointers to structs with a field for the index.
func NewIndexed[T any](compare func(T, T) int, setIndex func(T, int)) *Heap[T] {
	return &Heap[T]{compare: compare, setIndex: setIndex}
}

// Init creates a heap from the slice.
// The heap takes ownership of the slice: the caller must not use it subsequently.
// Init panics if the heap is not empty.
func (h *Heap[T]) Init(s []T) {
	if len(h.values) != 0 {
		panic("heap: Init: heap is not empty")
	}
	h.values = s
	if h.setIndex != nil {
		for i, e := range s {
			h.setIndex(e, i)
		}
	}
	h.heapify()
}

// Insert adds an element to the heap.
func (h *Heap[T]) Insert(value T) {
	h.values = append(h.values, value)
	if h.setIndex != nil {
		h.setIndex(value, len(h.values)-1)
	}
	h.up(len(h.values) - 1)
}

// InsertAll adds all elements of the sequence to the heap,
// re-establishing the heap property at the end.
// It is more efficient to call InsertAll on a long sequence than
// it is to call [Heap.Insert] on each element of the sequence.
func (h *Heap[T]) InsertAll(seq iter.Seq[T]) {
	start := len(h.values)
	h.values = slices.AppendSeq(h.values, seq)
	if start == len(h.values) {
		// Empty sequence.
		return
	}
	// TODO: optimization: if there are few elements, it's faster to call up on each one.
	if h.setIndex != nil {
		for i, e := range h.values[start:] {
			h.setIndex(e, start+i)
		}
	}
	h.heapify()
}

func (h *Heap[T]) heapify() {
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
	if h.setIndex != nil {
		for _, v := range h.values {
			h.setIndex(v, -1)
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
// Clone panics if h was created with [NewIndexed].
func (h *Heap[T]) Clone() *Heap[T] {
	if h.setIndex != nil {
		panic("heap: Clone called on heap created with NewIndexed")
	}
	return &Heap[T]{
		values:   slices.Clone(h.values),
		compare:  h.compare,
		setIndex: h.setIndex,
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
	if h.setIndex != nil {
		h.setIndex(h.values[n], -1)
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
// It panics if the heap is empty.
func (h *Heap[T]) ChangeMin(v T) {
	if len(h.values) == 0 {
		panic("heap: ChangeMin called on empty heap")
	}
	if h.setIndex != nil {
		h.setIndex(h.values[0], -1)
		h.setIndex(v, 0)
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
		if lc >= n {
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
	if h.setIndex != nil {
		h.setIndex(h.values[i], i)
		h.setIndex(h.values[j], j)
	}
}
