import Lean
open Lean

-- Alias for the fields of Lean.Json.obj, not a second JSON data model.
abbrev Fields := RBNode String (fun _ => Json)

-- Marker-free merge. Missing right members preserve inherited values; null,
-- scalars and arrays replace the inherited value.
mutual
  def merge : Json → Json → Json
    | .obj a, .obj b => .obj (mergeFields a b)
    | _, b => b
  termination_by _ b => sizeOf b

  -- Visit each right member once, inserting or replacing it by key.
  def mergeFields (a : Fields) : Fields → Fields
    | .leaf => a
    | .node _ l k v r =>
      let a := mergeFields a l
      let value := match a.find compare k with
        | none => v
        | some old => merge old v
      mergeFields (a.insert compare k value) r
  termination_by b => sizeOf b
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
