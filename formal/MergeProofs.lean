import MergeProofSupport
open Lean

/-! # Public merge laws

`JsonEq a b` means that `a` and `b` are the same JSON value. It is defined in
MergeProofSupport, together with the proofs.
-/

/-- Merging an object with itself gives the same JSON value (idempotence). -/
theorem merge_idempotent (a : Json) (h : JsonEq a a) :
    JsonEq (merge a a) a :=
  have m := MergeProofSupport.merge_semEq_treeOrdered a a h.2.2 h.1 h.1
  ⟨m.2, h.1, m.1⟩

/-- Merging two equal JSON values gives that same value. -/
theorem merge_jsonEq (a b : Json) (h : JsonEq a b) :
    JsonEq (merge a b) b :=
  have m := MergeProofSupport.merge_semEq_treeOrdered a b h.2.2 h.1 h.2.1
  ⟨m.2, h.2.1, m.1⟩

/-- An empty right object changes nothing, not even Lean's internal tree. -/
theorem merge_empty_right (a : Fields) :
    merge (.obj a) (.obj .leaf) = .obj a := by
  simp [merge, mergeFields]
