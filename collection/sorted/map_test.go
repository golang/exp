// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package sorted

import (
	"bytes"
	"cmp"
	"fmt"
	"iter"
	"maps"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

func TestLookup(t *testing.T) {
	for N := range 11 {
		m := NewMap[int, int](cmp.Compare)
		_, slice := permute(m, N)
		checkTreap(t, m)
		for k, want := range slice {
			v, ok := m.Lookup(k)
			if v != want || ok != (want > 0) {
				t.Fatalf("Lookup(%d) = %d, %v, want %d, %v\nM: %v", k, v, ok, want, want > 0, dump(m))
			}
		}
	}
}

// panics reports whether calling f causes a panic.
func panics(f func()) (panicked bool) {
	defer func() {
		panicked = recover() != nil
	}()
	f()
	return false
}

func TestSpanNthOutOfRange(t *testing.T) {
	tests := []struct {
		name string
		keys []int
		span func(*Map[int, int]) MapSpan[int, int]
		i    int
	}{
		{
			name: "Above(0)",
			keys: []int{0, 1},
			span: func(m *Map[int, int]) MapSpan[int, int] {
				return m.Above(0)
			},
			i: -1,
		},
		{
			name: "To(1)",
			keys: []int{1, 2, 3},
			span: func(m *Map[int, int]) MapSpan[int, int] {
				return m.To(1)
			},
			i: 1,
		},
		{
			name: "From(2)",
			keys: []int{1, 2, 3},
			span: func(m *Map[int, int]) MapSpan[int, int] {
				return m.From(2)
			},
			i: -1,
		},
		{
			name: "From(4)",
			keys: []int{1, 2, 3},
			span: func(m *Map[int, int]) MapSpan[int, int] {
				return m.From(4)
			},
			i: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewMap[int, int](cmp.Compare)
			for _, k := range tt.keys {
				m.Set(k, k)
			}

			s := tt.span(m)
			if !panics(func() {
				s.Nth(tt.i)
			}) {
				t.Errorf("Map%v.%s.Nth(%d) did not panic", tt.keys, tt.name, tt.i)
			}
		})
	}
}

func TestSetSpanNthOutOfRange(t *testing.T) {
	set := NewSet(cmp.Compare[int])
	for _, e := range []int{10, 20, 30} {
		set.Insert(e)
	}

	s := set.Below(20)
	if !panics(func() {
		s.Nth(1)
	}) {
		t.Errorf("Set[10 20 30].Below(20).Nth(1) did not panic")
	}
}

// permute populates a Map[int, int] with a permutation of
// the integers [0, n-1], as an input to tests.
//
// The actual keys and values are functions of the permutation values, not
// the values themselves.
// In the second return value, slice[k] == a non-zero v iff the map has the
// entry k:v.
func permute(m *Map[int, int], n int) (perm, slice []int) {
	perm = rand.Perm(n)
	slice = make([]int, 2*n+1)
	for i, x := range perm {
		m.Set(2*x+1, i+1)
		slice[2*x+1] = i + 1
	}
	// Overwrite-Set half the entries.
	for i, x := range perm[:len(perm)/2] {
		m.Set(2*x+1, i+100)
		slice[2*x+1] = i + 100
	}
	return perm, slice
}

// dump writes the map to a readable string.
func dump(m *Map[int, int]) string {
	var buf bytes.Buffer
	var walk func(*node[int, int])
	walk = func(x *node[int, int]) {
		if x == nil {
			fmt.Fprintf(&buf, "nil")
			return
		}
		fmt.Fprintf(&buf, "(%d[%d]=%d ", x.key, x.sz, x.val)
		walk(x.left)
		fmt.Fprintf(&buf, " ")
		walk(x.right)
		fmt.Fprintf(&buf, ")")
	}
	walk(m.root)
	return buf.String()
}

func TestGet(t *testing.T) {
	m := NewMap[int, int](cmp.Compare)
	// Missing key returns zero
	if got := m.Get(1); got != 0 {
		t.Errorf("Get(1) on empty map: got %d, want 0", got)
	}
	m.Set(1, 10)
	m.Set(2, 20)
	// Existing key returns value
	if got := m.Get(1); got != 10 {
		t.Errorf("Get(1): got %d, want 10", got)
	}
	if got := m.Get(2); got != 20 {
		t.Errorf("Get(2): got %d, want 20", got)
	}
	// Missing key returns zero
	if got := m.Get(3); got != 0 {
		t.Errorf("Get(3): got %d, want 0", got)
	}
}

func TestSet(t *testing.T) {
	m := NewMap[int, int](cmp.Compare)

	check := func(gotOld int, wasPresent bool) func(int, bool) {
		return func(wantOld int, wantPresent bool) {
			t.Helper()
			checkTreap(t, m)
			if gotOld != wantOld || wasPresent != wantPresent {
				t.Errorf("got %d, %t, want %d, %t", gotOld, wasPresent, wantOld, wantPresent)
			}
		}
	}

	check(m.Set(1, 10))(0, false)
	check(m.Set(2, 20))(0, false)
	check(m.Set(1, 5))(10, true)
	check(m.Set(1, 8))(5, true)
}

// TestSetReplacesEquivalentKey checks that Set replaces the stored key,
// not just the value, when the given key is equivalent to one already
// present. This follows the built-in map and matches hashed.Map.
func TestSetReplacesEquivalentKey(t *testing.T) {
	ci := func(x, y string) int { return cmp.Compare(strings.ToLower(x), strings.ToLower(y)) }
	m := NewMap[string, int](ci)

	if old, present := m.Set("Hello", 1); old != 0 || present {
		t.Errorf(`Set("Hello", 1) = (%d, %t), want (0, false)`, old, present)
	}
	// Updating via an equivalent key replaces both the value and the key.
	if old, present := m.Set("HELLO", 2); old != 1 || !present {
		t.Errorf(`Set("HELLO", 2) = (%d, %t), want (1, true)`, old, present)
	}
	if got, want := m.String(), "{HELLO: 2}"; got != want {
		t.Errorf("String() = %s, want %s", got, want)
	}
}

// checkTreap checks m's key order, subtree sizes, parent pointers and heap order.
func checkTreap(t *testing.T, m *Map[int, int]) {
	t.Helper()
	if m.root != nil && m.root.parent != nil {
		t.Fatalf("root %d has a parent", m.root.key)
	}
	var prev *node[int, int] // previous node in key order
	var check func(n *node[int, int])
	check = func(n *node[int, int]) {
		t.Helper()
		if n == nil {
			return
		}
		check(n.left)
		if prev != nil && prev.key >= n.key {
			t.Fatalf("key %d follows key %d", n.key, prev.key)
		}
		prev = n
		check(n.right)
		if g, w := n.size(), 1+n.left.size()+n.right.size(); g != w {
			t.Fatalf("bad size: got %d, want %d", g, w)
		}
		if n.pri == 0 {
			t.Fatalf("node %d in tree is marked deleted", n.key)
		}
		for _, c := range []*node[int, int]{n.left, n.right} {
			if c == nil {
				continue
			}
			if c.parent != n {
				t.Fatalf("node %d: child %d has wrong parent", n.key, c.key)
			}
			if c.pri < n.pri {
				t.Fatalf("node %d: child %d violates heap order", n.key, c.key)
			}
		}
	}
	check(m.root)
}

func TestMinMax(t *testing.T) {
	for N := range 11 {
		m := NewMap[int, int](cmp.Compare)
		_, slice := permute(m, N)
		haveMinKey, haveMinVal, haveMinOK := m.Min()
		haveMaxKey, haveMaxVal, haveMaxOK := m.Max()
		var (
			wantMinKey, wantMinVal int
			wantMaxKey, wantMaxVal int
			wok                    bool
		)
		if N != 0 {
			wantMinKey = 1
			wantMinVal = slice[wantMinKey]
			wantMaxKey = 2*N - 1
			wantMaxVal = slice[wantMaxKey]
			wok = true
		}
		if haveMinKey != wantMinKey || haveMinVal != wantMinVal || haveMinOK != wok {
			t.Errorf("N=%d Min() returned %d, %d, %t want %d, %d, %t", N, haveMinKey, haveMinVal, haveMinOK, wantMinKey, wantMinVal, wok)
		}
		if haveMaxKey != wantMaxKey || haveMaxVal != wantMaxVal || haveMaxOK != wok {
			t.Errorf("N=%d Max() returned %d, %d, %t want %d, %d, %t", N, haveMaxKey, haveMaxVal, haveMaxOK, wantMaxKey, wantMaxVal, wok)
		}
	}
}

func TestMinMaxRange(t *testing.T) {
	for N := range 11 {
		for blo, bhi := range bounds(N) {
			m := NewMap[int, int](cmp.Compare)
			_, slice := permute(m, N)
			r := newMapSpan(m, blo, bhi)
			haveMinKey, haveMinVal, haveMinOK := r.Min()
			haveMaxKey, haveMaxVal, haveMaxOK := r.Max()
			var (
				wantMinKey, wantMinVal int
				wantMaxKey, wantMaxVal int
				wok                    bool
			)
			for k, v := range slice {
				if v != 0 && in(k, blo, bhi) {
					if !wok {
						wantMinKey = k
						wantMinVal = v
						wok = true
					}
					wantMaxKey = k
					wantMaxVal = v
				}
			}
			if haveMinKey != wantMinKey || haveMinVal != wantMinVal || haveMinOK != wok {
				t.Errorf("N=%d, r=%s: Min() returned %d, %d, %t want %d, %d, %t",
					N, rdump(r), haveMinKey, haveMinVal, haveMinOK, wantMinKey, wantMinVal, wok)
			}
			if haveMaxKey != wantMaxKey || haveMaxVal != wantMaxVal || haveMaxOK != wok {
				t.Errorf("N=%d, r=%s: Max() returned %d, %d, %t want %d, %d, %t",
					N, rdump(r), haveMaxKey, haveMaxVal, haveMaxOK, wantMaxKey, wantMaxVal, wok)
			}
		}
	}
}

func TestDeleteFunc(t *testing.T) {
	m := NewMap[int, int](cmp.Compare)
	// keys 0..4, values 1..5
	for k, v := range []int{1, 2, 3, 4, 5} {
		m.Set(k, v)
	}

	// Delete even values
	gotb := m.DeleteFunc(func(k, v int) bool {
		return v%2 == 0
	})
	if !gotb {
		t.Fatal("got false, want true")
	}

	got := maps.Collect(m.All())
	want := map[int]int{0: 1, 2: 3, 4: 5}
	if !maps.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	// Delete remaining where key > 2
	gotb = m.DeleteFunc(func(k, v int) bool {
		return k > 2
	})
	if !gotb {
		t.Fatal("got false, want true")
	}

	got = maps.Collect(m.All())
	want = map[int]int{0: 1, 2: 3}
	if !maps.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	// Delete none
	gotb = m.DeleteFunc(func(k, v int) bool {
		return false
	})
	if gotb {
		t.Fatal("got true, want false")
	}
}

// TestDeleteFuncModify checks that DeleteFunc handles modifications
// made by del during iteration.
func TestDeleteFuncModify(t *testing.T) {
	t.Run("ClearAndSet", func(t *testing.T) {
		// Clearing the map and inserting a new key while returning true
		// must not delete the detached node and clobber the new root.
		m := NewMap[int, int](cmp.Compare)
		m.Set(1, 1)
		m.DeleteFunc(func(k, v int) bool {
			if k == 1 {
				m.Clear()
				m.Set(2, 2)
				return true
			}
			return false
		})
		got := maps.Collect(m.All())
		want := map[int]int{2: 2}
		if !maps.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
		checkTreap(t, m)
	})

	t.Run("ClearResurrect", func(t *testing.T) {
		// Clearing a multi-element map while returning true must leave it
		// empty, even when the visited node was the root (rotating it down
		// would otherwise install its former child back as m.root).
		for range 20 {
			m := NewMap[int, int](cmp.Compare)
			m.Set(1, 1)
			m.Set(2, 2)
			m.DeleteFunc(func(k, v int) bool {
				if k == 1 {
					m.Clear()
					return true
				}
				return false
			})
			if got := maps.Collect(m.All()); len(got) != 0 {
				t.Fatalf("got %v, want empty map", got)
			}
			checkTreap(t, m)
		}
	})

	t.Run("ToClear", func(t *testing.T) {
		// Clearing a prefix containing the current key while returning true
		// must not delete the detached node and wipe out remaining entries.
		m := NewMap[int, int](cmp.Compare)
		m.Set(1, 1)
		m.Set(3, 3)
		m.DeleteFunc(func(k, v int) bool {
			if k == 1 {
				m.To(2).Clear()
				return true
			}
			return false
		})
		got := maps.Collect(m.All())
		want := map[int]int{3: 3}
		if !maps.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
		checkTreap(t, m)
	})

	t.Run("AboveClear", func(t *testing.T) {
		// Clearing keys strictly above the current key replaces the current
		// node internally; returning true must still delete the current key.
		m := NewMap[int, int](cmp.Compare)
		m.Set(1, 1)
		m.Set(2, 2)
		m.Set(3, 3)
		changed := m.DeleteFunc(func(k, v int) bool {
			if k == 1 {
				m.Above(1).Clear()
				return true
			}
			return false
		})
		if !changed {
			t.Errorf("DeleteFunc returned false, want true")
		}
		if got := maps.Collect(m.All()); len(got) != 0 {
			t.Errorf("got %v, want empty map", got)
		}
		checkTreap(t, m)
	})

	t.Run("InsertBefore", func(t *testing.T) {
		// Inserting a key immediately before the deleted key must not
		// revisit the inserted key or disrupt continuing to the successor.
		for range 20 {
			m := NewMap[int, int](cmp.Compare)
			m.Set(10, 10)
			m.Set(20, 20)
			m.Set(30, 30)
			var visited []int
			changed := m.DeleteFunc(func(k, v int) bool {
				visited = append(visited, k)
				if k == 20 {
					m.Set(15, 15)
					return true
				}
				return false
			})
			if !changed {
				t.Fatalf("DeleteFunc returned false, want true")
			}
			if wantVisited := []int{10, 20, 30}; !slices.Equal(visited, wantVisited) {
				t.Fatalf("visited %v, want %v", visited, wantVisited)
			}
			got := maps.Collect(m.All())
			want := map[int]int{10: 10, 15: 15, 30: 30}
			if !maps.Equal(got, want) {
				t.Fatalf("got %v, want %v", got, want)
			}
			checkTreap(t, m)
		}
	})

	t.Run("InsertAfter", func(t *testing.T) {
		// Inserting a key immediately after the deleted key must visit the
		// newly inserted successor next and keep it intact after deleting the
		// current node.
		for range 20 {
			m := NewMap[int, int](cmp.Compare)
			m.Set(10, 10)
			m.Set(20, 20)
			m.Set(30, 30)
			var visited []int
			changed := m.DeleteFunc(func(k, v int) bool {
				visited = append(visited, k)
				if k == 20 {
					m.Set(25, 25)
					return true
				}
				return false
			})
			if !changed {
				t.Fatalf("DeleteFunc returned false, want true")
			}
			if wantVisited := []int{10, 20, 25, 30}; !slices.Equal(visited, wantVisited) {
				t.Fatalf("visited %v, want %v", visited, wantVisited)
			}
			got := maps.Collect(m.All())
			want := map[int]int{10: 10, 25: 25, 30: 30}
			if !maps.Equal(got, want) {
				t.Fatalf("got %v, want %v", got, want)
			}
			checkTreap(t, m)
		}
	})
}

func TestAll(t *testing.T) {
	for N := range 11 {
		m := NewMap[int, int](cmp.Compare)
		_, slice := permute(m, N)
		var have []int
		for k, v := range m.All() {
			if v != slice[k] {
				t.Errorf("All() returned %d, %d want %d, %d", k, v, k, slice[k])
			}
			have = append(have, k)
			if len(have) > N+5 { // too many; looping?
				break
			}
		}
		want := nonzeroIndexes(slice)
		if !slices.Equal(have, want) {
			t.Errorf("All() = %v, want %v", have, want)
		}
	}
}

func TestBackward(t *testing.T) {
	for N := range 11 {
		m := NewMap[int, int](cmp.Compare)
		_, slice := permute(m, N)
		var have []int
		for k, v := range m.Backward() {
			if v != slice[k] {
				t.Errorf("All() returned %d, %d want %d, %d", k, v, k, slice[k])
			}
			have = append(have, k)
			if len(have) > N+5 { // too many; looping?
				break
			}
		}
		want := nonzeroIndexes(slice)
		slices.Reverse(want)
		if !slices.Equal(have, want) {
			t.Errorf("All() = %v, want %v", have, want)
		}
	}
}

func TestKeys(t *testing.T) {
	t.Run("Map", func(t *testing.T) {
		for N := range 11 {
			m := NewMap[int, int](cmp.Compare)
			_, slice := permute(m, N)
			var have []int
			for k := range m.Keys() {
				have = append(have, k)
				if len(have) > N+5 {
					break
				}
			}
			want := nonzeroIndexes(slice)
			if !slices.Equal(have, want) {
				t.Errorf("N=%d: Keys() = %v, want %v", N, have, want)
			}
		}
	})
}

func TestValues(t *testing.T) {
	t.Run("Map", func(t *testing.T) {
		for N := range 11 {
			m := NewMap[int, int](cmp.Compare)
			_, slice := permute(m, N)
			var have []int
			for v := range m.Values() {
				have = append(have, v)
				if len(have) > N+5 {
					break
				}
			}
			var want []int
			for _, k := range nonzeroIndexes(slice) {
				want = append(want, slice[k])
			}
			if !slices.Equal(have, want) {
				t.Errorf("N=%d: Values() = %v, want %v", N, have, want)
			}
		}
	})
}

func TestAllRange(t *testing.T) {
	check := func(m *Map[int, int], slice []int, blo, bhi bound[int]) {
		var have []int
		r := newMapSpan(m, blo, bhi)
		for k, v := range r.All() {
			if v != slice[k] {
				t.Errorf("All() returned %d, %d want %d, %d", k, v, k, slice[k])
			}
			have = append(have, k)
			if len(have) > len(slice)+5 { // too many; looping?
				break
			}
		}
		var want []int
		for k, v := range slice {
			if v != 0 && in(k, blo, bhi) {
				want = append(want, k)
			}
		}
		if !slices.Equal(have, want) {
			t.Errorf("All() = %v, want %v", have, want)
		}
	}

	for N := range 11 {
		m := NewMap[int, int](cmp.Compare)
		_, slice := permute(m, N)
		for blo, bhi := range bounds(len(slice)) {
			check(m, slice, blo, bhi)
		}
	}
}

func TestBackwardRange(t *testing.T) {
	check := func(m *Map[int, int], slice []int, blo, bhi bound[int]) {
		var have []int
		r := newMapSpan(m, blo, bhi)
		for k, v := range r.Backward() {
			if v != slice[k] {
				t.Errorf("Backward(%s) returned %d, %d want %d, %d", r, k, v, k, slice[k])
			}
			have = append(have, k)
			if len(have) > len(slice)+5 { // too many; looping?
				break
			}
		}
		var want []int
		for k, v := range slice {
			if v != 0 && in(k, blo, bhi) {
				want = append(want, k)
			}
		}
		slices.Reverse(want)
		if !slices.Equal(have, want) {
			t.Errorf("Backward(%s) = %v, want %v", rdump(r), have, want)
		}
	}

	for N := range 11 {
		m := NewMap[int, int](cmp.Compare)
		_, slice := permute(m, N)
		for blo, bhi := range bounds(len(slice)) {
			check(m, slice, blo, bhi)
		}
	}
}

func TestKeysRange(t *testing.T) {
	t.Run("Range", func(t *testing.T) {
		for N := range 11 {
			m := NewMap[int, int](cmp.Compare)
			_, slice := permute(m, N)
			for blo, bhi := range bounds(len(slice)) {
				r := MapSpan[int, int]{m: m, lo: blo, hi: bhi}
				var have []int
				for k := range r.Keys() {
					have = append(have, k)
					if len(have) > len(slice)+5 {
						break
					}
				}
				var want []int
				for k, v := range slice {
					if v != 0 && in(k, blo, bhi) {
						want = append(want, k)
					}
				}
				if !slices.Equal(have, want) {
					t.Errorf("N=%d, r=%s: Keys() = %v, want %v", N, rdump(r), have, want)
				}
			}
		}
	})
}

func TestValuesRange(t *testing.T) {
	t.Run("Range", func(t *testing.T) {
		for N := range 11 {
			m := NewMap[int, int](cmp.Compare)
			_, slice := permute(m, N)
			for blo, bhi := range bounds(len(slice)) {
				r := MapSpan[int, int]{m: m, lo: blo, hi: bhi}
				var have []int
				for v := range r.Values() {
					have = append(have, v)
					if len(have) > len(slice)+5 {
						break
					}
				}
				var want []int
				for k, v := range slice {
					if v != 0 && in(k, blo, bhi) {
						want = append(want, v)
					}
				}
				if !slices.Equal(have, want) {
					t.Errorf("N=%d, r=%s: Values() = %v, want %v", N, rdump(r), have, want)
				}
			}
		}
	})
}

func TestDeleteRange(t *testing.T) {
	check := func(N int, blo, bhi bound[int]) {
		t.Helper()
		m := NewMap[int, int](cmp.Compare)
		r := newMapSpan(m, blo, bhi)
		_, slice := permute(m, N)
		r.Clear()
		var have []int
		for k := range m.All() {
			have = append(have, k)
		}
		want := keep(slice, func(k int) bool { return !in(k, blo, bhi) })
		if !slices.Equal(have, want) {
			t.Errorf("N=%d, after Clear(%s), All() = %v, want %v",
				N, rdump(r), have, want)
		}
		if g, w := m.Len(), len(have); g != w {
			t.Errorf("m.Len() = %d, want %d", g, w)
		}
		checkTreap(t, m)

		// Check that the map is still usable: fill it, then clear the range again.
		for k := range 2*N + 1 {
			m.Set(k, k)
			checkTreap(t, m)
		}
		for k := range 2*N + 1 {
			if g := m.Index(k); g != k {
				t.Errorf("N=%d, after Clear(%s) and refill, Index(%d) = %d", N, rdump(r), k, g)
			}
		}
		r.Clear()
		checkTreap(t, m)
		have = slices.Collect(m.Keys())
		want = nil
		for k := range 2*N + 1 {
			if !in(k, blo, bhi) {
				want = append(want, k)
			}
		}
		if !slices.Equal(have, want) {
			t.Errorf("N=%d, after second Clear(%s), Keys() = %v, want %v",
				N, rdump(r), have, want)
		}
	}

	for N := range 11 {
		for blo, bhi := range bounds(2*N + 1) {
			check(N, blo, bhi)
			if blo.present && bhi.present && blo.key < bhi.key {
				check(N, bhi, blo)
			}
		}
	}
}

// TestDeleteRangeKeepsKeys checks that clearing the span above or below
// a key does not remove that key, even when the map holds it in a form
// that is only equivalent, and that the stored form is kept.
func TestDeleteRangeKeepsKeys(t *testing.T) {
	fold := func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) }
	for _, stored := range []string{"hello", "Hello", "HELLO"} {
		for _, span := range []func(*Map[string, int]) MapSpan[string, int]{
			func(m *Map[string, int]) MapSpan[string, int] { return m.Above("hello") },
			func(m *Map[string, int]) MapSpan[string, int] { return m.Below("hello") },
		} {
			m := NewMap[string, int](fold)
			for _, k := range []string{"Apple", stored, "Zed"} {
				m.Set(k, 0)
			}
			s := span(m)
			s.Clear()
			if !m.Contains("hello") {
				t.Errorf("map holding %q: after Clear(%s), Contains(%q) = false", stored, rdump(s), "hello")
				continue
			}
			if m.Len() != 2 {
				t.Errorf("map holding %q: after Clear(%s), Len() = %d, want 2", stored, rdump(s), m.Len())
			} else if k, _ := m.Nth(m.Index("hello")); k != stored {
				t.Errorf("map holding %q: after Clear(%s), stored key = %q, want %q", stored, rdump(s), k, stored)
			}
		}
	}
}

// TestRandomOps applies long random sequences of Set, Delete and span
// Clear operations to a Map, checking it against a Go map after each step.
func TestRandomOps(t *testing.T) {
	const (
		maxKey = 64 // keys are in [0, maxKey)
		steps  = 2000
		seeds  = 10
	)
	for seed := range uint64(seeds) {
		r := rand.New(rand.NewPCG(seed, 0))
		// randBound returns a random bound, which may lie outside the keys.
		randBound := func() bound[int] {
			k := r.IntN(maxKey+4) - 2
			switch r.IntN(3) {
			case 0:
				return including(k)
			case 1:
				return excluding(k)
			default:
				return inf()
			}
		}
		m := NewMap[int, int](cmp.Compare)
		want := make(map[int]int)
		for step := range steps {
			var op string
			switch r.IntN(4) {
			case 0, 1:
				k, v := r.IntN(maxKey), r.IntN(1000)
				op = fmt.Sprintf("Set(%d)", k)
				m.Set(k, v)
				want[k] = v
			case 2:
				k := r.IntN(maxKey)
				op = fmt.Sprintf("Delete(%d)", k)
				m.Delete(k)
				delete(want, k)
			case 3:
				s := newMapSpan(m, randBound(), randBound())
				op = rdump(s) + ".Clear()"
				s.Clear()
				maps.DeleteFunc(want, func(k, _ int) bool { return in(k, s.lo, s.hi) })
			}
			checkTreap(t, m)
			if got := maps.Collect(m.All()); !maps.Equal(got, want) || m.Len() != len(want) {
				t.Fatalf("seed %d, step %d: after %s: Len() = %d, map = %v, want %v",
					seed, step, op, m.Len(), got, want)
			}
		}
	}
}

func TestAllDeleteRange(t *testing.T) {
	var deleteLo, deleteHi int
	for _, mode := range []string{"prev", "current", "next", "clear"} {
		for N := range 8 {
			for target := 1; target <= 2*N-1; target += 2 {
				m := NewMap[int, int](cmp.Compare)
				_, slice := permute(m, N)
				var have []int
				for k := range m.All() {
					deleteLo, deleteHi = clearRange(m, true, k, target, mode, slice)
					have = append(have, k)
				}
				want := nonzeroIndexes(slice)
				if !slices.Equal(have, want) {
					t.Errorf("All() deleting range [%d, %d] at %d = %v, want %v", deleteLo, deleteHi, target, have, want)
				}
				checkTreap(t, m)
			}
		}
	}
}

func TestBackwardDeleteRange(t *testing.T) {
	for _, mode := range []string{"prev", "current", "next", "clear"} {
		for N := range 8 {
			for target := 1; target <= 2*N-1; target += 2 {
				m := NewMap[int, int](cmp.Compare)
				_, slice := permute(m, N)
				var have []int
				var deleteLo, deleteHi int
				for k := range m.Backward() {
					deleteLo, deleteHi = clearRange(m, false, k, target, mode, slice)
					have = append(have, k)
				}
				want := nonzeroIndexes(slice)
				slices.Reverse(want)
				if !slices.Equal(have, want) {
					t.Errorf("Backward() deleting range [%d, %d] at %d = %v, want %v", deleteLo, deleteHi, target, have, want)
				}
				checkTreap(t, m)
			}
		}
	}
}

func clearRange(m *Map[int, int], forwards bool, k, target int, mode string, slice []int) (int, int) {
	var deleteLo, deleteHi int
	if k == target {
		switch mode {
		case "prev":
			deleteLo, deleteHi = k-5, k-1
		case "current":
			deleteLo, deleteHi = k-2, k+2
		case "next":
			deleteLo, deleteHi = k+1, k+5
		case "clear":
			deleteLo = math.MinInt
			deleteHi = math.MaxInt - 1
		}
		newMapSpan(m, including(deleteLo), including(deleteHi)).Clear()
		var lo, hi int
		if forwards {
			lo = max(deleteLo, k+1)
			hi = min(len(slice), deleteHi+1)
		} else {
			lo = max(deleteLo, 0)
			hi = min(k, deleteHi+1)
		}
		for i := lo; i < hi; i++ {
			slice[i] = 0
		}
	}
	return deleteLo, deleteHi
}

func TestNth(t *testing.T) {
	for N := range 11 {
		m := NewMap[int, int](cmp.Compare)
		_, slice := permute(m, N)
		var haveKeys, haveVals []int
		for i := range N {
			k, v := m.Nth(i)
			haveKeys = append(haveKeys, k)
			haveVals = append(haveVals, v)
		}
		var wantKeys, wantVals []int
		for k, v := range slice {
			if v != 0 {
				wantKeys = append(wantKeys, k)
				wantVals = append(wantVals, v)
			}
		}
		if !slices.Equal(haveKeys, wantKeys) {
			t.Errorf("keys: have %v, want %v", haveKeys, wantKeys)
		}
		if !slices.Equal(haveVals, wantVals) {
			t.Errorf("values: have %v, want %v", haveVals, wantVals)
		}
	}
}

func TestIndex(t *testing.T) {
	t.Run("Map", func(t *testing.T) {
		m := NewMap[int, int](cmp.Compare)
		// Empty map
		if got := m.Index(1); got != -1 {
			t.Errorf("empty map: got %d, want -1", got)
		}

		// Insert keys 2, 4, 6, 8, 10
		for i := 1; i <= 5; i++ {
			m.Set(2*i, i)
		}

		// Test existing keys
		for i := range 5 {
			key := 2 * (i + 1)
			if got := m.Index(key); got != i {
				t.Errorf("Index(%d): got %d, want %d", key, got, i)
			}
		}

		// Test non-existing keys
		for _, key := range []int{1, 3, 5, 100} {
			if got := m.Index(key); got != -1 {
				t.Errorf("Index(%d): got %d, want -1", key, got)
			}
		}
	})

	t.Run("Range", func(t *testing.T) {
		m := NewMap[int, int](cmp.Compare)
		// Insert keys 2, 4, 6, 8, 10
		for i := 1; i <= 5; i++ {
			m.Set(2*i, i)
		}

		// Range [4, 8] contains 4, 6, 8 at indices 0, 1, 2
		r := m.From(4).To(8)
		for i, key := range []int{4, 6, 8} {
			if got := r.Index(key); got != i {
				t.Errorf("Range.Index(%d): got %d, want %d", key, got, i)
			}
		}

		// Keys in map but outside range
		for _, key := range []int{2, 10} {
			if got := r.Index(key); got != -1 {
				t.Errorf("Range.Index(%d): got %d, want -1", key, got)
			}
		}

		// Keys not in map
		for _, key := range []int{1, 5, 100} {
			if got := r.Index(key); got != -1 {
				t.Errorf("Range.Index(%d): got %d, want -1", key, got)
			}
		}
	})
}

func TestRangeLen(t *testing.T) {
	t.Run("Range", func(t *testing.T) {
		m := NewMap[int, int](cmp.Compare)
		// Empty range on empty map
		if got := m.From(1).To(10).Len(); got != 0 {
			t.Errorf("empty map: got %d, want 0", got)
		}

		// Insert keys 2, 4, 6, 8, 10
		for i := 1; i <= 5; i++ {
			m.Set(2*i, i)
		}

		// Full map
		if got := m.From(0).To(100).Len(); got != 5 {
			t.Errorf("full range: got %d, want 5", got)
		}

		// Range [4, 8] contains 4, 6, 8
		if got := m.From(4).To(8).Len(); got != 3 {
			t.Errorf("From(4).To(8): got %d, want 3", got)
		}

		// Range (4, 8) contains only 6
		if got := m.Above(4).Below(8).Len(); got != 1 {
			t.Errorf("Above(4).Below(8): got %d, want 1", got)
		}

		// Empty range
		if got := m.From(100).To(200).Len(); got != 0 {
			t.Errorf("empty range: got %d, want 0", got)
		}
	})
}

func TestRangeNth(t *testing.T) {
	t.Run("Range", func(t *testing.T) {
		m := NewMap[int, int](cmp.Compare)
		// Insert keys 2, 4, 6, 8, 10 with values 1, 2, 3, 4, 5
		for i := 1; i <= 5; i++ {
			m.Set(2*i, i)
		}

		// Range [4, 8] contains 4, 6, 8
		r := m.From(4).To(8)
		for i, wantKey := range []int{4, 6, 8} {
			k, v := r.Nth(i)
			if k != wantKey {
				t.Errorf("Nth(%d) key: got %d, want %d", i, k, wantKey)
			}
			if v != wantKey/2 {
				t.Errorf("Nth(%d) value: got %d, want %d", i, v, wantKey/2)
			}
		}
	})
}

func TestDelete(t *testing.T) {
	checkLen := func(m *Map[int, int], n int) {
		t.Helper()
		if m.Len() != n {
			t.Errorf("m.Len() = %d, want %d", m.Len(), n)
		}
	}

	for N := range 11 {
		m := NewMap[int, int](cmp.Compare)
		checkLen(m, 0)
		_, slice := permute(m, N)
		checkLen(m, N)
		wantLen := N
		for _, x := range rand.Perm(len(slice)) {
			prev, ok := m.Delete(x)
			if prev != slice[x] || ok != (slice[x] > 0) {
				t.Errorf("Delete(%v) = %d, %t, want %d, %t", x, prev, ok, slice[x], slice[x] > 0)
			}
			if ok {
				wantLen--
			}
			checkLen(m, wantLen)
			slice[x] = 0
			var have []int
			for k := range m.All() {
				have = append(have, k)
			}
			want := nonzeroIndexes(slice)
			if !slices.Equal(have, want) {
				t.Errorf("after Delete(%v), All() = %v, want %v", x, have, want)
			}
		}
	}
}

func TestClone(t *testing.T) {
	equal := func(i1, i2 *Map[int, int]) bool {
		if i1.Len() != i2.Len() {
			return false
		}
		next, stop := iter.Pull2(i2.All())
		defer stop()
		for k1, v1 := range i1.All() {
			k2, v2, ok := next()
			if !ok || k1 != k2 || v1 != v2 {
				return false
			}
		}
		return true
	}

	t.Run("MapFunc", func(t *testing.T) {
		for N := range 11 {
			m := NewMap[int, int](func(i1, i2 int) int { return cmp.Compare(i1, i2) })
			permute(m, N)
			if !equal(m, m.Clone()) {
				t.Errorf("N=%d: not equal", N)
			}
		}
	})
}

func TestRangeClone(t *testing.T) {
	t.Run("Range", func(t *testing.T) {
		m := NewMap[int, int](cmp.Compare)
		// Insert keys 2, 4, 6, 8, 10 with values 1, 2, 3, 4, 5
		for i := 1; i <= 5; i++ {
			m.Set(2*i, i)
		}

		// Clone range [4, 8]
		clone := m.From(4).To(8).Clone()
		if clone.Len() != 3 {
			t.Errorf("Len: got %d, want 3", clone.Len())
		}
		for i, key := range []int{4, 6, 8} {
			k, v := clone.Nth(i)
			if k != key || v != key/2 {
				t.Errorf("Nth(%d): got (%d, %d), want (%d, %d)", i, k, v, key, key/2)
			}
		}

		// Verify clone is independent
		clone.Set(5, 99)
		if m.Len() != 5 {
			t.Errorf("original modified: Len = %d, want 5", m.Len())
		}
	})
}

func TestRangeCreation(t *testing.T) {
	m := NewMap[int, int](nil)
	for _, tc := range []struct {
		r    MapSpan[int, int]
		want string
	}{
		{m.From(2), "[2, ∞)"},
		{m.Above(2), "(2, ∞)"},
		{m.To(2), "(-∞, 2]"},
		{m.Below(2), "(-∞, 2)"},
		{m.From(2).To(5), "[2, 5]"},
		{m.From(2).Below(5), "[2, 5)"},
		{m.Above(2).To(5), "(2, 5]"},
		{m.Above(2).Below(5), "(2, 5)"},
	} {
		got := rdump(tc.r)
		if got != tc.want {
			t.Errorf("got %s, want %s", got, tc.want)
		}
	}
}

func rdump[K, V any](r MapSpan[K, V]) string {
	var b strings.Builder
	if !r.lo.present {
		b.WriteString("(-∞")
	} else {
		if r.lo.inclusive {
			b.WriteByte('[')
		} else {
			b.WriteByte('(')
		}
		fmt.Fprintf(&b, "%v", r.lo.key)
	}
	b.WriteString(", ")
	if !r.hi.present {
		b.WriteString("∞)")
	} else {
		fmt.Fprintf(&b, "%v", r.hi.key)
		if r.hi.inclusive {
			b.WriteByte(']')
		} else {
			b.WriteByte(')')
		}
	}
	return b.String()
}

func newMapSpan[K cmp.Ordered, V any](m *Map[K, V], lo, hi bound[K]) MapSpan[K, V] {
	return MapSpan[K, V]{m: m, lo: lo, hi: hi}
}

func inf() bound[int] { return bound[int]{} }

// bounds returns a sequence of all pairs of bound[int] for numbers in [0, n).
func bounds(n int) iter.Seq2[bound[int], bound[int]] {
	return func(yield func(_, _ bound[int]) bool) {
		for hi := range n {
			for _, bhi := range []bound[int]{including(hi), excluding(hi), inf()} {
				for lo := range hi + 1 {
					for _, blo := range []bound[int]{including(lo), excluding(lo), inf()} {
						if blo == inf() && bhi == inf() {
							continue
						}
						if !yield(blo, bhi) {
							return
						}
					}
				}
			}
		}
		// Produce an interval past the end. We already generate one before
		// the beginning, (-∞, 0).
		if !yield(excluding(n), inf()) {
			return
		}
		// Yield the infinite interval even if n == 0.
		yield(inf(), inf())
	}
}

func TestBounds(t *testing.T) {
	got := map[string]bool{}
	for blo, bhi := range bounds(2) {
		got[rdump(newMapSpan(NewMap[int, int](cmp.Compare), blo, bhi))] = true
	}
	wants := []string{
		"(0, 0)",
		"(0, 1)",
		"(0, ∞)",
		"[0, 0)",
		"[0, 1)",
		"[0, ∞)",
		"(0, 0]",
		"(0, 1]",
		"[0, 0]",
		"[0, 1]",

		"(1, 1)",
		"(1, ∞)",
		"[1, 1)",
		"[1, ∞)",
		"(1, 1]",
		"[1, 1]",

		"(-∞, 0)",
		"(-∞, 0]",
		"(-∞, 1)",
		"(-∞, 1]",

		"(2, ∞)",
		"(-∞, ∞)",
	}

	want := map[string]bool{}
	for _, w := range wants {
		want[w] = true
	}
	if !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func keep(s []int, f func(int) bool) []int {
	var r []int
	for k, v := range s {
		if v != 0 && f(k) {
			r = append(r, k)
		}
	}
	return r
}

// nonzeroIndexes returns the indexes i such that s[i] != 0.
func nonzeroIndexes(s []int) []int {
	var r []int
	for k, v := range s {
		if v != 0 {
			r = append(r, k)
		}
	}
	return r
}

// in reports whether n is within the interval specified by lo and hi.
func in(n int, lo, hi bound[int]) bool {
	if lo.present && ((lo.inclusive && n < lo.key) || (!lo.inclusive && n <= lo.key)) {
		return false
	}
	if hi.present && ((hi.inclusive && n > hi.key) || (!hi.inclusive && n >= hi.key)) {
		return false
	}
	return true
}

func TestRdump(t *testing.T) {
	m := NewMap[int, int](nil)
	for _, test := range []struct {
		r    MapSpan[int, int]
		want string
	}{
		{newMapSpan(m, inf(), inf()), "(-∞, ∞)"},
		{newMapSpan(m, including(1), inf()), "[1, ∞)"},
		{newMapSpan(m, inf(), excluding(3)), "(-∞, 3)"},
		{newMapSpan(m, including(1), including(3)), "[1, 3]"},
		{newMapSpan(m, including(1), excluding(3)), "[1, 3)"},
		{newMapSpan(m, excluding(1), including(3)), "(1, 3]"},
		{newMapSpan(m, excluding(1), excluding(3)), "(1, 3)"},
	} {
		got := rdump(test.r)
		if got != test.want {
			t.Errorf("%v: got %q, want %q", test.r, got, test.want)
		}
	}
}

func TestRangeBounds(t *testing.T) {
	m := NewMap[int, int](cmp.Compare[int])
	for _, test := range []struct {
		name string
		got  MapSpan[int, int]
		want string
	}{
		{
			"To1",
			m.Span().To(10),
			"(-∞, 10]",
		},
		{
			"To2",
			m.Span().To(10).To(10),
			"(-∞, 10]",
		},
		{
			"To3",
			m.Span().Below(10).To(10),
			"(-∞, 10)",
		},
		{
			"To4",
			m.Span().To(9).To(10),
			"(-∞, 9]",
		},
		{
			"Below1",
			m.Span().Below(10),
			"(-∞, 10)",
		},
		{
			"Below2",
			m.Span().To(10).Below(10),
			"(-∞, 10)",
		},
		{
			"Below3",
			m.Span().Below(10).Below(10),
			"(-∞, 10)",
		},
		{
			"Below4",
			m.Span().To(9).Below(10),
			"(-∞, 9]",
		},
		{
			"From1",
			m.Span().From(10),
			"[10, ∞)",
		},
		{
			"From2",
			m.Span().From(10).From(10),
			"[10, ∞)",
		},
		{
			"From3",
			m.Span().Above(10).From(10),
			"(10, ∞)",
		},
		{
			"From4",
			m.Span().From(11).From(10),
			"[11, ∞)",
		},
		{
			"Above1",
			m.Span().Above(10),
			"(10, ∞)",
		},
		{
			"Above2",
			m.Span().From(10).Above(10),
			"(10, ∞)",
		},
		{
			"Above3",
			m.Span().Above(10).Above(10),
			"(10, ∞)",
		},
		{
			"Above4",
			m.Span().From(11).Above(10),
			"[11, ∞)",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := rdump(test.got)
			if got != test.want {
				t.Errorf("got %s, want %s", got, test.want)
			}
		})
	}
}

func TestString(t *testing.T) {
	// Map
	for _, m := range []*Map[int, string]{
		NewMap[int, string](cmp.Compare),
	} {
		if got, want := m.String(), "{}"; got != want {
			t.Errorf("%T.String() = %q, want %q", m, got, want)
		}
		m.Set(1, "one")
		m.Set(2, "two")
		if got, want := m.String(), "{1: one, 2: two}"; got != want {
			t.Errorf("%T.String() = %q, want %q", m, got, want)
		}
	}

	// MapSpan
	mm := NewMap[int, string](cmp.Compare)
	mm.Set(1, "one")
	mm.Set(2, "two")
	mm.Set(3, "three")

	for _, test := range []struct {
		name string
		got  string
		want string
	}{
		{"MapSpanEmpty", mm.Above(3).String(), "{}"},
		{"MapSpanOne", mm.From(2).To(2).String(), "{2: two}"},
		{"MapSpanFull", mm.From(-1).To(10).String(), "{1: one, 2: two, 3: three}"},
	} {
		if test.got != test.want {
			t.Errorf("%s = %q, want %q", test.name, test.got, test.want)
		}
	}
}

// TestDeleteReinsert checks that iterators behave correctly when the
// current key is deleted and then re-inserted during iteration.
func TestDeleteReinsert(t *testing.T) {
	const N = 10
	t.Run("All", func(t *testing.T) {
		for target := range N {
			m := NewMap[int, int](cmp.Compare[int])
			for i := range N {
				m.Set(i, i)
			}
			var have []int
			for k := range m.All() {
				have = append(have, k)
				// bound iterations to avoid infinite loop
				if len(have) > 2*N {
					break
				}
				if k == target {
					m.Delete(k)
					m.Set(k, -k)
				}
			}
			var want []int
			for i := range N {
				want = append(want, i)
			}
			if !slices.Equal(have, want) {
				t.Fatalf("target %d: All() = %v, want %v", target, have, want)
			}
		}
	})
	t.Run("Backward", func(t *testing.T) {
		for target := range N {
			m := NewMap[int, int](cmp.Compare[int])
			for i := range N {
				m.Set(i, i)
			}
			var have []int
			for k := range m.Backward() {
				have = append(have, k)
				// bound iterations to avoid infinite loop
				if len(have) > 2*N {
					break
				}
				if k == target {
					m.Delete(k)
					m.Set(k, -k)
				}
			}
			var want []int
			for i := N - 1; i >= 0; i-- {
				want = append(want, i)
			}
			if !slices.Equal(have, want) {
				t.Fatalf("target %d: Backward() = %v, want %v", target, have, want)
			}
		}
	})
}

func BenchmarkMapSpanClear(b *testing.B) {
	const n = 10000
	const k, last = n, 2 * (n - 1)
	// Each span holds the single key k or last.
	for _, bc := range []struct {
		name   string
		lo, hi bound[int]
		k      int
	}{
		{"FromTo", including(k), including(k), k},
		{"AboveBelow", excluding(k - 2), excluding(k + 2), k},
		{"AboveBelowAbsent", excluding(k - 1), excluding(k + 1), k},
		{"From", including(last), inf(), last},
		{"Above", excluding(last - 2), inf(), last},
	} {
		b.Run(bc.name, func(b *testing.B) {
			// Use a new map for each case, holding the even keys in [0, 2n).
			m := NewMap[int, int](cmp.Compare)
			for i := range n {
				m.Set(2*i, 2*i)
			}
			s := newMapSpan(m, bc.lo, bc.hi)
			for b.Loop() {
				s.Clear()
				m.Set(bc.k, bc.k)
			}
		})
	}
}
