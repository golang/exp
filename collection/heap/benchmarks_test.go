// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package heap

import (
	"cmp"
	"fmt"
	"iter"
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

// BenchmarkInsertAll measures [Heap.InsertAll] on heaps of various sizes (n),
// with sequences of various lengths (m), for plain and indexed heaps.
//
// The order of the inserted values relative to those already in the heap
// matters a great deal, so there are three workloads:
//   - random: the new values are drawn from the same distribution as the
//     values in the heap.
//   - smaller: every new value is smaller than every value in the heap,
//     and than the new values before it. Each one belongs at the root.
//   - larger: every new value is larger than every value in the heap.
//     Each one can stay where it is appended.
//
// The reported ns/op is the time for one call to InsertAll, and ns/elem is
// that time divided by m. Both exclude the time to restore the heap to
// size n between calls. A call has a fixed overhead for iterating over the
// sequence, so ns/elem is largest for the shortest sequences.
//
// Compare implementations with
//
//	benchstat -col /impl -row /kind,/order,/n,/m -ignore .name
func BenchmarkInsertAll(b *testing.B) {
	benchmarkInsertAll(b, "", (*Heap[int]).InsertAll, (*Heap[*intIndexed]).InsertAll)
}

// The heap sizes and sequence lengths used by BenchmarkInsertAll.
var (
	insertAllSizes  = []int{10, 100, 1000, 10_000, 100_000, 1_000_000}
	insertAllCounts = []int{1, 10, 100, 1000}
)

// benchmarkInsertAll runs the InsertAll benchmarks using the given
// implementations of InsertAll for plain and indexed heaps.
// If prefix is non-empty, it is prepended to each sub-benchmark name.
func benchmarkInsertAll(b *testing.B, prefix string, plain func(*Heap[int], iter.Seq[int]), indexed func(*Heap[*intIndexed], iter.Seq[*intIndexed])) {
	for _, order := range []string{"random", "smaller", "larger"} {
		for _, heapSize := range insertAllSizes {
			for _, nInsert := range insertAllCounts {
				name := fmt.Sprintf("order=%s/n=%d/m=%d", order, heapSize, nInsert)
				b.Run(prefix+"kind=plain/"+name, func(b *testing.B) {
					runInsertAllBenchmark(b, heapSize, nInsert, order,
						func() *Heap[int] { return New(cmp.Compare[int]) },
						func(_, v int) int { return v },
						plain)
				})
				b.Run(prefix+"kind=indexed/"+name, func(b *testing.B) {
					runInsertAllBenchmark(b, heapSize, nInsert, order,
						func() *Heap[*intIndexed] {
							return NewIndexed(func(a, b *intIndexed) int {
								return cmp.Compare(a.value, b.value)
							}, (*intIndexed).indexp)
						},
						func(e *intIndexed, v int) *intIndexed {
							if e == nil {
								e = &intIndexed{index: -1}
							}
							e.value = v
							return e
						},
						indexed)
				})
			}
		}
	}
}

// runInsertAllBenchmark measures the time for insertAll to add nInsert
// elements to a heap of heapSize elements.
//
// Each benchmark iteration times several calls to insertAll, then restores the
// heaps to their original size by deleting random elements. For the random
// workload that leaves the distribution of values in the heap unchanged.
//
// The deleted elements are reused for the next iteration, so that the
// benchmark does not allocate elements, and so cause garbage collections,
// while it runs.
//
// The function setValue returns an element with the given value. Its first
// argument is an element to reuse, or the zero value if there is none.
func runInsertAllBenchmark[T any](b *testing.B, heapSize, nInsert int, order string, newHeap func() *Heap[T], setValue func(T, int) T, insertAll func(*Heap[T], iter.Seq[T])) {
	// A single short call is too brief to time accurately, so each
	// iteration inserts at least minElems elements in total.
	//
	// It does so by making several consecutive calls on one heap, as long as
	// together they don't grow the heap by more than 1/16, so that every call
	// sees a heap of about heapSize elements. The 1/16 is an arbitrary limit.
	//
	// A small heap doesn't allow enough consecutive calls: 512 calls that
	// each insert one element into a heap of 10 would mostly be measuring
	// much larger heaps. So in that case the benchmark uses several heaps,
	// making the allowed number of calls on each.
	const minElems = 512
	callsPerHeap := max(1, min(minElems/nInsert, heapSize/(16*nInsert)))
	nHeaps := max(1, minElems/(callsPerHeap*nInsert))

	rng := rand.New(rand.NewPCG(uint64(heapSize), uint64(nInsert)))
	// next returns the value for the next new element.
	var next func() int
	switch order {
	case "random":
		// Each value is random, so a new element is equally likely
		// to belong anywhere among the elements already in the heap.
		next = rng.Int
	case "smaller":
		// Each value is smaller than all those before it, so a new element
		// is smaller than every element in the heap and belongs at the root.
		v := 0
		next = func() int { v--; return v }
	case "larger":
		// Each value is larger than all those before it, so a new element
		// is larger than every element in the heap and can stay at the end.
		v := 0
		next = func() int { v++; return v }
	default:
		b.Fatalf("unknown order %q", order)
	}

	// See the comment at the top of the function for why there may be
	// more than one heap.
	heaps := make([]*Heap[T], nHeaps)
	for i := range heaps {
		s := make([]T, heapSize)
		for j := range s {
			var zero T
			s[j] = setValue(zero, next())
		}
		heaps[i] = newHeap()
		heaps[i].Init(s)
	}
	// elems[i] holds the elements for the i'th call to insertAll in an
	// iteration, and seqs[i] is the sequence over them.
	elems := make([][]T, nHeaps*callsPerHeap)
	seqs := make([]iter.Seq[T], len(elems))
	for i := range elems {
		elems[i] = make([]T, nInsert)
		seqs[i] = slices.Values(elems[i])
	}

	var free []T // elements removed from the heaps
	var elapsed time.Duration
	for b.Loop() {
		// Undo the previous iteration's insertions: bring each heap back
		// to heapSize by deleting elements at random positions, saving
		// the deleted elements for reuse.
		// (On the first iteration there is nothing to delete.)
		for _, h := range heaps {
			for h.Len() > heapSize {
				i := rng.IntN(h.Len())
				free = append(free, h.values[i])
				h.Delete(i)
			}
		}
		// Give new values to the elements that this iteration will insert.
		for _, s := range elems {
			for i := range s {
				var e T
				if len(free) > 0 {
					e = free[len(free)-1]
					free = free[:len(free)-1]
				}
				s[i] = setValue(e, next())
			}
		}

		// Time only the calls to insertAll.
		//
		// This uses its own clock rather than stopping the benchmark timer
		// during the setup above, for two reasons. First, b.StopTimer and
		// b.StartTimer disturb the code they surround: in one measurement
		// they added about 3µs to each iteration, while many of the calls
		// timed here take around 100ns. Second, b.Loop runs until the
		// benchmark timer reaches the benchmark time, so if the timer
		// excluded the setup, which can take thousands of times longer than
		// the calls, the benchmark would run for hours.
		start := time.Now()
		i := 0
		for _, h := range heaps {
			for range callsPerHeap {
				insertAll(h, seqs[i])
				i++
			}
		}
		elapsed += time.Since(start)
	}
	// Report the time measured above in place of the benchmark timer's,
	// which includes the setup.
	nsPerCall := float64(elapsed.Nanoseconds()) / float64(b.N*len(seqs))
	b.ReportMetric(nsPerCall, "ns/op")
	b.ReportMetric(nsPerCall/float64(nInsert), "ns/elem")
}
