// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package heap

import (
	"cmp"
	"math"
	"slices"
	"testing"
)

func TestHeapBasicOperations(t *testing.T) {
	h := New(cmp.Compare[int])

	// Test empty heap
	if h.Len() != 0 {
		t.Errorf("new heap should have length 0, got %d", h.Len())
	}

	// Test Insert and Len
	h.Insert(5)
	h.Insert(3)
	h.Insert(7)
	h.Insert(1)

	if h.Len() != 4 {
		t.Errorf("heap should have length 4, got %d", h.Len())
	}

	// Test Min
	if min := h.Min(); min != 1 {
		t.Errorf("Min() = %d, want 1", min)
	}

	// Min should not remove element
	if h.Len() != 4 {
		t.Errorf("Min() should not remove element, len = %d", h.Len())
	}

	// Test TakeMin
	if min := h.TakeMin(); min != 1 {
		t.Errorf("TakeMin() = %d, want 1", min)
	}
	if h.Len() != 3 {
		t.Errorf("after TakeMin, len should be 3, got %d", h.Len())
	}

	if min := h.TakeMin(); min != 3 {
		t.Errorf("TakeMin() = %d, want 3", min)
	}
	if min := h.TakeMin(); min != 5 {
		t.Errorf("TakeMin() = %d, want 5", min)
	}
	if min := h.TakeMin(); min != 7 {
		t.Errorf("TakeMin() = %d, want 7", min)
	}

	if h.Len() != 0 {
		t.Errorf("heap should be empty, len = %d", h.Len())
	}
}

func TestHeapBuild(t *testing.T) {
	h := New(cmp.Compare[int])
	h.Init([]int{5, 2, 8, 1, 9, 3, 7})

	// Extract all elements - should come out in sorted order
	extracted := slices.Collect(h.Drain())

	expected := []int{1, 2, 3, 5, 7, 8, 9}
	if !slices.Equal(extracted, expected) {
		t.Errorf("extracted = %v, want %v", extracted, expected)
	}
}

func TestHeapFunc(t *testing.T) {
	// Create a max-heap by reversing the comparison
	h := New(func(a, b int) int {
		if a > b {
			return -1
		} else if a < b {
			return 1
		}
		return 0
	})
	h.Init([]int{5, 3, 7, 1})

	// Should extract in descending order
	if max := h.TakeMin(); max != 7 {
		t.Errorf("TakeMin() = %d, want 7", max)
	}
	if max := h.TakeMin(); max != 5 {
		t.Errorf("TakeMin() = %d, want 5", max)
	}
	if max := h.TakeMin(); max != 3 {
		t.Errorf("TakeMin() = %d, want 3", max)
	}
	if max := h.TakeMin(); max != 1 {
		t.Errorf("TakeMin() = %d, want 1", max)
	}
}

type intIndexed struct {
	value int
	index int
}

func (ii *intIndexed) indexp() *int { return &ii.index }

func TestItemDelete(t *testing.T) {
	h := NewIndexed(func(a, b *intIndexed) int {
		return cmp.Compare(a.value, b.value)
	}, (*intIndexed).indexp)

	items := []*intIndexed{
		{value: 1},
		{value: 3},
		{value: 7},
		{value: 5},
	}
	h.Init(slices.Clone(items))

	if h.Len() != 4 {
		t.Fatalf("heap should have 4 elements, got %d", h.Len())
	}

	// Delete the middle element (value 3)
	h.Delete(items[1].index)
	if h.Len() != 3 {
		t.Errorf("after Delete, heap should have 3 elements, got %d", h.Len())
	}

	// Extract all remaining elements
	var got []int
	for e := range h.Drain() {
		got = append(got, e.value)
	}

	want := []int{1, 5, 7}
	if !slices.Equal(got, want) {
		t.Errorf("got = %v, want %v", got, want)
	}
}

func TestFix(t *testing.T) {
	h := NewIndexed(func(a, b *intIndexed) int {
		return cmp.Compare(a.value, b.value)
	}, (*intIndexed).indexp)

	items := []*intIndexed{
		{value: 5},
		{value: 3},
		{value: 7},
		{value: 1},
		{value: 9},
	}
	// Save reference before Init reorders the slice.
	itemToModify := items[3]
	h.Init(items)

	// Modify the item (originally value 1) to 8.
	itemToModify.value = 8
	h.Fix(itemToModify.index)

	// Extract all elements - should still be in sorted order.
	var got []int
	for v := range h.Drain() {
		got = append(got, v.value)
	}

	want := []int{3, 5, 7, 8, 9}
	if !slices.Equal(got, want) {
		t.Errorf("after Fix, got = %v, want %v", got, want)
	}
}

func TestDownOverflow(t *testing.T) {
	// 2*i + 1 overflows int when i > math.MaxInt/2.
	t.Run("at leaf", func(t *testing.T) {
		h := &Heap[struct{}]{
			values:  make([]struct{}, math.MaxInt/2+2),
			compare: func(struct{}, struct{}) int { return 0 },
		}
		if h.down(math.MaxInt/2 + 1) {
			t.Error("down returned true for leaf node")
		}
	})

	t.Run("after descending", func(t *testing.T) {
		h := &Heap[struct{}]{
			values:  make([]struct{}, math.MaxInt),
			compare: func(struct{}, struct{}) int { return -1 },
		}
		if !h.down(math.MaxInt/2 - 1) {
			t.Error("down returned false when child was smaller")
		}
	})
}

func TestClear(t *testing.T) {
	h := NewIndexed(func(a, b *intIndexed) int {
		return cmp.Compare(a.value, b.value)
	}, (*intIndexed).indexp)

	items := []*intIndexed{
		{value: 5},
		{value: 3},
		{value: 7},
	}
	// Use Insert individually since we need to keep items valid after Clear.
	for _, item := range items {
		h.Insert(item)
	}

	h.Clear()

	if h.Len() != 0 {
		t.Errorf("after Clear, len should be 0, got %d", h.Len())
	}

	// Verify indices are set to -1 after clear.
	for _, item := range items {
		if item.index != -1 {
			t.Errorf("after Clear, item.index = %d, want -1", item.index)
		}
	}

	// Clearing an already-empty indexed heap is a no-op.
	h.Clear()
	if h.Len() != 0 {
		t.Errorf("after second Clear, len should be 0, got %d", h.Len())
	}

	// Clear on a non-indexed heap.
	h2 := New(cmp.Compare[int])
	h2.Init([]int{3, 1, 2})
	h2.Clear()
	if h2.Len() != 0 {
		t.Errorf("after Clear on non-indexed heap, len = %d, want 0", h2.Len())
	}
}

func TestAll(t *testing.T) {
	h := New(cmp.Compare[int])
	h.Init([]int{5, 2, 8, 1, 9})

	// Collect all elements
	var collected []int
	for v := range h.All() {
		collected = append(collected, v)
	}

	if len(collected) != 5 {
		t.Errorf("All() yielded %d elements, want 5", len(collected))
	}

	// All original values should be present
	slices.Sort(collected)
	expected := []int{1, 2, 5, 8, 9}
	if !slices.Equal(collected, expected) {
		t.Errorf("All() values = %v, want %v", collected, expected)
	}
}

func TestAllEarlyBreak(t *testing.T) {
	h := New(cmp.Compare[int])

	for i := range 10 {
		h.Insert(i)
	}

	// Test that breaking early works
	count := 0
	for range h.All() {
		count++
		if count >= 3 {
			break
		}
	}

	if count != 3 {
		t.Errorf("broke after %d iterations, want 3", count)
	}

	// Heap should still be intact
	if h.Len() != 10 {
		t.Errorf("heap len = %d, want 10", h.Len())
	}
}

func TestDrain(t *testing.T) {
	h := New(cmp.Compare[int])

	// Drain on an empty heap yields nothing.
	if got := slices.Collect(h.Drain()); len(got) != 0 {
		t.Errorf("Drain on empty heap = %v, want empty", got)
	}

	// Breaking early from Drain leaves remaining elements in the heap.
	h.Init([]int{5, 2, 8, 1, 9})
	var got []int
	for v := range h.Drain() {
		got = append(got, v)
		if len(got) == 2 {
			break
		}
	}
	if want := []int{1, 2}; !slices.Equal(got, want) {
		t.Errorf("early Drain got %v, want %v", got, want)
	}
	if want := []int{5, 8, 9}; !slices.Equal(slices.Collect(h.Drain()), want) {
		t.Errorf("remaining Drain got %v, want values %v", got, want)
	}
}

func TestPanicOnEmptyHeap(t *testing.T) {
	h := New(cmp.Compare[int])

	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Min() on empty heap should panic")
		}
	}()

	h.Min()
}

func TestPanicOnEmptyTakeMin(t *testing.T) {
	h := New(cmp.Compare[int])

	defer func() {
		if r := recover(); r == nil {
			t.Errorf("TakeMin() on empty heap should panic")
		}
	}()

	h.TakeMin()
}

func panics(f func()) (b bool) {
	defer func() {
		if recover() != nil {
			b = true
		}
	}()
	f()
	return false
}

func TestPanics(t *testing.T) {
	h := New(cmp.Compare[int])
	h.Init([]int{1, 2, 3})

	t.Run("Delete(-1)", func(t *testing.T) {
		if !panics(func() { h.Delete(-1) }) {
			t.Error("should panic")
		}
	})
	t.Run("Delete(0)", func(t *testing.T) {
		if panics(func() { h.Delete(0) }) {
			t.Error("should not panic")
		}
	})
	t.Run("Fix(-1)", func(t *testing.T) {
		if !panics(func() { h.Fix(-1) }) {
			t.Error("should panic")
		}
	})
	t.Run("Fix(0)", func(t *testing.T) {
		if panics(func() { h.Fix(0) }) {
			t.Error("should not panic")
		}
	})
	t.Run("ChangeMin on empty", func(t *testing.T) {
		empty := New(cmp.Compare[int])
		if !panics(func() { empty.ChangeMin(1) }) {
			t.Error("should panic")
		}
	})
}

func TestHeapWithStrings(t *testing.T) {
	h := New(cmp.Compare[string])
	h.Init([]string{"dog", "cat", "bird", "ant"})

	if min := h.Min(); min != "ant" {
		t.Errorf("Min() = %q, want %q", min, "ant")
	}

	extracted := slices.Collect(h.Drain())

	expected := []string{"ant", "bird", "cat", "dog"}
	if !slices.Equal(extracted, expected) {
		t.Errorf("extracted = %v, want %v", extracted, expected)
	}
}

func TestLargeHeap(t *testing.T) {
	h := New(cmp.Compare[int])

	// Insert 1000 elements in reverse order
	for i := 1000; i > 0; i-- {
		h.Insert(i)
	}

	// Extract all and verify they come out sorted
	prev := 0
	for curr := range h.Drain() {
		if curr <= prev {
			t.Errorf("extracted %d after %d, not in sorted order", curr, prev)
		}
		prev = curr
	}

	if prev != 1000 {
		t.Errorf("last extracted value = %d, want 1000", prev)
	}
}

func TestIndexFuncNoAllocs(t *testing.T) {
	h := NewIndexed(func(a, b *intIndexed) int {
		return cmp.Compare(a.value, b.value)
	}, (*intIndexed).indexp)

	items := make([]*intIndexed, 100)
	for i := range items {
		items[i] = &intIndexed{value: i}
	}
	orig := slices.Clone(items)
	h.Init(items)

	// Verify Delete requires no allocation.
	allocs := testing.AllocsPerRun(5, func() {
		h.Delete(orig[50].index)
		// Re-insert so we can delete again.
		orig[50].value = 50
		h.Insert(orig[50])
	})
	if allocs != 0 {
		t.Errorf("Delete: got %v allocs, want 0", allocs)
	}

	// Verify Fix requires no allocation.
	allocs = testing.AllocsPerRun(5, func() {
		items[25].value = 1000
		h.Fix(items[25].index)
		items[25].value = 25
		h.Fix(items[25].index)
	})
	if allocs != 0 {
		t.Errorf("Fix: got %v allocs, want 0", allocs)
	}
}

func TestInit(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		h := New(cmp.Compare[int])
		data := []int{7, 2, 9, 1, 5}
		h.Init(data)

		got := slices.Collect(h.Drain())
		want := []int{1, 2, 5, 7, 9}
		if !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	t.Run("takes ownership", func(t *testing.T) {
		h := New(cmp.Compare[int])
		data := []int{7, 2, 9, 1, 5}
		h.Init(data)

		// Modifying original slice should affect heap (ownership taken).
		data[0] = 100
		found := false
		for v := range h.All() {
			if v == 100 {
				found = true
				break
			}
		}
		if !found {
			t.Error("heap should have taken ownership of slice")
		}
	})

	t.Run("panics if not empty", func(t *testing.T) {
		h := New(cmp.Compare[int])
		h.Insert(1)
		if !panics(func() { h.Init([]int{2, 3}) }) {
			t.Error("Init on non-empty heap should panic")
		}
	})

	t.Run("with indexFunc", func(t *testing.T) {
		h := NewIndexed(func(a, b *intIndexed) int {
			return cmp.Compare(a.value, b.value)
		}, (*intIndexed).indexp)

		items := []*intIndexed{
			{value: 7},
			{value: 2},
			{value: 9},
			{value: 1},
			{value: 5},
		}
		h.Init(items)

		// Verify indexes are set correctly.
		for _, item := range items {
			if item.index < 0 || item.index >= len(items) {
				t.Errorf("item with value %d has invalid index %d", item.value, item.index)
			}
		}

		// Delete an item to verify indexes work.
		h.Delete(items[1].index) // value 2

		var got []int
		for v := range h.Drain() {
			got = append(got, v.value)
		}
		want := []int{1, 5, 7, 9}
		if !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	t.Run("empty with indexFunc", func(t *testing.T) {
		h := NewIndexed(func(a, b *intIndexed) int {
			return cmp.Compare(a.value, b.value)
		}, (*intIndexed).indexp)

		h.Init(nil)
		if h.Len() != 0 {
			t.Errorf("Len() = %d, want 0", h.Len())
		}
	})
}

func TestInsertAll(t *testing.T) {
	t.Run("into empty heap", func(t *testing.T) {
		h := New(func(a, b int) int { return cmp.Compare(a, b) })
		h.InsertAll(slices.Values([]int{7, 2, 9, 1, 5}))

		got := slices.Collect(h.Drain())
		want := []int{1, 2, 5, 7, 9}
		if !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	t.Run("appends to existing", func(t *testing.T) {
		h := New(cmp.Compare[int])
		h.Insert(10)
		h.Insert(20)

		h.InsertAll(slices.Values([]int{5, 15, 25}))

		got := slices.Collect(h.Drain())
		want := []int{5, 10, 15, 20, 25}
		if !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	t.Run("with indexFunc appends to existing", func(t *testing.T) {
		h := NewIndexed(func(a, b *intIndexed) int {
			return cmp.Compare(a.value, b.value)
		}, (*intIndexed).indexp)

		// Insert initial items.
		initial := []*intIndexed{{value: 10}, {value: 20}}
		for _, item := range initial {
			h.Insert(item)
		}

		// InsertAll more items.
		more := []*intIndexed{{value: 5}, {value: 15}, {value: 25}}
		h.InsertAll(slices.Values(more))

		// Verify all indexes are valid.
		all := append(initial, more...)
		for _, item := range all {
			if item.index < 0 || item.index >= len(all) {
				t.Errorf("item with value %d has invalid index %d", item.value, item.index)
			}
		}

		var got []int
		for v := range h.Drain() {
			got = append(got, v.value)
		}
		want := []int{5, 10, 15, 20, 25}
		if !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	t.Run("empty sequence", func(t *testing.T) {
		h := New(cmp.Compare[int])
		h.Insert(1)
		h.InsertAll(slices.Values([]int(nil)))
		if h.Len() != 1 || h.Min() != 1 {
			t.Errorf("after empty InsertAll, Len=%d, Min=%d; want 1, 1", h.Len(), h.Min())
		}
	})

	t.Run("sizes", func(t *testing.T) {
		// InsertAll calls Insert on the first elements of the sequence,
		// up to a tenth of the heap's size, and heapifies if there are more.
		// Exercise sequences on both sides of that boundary.
		for _, n := range []int{0, 1, 9, 10, 11, 100, 1000} {
			for _, m := range []int{0, 1, 2, n / 10, n/10 + 1, n, 2*n + 1} {
				h := NewIndexed(func(a, b *intIndexed) int {
					return cmp.Compare(a.value, b.value)
				}, (*intIndexed).indexp)
				// Use descending values, so that each new element
				// has to move to the root.
				next := n + m
				newItems := func(k int) []*intIndexed {
					items := make([]*intIndexed, k)
					for i := range items {
						items[i] = &intIndexed{value: next}
						next--
					}
					return items
				}
				h.Init(newItems(n))
				h.InsertAll(slices.Values(newItems(m)))

				if h.Len() != n+m {
					t.Fatalf("n=%d, m=%d: Len = %d, want %d", n, m, h.Len(), n+m)
				}
				i := 0
				for item := range h.All() {
					if item.index != i {
						t.Fatalf("n=%d, m=%d: element at %d has index %d", n, m, i, item.index)
					}
					i++
				}
				want := 1
				for item := range h.Drain() {
					if item.value != want {
						t.Fatalf("n=%d, m=%d: Drain yielded %d, want %d", n, m, item.value, want)
					}
					want++
				}
			}
		}
	})

	t.Run("overflow", func(t *testing.T) {
		// When len(h.values) is near math.MaxInt, len + len/10 overflows int.
		// Using struct{} lets us construct a max-length slice without allocating.
		t.Run("empty sequence", func(t *testing.T) {
			h := &Heap[struct{}]{
				values: make([]struct{}, math.MaxInt),
				compare: func(struct{}, struct{}) int {
					t.Fatal("compare called during empty InsertAll")
					return 0
				},
			}
			h.InsertAll(slices.Values([]struct{}(nil)))
			if h.Len() != math.MaxInt {
				t.Fatalf("Len = %d, want %d", h.Len(), math.MaxInt)
			}
		})

		t.Run("empty sequence indexed", func(t *testing.T) {
			h := &Heap[struct{}]{
				values: make([]struct{}, math.MaxInt),
				compare: func(struct{}, struct{}) int {
					t.Fatal("compare called during empty InsertAll")
					return 0
				},
				index: func(struct{}) *int {
					t.Fatal("index called during empty InsertAll")
					return nil
				},
			}
			h.InsertAll(slices.Values([]struct{}(nil)))
			if h.Len() != math.MaxInt {
				t.Fatalf("Len = %d, want %d", h.Len(), math.MaxInt)
			}
		})

		t.Run("one element", func(t *testing.T) {
			calls := 0
			h := &Heap[struct{}]{
				values: make([]struct{}, math.MaxInt-1, math.MaxInt),
				compare: func(struct{}, struct{}) int {
					calls++
					if calls > 100 {
						t.Fatal("too many comparisons; InsertAll unexpectedly called heapify")
					}
					return 0
				},
			}
			h.InsertAll(slices.Values([]struct{}{{}}))
			if h.Len() != math.MaxInt {
				t.Fatalf("Len = %d, want %d", h.Len(), math.MaxInt)
			}
		})
	})
}

func TestChangeMinIndexed(t *testing.T) {
	h := NewIndexed(func(a, b *intIndexed) int {
		return cmp.Compare(a.value, b.value)
	}, (*intIndexed).indexp)

	item1 := &intIndexed{value: 2, index: -1}
	item2 := &intIndexed{value: 5, index: -1}
	item3 := &intIndexed{value: 8, index: -1}
	h.Init([]*intIndexed{item1, item2, item3})

	// Replace min (item1, value 2) with a new element (value 1) that stays at index 0.
	replacement1 := &intIndexed{value: 1, index: -1}
	h.ChangeMin(replacement1)

	if item1.index != -1 {
		t.Errorf("removed min item1.index = %d, want -1", item1.index)
	}
	if replacement1.index != 0 {
		t.Errorf("replacement1.index = %d, want 0", replacement1.index)
	}

	// Replace min (replacement1, value 1) with a new element (value 10) that moves down.
	replacement2 := &intIndexed{value: 10, index: -1}
	h.ChangeMin(replacement2)

	if replacement1.index != -1 {
		t.Errorf("removed min replacement1.index = %d, want -1", replacement1.index)
	}
	if item2.index != 0 {
		t.Errorf("new min item2.index = %d, want 0", item2.index)
	}
	if replacement2.index <= 0 || replacement2.index >= h.Len() {
		t.Errorf("replacement2.index = %d, want in [1, %d)", replacement2.index, h.Len())
	}
}

func TestClone(t *testing.T) {
	items := []int{5, 2, 8, 1, 9, 3, 7}
	h := New(cmp.Compare[int])
	h.Init(slices.Clone(items))

	c := h.Clone()
	if !slices.Equal(c.values, h.values) {
		t.Errorf("Clone values = %v, want %v", c.values, h.values)
	}
	if &c.values[0] == &h.values[0] {
		t.Error("Clone shares underlying slice storage with original")
	}

	// Mutating the original should not affect the clone.
	h.ChangeMin(100)
	h.Insert(0)
	want := slices.Clone(items)
	slices.Sort(want)
	if got := slices.Collect(c.Drain()); !slices.Equal(got, want) {
		t.Errorf("after mutating original, c.Drain() = %v, want %v", got, want)
	}

	// Clone on an indexed heap panics.
	hi := NewIndexed(func(a, b *intIndexed) int {
		return cmp.Compare(a.value, b.value)
	}, (*intIndexed).indexp)

	if !panics(func() { hi.Clone() }) {
		t.Error("Clone on indexed heap should panic")
	}
}

func TestRemovedElementIndex(t *testing.T) {
	newIndexedHeap := func(vals ...int) (*Heap[*intIndexed], []*intIndexed) {
		h := NewIndexed(func(a, b *intIndexed) int {
			return cmp.Compare(a.value, b.value)
		}, (*intIndexed).indexp)

		items := make([]*intIndexed, len(vals))
		for i, v := range vals {
			items[i] = &intIndexed{value: v}
		}
		h.Init(slices.Clone(items))
		return h, items
	}

	t.Run("TakeMin", func(t *testing.T) {
		h, _ := newIndexedHeap(1, 3, 5, 7)
		// TakeMin when len > 1 swaps index 0 with the last element.
		min := h.TakeMin()
		if min.index != -1 {
			t.Errorf("after TakeMin (len > 1), removed item index = %d, want -1", min.index)
		}
		for h.Len() > 0 {
			got := h.TakeMin()
			if got.index != -1 {
				t.Errorf("after TakeMin (value %d), removed item index = %d, want -1", got.value, got.index)
			}
		}
	})

	t.Run("Delete", func(t *testing.T) {
		h, items := newIndexedHeap(1, 3, 5, 7)
		var nonLast *intIndexed
		for _, item := range items {
			if item.index < h.Len()-1 {
				nonLast = item
				break
			}
		}
		h.Delete(nonLast.index)
		if nonLast.index != -1 {
			t.Errorf("after Delete of non-last element, removed item index = %d, want -1", nonLast.index)
		}

		var last *intIndexed
		for _, item := range items {
			if item.index == h.Len()-1 {
				last = item
				break
			}
		}
		h.Delete(last.index)
		if last.index != -1 {
			t.Errorf("after Delete of last element, removed item index = %d, want -1", last.index)
		}
	})
}

func TestDetectDuplicates(t *testing.T) {
	cmpItem := func(a, b *intIndexed) int {
		return cmp.Compare(a.value, b.value)
	}
	newIndexed := func() *Heap[*intIndexed] {
		return NewIndexed(cmpItem, (*intIndexed).indexp)
	}

	t.Run("Insert non-indexed allows duplicates", func(t *testing.T) {
		h := New(cmpItem)
		a := &intIndexed{value: 1}
		if panics(func() {
			h.Insert(a)
			h.Insert(a)
		}) {
			t.Error("Insert duplicate on non-indexed heap panicked")
		}
	})

	t.Run("Insert negative index", func(t *testing.T) {
		// Exercises *p >= 0 being false (e.g. a previously removed element).
		h := newIndexed()
		a := &intIndexed{value: 1}
		b := &intIndexed{value: 2}
		h.Insert(a)
		h.Insert(b)
		removed := h.TakeMin()
		if removed.index != -1 {
			t.Fatalf("removed.index = %d, want -1", removed.index)
		}
		if panics(func() { h.Insert(removed) }) {
			t.Error("Insert of removed element (index -1) panicked")
		}
	})

	t.Run("Insert index at or past len", func(t *testing.T) {
		// Exercises *p >= 0 true, *p < len(h.values) false.
		h := newIndexed()
		// Empty heap: *p == 0, len == 0.
		a := &intIndexed{value: 1}
		if panics(func() { h.Insert(a) }) {
			t.Error("Insert into empty heap panicked")
		}
		// Non-empty heap: *p == 5, len == 1.
		b := &intIndexed{value: 2, index: 5}
		if panics(func() { h.Insert(b) }) {
			t.Error("Insert with index >= len panicked")
		}
	})

	t.Run("Insert in-range index with distinct pointer", func(t *testing.T) {
		// Exercises *p >= 0 true, *p < len(h.values) true, p == h.index(h.values[*p]) false.
		h := newIndexed()
		h.Insert(&intIndexed{value: 1})
		h.Insert(&intIndexed{value: 2})
		// Fresh zero-valued item has index 0 (< len 2) but a distinct pointer.
		if panics(func() { h.Insert(&intIndexed{value: 3}) }) {
			t.Error("Insert of fresh item with index 0 panicked")
		}
		// Non-zero in-range index (1 < len 3) with a distinct pointer.
		if panics(func() { h.Insert(&intIndexed{value: 4, index: 1}) }) {
			t.Error("Insert of distinct item with in-range index 1 panicked")
		}
	})

	t.Run("Insert duplicate", func(t *testing.T) {
		// Exercises all three sub-conditions true.
		h := newIndexed()
		a := &intIndexed{value: 1}
		b := &intIndexed{value: 2}
		c := &intIndexed{value: 3}
		h.Insert(a)
		h.Insert(b)
		h.Insert(c)
		if !panics(func() { h.Insert(a) }) {
			t.Error("Insert duplicate at index 0 should panic")
		}
		if !panics(func() { h.Insert(c) }) {
			t.Error("Insert duplicate at non-zero index should panic")
		}
	})

	t.Run("Insert shared index pointer", func(t *testing.T) {
		var shared int
		h := NewIndexed(cmpItem, func(*intIndexed) *int { return &shared })
		h.Insert(&intIndexed{value: 1})
		if !panics(func() { h.Insert(&intIndexed{value: 2}) }) {
			t.Error("Insert with duplicate index pointer should panic")
		}
	})

	t.Run("Init", func(t *testing.T) {
		h := newIndexed()
		a := &intIndexed{value: 1}
		b := &intIndexed{value: 2}
		if !panics(func() { h.Init([]*intIndexed{a, b, a}) }) {
			t.Error("Init with duplicate element should panic")
		}

		h2 := New(cmpItem)
		if panics(func() { h2.Init([]*intIndexed{a, b, a}) }) {
			t.Error("Init with duplicate on non-indexed heap panicked")
		}
	})

	t.Run("InsertAll duplicate within sequence", func(t *testing.T) {
		h := newIndexed()
		a := &intIndexed{value: 1}
		b := &intIndexed{value: 2}
		if !panics(func() { h.InsertAll(slices.Values([]*intIndexed{a, b, a})) }) {
			t.Error("InsertAll with duplicate in sequence should panic")
		}
	})

	t.Run("InsertAll duplicate with existing element", func(t *testing.T) {
		h := newIndexed()
		a := &intIndexed{value: 1}
		b := &intIndexed{value: 2}
		h.Insert(a)
		if !panics(func() { h.InsertAll(slices.Values([]*intIndexed{b, a})) }) {
			t.Error("InsertAll with element already in heap should panic")
		}
	})

	t.Run("InsertAll duplicate in larger heap", func(t *testing.T) {
		// With 20 elements in the heap, InsertAll calls Insert on the
		// first two elements of the sequence and heapifies for the rest.
		// A duplicate must be detected in either part.
		for _, pos := range []int{0, 1, 2, 4} {
			h := newIndexed()
			var items []*intIndexed
			for i := range 20 {
				items = append(items, &intIndexed{value: i})
			}
			h.Init(slices.Clone(items))
			seq := make([]*intIndexed, 5)
			for i := range seq {
				seq[i] = &intIndexed{value: 100 + i}
			}
			seq[pos] = items[7]
			if !panics(func() { h.InsertAll(slices.Values(seq)) }) {
				t.Errorf("InsertAll with existing element at position %d should panic", pos)
			}
		}
	})

	t.Run("ChangeMin duplicate with existing element", func(t *testing.T) {
		h := newIndexed()
		a := &intIndexed{value: 1}
		b := &intIndexed{value: 2}
		h.Init([]*intIndexed{a, b})
		if !panics(func() { h.ChangeMin(b) }) {
			t.Error("ChangeMin with element already in heap should panic")
		}
	})

	t.Run("ChangeMin with current minimum", func(t *testing.T) {
		h := newIndexed()
		a := &intIndexed{value: 1}
		b := &intIndexed{value: 2}
		h.Init([]*intIndexed{a, b})
		// Modify the minimum in place, then replace it with itself.
		a.value = 3
		if panics(func() { h.ChangeMin(h.Min()) }) {
			t.Fatal("ChangeMin with the current minimum panicked")
		}
		if got := h.Min(); got != b {
			t.Errorf("Min() = %v, want %v", got, b)
		}
		if a.index != 1 || b.index != 0 {
			t.Errorf("indexes = %d, %d; want 1, 0", a.index, b.index)
		}
	})
}
