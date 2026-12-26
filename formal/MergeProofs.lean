import MergeProofSupport
open Lean

/-! # Public merge laws

The first three theorems describe the meaning of merge results.
The supporting definitions, equivalence laws and proofs live in MergeProofSupport.
-/

/-- Merging an object with itself preserves its JSON meaning (idempotence). -/
theorem merge_idempotent (a : ValidJson) :
    SemEq (merge a.val a.val) a.val :=
  (MergeProofSupport.merge_semEq_valid a.val a.val (SemEq.refl a.val)
    a.property a.property).1

/-- Merging semantically equal valid JSON values preserves their common meaning,
even when their internal object trees differ. -/
theorem merge_semEq (a b : ValidJson) (h : SemEq a.val b.val) :
    SemEq (merge a.val b.val) b.val :=
  (MergeProofSupport.merge_semEq_valid a.val b.val h a.property b.property).1

/-- An empty right object contributes no members, preserving the left object's meaning. -/
theorem merge_empty_right_semEq (a : Fields) :
    SemEq (merge (.obj a) (.obj .leaf)) (.obj a) := by
  simp only [merge, mergeFields]
  exact SemEq.refl _

/-! ## Additional Lean-only guarantees

These also express representation-level properties.
-/

/-- Empty-right merge preserves even the exact Lean tree representation. -/
theorem merge_empty_right (a : Fields) :
    merge (.obj a) (.obj .leaf) = .obj a := by
  simp [merge, mergeFields]

/-- Equal valid inputs also produce a result with ordered, recursively valid
merge-relevant object trees. This is stronger than semantic equality alone. -/
theorem merge_semEq_valid (a b : ValidJson) (h : SemEq a.val b.val) :
    SemEq (merge a.val b.val) b.val ∧ WellFormedJson (merge a.val b.val) :=
  MergeProofSupport.merge_semEq_valid a.val b.val h a.property b.property
