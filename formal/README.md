# Formal verification

The Lean toolchain is pinned in `formal/lean-toolchain`. The formal-verification
workflow compiles `MergeOracle.lean` and `MergeProofSupport.lean`, checks
`MergeProofs.lean`, then runs conformance tests against the actual Go
`internal.MergeObjects` function.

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
go test ./internal -run '^TestMergeModelConformance(Exhaustive)?$' -count=1 -v
```

The tests are opt-in for ordinary Go test runs; the formal-verification workflow
sets and validates LEAN_BIN explicitly. Go generates 3,000 input pairs from
three fixed seeds, sends them to the Lean model in one process using
newline-delimited JSON, and compares the decoded results independently with Go.
Failure reports the smallest counterexample in the generated sample (no
shrinking), with the case identifier and expected/actual values.

A second test enumerates, rather than samples, every pair of 36 small objects
(1,296 pairs): keys `a` and `b`, each absent or bound to `null`, `[1]`, `[2]`,
`{"a": [1]}` or `{"a": null, "b": [2]}`. It is certain to include left-only,
right-only, recursive and overriding members, and every `(a, a)` and `(a, {})`
pair in that space. It is not a proof for larger or other inputs.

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
presents the main public merge laws at the top; `MergeProofSupport.lean`
contains their supporting definitions, reusable lemmas, private proofs and
checked examples. Running the model does not require either proof module.

`SemEq` compares observations at every finite JSON path (object key or array
index). The observations distinguish missing paths, explicit null, atomic
values (using Lean's stored scalar equality), objects and array lengths.
Object layout and color are not observable. This is an extensional,
recursive equality on tree-ordered JSON, not equality of the raw tree representation.

The public theorems take `TreeOrderedJson` inputs: a JSON value bundled with a proof
of `TreeOrdered`, meaning that every object's search tree is in order.
`merge_idempotent` proves `SemEq (merge a a) a`.
The stronger `merge_semEq` theorem proves `SemEq (merge a b) b` when
`SemEq a b`, including
different tree layouts. `TreeOrdered` requires strictly
ordered in-order keys and recursively tree-ordered members of object values. Arrays
are opaque to merge. It is not a full red-black invariant or JSON validator;
we have not proven that parsing always establishes this premise.

`normalize` rebuilds every object's tree by inserting its members one at a
time, so its result is always `TreeOrdered` (`normalize_treeOrdered`), and it
keeps the meaning of a value that already was (`normalize_semEq`). It descends
through objects only; arrays stay opaque. `JsonEq a b` compares normalized
values, and `merge_jsonEq` states that merging any two `JsonEq` values, once
normalized, preserves their meaning. It makes no claim about merging raw,
badly ordered trees.

The proof establishes that `RBNode.insert` at an existing, retrievable key
preserves any in-order projection whose old and new projected values agree,
including through balancing rotations. For ordered trees, lookup agrees
with in-order association-list lookup. Together, these lemmas establish
semantic lookup preservation, ordering preservation and recursive tree order
for semantically equivalent replacement values. Merging a covered subtree
therefore preserves the accumulator's lookup semantics and tree order.
Lean checks examples with distinct tree layouts and distinguishes absent paths from null and different array lengths.
The addition of new keys and general-case merge behavior are checked by Go
conformance tests, not a complete formal specification proof. All merge
functions have checked termination.

Random generation is bounded (depth parameter 4, seven key candidates, a
finite atom sample); the test does not prove equivalence for all inputs.

The reserved `$super` namespace, `$super*`, error behavior, expression
evaluation, file resolution and non-object roots are outside this first
model. The test checks the default merge policy only.
