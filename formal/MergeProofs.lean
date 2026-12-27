import MergeProofSupport
open Lean

/-! # Public merge laws

The first three theorems describe the meaning of merge results.
The supporting definitions, equivalence laws and proofs live in MergeProofSupport.
-/

/-- Merging an object with itself preserves its JSON meaning (idempotence). -/
theorem merge_idempotent (a : TreeOrderedJson) :
    SemEq (merge a.val a.val) a.val :=
  (MergeProofSupport.merge_semEq_treeOrdered a.val a.val (SemEq.refl a.val)
    a.property a.property).1

/-- Merging semantically equal tree-ordered JSON values preserves their common meaning,
even when their internal object trees differ. -/
theorem merge_semEq (a b : TreeOrderedJson) (h : SemEq a.val b.val) :
    SemEq (merge a.val b.val) b.val :=
  (MergeProofSupport.merge_semEq_treeOrdered a.val b.val h a.property b.property).1

/-- Two JSON values mean the same, counting every object member wherever it
sits in Lean's internal tree. -/
def JsonEq (a b : Json) : Prop := SemEq (normalize a) (normalize b)

/-- Merging any two semantically equal JSON values, once normalized, preserves
their common meaning. No condition on the inputs' internal trees is needed. -/
theorem merge_jsonEq (a b : Json) (h : JsonEq a b) :
    SemEq (merge (normalize a) (normalize b)) (normalize b) :=
  merge_semEq ⟨normalize a, normalize_treeOrdered a⟩
    ⟨normalize b, normalize_treeOrdered b⟩ h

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

/-- Equal tree-ordered inputs also produce a result whose merge-relevant object
trees are recursively ordered. This is stronger than semantic equality alone. -/
theorem merge_semEq_treeOrdered (a b : TreeOrderedJson) (h : SemEq a.val b.val) :
    SemEq (merge a.val b.val) b.val ∧ TreeOrdered (merge a.val b.val) :=
  MergeProofSupport.merge_semEq_treeOrdered a.val b.val h a.property b.property
