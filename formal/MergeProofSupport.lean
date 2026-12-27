import MergeOracle
import Std
open Lean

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

-- Public semantic laws: equality is an equivalence relation at each level.
theorem OptSemEq.refl (a : Option Json) : OptSemEq a a := fun _ => rfl
theorem OptSemEq.symm {a b : Option Json} (h : OptSemEq a b) : OptSemEq b a :=
  fun p => (h p).symm
theorem OptSemEq.trans {a b c : Option Json} (h : OptSemEq a b) (g : OptSemEq b c) :
    OptSemEq a c := fun p => (h p).trans (g p)

theorem SemEq.refl (a : Json) : SemEq a a := OptSemEq.refl _
theorem SemEq.symm {a b : Json} (h : SemEq a b) : SemEq b a :=
  OptSemEq.symm (a := some a) (b := some b) h
theorem SemEq.trans {a b c : Json} (h : SemEq a b) (g : SemEq b c) :
    SemEq a c := OptSemEq.trans (a := some a) (b := some b) (c := some c) h g
theorem FieldsSemEq.refl (a : Fields) : FieldsSemEq a a := fun _ => OptSemEq.refl _
theorem FieldsSemEq.symm {a b : Fields} (h : FieldsSemEq a b) : FieldsSemEq b a :=
  fun k => (h k).symm
theorem FieldsSemEq.trans {a b c : Fields} (h : FieldsSemEq a b) (g : FieldsSemEq b c) :
    FieldsSemEq a c := fun k => (h k).trans (g k)

-- Object equality is precisely semantic equality of their member mappings.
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

-- Semantic equality with a present value implies presence.
theorem optSemEq_some {a : Option Json} {v : Json} (h : OptSemEq a (some v)) :
    ∃ old, a = some old ∧ SemEq old v := by
  cases a with
  | none => have e := h []; simp [observe] at e
  | some old => exact ⟨old, rfl, h⟩

-- Internal proof machinery: an in-order projection is independent of rotations and colors.
def entries (project : Json → α) : Fields → List (String × α)
  | .leaf => []
  | .node _ l k v r => entries project l ++ (k, project v) :: entries project r

private theorem entries_balance1 (project : Json → α) (l r : Fields) (k : String) (v : Json) :
    entries project (RBNode.balance1 l k v r) =
      entries project l ++ (k, project v) :: entries project r := by
  unfold RBNode.balance1
  split <;> simp [entries, List.append_assoc]

private theorem entries_balance2 (project : Json → α) (l r : Fields) (k : String) (v : Json) :
    entries project (RBNode.balance2 l k v r) =
      entries project l ++ (k, project v) :: entries project r := by
  unfold RBNode.balance2
  split <;> simp [entries, List.append_assoc]

private theorem entries_setBlack (project : Json → α) (a : Fields) :
    entries project a.setBlack = entries project a := by
  cases a <;> rfl

-- Updating a found key with the same projection preserves the entire
-- in-order projection, including when library insertion rebalances.
private theorem entries_ins_preserves (project : Json → α) (a : Fields)
    (k : String) (old v : Json)
    (h : a.find compare k = some old) (eq : project v = project old) :
    entries project (a.ins compare k v) = entries project a := by
  induction a with
  | leaf => simp [RBNode.find] at h
  | node c l key value r ihl ihr =>
    simp only [RBNode.find] at h
    cases hc : compare k key with
    | lt =>
      rw [hc] at h
      cases c <;> simp [RBNode.ins, hc, entries_balance1, entries, ihl h]
    | eq =>
      rw [hc] at h
      have ek := Std.LawfulEqOrd.eq_of_compare hc
      simp only [Option.some.injEq] at h
      cases c <;> simp [RBNode.ins, hc, entries, ek, h, eq]
    | gt =>
      rw [hc] at h
      cases c <;> simp [RBNode.ins, hc, entries_balance2, entries, ihr h]

private theorem entries_insert_preserves (project : Json → α) (a : Fields)
    (k : String) (old v : Json)
    (h : a.find compare k = some old) (eq : project v = project old) :
    entries project (a.insert compare k v) = entries project a := by
  unfold RBNode.insert
  split <;> simp [entries_setBlack, entries_ins_preserves project a k old v h eq]

def keys : Fields → List String
  | .leaf => []
  | .node _ l k _ r => keys l ++ k :: keys r

private theorem entries_keys (project : Json → α) (a : Fields) :
    (entries project a).map Prod.fst = keys a := by
  induction a with
  | leaf => rfl
  | node c l k v r ihl ihr => simp [entries, keys, ihl, ihr]

def Ordered (a : Fields) : Prop :=
  (keys a).Pairwise (fun k k' => compare k k' = .lt)

-- Public invariant: replacing an existing member preserves key ordering.
theorem ordered_insert_preserves (a : Fields) (k : String) (old v : Json)
    (h : a.find compare k = some old) (ord : Ordered a) :
    Ordered (a.insert compare k v) := by
  have e := entries_insert_preserves (fun _ => ()) a k old v h rfl
  have ke := congrArg (List.map Prod.fst) e
  simp only [entries_keys] at ke
  unfold Ordered at *
  rw [ke]
  exact ord

private theorem entries_lookup_absent (project : Json → α) (a : Fields) (k : String)
    (h : k ∉ keys a) : (entries project a).lookup k = none := by
  apply List.lookup_eq_none_iff.mpr
  intro p hp
  have hp' : p.1 ∈ keys a := by
    rw [← entries_keys project a]
    exact List.mem_map_of_mem hp
  have ne : k ≠ p.1 := by
    intro eq
    apply h
    rw [eq]
    exact hp'
  simpa using ne

-- On ordered trees, the library lookup is exactly the lookup on the
-- in-order association list. The order invariant excludes unreachable keys.
private theorem find_entries (project : Json → α) (a : Fields) (k : String)
    (ord : Ordered a) :
    (a.find compare k).map project = (entries project a).lookup k := by
  induction a with
  | leaf => rfl
  | node c l key v r ihl ihr =>
    simp only [Ordered, keys, List.pairwise_append, List.pairwise_cons] at ord
    obtain ⟨ol, ⟨hr, or⟩, hl⟩ := ord
    have hl' : ∀ x ∈ keys l, compare x key = .lt :=
      fun x h => hl x h key (List.mem_cons_self ..)
    have hlAbsent (hc : compare k key ≠ .lt) : k ∉ keys l :=
      fun h => hc (hl' k h)
    have hrAbsent (hc : compare key k ≠ .lt) : k ∉ keys r :=
      fun h => hc (hr k h)
    simp only [RBNode.find, entries, List.lookup_append, List.lookup_cons]
    cases hc : compare k key with
    | lt =>
      have ne : k ≠ key := by intro e; subst k; simp [Std.compare_self] at hc
      have hka : compare key k = .gt := Std.OrientedCmp.gt_of_lt hc
      rw [entries_lookup_absent project r k (hrAbsent (by simp [hka]))]
      have neB : (k == key) = false := by simpa using ne
      simp [neB, ihl (show Ordered l from ol)]
    | eq =>
      have e := Std.LawfulEqOrd.eq_of_compare hc
      rw [entries_lookup_absent project l k (hlAbsent (by simp [hc]))]
      simp [e]
    | gt =>
      have ne : k ≠ key := by intro e; subst k; simp [Std.compare_self] at hc
      rw [entries_lookup_absent project l k (hlAbsent (by simp [hc]))]
      have neB : (k == key) = false := by simpa using ne
      simp [neB, ihr (show Ordered r from or)]

-- Public semantic invariant: replacing an existing member with an equivalent
-- value preserves the meaning of the entire object mapping.
theorem insert_semEq_preserves (a : Fields) (k : String) (old v : Json)
    (h : a.find compare k = some old) (eq : SemEq v old) (ord : Ordered a) :
    FieldsSemEq (a.insert compare k v) a := by
  let project := fun j : Json => observe (some j)
  have pe : project v = project old := funext eq
  have e := entries_insert_preserves project a k old v h pe
  have ord' := ordered_insert_preserves a k old v h ord
  intro q path
  have qe : ((a.insert compare k v).find compare q).map project =
      (a.find compare q).map project := by
    rw [find_entries project _ q ord', find_entries project _ q ord, e]
  cases h1 : (a.insert compare k v).find compare q <;>
    cases h2 : a.find compare q <;> simp only [h1, h2, Option.map] at qe
  · rfl
  · contradiction
  · contradiction
  · exact congrFun (Option.some.inj qe) path

-- Every actual member of an ordered tree is reachable by its key.
private theorem lookup_member (a : Fields) (k : String) (value : Json)
    (h : (k, value) ∈ entries id a) (ord : Ordered a) :
    a.find compare k = some value := by
  induction a with
  | leaf => simp [entries] at h
  | node c l key v r ihl ihr =>
    simp only [Ordered, keys, List.pairwise_append, List.pairwise_cons] at ord
    obtain ⟨ol, ⟨hr, or⟩, hl⟩ := ord
    simp only [entries, List.mem_append, List.mem_cons, id_eq] at h
    rcases h with hL | hRoot | hR
    · have km : k ∈ keys l := by
        rw [← entries_keys id l]
        exact List.mem_map_of_mem hL
      have hc := hl k km key (List.mem_cons_self ..)
      simp [RBNode.find, hc, ihl hL (show Ordered l from ol)]
    · cases hRoot
      simp [RBNode.find, Std.compare_self]
    · have km : k ∈ keys r := by
        rw [← entries_keys id r]
        exact List.mem_map_of_mem hR
      have hc := Std.OrientedCmp.gt_of_lt (hr k km)
      simp [RBNode.find, hc, ihr hR (show Ordered r from or)]

-- Only merge-relevant object trees must be ordered; arrays are opaque.
mutual
  def TreeOrdered : Json → Prop
    | .obj f => Ordered f ∧ TreeOrderedFields f
    | _ => True
  termination_by j => sizeOf j

  def TreeOrderedFields : Fields → Prop
    | .leaf => True
    | .node _ l _ v r => TreeOrderedFields l ∧ TreeOrdered v ∧ TreeOrderedFields r
  termination_by a => sizeOf a
end

-- TreeOrdered means that every object's search tree is in order, so lookup can
-- reach every member. It says nothing about the order of keys in JSON text.

/-- `a` and `b` are the same JSON value, however Lean stores them internally.
It holds only between properly stored objects (`TreeOrdered`, as built by
normal insertion), so `JsonEq a a` says that `a` is one. -/
structure JsonEq (a b : Json) : Prop where
  orderedA : TreeOrdered a
  orderedB : TreeOrdered b
  same : SemEq a b

private theorem treeOrdered_entries (a : Fields) :
    TreeOrderedFields a ↔ ∀ p ∈ entries TreeOrdered a, p.2 := by
  induction a with
  | leaf => simp [TreeOrderedFields, entries]
  | node c l k v r ihl ihr =>
    simp only [TreeOrderedFields, entries, ihl, ihr, List.mem_append, List.mem_cons]
    constructor
    · rintro ⟨hl, hv, hr⟩ p (h | h | h)
      · exact hl p h
      · simpa [h] using hv
      · exact hr p h
    · intro h
      exact ⟨fun p hp => h p (Or.inl hp), h _ (Or.inr (Or.inl rfl)),
        fun p hp => h p (Or.inr (Or.inr hp))⟩

-- Public invariant: a member of a tree-ordered value is itself tree-ordered.
theorem treeOrdered_lookup (a : Fields) (k : String) (v : Json)
    (h : a.find compare k = some v) (treeOrd : TreeOrderedFields a) : TreeOrdered v := by
  induction a with
  | leaf => simp [RBNode.find] at h
  | node c l key old r ihl ihr =>
    simp only [RBNode.find] at h
    simp only [TreeOrderedFields] at treeOrd
    cases hc : compare k key with
    | lt => exact ihl (by simpa [hc] using h) treeOrd.1
    | eq =>
      have e : old = v := by simpa [hc] using h
      simpa [e] using treeOrd.2.1
    | gt => exact ihr (by simpa [hc] using h) treeOrd.2.2

-- Public invariant: replacing a found member with a tree-ordered value preserves tree order.
theorem treeOrdered_insert_preserves (a : Fields) (k : String) (old v : Json)
    (h : a.find compare k = some old) (treeOrd : TreeOrderedFields a) (sv : TreeOrdered v) :
    TreeOrderedFields (a.insert compare k v) := by
  have vo := treeOrdered_lookup a k old h treeOrd
  have e : TreeOrdered v = TreeOrdered old := propext ⟨fun _ => vo, fun _ => sv⟩
  have he := entries_insert_preserves TreeOrdered a k old v h e
  rw [treeOrdered_entries, he]
  exact (treeOrdered_entries a).mp treeOrd

-- The right subtree is covered when all of its members can be retrieved
-- from the accumulator with the same meaning and have tree-ordered nested values.
def Covered (a : Fields) : Fields → Prop
  | .leaf => True
  | .node _ l k v r =>
    OptSemEq (a.find compare k) (some v) ∧ TreeOrdered v ∧ Covered a l ∧ Covered a r

private theorem covered_of_members (a b : Fields)
    (h : ∀ k v, (k, v) ∈ entries id b → a.find compare k = some v)
    (treeOrd : TreeOrderedFields b) : Covered a b := by
  induction b with
  | leaf => simp [Covered]
  | node c l k v r ihl ihr =>
    simp only [TreeOrderedFields] at treeOrd
    simp only [Covered]
    have hk : a.find compare k = some v := h k v (by simp [entries])
    exact ⟨by rw [hk]; exact OptSemEq.refl _, treeOrd.2.1,
      ihl (fun key val hp => h key val (by simp [entries, hp])) treeOrd.1,
      ihr (fun key val hp => h key val (by simp [entries, hp])) treeOrd.2.2⟩

private theorem covered_self (a : Fields) (ord : Ordered a) (treeOrd : TreeOrderedFields a) :
    Covered a a := covered_of_members a a (fun k v h => lookup_member a k v h ord) treeOrd

private theorem covered_congr (a a' b : Fields) (eq : FieldsSemEq a' a) (h : Covered a b) :
    Covered a' b := by
  induction b with
  | leaf => simp [Covered]
  | node c l k v r ihl ihr =>
    simp only [Covered] at *
    exact ⟨(eq k).trans h.1, h.2.1, ihl h.2.2.1, ihr h.2.2.2⟩

mutual
  -- Stronger than idempotence: merge semantically equal objects, even
  -- with different layouts, and retain the needed ordering invariant.
  private theorem merge_semEq_treeOrdered_aux (a b : Json) (h : SemEq a b)
      (sa : TreeOrdered a) (sb : TreeOrdered b) :
      SemEq (merge a b) b ∧ TreeOrdered (merge a b) := by
    cases a <;> cases b <;> try (simp [merge]; exact ⟨SemEq.refl _, sb⟩)
    case obj.obj a b =>
      simp only [TreeOrdered] at sa sb
      rw [merge]
      have hfields := objects_semEq.mp h
      have hcoveredA := covered_congr b a b hfields (covered_self b sb.1 sb.2)
      obtain ⟨p, ord, treeOrd⟩ := mergeFields_preserves a b hcoveredA sa.1 sa.2
      exact ⟨objects_semEq.mpr (p.trans hfields), by simp [TreeOrdered, ord, treeOrd]⟩
  termination_by sizeOf b

  private theorem mergeFields_preserves (a b : Fields) (h : Covered a b)
      (ord : Ordered a) (treeOrd : TreeOrderedFields a) :
      FieldsSemEq (mergeFields a b) a ∧ Ordered (mergeFields a b) ∧ TreeOrderedFields (mergeFields a b) := by
    cases b with
    | leaf => rw [mergeFields]; exact ⟨FieldsSemEq.refl _, ord, treeOrd⟩
    | node c l k v r =>
      simp only [Covered] at h
      obtain ⟨hk, hv, hl, hr⟩ := h
      let a' := mergeFields a l
      obtain ⟨pl, ol, vl⟩ := mergeFields_preserves a l hl ord treeOrd
      obtain ⟨old, hf, he⟩ := optSemEq_some ((pl k).trans hk)
      have vo := treeOrdered_lookup a' k old hf vl
      obtain ⟨pm, vm⟩ := merge_semEq_treeOrdered_aux old v he vo hv
      have pm' : SemEq (merge old v) old := OptSemEq.trans pm (OptSemEq.symm he)
      let a'' := a'.insert compare k (merge old v)
      have pu : FieldsSemEq a'' a' := insert_semEq_preserves a' k old _ hf pm' ol
      have ou : Ordered a'' := ordered_insert_preserves a' k old _ hf ol
      have vu : TreeOrderedFields a'' := treeOrdered_insert_preserves a' k old _ hf vl vm
      have pr : FieldsSemEq a'' a := pu.trans pl
      have coveredR := covered_congr a a'' r pr hr
      obtain ⟨pR, oR, vR⟩ := mergeFields_preserves a'' r coveredR ou vu
      have hf' : (mergeFields a l).find compare k = some old := hf
      simp only [mergeFields, hf']
      exact ⟨pR.trans pr, oR, vR⟩
  termination_by sizeOf b
end

-- Bridge to the public theorem declarations; the mutually recursive
-- proof and its coverage invariant remain private in this module.
theorem MergeProofSupport.merge_semEq_treeOrdered (a b : Json) (h : SemEq a b)
    (sa : TreeOrdered a) (sb : TreeOrdered b) :
    SemEq (merge a b) b ∧ TreeOrdered (merge a b) :=
  merge_semEq_treeOrdered_aux a b h sa sb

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

private theorem leftLayout_treeOrdered : TreeOrdered (.obj leftLayout) := by
  have ha : compare "a" "b" = Ordering.lt := by decide
  simp [TreeOrdered, TreeOrderedFields, leftLayout, Ordered, keys, ha]

private theorem rightLayout_treeOrdered : TreeOrdered (.obj rightLayout) := by
  have ha : compare "a" "b" = Ordering.lt := by decide
  simp [TreeOrdered, TreeOrderedFields, rightLayout, Ordered, keys, ha]

example : SemEq (merge (.obj leftLayout) (.obj rightLayout)) (.obj rightLayout) :=
  (MergeProofSupport.merge_semEq_treeOrdered _ _ layouts_semEq leftLayout_treeOrdered rightLayout_treeOrdered).1

