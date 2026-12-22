import Lean
import Std
open Lean

-- Alias for the fields of Lean.Json.obj, not a second JSON data model.
abbrev Fields := RBNode String (fun _ => Json)

-- Replacing an existing value never changes the ordering of keys.
def replaceField (k : String) (v : Json) : Fields → Fields
  | .leaf => .leaf
  | .node c l key old r =>
    match compare k key with
    | .lt => .node c (replaceField k v l) key old r
    | .eq => .node c l key v r
    | .gt => .node c l key old (replaceField k v r)

-- Marker-free merge. Missing right members preserve inherited values; null,
-- scalars and arrays replace the inherited value.
mutual
  def merge : Json → Json → Json
    | .obj a, .obj b => .obj (mergeFields a b)
    | _, b => b
  termination_by _ b => sizeOf b

  -- Visit each right member once. Insert new keys; update existing keys
  -- along their search path, without changing keys or colors.
  def mergeFields (a : Fields) : Fields → Fields
    | .leaf => a
    | .node _ l k v r =>
      let a := mergeFields a l
      let a := match a.find compare k with
        | none => a.insert compare k v
        | some old => replaceField k (merge old v) a
      mergeFields a r
  termination_by b => sizeOf b
end

inductive PathStep where
  | key (name : String)
  | index (i : Nat)

-- An observation exposes the node kind, atomic value, or array length,
-- never an object tree shape. None means the path is absent.
inductive Observation where
  | atom (value : Json)
  | object
  | array (length : Nat)

def shallow : Json → Observation
  | .obj _ => .object
  | .arr a => .array a.size
  | a => .atom a

def observe (j : Option Json) : List PathStep → Option Observation
  | [] => j.map shallow
  | .key k :: rest =>
    match j with
    | some (.obj f) => observe (f.find compare k) rest
    | _ => none
  | .index i :: rest =>
    match j with
    | some (.arr a) => observe a[i]? rest
    | _ => none

-- Semantic equality is agreement at every finite key/index path.
def OptSemEq (a b : Option Json) : Prop :=
  ∀ path, observe a path = observe b path

def SemEq (a b : Json) : Prop := OptSemEq (some a) (some b)

def FieldsSemEq (a b : Fields) : Prop :=
  ∀ k, OptSemEq (a.find compare k) (b.find compare k)

theorem OptSemEq.refl (a : Option Json) : OptSemEq a a := fun _ => rfl
theorem OptSemEq.symm {a b : Option Json} (h : OptSemEq a b) : OptSemEq b a :=
  fun p => (h p).symm
theorem OptSemEq.trans {a b c : Option Json} (h : OptSemEq a b) (g : OptSemEq b c) :
    OptSemEq a c := fun p => (h p).trans (g p)

theorem SemEq.refl (a : Json) : SemEq a a := OptSemEq.refl _
theorem FieldsSemEq.refl (a : Fields) : FieldsSemEq a a := fun _ => OptSemEq.refl _
theorem FieldsSemEq.symm {a b : Fields} (h : FieldsSemEq a b) : FieldsSemEq b a :=
  fun k => (h k).symm
theorem FieldsSemEq.trans {a b c : Fields} (h : FieldsSemEq a b) (g : FieldsSemEq b c) :
    FieldsSemEq a c := fun k => (h k).trans (g k)

theorem objects_semEq {a b : Fields} : SemEq (.obj a) (.obj b) ↔ FieldsSemEq a b := by
  constructor
  · intro h k p
    exact h (.key k :: p)
  · intro h p
    cases p with
    | nil => rfl
    | cons s p =>
      cases s with
      | key k => exact h k p
      | index i => rfl

theorem optSemEq_some {a : Option Json} {v : Json} (h : OptSemEq a (some v)) :
    ∃ old, a = some old ∧ SemEq old v := by
  cases a with
  | none => have e := h []; simp [observe] at e
  | some old => exact ⟨old, rfl, h⟩

-- Replacing a value by a semantically equal one preserves every lookup.
theorem replaceField_preserves (a : Fields) (k : String) (old v : Json)
    (h : a.find compare k = some old) (eq : SemEq v old) :
    FieldsSemEq (replaceField k v a) a := by
  induction a with
  | leaf => simp [RBNode.find] at h
  | node c l key value r ihl ihr =>
    simp only [replaceField, RBNode.find] at *
    cases hk : compare k key with
    | lt =>
      rw [hk] at h
      intro q
      simp only [hk, RBNode.find]
      cases hq : compare q key with
      | lt => exact ihl h q
      | eq => exact OptSemEq.refl _
      | gt => exact OptSemEq.refl _
    | eq =>
      rw [hk] at h
      simp only [Option.some.injEq] at h
      subst value
      intro q
      simp only [hk, RBNode.find]
      cases hq : compare q key with
      | lt => exact OptSemEq.refl _
      | eq => exact eq
      | gt => exact OptSemEq.refl _
    | gt =>
      rw [hk] at h
      intro q
      simp only [hk, RBNode.find]
      cases hq : compare q key with
      | lt => exact OptSemEq.refl _
      | eq => exact OptSemEq.refl _
      | gt => exact ihr h q

-- Coverage is a semantic invariant: every traversed member must be
-- retrievable from the lookup map with the same meaning; nested object
-- members must satisfy the same property. Arrays are opaque to merge.
mutual
  def WellFormedJson : Json → Prop
    | .obj f => Covered f f
    | _ => True
  termination_by j => sizeOf j

  def Covered (a : Fields) : Fields → Prop
    | .leaf => True
    | .node _ l k v r =>
      OptSemEq (a.find compare k) (some v) ∧ WellFormedJson v ∧ Covered a l ∧ Covered a r
  termination_by b => sizeOf b
end

theorem covered_congr (a a' b : Fields) (eq : FieldsSemEq a' a) (h : Covered a b) :
    Covered a' b := by
  induction b with
  | leaf => simp [Covered]
  | node c l k v r ihl ihr =>
    simp only [Covered] at *
    exact ⟨(eq k).trans h.1, h.2.1, ihl h.2.2.1, ihr h.2.2.2⟩

theorem merge_empty_right (a : Fields) :
    merge (.obj a) (.obj .leaf) = .obj a := by
  simp [merge, mergeFields]

mutual
  -- Stronger than idempotence: even different tree layouts may be equal.
  theorem merge_semEq (a b : Json) (h : SemEq a b) (valid : WellFormedJson b) :
      SemEq (merge a b) b := by
    cases a <;> cases b <;> try (simp [merge]; exact SemEq.refl _)
    case obj.obj a b =>
      rw [merge, objects_semEq]
      have hfields := objects_semEq.mp h
      have hcovered : Covered b b := by simpa [WellFormedJson] using valid
      have hcoveredA := covered_congr b a b hfields hcovered
      exact (mergeFields_preserves a b hcoveredA).trans hfields
  termination_by sizeOf b

  theorem mergeFields_preserves (a b : Fields) (h : Covered a b) :
      FieldsSemEq (mergeFields a b) a := by
    cases b with
    | leaf => rw [mergeFields]; exact FieldsSemEq.refl _
    | node c l k v r =>
      simp only [Covered] at h
      obtain ⟨hk, hv, hl, hr⟩ := h
      let a' := mergeFields a l
      have pl : FieldsSemEq a' a := mergeFields_preserves a l hl
      obtain ⟨old, hf, he⟩ := optSemEq_some ((pl k).trans hk)
      have pm : SemEq (merge old v) v := merge_semEq old v he hv
      have pm' : SemEq (merge old v) old := OptSemEq.trans pm (OptSemEq.symm he)
      let a'' := replaceField k (merge old v) a'
      have pu : FieldsSemEq a'' a' := replaceField_preserves a' k old _ hf pm'
      have pr : FieldsSemEq a'' a := pu.trans pl
      have coveredR := covered_congr a a'' r pr hr
      have pR := mergeFields_preserves a'' r coveredR
      rw [mergeFields]
      change FieldsSemEq (mergeFields (match a'.find compare k with
        | none => a'.insert compare k v
        | some old => replaceField k (merge old v) a') r) a
      rw [hf]
      exact pR.trans pr
  termination_by sizeOf b
end

theorem merge_idempotent (a : Json) (valid : WellFormedJson a) :
    SemEq (merge a a) a := merge_semEq a a (SemEq.refl a) valid

-- Proof regressions: absence is not null; differently laid-out trees
-- can represent the same object and can be merged semantically idempotently.
example : ¬ OptSemEq none (some .null) := by
  intro h
  have e := h []
  simp [observe] at e

example : ¬ SemEq (.arr #[]) (.arr #[.null]) := by
  intro h
  have e := h []
  simp [observe, shallow] at e

private def leftLayout : Fields :=
  .node .black .leaf "a" (.str "A") (.node .red .leaf "b" .null .leaf)
private def rightLayout : Fields :=
  .node .black (.node .red .leaf "a" (.str "A") .leaf) "b" .null .leaf

example : leftLayout ≠ rightLayout := by
  simp [leftLayout, rightLayout]

private theorem layouts_semEq : SemEq (.obj leftLayout) (.obj rightLayout) := by
  apply objects_semEq.mpr
  intro k
  simp only [leftLayout, rightLayout, RBNode.find]
  cases ha : compare k "a" <;> cases hb : compare k "b" <;> try exact OptSemEq.refl _
  all_goals
    exfalso
    first
    | have e := Std.LawfulEqOrd.eq_of_compare ha
      subst k
      exact (by decide : compare "a" "b" ≠ Ordering.eq) hb
    | have e := Std.LawfulEqOrd.eq_of_compare hb
      subst k
      exact (by decide : compare "b" "a" ≠ Ordering.lt) ha
    | have e := Std.LawfulEqOrd.eq_of_compare ha
      subst k
      exact (by decide : compare "a" "b" ≠ Ordering.gt) hb

private theorem rightLayout_valid : WellFormedJson (.obj rightLayout) := by
  have ha : compare "a" "b" = Ordering.lt := by decide
  simp [WellFormedJson, Covered, rightLayout, RBNode.find, ha]
  exact ⟨OptSemEq.refl _, OptSemEq.refl _⟩

example : SemEq (merge (.obj leftLayout) (.obj rightLayout)) (.obj rightLayout) :=
  merge_semEq _ _ layouts_semEq rightLayout_valid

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
