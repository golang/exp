// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package heap

import (
	"cmp"
	"math/rand/v2"
	"slices"
	"testing"
)

type benchTask struct {
	priority int
	index    int
}

func BenchmarkHeapsort(b *testing.B) {
	nums := make([]int, 1000)
	for i := range nums {
		nums[i] = rand.Int()
	}
	b.Run("Int", func(b *testing.B) {
		for b.Loop() {
			h := New(cmp.Compare[int])
			h.Init(slices.Clone(nums))
			for h.Len() > 0 {
				h.TakeMin()
			}
		}
	})
	b.Run("Ordered", func(b *testing.B) {
		for b.Loop() {
			h := newOrderedHeap[int]()
			h.Init(slices.Clone(nums))
			for h.Len() > 0 {
				h.TakeMin()
			}
		}
	})

	b.Run("Struct", func(b *testing.B) {
		nums := make([]*intIndexed, 1000)
		for i := range nums {
			nums[i] = &intIndexed{value: rand.Int()}
		}
		b.ResetTimer()
		for b.Loop() {
			h := New(func(a, b *intIndexed) int { return cmp.Compare(a.value, b.value) })
			h.Init(slices.Clone(nums))
			for h.Len() > 0 {
				h.TakeMin()
			}
		}
	})
}

func BenchmarkPriorityQueue(b *testing.B) {
	cmpTask := func(a, b *benchTask) int { return cmp.Compare(a.priority, b.priority) }

	// Pre-generate all random numbers for deterministic iterations
	const (
		nRounds      = 50
		nAddPerRound = 10
		nTasks       = nRounds * nAddPerRound
	)

	initialPriorities := make([]int, nTasks)
	for i := range initialPriorities {
		initialPriorities[i] = rand.IntN(1000)
	}

	// For each round: 3 task indices and 3 new priorities for Fix
	changeTaskIdx := make([]int, nRounds*3)
	changePriority := make([]int, nRounds*3)
	for i := range changeTaskIdx {
		changeTaskIdx[i] = rand.IntN(nTasks)
		changePriority[i] = rand.IntN(1000)
	}

	for b.Loop() {
		h := NewIndexed(cmpTask, func(t *benchTask) *int { return &t.index })

		// Pool of tasks we can add/remove/modify.
		// An index of -1 means that the task is not in the heap.
		tasks := make([]*benchTask, nTasks)
		for i := range tasks {
			tasks[i] = &benchTask{priority: initialPriorities[i], index: -1}
		}

		// Simulate priority queue workload
		for round := range nRounds {
			// Add some tasks
			for i := range nAddPerRound {
				idx := (round*10 + i) % len(tasks)
				if tasks[idx].index != -1 {
					b.Fatal("task to be inserted is already in heap")
				}
				h.Insert(tasks[idx])
			}

			// Process highest priority tasks
			for range 5 {
				if h.Len() > 0 {
					h.TakeMin()
				}
			}

			// Change priority of some tasks still in heap
			for j := range 3 {
				idx := changeTaskIdx[round*3+j]
				t := tasks[idx]
				if t.index >= 0 && t.index < h.Len() {
					t.priority = changePriority[round*3+j]
					h.Fix(t.index)
				}
			}

			// Delete a task from heap
			if h.Len() > 1 {
				h.Delete(1)
			}
		}

		// Drain remaining
		for h.Len() > 0 {
			h.TakeMin()
		}
	}
}

func BenchmarkTopK(b *testing.B) {
	// Compare with `benchstat -col /kind`
	data := make([]int, 10000)
	for i := range data {
		data[i] = rand.Int()
	}

	const k = 5

	b.Run("kind=Ordered", func(b *testing.B) {
		for b.Loop() {
			h := newOrderedHeap[int]()
			// Insert first k elements
			h.Init(slices.Clone(data[:k]))

			// For remaining elements, replace min if we find a larger value
			for _, v := range data[k:] {
				if v > h.Min() {
					h.ChangeMin(v)
				}
			}
		}
	})
	b.Run("kind=int", func(b *testing.B) {
		for b.Loop() {
			h := newIntHeap()
			// Insert first k elements
			h.Init(slices.Clone(data[:k]))

			// For remaining elements, replace min if we find a larger value
			for _, v := range data[k:] {
				if v > h.Min() {
					h.ChangeMin(v)
				}
			}
		}
	})
	b.Run("kind=Grafana", func(b *testing.B) {
		for b.Loop() {
			// Clone data because grafanaHeapify treats its argument as the storage.
			h := slices.Clone(data[:k])
			grafanaHeapify(h)

			// For remaining elements, replace min if we find a larger value
			for _, v := range data[k:] {
				if v > grafanaMin(h) {
					grafanaChangeMin(h, v)
				}
			}
		}
	})
	b.Run("kind=Heap", func(b *testing.B) {
		for b.Loop() {
			h := New[int](cmp.Compare[int])
			// Insert first k elements
			h.Init(slices.Clone(data[:k]))

			// For remaining elements, replace min if we find a larger value
			for _, v := range data[k:] {
				if v > h.Min() {
					h.ChangeMin(v)
				}
			}
		}
	})
}
