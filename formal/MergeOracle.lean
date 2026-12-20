import Lean
open Lean

-- The executable model for ordinary marker-free object merge.
inductive V where
  | missing
  | leaf (j : Json)
  | obj (fields : String → V)

instance : Inhabited V := ⟨.missing⟩

def merge : V → V → V
  | a, .missing => a
  | .obj a, .obj b => .obj (fun k => merge (a k) (b k))
  | _, b => b

-- Sanity proofs on the exact model used by the executable oracle.
theorem missingRight (a : V) : merge a .missing = a := by
  cases a <;> rfl

theorem merge_idempotent (a : V) : merge a a = a := by
  induction a with
  | missing => rfl
  | leaf j => rfl
  | obj f ih =>
    simp only [merge]
    congr
    funext k
    exact ih k

-- Only object nodes are traversed. Arrays are opaque replacement values.
partial def fromJson : Json → V
  | .obj o => .obj fun k =>
      match o.find compare k with
      | some j => fromJson j
      | none => .missing
  | j => .leaf j

-- Collect a finite key universe from the actual input, independently of Go.
partial def keys : Json → List String
  | .obj o => o.fold (init := []) fun acc k v => k :: (keys v ++ acc)
  | _ => []

-- ks is a finite, document-wide universe of candidate object member names,
-- not the keys of the current object or a list of key paths. evaluate collects
-- these names from both input documents, across all recursively merged object
-- levels (arrays are opaque). For example, {"a":{"b":1}} yields ["a","b"].
-- V.obj stores a lookup function (String → V), which cannot enumerate its keys.
-- We therefore try the same ks at every object level and omit candidates whose
-- lookup returns .missing. This is a representation/interface choice, not
-- a requirement of JSON++ merge semantics. Arbitrary V values may require a
-- different key universe; names outside ks cannot be serialized.
partial def toJson (ks : List String) : V → Option Json
  | .missing => none
  | .leaf j => some j
  | .obj f => some (Json.mkObj (ks.filterMap fun k =>
      (toJson ks (f k)).map fun j => (k, j)))

def evaluate (j : Json) : Except String Json := do
  let a ← j.getArrVal? 0
  let b ← j.getArrVal? 1
  let _ ← a.getObj?
  let _ ← b.getObj?
  let ks := (keys a ++ keys b).eraseDups
  match toJson ks (merge (fromJson a) (fromJson b)) with
  | some out => pure out
  | none => throw "unexpected missing root"

-- NDJSON: one [parent, child] pair per input line, one result per output line.
def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let line ← input.getLine
    if line.isEmpty then break
    let result := Json.parse line >>= evaluate
    match result with
    | .ok out => output.putStrLn out.compress
    | .error msg => throw (IO.userError msg)
