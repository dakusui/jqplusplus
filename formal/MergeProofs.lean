import MergeProofSupport
open Lean

/-! # Public merge laws

The first three theorems describe properties observable in both implementations.
Their actual elaborated types are exported for Go property-based testing.
The supporting definitions, equivalence laws and proofs live in MergeProofSupport.
-/

/-- Merging an object with itself preserves its JSON meaning (idempotence). -/
theorem merge_idempotent (a : Json) (valid : WellFormedJson a) :
    SemEq (merge a a) a :=
  (MergeProofSupport.merge_semEq_valid a a (SemEq.refl a) valid valid).1

/-- Merging semantically equal valid JSON values preserves their common meaning,
even when their internal object trees differ. -/
theorem merge_semEq (a b : Json) (h : SemEq a b)
    (va : WellFormedJson a) (vb : WellFormedJson b) :
    SemEq (merge a b) b :=
  (MergeProofSupport.merge_semEq_valid a b h va vb).1

/-- An empty right object contributes no members, preserving the left object's meaning. -/
theorem merge_empty_right_semEq (a : Fields) :
    SemEq (merge (.obj a) (.obj .leaf)) (.obj a) := by
  simp only [merge, mergeFields]
  exact SemEq.refl _

-- Selection, not a second specification: the exporter inspects these theorem types.
def goPropertyTheorems : List Name :=
  [``merge_idempotent, ``merge_semEq, ``merge_empty_right_semEq]

/-! ## Additional Lean-only guarantees

These express representation-level properties not observable as such in Go.
-/

/-- Empty-right merge preserves even the exact Lean tree representation. -/
theorem merge_empty_right (a : Fields) :
    merge (.obj a) (.obj .leaf) = .obj a := by
  simp [merge, mergeFields]

/-- Equal valid inputs also produce a result with ordered, recursively valid
merge-relevant object trees. This is stronger than semantic equality alone. -/
theorem merge_semEq_valid (a b : Json) (h : SemEq a b)
    (va : WellFormedJson a) (vb : WellFormedJson b) :
    SemEq (merge a b) b ∧ WellFormedJson (merge a b) :=
  MergeProofSupport.merge_semEq_valid a b h va vb
