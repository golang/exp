/-
Copyright 2026 The Go Authors. All rights reserved.
Use of this source code is governed by a BSD-style
license that can be found in the LICENSE file.
-/

/-!
# Specification vocabulary for the Lean model of `../heap.go`

A heap is modelled as an `Array T` (the Go field `Heap.values`) together with
a comparison function `cmp : T → T → Int` (the Go field `Heap.compare`).
Everything here is a definition or theorem used to state and prove
properties; nothing is executable heap code.

This file is the Lean counterpart of `../dafny/spec.dfy`, and uses the same
names where Lean conventions allow.

Assumptions:
- `cmp` is a pure, total function. Go comparison functions that panic,
  have side effects, or are inconsistent are out of scope.
- Indices are unbounded natural numbers.

This file depends only on the Lean core library.
-/

namespace HeapSpec

variable {T : Type} {cmp : T → T → Int} {s : Array T}

/-! ## Ordering -/

/-- `TotalPreorder cmp` states the requirements on a comparison function,
which "should behave like `cmp.Compare`" according to the documentation of
`New`:
- the signs of `cmp a b` and `cmp b a` are opposite, and
- "less than or equal" is transitive.

Reflexivity (`cmp a a = 0`) follows from the first clause, and totality from
the fact that `cmp` always returns a value. Distinct values may compare
equal, so this is a preorder and not an order. -/
structure TotalPreorder (cmp : T → T → Int) : Prop where
  flip : ∀ a b, cmp a b < 0 ↔ cmp b a > 0
  trans : ∀ a b c, cmp a b ≤ 0 → cmp b c ≤ 0 → cmp a c ≤ 0

theorem cmp_refl (h : TotalPreorder cmp) (a : T) : cmp a a = 0 := by
  have := h.flip a a
  omega

/-- Relates the two ways of writing "`a` is at most `b`". The Go code tests
`compare(child, parent) >= 0`; proofs usually want `cmp parent child ≤ 0`. -/
theorem cmp_flip (h : TotalPreorder cmp) (a b : T) : cmp a b ≥ 0 ↔ cmp b a ≤ 0 := by
  have h1 := h.flip a b
  have h2 := h.flip b a
  omega

/-! ## Tree shape -/

/-- The index of the parent of the node at index `i`, for `i > 0`.
It is the Go expression `(i - 1) / 2`. (Subtraction on `Nat` truncates, so
`parent 0 = 0`; every use below is guarded by `0 < i`.) -/
def parent (i : Nat) : Nat := (i - 1) / 2

theorem parent_le (j : Nat) : parent j ≤ j := by
  unfold parent; omega

theorem parent_lt {j : Nat} (h : 0 < j) : parent j < j := by
  unfold parent; omega

/-- The parent of a valid index is a valid index. Used to justify the array
accesses in the definitions below. -/
theorem parent_lt_size {j : Nat} (hj : j < s.size) : parent j < s.size :=
  Nat.lt_of_le_of_lt (parent_le j) hj

/-- The children of `i` are at `2*i+1` and `2*i+2`, as in the Go function
`down`. -/
theorem parent_left (i : Nat) : parent (2 * i + 1) = i := by
  unfold parent; omega

theorem parent_right (i : Nat) : parent (2 * i + 2) = i := by
  unfold parent; omega

theorem children_of_parent {j : Nat} (h : 0 < j) :
    j = 2 * parent j + 1 ∨ j = 2 * parent j + 2 := by
  unfold parent; omega

/-! ## Heap predicates -/

/-- `HeapFrom cmp s lo` holds if every node whose parent is at index `lo` or
greater is no smaller than its parent. Informally: every subtree rooted at an
index `≥ lo` is a heap. It is the loop invariant of `heapify`. -/
def HeapFrom (cmp : T → T → Int) (s : Array T) (lo : Nat) : Prop :=
  ∀ (j : Nat) (hj : j < s.size), 0 < j → lo ≤ parent j →
    cmp s[j] (s[parent j]'(parent_lt_size hj)) ≥ 0

/-- The heap property: every node other than the root is no smaller than its
parent. -/
def IsHeap (cmp : T → T → Int) (s : Array T) : Prop :=
  HeapFrom cmp s 0

/-- `HeapExceptUp cmp s i` holds if `s` would be a heap but for the node at
index `i`, which may be smaller than its parent. It is the precondition of
`up(i)`.

The second clause says that `i`'s children are no smaller than `i`'s parent,
so that swapping `i` with its parent cannot introduce a violation below. -/
def HeapExceptUp (cmp : T → T → Int) (s : Array T) (i : Nat) : Prop :=
  (∀ (j : Nat) (hj : j < s.size), 0 < j → j ≠ i →
      cmp s[j] (s[parent j]'(parent_lt_size hj)) ≥ 0) ∧
  (∀ (hi : i < s.size), 0 < i →
    ∀ (j : Nat) (hj : j < s.size), 0 < j → parent j = i →
      cmp s[j] (s[parent i]'(parent_lt_size hi)) ≥ 0)

/-- `HeapFromExceptDown cmp s lo i` holds if `HeapFrom cmp s lo` would hold
but for the node at index `i`, which may be larger than its children. It is
the precondition of `down(i)`.

The second clause says that `i`'s children are no smaller than `i`'s parent
(when that parent is in the part of the tree being considered), so that
swapping `i` with a child cannot introduce a violation above. -/
def HeapFromExceptDown (cmp : T → T → Int) (s : Array T) (lo i : Nat) : Prop :=
  (∀ (j : Nat) (hj : j < s.size), 0 < j → lo ≤ parent j → parent j ≠ i →
      cmp s[j] (s[parent j]'(parent_lt_size hj)) ≥ 0) ∧
  (∀ (hi : i < s.size), 0 < i → lo ≤ parent i →
    ∀ (j : Nat) (hj : j < s.size), 0 < j → parent j = i →
      cmp s[j] (s[parent i]'(parent_lt_size hi)) ≥ 0)

/-- `HeapFromExceptDown` for the whole tree. -/
def HeapExceptDown (cmp : T → T → Int) (s : Array T) (i : Nat) : Prop :=
  HeapFromExceptDown cmp s 0 i

/-! ## Consequences of the heap property -/

/-- The root of a heap is no larger than any element.
This is what makes `Min` and `TakeMin` correct. -/
theorem root_is_min (h : TotalPreorder cmp) (hh : IsHeap cmp s)
    (k : Nat) (hk : k < s.size) :
    cmp (s[0]'(Nat.lt_of_le_of_lt (Nat.zero_le k) hk)) s[k] ≤ 0 := by
  induction k using Nat.strongRecOn with
  | _ k ih =>
    if h0 : k = 0 then
      subst h0
      exact Int.le_of_eq (cmp_refl h _)
    else
      have hpos : 0 < k := Nat.pos_of_ne_zero h0
      have hp := ih (parent k) (parent_lt hpos) (parent_lt_size hk)
      have hkp := hh k hk hpos (Nat.zero_le _)
      exact h.trans _ _ _ hp ((cmp_flip h _ _).mp hkp)

/-- In a heap, a node is no smaller than its grandparent. -/
theorem grandparent_ordered (h : TotalPreorder cmp) (hh : IsHeap cmp s)
    (j : Nat) (hj : j < s.size) (hp : 0 < parent j) :
    cmp s[j] (s[parent (parent j)]'(parent_lt_size (parent_lt_size hj))) ≥ 0 := by
  have hpos : 0 < j := by unfold parent at hp; omega
  have h1 := hh j hj hpos (Nat.zero_le _)
  have h2 := hh (parent j) (parent_lt_size hj) hp (Nat.zero_le _)
  exact (cmp_flip h _ _).mpr
    (h.trans _ _ _ ((cmp_flip h _ _).mp h2) ((cmp_flip h _ _).mp h1))

/-! ## Relating the predicates

A heap with one possible violation that turns out not to be violated is a
heap. -/

theorem except_up_at_root (hu : HeapExceptUp cmp s 0) : IsHeap cmp s := by
  intro j hj hpos _
  exact hu.1 j hj hpos (Nat.ne_of_gt hpos)

theorem except_up_ordered {i : Nat} (hu : HeapExceptUp cmp s i)
    (ho : ∀ (hi : i < s.size), 0 < i →
      cmp s[i] (s[parent i]'(parent_lt_size hi)) ≥ 0) :
    IsHeap cmp s := by
  intro j hj hpos _
  if e : j = i then
    subst e
    exact ho hj hpos
  else
    exact hu.1 j hj hpos e

theorem except_down_at_leaf {lo i : Nat} (hd : HeapFromExceptDown cmp s lo i)
    (hleaf : s.size ≤ 2 * i + 1) : HeapFrom cmp s lo := by
  intro j hj hpos hlo
  apply hd.1 j hj hpos hlo
  intro e
  unfold parent at e
  omega

theorem except_down_ordered {lo i : Nat} (hd : HeapFromExceptDown cmp s lo i)
    (ho : ∀ (j : Nat) (hj : j < s.size) (hi : i < s.size), 0 < j → parent j = i →
      cmp s[j] s[i] ≥ 0) :
    HeapFrom cmp s lo := by
  intro j hj hpos hlo
  if e : parent j = i then
    subst e
    exact ho j hj (parent_lt_size hj) hpos rfl
  else
    exact hd.1 j hj hpos hlo e

/-! A heap is a heap with one possible violation, anywhere. -/

theorem heap_is_except_up (h : TotalPreorder cmp) (hh : IsHeap cmp s) (i : Nat) :
    HeapExceptUp cmp s i := by
  refine ⟨fun j hj hpos _ => hh j hj hpos (Nat.zero_le _), ?_⟩
  intro hi hipos j hj hpos e
  subst e
  exact grandparent_ordered h hh j hj hipos

theorem heap_is_except_down (h : TotalPreorder cmp) (hh : IsHeap cmp s) (i : Nat) :
    HeapExceptDown cmp s i := by
  refine ⟨fun j hj hpos _ _ => hh j hj hpos (Nat.zero_le _), ?_⟩
  intro hi hipos _ j hj hpos e
  subst e
  exact grandparent_ordered h hh j hj hipos

/-- Appending to a heap leaves a possible violation only at the new last
element. This establishes the precondition of `up` in `Insert`. -/
theorem append_is_except_up (hh : IsHeap cmp s) (v : T) :
    HeapExceptUp cmp (s.push v) s.size := by
  constructor
  · intro j hj hpos hne
    have hj' : j < s.size := by
      rw [Array.size_push] at hj
      omega
    rw [Array.getElem_push_lt hj', Array.getElem_push_lt (parent_lt_size hj')]
    exact hh j hj' hpos (Nat.zero_le _)
  · intro _ _ j hj hpos e
    rw [Array.size_push] at hj
    unfold parent at e
    omega

/-! Facts used by `heapify`, which calls `down(i)` for `i` from
`len/2 - 1` down to `0`. -/

/-- Initially, no node has a parent at index `s.size / 2` or beyond. -/
theorem heap_from_leaves (cmp : T → T → Int) (s : Array T) :
    HeapFrom cmp s (s.size / 2) := by
  intro j hj hpos hlo
  unfold parent at hlo
  omega

/-- Extending the invariant downward by one index leaves a possible violation
only at that index. -/
theorem heap_from_step {lo : Nat} (hf : HeapFrom cmp s (lo + 1)) :
    HeapFromExceptDown cmp s lo lo := by
  constructor
  · intro j hj hpos hlo hne
    exact hf j hj hpos (by omega)
  · intro _ hpos hlo
    have := parent_lt hpos
    omega

/-! ## Contents

The Go statement `s[i], s[j] = s[j], s[i]` is modelled by `Array.swap`.
"Same contents" is modelled by `Array.Perm`: one array is a permutation of
the other. (The Dafny model uses equality of multisets, which is
equivalent.) -/

/-- Swapping two elements does not change the contents of the heap. -/
theorem swap_preserves_contents {i j : Nat} (hi : i < s.size) (hj : j < s.size) :
    (s.swap i j hi hj).Perm s :=
  Array.swap_perm hi hj

end HeapSpec
