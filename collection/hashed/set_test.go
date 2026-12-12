// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package hashed_test

import (
	"slices"
	"strings"
	"testing"

	"golang.org/x/exp/collection/hashed"
)

// The tests in this file use the caseInsensitive hasher,
// so that equivalent elements need not be identical strings.

func setOf(elems ...string) *hashed.Set[string] {
	s := hashed.NewSet(caseInsensitive{})
	for _, e := range elems {
		s.Insert(e)
	}
	return s
}

// elems returns the elements of s in sorted order.
func elems(s *hashed.Set[string]) []string {
	return slices.Sorted(s.All())
}

func TestSet(t *testing.T) {
	s := setOf()
	if n := s.Len(); n != 0 {
		t.Errorf("empty set: Len() = %d, want 0", n)
	}
	if s.Contains("a") {
		t.Error("empty set: Contains(a) = true, want false")
	}
	if s.Delete("a") {
		t.Error("empty set: Delete(a) = true, want false")
	}

	// Each step starts from the set left by the previous one.
	for _, test := range []struct {
		op   string // "insert" or "delete"
		elem string
		want bool     // the result of Insert or Delete
		set  []string // the elements afterwards, sorted
	}{
		// A new element is added.
		{"insert", "Hello", true, []string{"Hello"}},
		// An equivalent element does not grow the set,
		// but it replaces the stored element.
		{"insert", "HELLO", false, []string{"HELLO"}},
		// An unrelated element, which the deletes below must leave alone.
		{"insert", "world", true, []string{"HELLO", "world"}},
		// Delete removes the stored element equivalent to its argument.
		{"delete", "hello", true, []string{"world"}},
		{"delete", "hello", false, []string{"world"}},
		// A deleted element can be inserted again.
		{"insert", "hELLO", true, []string{"hELLO", "world"}},
	} {
		var got bool
		if test.op == "insert" {
			got = s.Insert(test.elem)
		} else {
			got = s.Delete(test.elem)
		}
		if got != test.want {
			t.Fatalf("%s(%q) = %t, want %t", test.op, test.elem, got, test.want)
		}
		if got := elems(s); !slices.Equal(got, test.set) {
			t.Fatalf("after %s(%q): elements %v, want %v", test.op, test.elem, got, test.set)
		}
		if got := s.Len(); got != len(test.set) {
			t.Fatalf("after %s(%q): Len() = %d, want %d", test.op, test.elem, got, len(test.set))
		}
		if got, want := s.Contains(test.elem), test.op == "insert"; got != want {
			t.Fatalf("after %s(%q): Contains(%q) = %t, want %t",
				test.op, test.elem, test.elem, got, want)
		}
	}

	s.Clear()
	if n := s.Len(); n != 0 {
		t.Errorf("after Clear: Len() = %d, want 0", n)
	}
	if s.Contains("hello") {
		t.Error("after Clear: Contains(hello) = true, want false")
	}
}

func TestSetDeleteFunc(t *testing.T) {
	if setOf().DeleteFunc(func(string) bool { return true }) {
		t.Error("DeleteFunc on an empty set = true, want false")
	}

	s := setOf("a", "B", "c", "D")
	isUpper := func(e string) bool { return strings.ToUpper(e) == e }
	if !s.DeleteFunc(isUpper) {
		t.Error("DeleteFunc(isUpper) = false, want true")
	}
	if got, want := elems(s), []string{"a", "c"}; !slices.Equal(got, want) {
		t.Errorf("after DeleteFunc(isUpper): %v, want %v", got, want)
	}
	if s.DeleteFunc(isUpper) {
		t.Error("second DeleteFunc(isUpper) = true, want false")
	}
}

func TestSetClone(t *testing.T) {
	s := setOf("a", "b")
	c := s.Clone()
	c.Insert("c")
	s.Delete("a")
	if got, want := elems(s), []string{"b"}; !slices.Equal(got, want) {
		t.Errorf("original = %v, want %v", got, want)
	}
	if got, want := elems(c), []string{"a", "b", "c"}; !slices.Equal(got, want) {
		t.Errorf("clone = %v, want %v", got, want)
	}
	if !c.Contains("C") {
		t.Error("clone.Contains(C) = false, want true")
	}
}

func TestSetString(t *testing.T) {
	for _, test := range []struct {
		s    *hashed.Set[string]
		want string
	}{
		{setOf(), "{}"},
		{setOf("b"), "{b}"},
		{setOf("b", "a"), "{a, b}"},
	} {
		if got := test.s.String(); got != test.want {
			t.Errorf("String() = %s, want %s", got, test.want)
		}
	}
}

// TestSetAlgebra checks the set operations against a reference implementation
// on every pair of sets drawn from six classes of equivalent strings.
func TestSetAlgebra(t *testing.T) {
	// The first spelling of each class is lower case.
	classes := [][]string{
		{"a", "A"}, {"b", "B"}, {"c", "C"}, {"d", "D"}, {"e", "E"},
		{"k", "\u212a"}, // U+212A KELVIN SIGN
	}
	nsets := 1 << len(classes) // number of subsets of classes

	// A reference set is a sorted slice of distinct lower-case strings,
	// one for each class of equivalent elements.
	type ref = []string

	// refOf returns the reference set for the elements of s.
	refOf := func(t *testing.T, s *hashed.Set[string]) ref {
		t.Helper()
		var r ref
		for e := range s.All() {
			r = append(r, strings.ToLower(e))
		}
		slices.Sort(r)
		if len(slices.Compact(slices.Clone(r))) != len(r) {
			t.Fatalf("set %v holds equivalent elements", s)
		}
		if len(r) != s.Len() {
			t.Fatalf("set %v: All yields %d elements, Len() = %d", s, len(r), s.Len())
		}
		return r
	}
	// subset returns the set of the classes in mask, and its reference.
	// Left operands spell each element with the first spelling of its class,
	// right operands with the second, so that an operation that compared
	// elements with == instead of the set's equivalence would fail.
	subset := func(mask int, left bool) (*hashed.Set[string], ref) {
		s := setOf()
		var r ref
		for i, class := range classes {
			if mask&(1<<i) != 0 {
				if left {
					s.Insert(class[0])
				} else {
					s.Insert(class[1])
				}
				r = append(r, class[0])
			}
		}
		return s, r
	}
	filter := func(r ref, keep func(string) bool) ref {
		var res ref
		for _, e := range r {
			if keep(e) {
				res = append(res, e)
			}
		}
		return res
	}
	// Reference set operations. Results are sorted, since inputs are.
	union := func(a, b ref) ref {
		res := slices.Concat(a, b)
		slices.Sort(res)
		return slices.Compact(res)
	}
	intersection := func(a, b ref) ref {
		return filter(a, func(e string) bool { return slices.Contains(b, e) })
	}
	difference := func(a, b ref) ref {
		return filter(a, func(e string) bool { return !slices.Contains(b, e) })
	}
	symmetricDifference := func(a, b ref) ref {
		return union(difference(a, b), difference(b, a))
	}

	checkEqual := func(t *testing.T, op string, a, b ref, got *hashed.Set[string], want ref) {
		t.Helper()
		if g := refOf(t, got); !slices.Equal(g, want) {
			t.Errorf("%v %s %v = %v, want %v", a, op, b, g, want)
		}
	}

	// Each operation comes in a functional form, which must not modify its
	// arguments, and a mutating form, which modifies its receiver.
	type op struct {
		name string
		ref  func(a, b ref) ref
		fn   func(a, b *hashed.Set[string]) *hashed.Set[string]
		with func(a, b *hashed.Set[string])
	}
	ops := []op{
		{"∪", union, (*hashed.Set[string]).Union, (*hashed.Set[string]).UnionWith},
		{"∩", intersection, (*hashed.Set[string]).Intersection, (*hashed.Set[string]).IntersectionWith},
		{"−", difference, (*hashed.Set[string]).Difference, (*hashed.Set[string]).DifferenceWith},
		{"△", symmetricDifference, (*hashed.Set[string]).SymmetricDifference, (*hashed.Set[string]).SymmetricDifferenceWith},
	}

	for _, op := range ops {
		t.Run(op.name, func(t *testing.T) {
			for x := range nsets {
				// Aliasing: both operands are the same set.
				c, cr := subset(x, true)
				checkEqual(t, op.name, cr, cr, op.fn(c, c), op.ref(cr, cr))
				op.with(c, c)
				checkEqual(t, op.name+"=", cr, cr, c, op.ref(cr, cr))

				for y := range nsets {
					a, ar := subset(x, true)
					b, br := subset(y, false)
					want := op.ref(ar, br)

					// Functional form: result is correct and arguments are unchanged.
					checkEqual(t, op.name, ar, br, op.fn(a, b), want)
					if g := refOf(t, a); !slices.Equal(g, ar) {
						t.Errorf("%v %s %v modified receiver to %v", ar, op.name, br, g)
					}
					if g := refOf(t, b); !slices.Equal(g, br) {
						t.Errorf("%v %s %v modified argument to %v", ar, op.name, br, g)
					}

					// Mutating form: receiver becomes the result, argument is unchanged.
					op.with(a, b)
					checkEqual(t, op.name+"=", ar, br, a, want)
					if g := refOf(t, b); !slices.Equal(g, br) {
						t.Errorf("%v %s= %v modified argument to %v", ar, op.name, br, g)
					}
				}
			}
		})
	}

	t.Run("Equal", func(t *testing.T) {
		for x := range nsets {
			a, ar := subset(x, true)
			if !a.Equal(a) {
				t.Errorf("%v.Equal(itself) = false", ar)
			}
			for y := range nsets {
				b, br := subset(y, false)
				if got, want := a.Equal(b), x == y; got != want {
					t.Errorf("%v.Equal(%v) = %t, want %t", ar, br, got, want)
				}
			}
		}
	})

	t.Run("Intersects", func(t *testing.T) {
		for x := range nsets {
			a, ar := subset(x, true)
			if got, want := a.Intersects(a), x != 0; got != want {
				t.Errorf("%v.Intersects(itself) = %t, want %t", ar, got, want)
			}
			for y := range nsets {
				b, br := subset(y, false)
				want := x&y != 0
				if got := a.Intersects(b); got != want {
					t.Errorf("%v.Intersects(%v) = %t, want %t", ar, br, got, want)
				}
				if got := b.Intersects(a); got != want {
					t.Errorf("%v.Intersects(%v) = %t, want %t", br, ar, got, want)
				}
			}
		}
	})
}

func TestNilSetPanics(t *testing.T) {
	panics := func(name string, f func()) {
		t.Helper()
		defer func() {
			t.Helper()
			if r := recover(); r == nil {
				t.Errorf("want panic for nil Set.%s", name)
			}
		}()
		f()
	}

	var s *hashed.Set[string]
	other := hashed.NewSet(caseInsensitive{})

	panics("Len", func() { s.Len() })
	panics("All", func() { s.All() })
	panics("Contains", func() { s.Contains("key") })
	panics("Insert", func() { s.Insert("key") })
	panics("Delete", func() { s.Delete("key") })
	panics("Clear", func() { s.Clear() })
	panics("String", func() { _ = s.String() })
	panics("Clone", func() { s.Clone() })
	panics("Union", func() { s.Union(other) })
	panics("UnionWith", func() { s.UnionWith(other) })
	panics("Intersection", func() { s.Intersection(other) })
	panics("IntersectionWith", func() { s.IntersectionWith(other) })
	panics("Difference", func() { s.Difference(other) })
	panics("DifferenceWith", func() { s.DifferenceWith(other) })
	panics("SymmetricDifference", func() { s.SymmetricDifference(other) })
	panics("SymmetricDifferenceWith", func() { s.SymmetricDifferenceWith(other) })
	panics("Intersects", func() { s.Intersects(other) })

	// Also test when 'other' is nil on an initialized set
	initialized := hashed.NewSet(caseInsensitive{})

	panics("Initialized.Union(nil)", func() { initialized.Union(s) })
	panics("Initialized.Intersection(nil)", func() { initialized.Intersection(s) })
	panics("Initialized.Difference(nil)", func() { initialized.Difference(s) })
	panics("Initialized.SymmetricDifference(nil)", func() { initialized.SymmetricDifference(s) })
}
