// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Specification vocabulary for the Dafny model of ../heap.go.
//
// A heap is modelled as a seq<T> (the Go field Heap.values) together with a
// comparison function cmp: (T, T) -> int (the Go field Heap.compare).
// Everything here is ghost: it is used only to state and prove properties.
//
// Assumptions:
//   - T is a (!new) type, that is, it contains no heap references. This lets
//     the ordering axioms quantify over all values of T.
//   - cmp is a pure, total function. Go comparison functions that panic,
//     have side effects, or are inconsistent are out of scope.
//   - Indices are unbounded integers.

module HeapSpec {

  // ---------------------------------------------------------------------
  // Ordering

  // TotalPreorder states the requirements on a comparison function, which
  // "should behave like cmp.Compare" according to the documentation of New:
  //   - the signs of cmp(a, b) and cmp(b, a) are opposite, and
  //   - "less than or equal" is transitive.
  // Reflexivity (cmp(a, a) == 0) follows from the first clause, and totality
  // from the fact that cmp always returns a value. Distinct values may
  // compare equal, so this is a preorder and not an order.
  ghost predicate TotalPreorder<T(!new)>(cmp: (T, T) -> int) {
    && (forall a: T, b: T :: cmp(a, b) < 0 <==> cmp(b, a) > 0)
    && (forall a: T, b: T, c: T :: cmp(a, b) <= 0 && cmp(b, c) <= 0 ==> cmp(a, c) <= 0)
  }

  lemma CmpReflexive<T(!new)>(cmp: (T, T) -> int, a: T)
    requires TotalPreorder(cmp)
    ensures cmp(a, a) == 0
  {
  }

  // CmpFlip relates the two ways of writing "a is at most b". The Go code
  // tests "compare(child, parent) >= 0"; proofs usually want
  // "cmp(parent, child) <= 0".
  lemma CmpFlip<T(!new)>(cmp: (T, T) -> int, a: T, b: T)
    requires TotalPreorder(cmp)
    ensures cmp(a, b) >= 0 <==> cmp(b, a) <= 0
  {
  }

  lemma CmpTransitive<T(!new)>(cmp: (T, T) -> int, a: T, b: T, c: T)
    requires TotalPreorder(cmp)
    requires cmp(a, b) <= 0 && cmp(b, c) <= 0
    ensures cmp(a, c) <= 0
  {
  }

  // ---------------------------------------------------------------------
  // Tree shape

  // Parent is the index of the parent of the node at index i, for i > 0.
  // It is the Go expression (i - 1) / 2. (Dafny and Go division agree on
  // non-negative operands.)
  function Parent(i: int): int {
    (i - 1) / 2
  }

  // The children of i are at 2*i+1 and 2*i+2, as in the Go function down.
  lemma ParentOfChildren(i: int)
    ensures Parent(2 * i + 1) == i
    ensures Parent(2 * i + 2) == i
  {
  }

  lemma ChildrenOfParent(j: int)
    ensures j == 2 * Parent(j) + 1 || j == 2 * Parent(j) + 2
  {
  }

  // ---------------------------------------------------------------------
  // Heap predicates

  // HeapFrom holds if every node whose parent is at index lo or greater is
  // no smaller than its parent. Informally: every subtree rooted at an index
  // >= lo is a heap. It is the loop invariant of heapify.
  ghost predicate HeapFrom<T>(cmp: (T, T) -> int, s: seq<T>, lo: int) {
    forall j :: 0 < j < |s| && Parent(j) >= lo ==> cmp(s[j], s[Parent(j)]) >= 0
  }

  // IsHeap is the heap property: every node other than the root is no
  // smaller than its parent.
  ghost predicate IsHeap<T>(cmp: (T, T) -> int, s: seq<T>) {
    HeapFrom(cmp, s, 0)
  }

  // HeapExceptUp holds if s would be a heap but for the node at index i,
  // which may be smaller than its parent. It is the precondition of up(i).
  //
  // The second clause says that i's children are no smaller than i's
  // parent, so that swapping i with its parent cannot introduce a violation
  // below.
  ghost predicate HeapExceptUp<T>(cmp: (T, T) -> int, s: seq<T>, i: int) {
    && (forall j :: 0 < j < |s| && j != i ==> cmp(s[j], s[Parent(j)]) >= 0)
    && (0 < i < |s| ==>
          forall j :: 0 < j < |s| && Parent(j) == i ==> cmp(s[j], s[Parent(i)]) >= 0)
  }

  // HeapFromExceptDown holds if HeapFrom(cmp, s, lo) would hold but for the
  // node at index i, which may be larger than its children. It is the
  // precondition of down(i).
  //
  // The second clause says that i's children are no smaller than i's
  // parent (when that parent is in the part of the tree being considered),
  // so that swapping i with a child cannot introduce a violation above.
  ghost predicate HeapFromExceptDown<T>(cmp: (T, T) -> int, s: seq<T>, lo: int, i: int) {
    && (forall j :: 0 < j < |s| && Parent(j) >= lo && Parent(j) != i ==>
          cmp(s[j], s[Parent(j)]) >= 0)
    && (0 < i < |s| && Parent(i) >= lo ==>
          forall j :: 0 < j < |s| && Parent(j) == i ==> cmp(s[j], s[Parent(i)]) >= 0)
  }

  // HeapExceptDown is HeapFromExceptDown for the whole tree.
  ghost predicate HeapExceptDown<T>(cmp: (T, T) -> int, s: seq<T>, i: int) {
    HeapFromExceptDown(cmp, s, 0, i)
  }

  // ---------------------------------------------------------------------
  // Consequences of the heap property

  // RootIsMin: the root of a heap is no larger than any element.
  // This is what makes Min and TakeMin correct.
  lemma RootIsMin<T(!new)>(cmp: (T, T) -> int, s: seq<T>, k: int)
    requires TotalPreorder(cmp)
    requires IsHeap(cmp, s)
    requires 0 <= k < |s|
    ensures cmp(s[0], s[k]) <= 0
    decreases k
  {
    if k == 0 {
      CmpReflexive(cmp, s[0]);
    } else {
      var p := Parent(k);
      RootIsMin(cmp, s, p);
      assert cmp(s[k], s[p]) >= 0;
      CmpFlip(cmp, s[k], s[p]);
      CmpTransitive(cmp, s[0], s[p], s[k]);
    }
  }

  lemma RootIsMinAll<T(!new)>(cmp: (T, T) -> int, s: seq<T>)
    requires TotalPreorder(cmp)
    requires IsHeap(cmp, s)
    ensures forall k :: 0 <= k < |s| ==> cmp(s[0], s[k]) <= 0
  {
    forall k | 0 <= k < |s|
      ensures cmp(s[0], s[k]) <= 0
    {
      RootIsMin(cmp, s, k);
    }
  }

  // ---------------------------------------------------------------------
  // Relating the predicates

  // A heap with one possible violation that turns out not to be violated
  // is a heap.

  lemma ExceptUpAtRoot<T>(cmp: (T, T) -> int, s: seq<T>)
    requires HeapExceptUp(cmp, s, 0)
    ensures IsHeap(cmp, s)
  {
  }

  lemma ExceptUpOrdered<T>(cmp: (T, T) -> int, s: seq<T>, i: int)
    requires HeapExceptUp(cmp, s, i)
    requires 0 < i < |s| ==> cmp(s[i], s[Parent(i)]) >= 0
    ensures IsHeap(cmp, s)
  {
  }

  lemma ExceptDownAtLeaf<T>(cmp: (T, T) -> int, s: seq<T>, lo: int, i: int)
    requires HeapFromExceptDown(cmp, s, lo, i)
    requires 2 * i + 1 >= |s|
    ensures HeapFrom(cmp, s, lo)
  {
  }

  lemma ExceptDownOrdered<T>(cmp: (T, T) -> int, s: seq<T>, lo: int, i: int)
    requires HeapFromExceptDown(cmp, s, lo, i)
    requires forall j :: 0 < j < |s| && Parent(j) == i ==> cmp(s[j], s[i]) >= 0
    ensures HeapFrom(cmp, s, lo)
  {
  }

  // A heap is a heap with one possible violation, anywhere.

  lemma HeapIsExceptUp<T(!new)>(cmp: (T, T) -> int, s: seq<T>, i: int)
    requires TotalPreorder(cmp)
    requires IsHeap(cmp, s)
    ensures HeapExceptUp(cmp, s, i)
  {
    if 0 < i < |s| {
      forall j | 0 < j < |s| && Parent(j) == i
        ensures cmp(s[j], s[Parent(i)]) >= 0
      {
        GrandparentOrdered(cmp, s, j);
      }
    }
  }

  lemma HeapIsExceptDown<T(!new)>(cmp: (T, T) -> int, s: seq<T>, i: int)
    requires TotalPreorder(cmp)
    requires IsHeap(cmp, s)
    ensures HeapExceptDown(cmp, s, i)
  {
    if 0 < i < |s| {
      forall j | 0 < j < |s| && Parent(j) == i
        ensures cmp(s[j], s[Parent(i)]) >= 0
      {
        GrandparentOrdered(cmp, s, j);
      }
    }
  }

  // In a heap, a node is no smaller than its grandparent.
  lemma GrandparentOrdered<T(!new)>(cmp: (T, T) -> int, s: seq<T>, j: int)
    requires TotalPreorder(cmp)
    requires IsHeap(cmp, s)
    requires 0 < j < |s| && 0 < Parent(j)
    ensures cmp(s[j], s[Parent(Parent(j))]) >= 0
  {
    var p := Parent(j);
    var g := Parent(p);
    assert cmp(s[j], s[p]) >= 0;
    assert cmp(s[p], s[g]) >= 0;
    CmpFlip(cmp, s[j], s[p]);
    CmpFlip(cmp, s[p], s[g]);
    CmpTransitive(cmp, s[g], s[p], s[j]);
    CmpFlip(cmp, s[j], s[g]);
  }

  // Appending to a heap leaves a possible violation only at the new last
  // element. This establishes the precondition of up in Insert.
  lemma AppendIsExceptUp<T>(cmp: (T, T) -> int, s: seq<T>, v: T)
    requires IsHeap(cmp, s)
    ensures HeapExceptUp(cmp, s + [v], |s|)
  {
    var t := s + [v];
    forall j | 0 < j < |t| && j != |s|
      ensures cmp(t[j], t[Parent(j)]) >= 0
    {
      assert t[j] == s[j] && t[Parent(j)] == s[Parent(j)];
    }
  }

  // Facts used by heapify, which calls down(i) for i from |s|/2 - 1 to 0.

  // Initially, no node has a parent at index |s|/2 or beyond.
  lemma HeapFromLeaves<T>(cmp: (T, T) -> int, s: seq<T>)
    ensures HeapFrom(cmp, s, |s| / 2)
  {
  }

  // Extending the invariant downward by one index leaves a possible
  // violation only at that index.
  lemma HeapFromStep<T>(cmp: (T, T) -> int, s: seq<T>, lo: int)
    requires HeapFrom(cmp, s, lo + 1)
    ensures HeapFromExceptDown(cmp, s, lo, lo)
  {
  }

  // ---------------------------------------------------------------------
  // Contents

  // Swap is the Go statement  s[i], s[j] = s[j], s[i].
  function Swap<T>(s: seq<T>, i: int, j: int): seq<T>
    requires 0 <= i < |s| && 0 <= j < |s|
  {
    s[i := s[j]][j := s[i]]
  }

  // Swapping two elements does not change the contents of the heap.
  lemma SwapPreservesMultiset<T>(s: seq<T>, i: int, j: int)
    requires 0 <= i < |s| && 0 <= j < |s|
    ensures multiset(Swap(s, i, j)) == multiset(s)
  {
  }
}
