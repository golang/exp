/-
Copyright 2026 The Go Authors. All rights reserved.
Use of this source code is governed by a BSD-style
license that can be found in the LICENSE file.
-/

import Spec

/-!
# Sanity checks for `Spec.lean`

Concrete examples showing that the predicates hold where they should and
fail where they should. A specification that is accidentally unsatisfiable
or accidentally trivial would make every later proof meaningless, so these
guard against that.

This is the Lean counterpart of `../dafny/spec_test.dfy`, with the same
examples.
-/

namespace HeapSpecTest

open HeapSpec

/-! The heap predicates quantify only over indices below `s.size`, so for a
concrete array and a decidable comparison they can be checked by evaluation.
These instances let the examples below be proved by `decide`. -/

section Decidable
variable {T : Type} (cmp : T → T → Int) (s : Array T) (lo i : Nat)

instance : Decidable (HeapFrom cmp s lo) := by
  unfold HeapFrom; infer_instance

instance : Decidable (IsHeap cmp s) := by
  unfold IsHeap; infer_instance

instance : Decidable (HeapExceptUp cmp s i) := by
  unfold HeapExceptUp; infer_instance

instance : Decidable (HeapFromExceptDown cmp s lo i) := by
  unfold HeapFromExceptDown; infer_instance

instance : Decidable (HeapExceptDown cmp s i) := by
  unfold HeapExceptDown; infer_instance

end Decidable

/-! ## Comparison functions -/

/-- Behaves like Go's `cmp.Compare[int]`. -/
def intCmp (a b : Int) : Int :=
  if a < b then -1 else if a > b then 1 else 0

/-- Compares by last digit, so distinct values can compare equal:
a preorder that is not an order. -/
def mod10Cmp (a b : Int) : Int :=
  intCmp (a % 10) (b % 10)

/-- Not a valid comparison function. -/
def alwaysLess (_ _ : Int) : Int := -1

/-- Rock-paper-scissors on `{0, 1, 2}`: sign-antisymmetric but not
transitive. -/
def cyclic (a b : Int) : Int :=
  if a % 3 = b % 3 then 0 else if (a % 3 + 1) % 3 = b % 3 then -1 else 1

theorem intCmp_neg (a b : Int) : intCmp a b < 0 ↔ a < b := by
  unfold intCmp; split <;> (try split) <;> omega

theorem intCmp_pos (a b : Int) : intCmp a b > 0 ↔ b < a := by
  unfold intCmp; split <;> (try split) <;> omega

theorem intCmp_nonpos (a b : Int) : intCmp a b ≤ 0 ↔ a ≤ b := by
  unfold intCmp; split <;> (try split) <;> omega

theorem intCmp_preorder : TotalPreorder intCmp where
  flip a b := by rw [intCmp_neg, intCmp_pos]
  trans a b c := by
    rw [intCmp_nonpos, intCmp_nonpos, intCmp_nonpos]
    omega

theorem mod10Cmp_preorder : TotalPreorder mod10Cmp where
  flip _ _ := intCmp_preorder.flip _ _
  trans _ _ _ := intCmp_preorder.trans _ _ _

theorem alwaysLess_not_preorder : ¬ TotalPreorder alwaysLess := by
  intro h
  have : alwaysLess 1 0 > 0 := (h.flip 0 1).mp (by decide)
  revert this
  decide

theorem cyclic_not_preorder : ¬ TotalPreorder cyclic := by
  intro h
  have : cyclic 0 2 ≤ 0 := h.trans 0 1 2 (by decide) (by decide)
  revert this
  decide

/-! ## Tree shape -/

example : parent 1 = 0 ∧ parent 2 = 0 := by decide
example : parent 3 = 1 ∧ parent 4 = 1 := by decide
example : parent 5 = 2 ∧ parent 6 = 2 := by decide

/-! ## `IsHeap` -/

example : IsHeap intCmp #[] := by decide
example : IsHeap intCmp #[7] := by decide
example : IsHeap intCmp #[1, 3, 2, 4, 3] := by decide
example : IsHeap intCmp #[1, 1, 1] := by decide
example : ¬ IsHeap intCmp #[2, 1] := by decide
example : ¬ IsHeap intCmp #[1, 3, 2, 2] := by decide
-- A sorted sequence is a heap, but a heap need not be sorted.
example : IsHeap intCmp #[1, 2, 3, 4] := by decide
example : IsHeap intCmp #[1, 3, 2] := by decide

/-! ## `HeapFrom` -/

-- Subtrees rooted at 1 and 2 are heaps, but the root is too big.
example : HeapFrom intCmp #[9, 1, 2, 3, 4, 5, 6] 1 := by decide
example : ¬ HeapFrom intCmp #[9, 1, 2, 3, 4, 5, 6] 0 := by decide
-- The subtree rooted at 1 is not a heap.
example : ¬ HeapFrom intCmp #[0, 5, 2, 3] 1 := by decide
example : HeapFrom intCmp #[0, 5, 2, 3] 2 := by decide

/-! ## `HeapExceptUp` -/

-- 0 was just appended to the heap [1, 3, 2].
example : HeapExceptUp intCmp #[1, 3, 2, 0] 3 := by decide
example : ¬ IsHeap intCmp #[1, 3, 2, 0] := by decide
-- After one swap in up, the violation has moved to index 1.
example : HeapExceptUp intCmp #[1, 0, 2, 3] 1 := by decide
-- The violation is at 3, not at 1.
example : ¬ HeapExceptUp intCmp #[1, 3, 2, 0] 1 := by decide
-- Index 1 is smaller than its parent, but its child (index 3) is smaller
-- than its grandparent, so moving index 1 up would not yield a heap.
example : ¬ HeapExceptUp intCmp #[5, 3, 6, 4] 1 := by decide

/-! ## `HeapExceptDown` -/

-- The root was replaced by a large value.
example : HeapExceptDown intCmp #[9, 1, 2, 3, 4] 0 := by decide
example : ¬ IsHeap intCmp #[9, 1, 2, 3, 4] := by decide
-- After one swap in down, the violation has moved to index 1.
example : HeapExceptDown intCmp #[1, 9, 2, 3, 4] 1 := by decide
-- The violation is at 0, not at 1.
example : ¬ HeapExceptDown intCmp #[9, 1, 2, 3, 4] 1 := by decide
-- Index 1 is larger than its child, but that child is smaller than
-- index 1's parent, so moving index 1 down would not yield a heap.
example : ¬ HeapExceptDown intCmp #[5, 8, 6, 4] 1 := by decide
-- The same sequence is fine if only subtrees rooted at >= 1 matter.
example : HeapFromExceptDown intCmp #[5, 8, 6, 4] 1 1 := by decide

/-! ## Swap -/

example : (#[1, 2, 3] : Array Int).swap 0 2 = #[3, 2, 1] := by decide
example : (#[1, 2, 3] : Array Int).swap 1 1 = #[1, 2, 3] := by decide

/-! ## `root_is_min` is usable with a preorder that is not an order -/

example : mod10Cmp 21 13 ≤ 0 :=
  root_is_min (s := #[21, 13, 11, 34]) mod10Cmp_preorder (by decide) 1 (by decide)

end HeapSpecTest
