// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package hashed_test

import (
	"bytes"
	"hash/maphash"
	"testing"

	"golang.org/x/exp/collection/hashed"
	"golang.org/x/exp/collection/set"
)

// bytesHasher is a [maphash.Hasher] for []byte.
type bytesHasher struct{}

func (bytesHasher) Hash(h *maphash.Hash, b []byte) { h.Write(b) }
func (bytesHasher) Equal(x, y []byte) bool         { return bytes.Equal(x, y) }

func TestStringNonComparableKeys(t *testing.T) {
	m := hashed.NewMap[[]byte, int](bytesHasher{})
	m.Set([]byte("b"), 2)
	m.Set([]byte("a"), 1)
	if got, want := m.String(), "{[97]: 1, [98]: 2}"; got != want {
		t.Errorf("Map.String() = %s, want %s", got, want)
	}

	s := hashed.NewSet(bytesHasher{})
	s.Insert([]byte("b"))
	s.Insert([]byte("a"))
	if got, want := s.String(), "{[97], [98]}"; got != want {
		t.Errorf("Set.String() = %s, want %s", got, want)
	}
}

func TestStringInterfaceKeys(t *testing.T) {
	// For comparable values, a hashed.Set[any] should print like a
	// set.Set[any], which orders its elements as fmt orders map keys.
	elems := []any{nil, 3, "x", 1, true, 2.5, 2}
	s := hashed.NewSet(maphash.ComparableHasher[any]{})
	for _, e := range elems {
		s.Insert(e)
	}
	want := set.Of(elems...).String()
	for range 100 { // map iteration order is random
		if got := s.String(); got != want {
			t.Fatalf("String() = %s, want %s", got, want)
		}
	}
}
