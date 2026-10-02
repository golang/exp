// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Sanity checks for spec.dfy: concrete examples showing that the predicates
// hold where they should and fail where they should. A specification that is
// accidentally unsatisfiable or accidentally trivial would make every later
// proof meaningless, so these guard against that.

include "spec.dfy"

module HeapSpecTest {
  import opened HeapSpec

  // IntCmp behaves like Go's cmp.Compare[int].
  function IntCmp(a: int, b: int): int {
    if a < b then -1 else if a > b then 1 else 0
  }

  // Mod10Cmp compares by last digit, so distinct values can compare equal:
  // a preorder that is not an order.
  function Mod10Cmp(a: int, b: int): int {
    IntCmp(a % 10, b % 10)
  }

  // AlwaysLess is not a valid comparison function.
  function AlwaysLess(a: int, b: int): int {
    -1
  }

  // Rock-paper-scissors on {0, 1, 2}: sign-antisymmetric but not transitive.
  function Cyclic(a: int, b: int): int {
    var x, y := a % 3, b % 3;
    if x == y then 0 else if (x + 1) % 3 == y then -1 else 1
  }

  lemma OrderingExamples()
    ensures TotalPreorder(IntCmp)
    ensures TotalPreorder(Mod10Cmp)
    ensures !TotalPreorder(AlwaysLess)
    ensures !TotalPreorder(Cyclic)
  {
    assert AlwaysLess(0, 1) < 0 && !(AlwaysLess(1, 0) > 0);
    assert Cyclic(0, 1) <= 0 && Cyclic(1, 2) <= 0 && !(Cyclic(0, 2) <= 0);
  }

  lemma ParentExamples()
    ensures Parent(1) == 0 && Parent(2) == 0
    ensures Parent(3) == 1 && Parent(4) == 1
    ensures Parent(5) == 2 && Parent(6) == 2
  {
  }

  lemma IsHeapExamples()
    ensures IsHeap<int>(IntCmp, [])
    ensures IsHeap(IntCmp, [7])
    ensures IsHeap(IntCmp, [1, 3, 2, 4, 3])
    ensures IsHeap(IntCmp, [1, 1, 1])
    ensures !IsHeap(IntCmp, [2, 1])
    ensures !IsHeap(IntCmp, [1, 3, 2, 2])
    // A sorted sequence is a heap, but a heap need not be sorted.
    ensures IsHeap(IntCmp, [1, 2, 3, 4])
    ensures IsHeap(IntCmp, [1, 3, 2])
  {
    var bad1 := [2, 1];
    assert Parent(1) == 0 && IntCmp(bad1[1], bad1[0]) < 0;
    var bad2 := [1, 3, 2, 2];
    assert Parent(3) == 1 && IntCmp(bad2[3], bad2[1]) < 0;
  }

  lemma HeapFromExamples()
    // Subtrees rooted at 1 and 2 are heaps, but the root is too big.
    ensures HeapFrom(IntCmp, [9, 1, 2, 3, 4, 5, 6], 1)
    ensures !HeapFrom(IntCmp, [9, 1, 2, 3, 4, 5, 6], 0)
    // The subtree rooted at 1 is not a heap.
    ensures !HeapFrom(IntCmp, [0, 5, 2, 3], 1)
    ensures HeapFrom(IntCmp, [0, 5, 2, 3], 2)
  {
    var a := [9, 1, 2, 3, 4, 5, 6];
    assert Parent(1) == 0 && IntCmp(a[1], a[0]) < 0;
    var b := [0, 5, 2, 3];
    assert Parent(3) == 1 && IntCmp(b[3], b[1]) < 0;
  }

  lemma ExceptUpExamples()
    // 0 was just appended to the heap [1, 3, 2].
    ensures HeapExceptUp(IntCmp, [1, 3, 2, 0], 3)
    ensures !IsHeap(IntCmp, [1, 3, 2, 0])
    // After one swap in up, the violation has moved to index 1.
    ensures HeapExceptUp(IntCmp, [1, 0, 2, 3], 1)
    // The violation is at 3, not at 1.
    ensures !HeapExceptUp(IntCmp, [1, 3, 2, 0], 1)
    // Index 1 is smaller than its parent, but its child (index 3) is smaller
    // than its grandparent, so moving index 1 up would not yield a heap.
    ensures !HeapExceptUp(IntCmp, [5, 3, 6, 4], 1)
  {
    var a := [1, 3, 2, 0];
    assert Parent(3) == 1 && IntCmp(a[3], a[1]) < 0;
    var b := [5, 3, 6, 4];
    assert Parent(3) == 1 && Parent(1) == 0 && IntCmp(b[3], b[0]) < 0;
  }

  lemma ExceptDownExamples()
    // The root was replaced by a large value.
    ensures HeapExceptDown(IntCmp, [9, 1, 2, 3, 4], 0)
    ensures !IsHeap(IntCmp, [9, 1, 2, 3, 4])
    // After one swap in down, the violation has moved to index 1.
    ensures HeapExceptDown(IntCmp, [1, 9, 2, 3, 4], 1)
    // The violation is at 0, not at 1.
    ensures !HeapExceptDown(IntCmp, [9, 1, 2, 3, 4], 1)
    // Index 1 is larger than its child, but that child is smaller than
    // index 1's parent, so moving index 1 down would not yield a heap.
    ensures !HeapExceptDown(IntCmp, [5, 8, 6, 4], 1)
    // The same sequence is fine if only subtrees rooted at >= 1 matter.
    ensures HeapFromExceptDown(IntCmp, [5, 8, 6, 4], 1, 1)
  {
    var a := [9, 1, 2, 3, 4];
    assert Parent(1) == 0 && IntCmp(a[1], a[0]) < 0;
    var b := [5, 8, 6, 4];
    assert Parent(3) == 1 && Parent(1) == 0 && IntCmp(b[3], b[0]) < 0;
  }

  lemma SwapExamples()
    ensures Swap([1, 2, 3], 0, 2) == [3, 2, 1]
    ensures Swap([1, 2, 3], 1, 1) == [1, 2, 3]
  {
  }

  // RootIsMin is usable with a preorder that is not an order.
  lemma RootIsMinExample()
    ensures Mod10Cmp(21, 13) <= 0
  {
    var s := [21, 13, 11, 34];
    assert IsHeap(Mod10Cmp, s);
    OrderingExamples();
    RootIsMin(Mod10Cmp, s, 1);
  }
}
