import MergeProofSupport
open Lean

/-! # Public merge laws

`JsonEq a b` means that `a` and `b` are the same JSON value. It is defined in
MergeProofSupport, together with the proofs.
-/

/-- Merging an object with itself gives the same JSON value (idempotence). -/
theorem merge_idempotent (a : Json) (h : JsonEq a a) :
    JsonEq (merge a a) a :=
  have ⟨same, ordered⟩ :=
    MergeProofSupport.merge_semEq_treeOrdered a a h.same h.orderedA h.orderedA
  { orderedA := ordered, orderedB := h.orderedA, same := same }

/-- Merging two equal JSON values gives that same value. -/
theorem merge_jsonEq (a b : Json) (h : JsonEq a b) :
    JsonEq (merge a b) b :=
  have ⟨same, ordered⟩ :=
    MergeProofSupport.merge_semEq_treeOrdered a b h.same h.orderedA h.orderedB
  { orderedA := ordered, orderedB := h.orderedB, same := same }

/-- Merging an empty object onto an object changes nothing. -/
theorem merge_empty_right (a) :
    merge (.obj a) (Json.mkObj []) = .obj a := by
  simp [Json.mkObj, Id.run, merge, mergeFields]
