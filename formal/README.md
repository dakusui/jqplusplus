# Formal verification

The Lean toolchain is pinned in `formal/lean-toolchain`. The formal-verification
workflow compiles `MergeOracle.lean` and `MergeProofSupport.lean`, checks
`MergeProofs.lean`, then runs conformance and theorem-derived property tests
against the actual Go `internal.MergeObjects` function.

## Reproduce

With the Go version in `go.mod` and Elan installed, run from the repository root:

```sh
(
  cd formal
  proof_dir="$(mktemp -d)"
  trap 'rm -rf "$proof_dir"' EXIT
  lean -DwarningAsError=true OverrideAssociativity.lean &&
    lean -DwarningAsError=true -o "$proof_dir/MergeOracle.olean" MergeOracle.lean &&
    LEAN_PATH="$proof_dir" lean -DwarningAsError=true -o "$proof_dir/MergeProofSupport.olean" MergeProofSupport.lean &&
    LEAN_PATH="$proof_dir" lean -DwarningAsError=true MergeProofs.lean
)
export LEAN_BIN="$(cd formal && elan which lean)"
go test ./internal -run '^TestMerge(ModelConformance|TheoremProperties) -count=1 -v
```

The test is opt-in for ordinary Go test runs; the formal-verification workflow
sets and validates LEAN_BIN explicitly. Go generates 3,000 input pairs from
three fixed seeds, sends them to the Lean model in one process using
newline-delimited JSON, and compares the decoded results independently with Go.
Failure reports the smallest counterexample in the generated sample (no
shrinking), with seed, case index and expected/actual values.

The following optional experiment repeats the test with three independent
mutations of the Go implementation (left precedence, shallow merge,
and skipped array replacement) in a disposable copy:

```sh
python3 formal/run_merge_mutations.py
```

The script expects the original source patterns to match; it will fail if a
future implementation changes them, and it never edits the checkout.

## Direct theorem-derived property tests

`MergeProofs.lean` contains the human-readable public theorem statements and
the list `goPropertyTheorems` selecting those portable to Go. The Lean
metaprogram `ExportMergeProperties.lean` reads the elaborated types of those
theorems from Lean's environment, including data binders, assumptions and
conclusions. It exports a small JSON expression tree; unsupported expressions
and binder types fail explicitly. There is no handwritten copy of the
individual property formulas in Go.

`TestMergeTheoremProperties` compiles and imports the proven theorems, then
interprets the exported expressions. Every `merge` application invokes the
actual Go `MergeObjects`, not the Lean oracle. The interpreter maps `SemEq`
to equality of normalized finite JSON data (objects as maps, arrays in
order). `WellFormedJson` is projected to the valid JSON domain in Go: map
keys are unique and Go does not expose Lean's tree ordering. This is a
representation-specific interpretation for the generated marker-free
objects, not a proof of parser validity or equivalence of arbitrary Lean
JSON values. The structural empty-right identity and recursive tree
validity theorems remain Lean-only; the semantic empty-right corollary is
exported instead.

For every selected theorem, three fixed seeds generate 1,000 trials each,
with both correlated and independent assignments for multiple data
parameters. All data bindings are generated object roots (including nested
arrays and scalars); assumptions are checked before evaluating the
conclusion. At least 3,000 non-vacuous trials and an actual Go merge call in
every checked conclusion are required per theorem. Failures include the
theorem name, seed, index and concrete bindings. Unsupported expression
shapes are rejected. The same three portable laws may hold even for
incorrect merge implementations (e.g. left-wins), so this test complements,
rather than replaces, the independent Go/Lean conformance test.

## Scope and guarantees

`MergeOracle.lean` defines ordinary recursive object merge. Null is distinct
from a missing key; arrays without composition markers are opaque replacement
values. The empty-right-object identity and idempotence proofs use exactly the
same merge function as the executable oracle, directly on two `Lean.Json`
values. Missing right members are preserved because object traversal visits
only existing right members; explicit JSON null is a replacement value.
There is no separate value model, conversion step or global key universe.

Lean JSON objects use red-black trees; propositional equality includes their
shape and colors. The executable merge now uses just one member traversal.
All keys are inserted or replaced directly by `RBNode.insert`. There is no
tree-alignment shortcut or custom replacement operation. `MergeProofs.lean`
presents the main public merge laws at the top; `MergeProofSupport.lean`
contains their supporting definitions, reusable lemmas, private proofs and
checked examples. Running the model does not require either proof module.

`SemEq` compares observations at every finite JSON path (object key or array
index). The observations distinguish missing paths, explicit null, atomic
values (using Lean's stored scalar equality), objects and array lengths.
Object layout and color are not observable. This is an extensional,
recursive equality on valid JSON, not equality of the raw tree representation.

`merge_idempotent` proves `SemEq (merge a a) a` under `WellFormedJson a`.
The stronger `merge_semEq` theorem proves `SemEq (merge a b) b` when
`SemEq a b` and both `WellFormedJson a` and `WellFormedJson b`, including
different tree layouts. The well-formedness premise requires strictly
ordered in-order keys and recursively valid members of object values. Arrays
are opaque to merge. It is not a full red-black invariant or JSON validator;
we have not proven that parsing always establishes this premise.

The proof establishes that `RBNode.insert` at an existing, retrievable key
preserves any in-order projection whose old and new projected values agree,
including through balancing rotations. For ordered trees, lookup agrees
with in-order association-list lookup. Together, these lemmas establish
semantic lookup preservation, ordering preservation and recursive validity
for semantically equivalent replacement values. Merging a covered subtree
therefore preserves the accumulator's lookup semantics and well-formedness.
Lean checks examples with distinct tree layouts and distinguishes absent paths from null and different array lengths.
The addition of new keys and general-case merge behavior are checked by Go
conformance tests, not a complete formal specification proof. All merge
functions have checked termination.

Random generation is bounded (depth parameter 4, seven key candidates, a
finite atom sample); the test does not prove equivalence for all inputs.

The reserved `$super` namespace, `$super*`, error behavior, expression
evaluation, file resolution and non-object roots are outside this first
model. The test checks the default merge policy only.
 -count=1 -v
```

The test is opt-in for ordinary Go test runs; the formal-verification workflow
sets and validates LEAN_BIN explicitly. Go generates 3,000 input pairs from
three fixed seeds, sends them to the Lean model in one process using
newline-delimited JSON, and compares the decoded results independently with Go.
Failure reports the smallest counterexample in the generated sample (no
shrinking), with seed, case index and expected/actual values.

The following optional experiment repeats the test with three independent
mutations of the Go implementation (left precedence, shallow merge,
and skipped array replacement) in a disposable copy:

```sh
python3 formal/run_merge_mutations.py
```

The script expects the original source patterns to match; it will fail if a
future implementation changes them, and it never edits the checkout.

## Scope and guarantees

`MergeOracle.lean` defines ordinary recursive object merge. Null is distinct
from a missing key; arrays without composition markers are opaque replacement
values. The empty-right-object identity and idempotence proofs use exactly the
same merge function as the executable oracle, directly on two `Lean.Json`
values. Missing right members are preserved because object traversal visits
only existing right members; explicit JSON null is a replacement value.
There is no separate value model, conversion step or global key universe.

Lean JSON objects use red-black trees; propositional equality includes their
shape and colors. The executable merge now uses just one member traversal.
All keys are inserted or replaced directly by `RBNode.insert`. There is no
tree-alignment shortcut or custom replacement operation. `MergeProofs.lean`
imports the executable model and contains all supporting proofs and checked
examples; running the model does not require loading the proof module.

`SemEq` compares observations at every finite JSON path (object key or array
index). The observations distinguish missing paths, explicit null, atomic
values (using Lean's stored scalar equality), objects and array lengths.
Object layout and color are not observable. This is an extensional,
recursive equality on valid JSON, not equality of the raw tree representation.

`merge_idempotent` proves `SemEq (merge a a) a` under `WellFormedJson a`.
The stronger `merge_semEq` theorem proves `SemEq (merge a b) b` when
`SemEq a b` and both `WellFormedJson a` and `WellFormedJson b`, including
different tree layouts. The well-formedness premise requires strictly
ordered in-order keys and recursively valid members of object values. Arrays
are opaque to merge. It is not a full red-black invariant or JSON validator;
we have not proven that parsing always establishes this premise.

The proof establishes that `RBNode.insert` at an existing, retrievable key
preserves any in-order projection whose old and new projected values agree,
including through balancing rotations. For ordered trees, lookup agrees
with in-order association-list lookup. Together, these lemmas establish
semantic lookup preservation, ordering preservation and recursive validity
for semantically equivalent replacement values. Merging a covered subtree
therefore preserves the accumulator's lookup semantics and well-formedness.
Lean checks examples with distinct tree layouts and distinguishes absent paths from null and different array lengths.
The addition of new keys and general-case merge behavior are checked by Go
conformance tests, not a complete formal specification proof. All merge
functions have checked termination.

Random generation is bounded (depth parameter 4, seven key candidates, a
finite atom sample); the test does not prove equivalence for all inputs.

The reserved `$super` namespace, `$super*`, error behavior, expression
evaluation, file resolution and non-object roots are outside this first
model. The test checks the default merge policy only.
