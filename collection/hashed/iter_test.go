// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package hashed_test

import (
	"hash/maphash"
	"slices"
	"testing"

	"golang.org/x/exp/collection/hashed"
)

func TestIterationNonDeterminism(t *testing.T) {
	m := hashed.NewMap[int, int](maphash.ComparableHasher[int]{})
	const n = 100
	for i := range n {
		m.Set(i, i)
	}

	first := slices.Collect(m.Keys())
	if len(first) != n {
		t.Fatalf("collected %d items, want %d", len(first), n)
	}

	// Repeatedly collect sequences until we find one that differs
	// from the first. With Go's map randomization, this should
	// happen almost immediately for a map of size 100.
	const maxAttempts = 10
	for i := range maxAttempts {
		second := slices.Collect(m.Keys())
		if len(first) != len(second) {
			t.Fatalf("attempt %d: lengths differ: %d != %d", i, len(first), len(second))
		}
		if !slices.Equal(first, second) {
			return // Found a different sequence, success.
		}
	}

	t.Errorf("iteration order was deterministic over %d iterations of %d elements", maxAttempts, n)
}

func TestIterationMutation(t *testing.T) {
	m := hashed.NewMap[int, int](maphash.ComparableHasher[int]{})
	const n = 100
	for i := range n {
		m.Set(i, i*10)
	}

	// Ensure that mutation during iteration doesn't crash and
	// generally follows the promised semantics.
	count := 0
	for k := range m.Keys() {
		if k == 50 {
			// Add 1000 new items to trigger potential reallocations.
			for j := range 1000 {
				m.Set(n+j, j)
			}
			// Delete some existing items.
			for j := 0; j < n; j += 2 {
				m.Delete(j)
			}
		}
		count++
	}
	// The exact count depends on the iteration order, but it
	// should be at least some reasonable number.
	if count < n/2 {
		t.Errorf("iteration ended early: count=%d", count)
	}
}

// mod16Hasher hashes an int by its value mod 16,
// so keys that differ by a multiple of 16 share a bucket.
type mod16Hasher struct{}

func (mod16Hasher) Hash(h *maphash.Hash, k int) { h.WriteByte(byte(k % 16)) }
func (mod16Hasher) Equal(x, y int) bool         { return x == y }

// TestIterationRefill checks that no entry is yielded twice when the
// loop body empties the map and then refills the iterator's bucket.
func TestIterationRefill(t *testing.T) {
	// Failure depends on the random iteration order, so try many times.
	for range 1000 {
		m := hashed.NewMap[int, int](mod16Hasher{})
		for k := range 16 {
			m.Set(k, 0)
		}
		var keys []int
		for k := range m.Keys() {
			keys = append(keys, k)
			if len(keys) > 1 {
				continue
			}
			for k := range 16 {
				m.Delete(k)
			}
			m.Set(k+16, 0)
			m.Set(k+32, 0)
		}
		seen := make(map[int]bool)
		for _, k := range keys {
			if seen[k] {
				t.Fatalf("Keys yielded %v: key %d twice", keys, k)
			}
			seen[k] = true
		}
	}
}
