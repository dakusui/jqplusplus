import Lean
open Lean

-- Lean.Json.obj stores its members in a red-black tree. This is a type alias,
-- not a separate JSON model.
abbrev Fields := RBNode String (fun _ => Json)

-- Ordinary marker-free merge. Missing right members are preserved by
-- object traversal; an explicit Json.null replaces the inherited value.
-- Arrays and scalars are opaque replacement values.
mutual
  def merge : Json → Json → Json
    | Json.obj a, Json.obj b =>
      match mergeAligned a b with
      | some out => Json.obj out
      | none => Json.obj (mergeFields a b)
    | _, b => b
  termination_by _ b => sizeOf b + 1

  -- If the object trees have the same key layout, merge the values in place
  -- in that layout, preserving the right tree's shape and colors. This avoids
  -- gratuitous tree rebuilding (structural equality includes the tree shape).
  -- If keys or shapes differ, return none and use mergeFields instead.
  def mergeAligned : Fields → Fields → Option Fields
    | RBNode.leaf, RBNode.leaf => some RBNode.leaf
    | RBNode.node _ al ak av ar, RBNode.node color bl bk bv br =>
      if ak = bk then do
        let l ← mergeAligned al bl
        let r ← mergeAligned ar br
        pure (RBNode.node color l bk (merge av bv) r)
      else none
    | _, _ => none
  termination_by _ b => sizeOf b + 1

  -- General case: traverse the right tree and insert each member into the
  -- left tree, recursively merging collisions. Only local keys are visited.
  def mergeFields (a : Fields) : Fields → Fields
    | RBNode.leaf => a
    | RBNode.node _ l k v r =>
      let a := mergeFields a l
      let value := match a.find compare k with
        | none => v
        | some old => merge old v
      mergeFields (a.insert compare k value) r
  termination_by b => sizeOf b + 1
end

-- Both proofs concern the executable merge, not a separate reference model.
theorem merge_empty_right (a : Fields) :
    merge (Json.obj a) (Json.obj RBNode.leaf) = Json.obj a := by
  cases a <;> simp [merge, mergeAligned, mergeFields]

mutual
  theorem merge_idempotent (a : Json) : merge a a = a := by
    cases a with
    | obj f => simp [merge, mergeAligned_idempotent f]
    | null => simp [merge]
    | bool _ => simp [merge]
    | num _ => simp [merge]
    | str _ => simp [merge]
    | arr _ => simp [merge]
  termination_by sizeOf a

  theorem mergeAligned_idempotent (a : Fields) : mergeAligned a a = some a := by
    cases a with
    | leaf => rw [mergeAligned]
    | node c l k v r =>
      rw [mergeAligned]
      simp only [if_pos rfl, mergeAligned_idempotent l, mergeAligned_idempotent r]
      simp [merge_idempotent v]
  termination_by sizeOf a
end

def evaluate (j : Json) : Except String Json := do
  let a ← j.getArrVal? 0
  let b ← j.getArrVal? 1
  let _ ← a.getObj?
  let _ ← b.getObj?
  pure (merge a b)

-- NDJSON: one [parent, child] pair per input line, one result per output line.
def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let line ← input.getLine
    if line.isEmpty then break
    let result := Json.parse line >>= evaluate
    match result with
    | Except.ok out => output.putStrLn out.compress
    | Except.error msg => throw (IO.userError msg)
