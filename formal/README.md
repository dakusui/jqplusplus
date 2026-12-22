# Formal verification

The Lean toolchain is pinned in `formal/lean-toolchain`. The formal-verification
workflow checks the proof files and runs the property-based conformance test
against the actual Go `internal.MergeObjects` function.

## Reproduce

With the Go version in `go.mod` and Elan installed, run from the repository root:

```sh
(cd formal && lean -DwarningAsError=true OverrideAssociativity.lean &&
  lean -DwarningAsError=true MergeOracle.lean)
export LEAN_BIN="$(cd formal && elan which lean)"
go test ./internal -run '^TestMergeModelConformance$' -count=1 -v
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
New keys are inserted with the standard tree insertion; an existing key is
updated along its search path without changing keys or colors. There is no
tree-alignment shortcut.

`SemEq` compares observations at every finite JSON path (object key or array
index). The observations distinguish missing paths, explicit null, atomic
values (using Lean's stored scalar equality), objects and array lengths.
Object layout and color are not observable. This is an extensional,
recursive equality on valid JSON, not equality of the raw tree representation.

`merge_idempotent` proves `SemEq (merge a a) a` under `WellFormedJson a`.
The stronger `merge_semEq` theorem proves `SemEq (merge a b) b` when
`SemEq a b` and `WellFormedJson b`, including different tree layouts.
The well-formedness premise requires every traversed right member to be
retrievable with the same meaning, recursively for object values. Arrays
are opaque to merge. It is not a full red-black invariant or JSON validator;
we have not proven that parsing always establishes this premise.

The proof establishes that replacing a member by a semantically equal
value preserves every lookup, and that merging a covered subtree preserves
the accumulator's lookup semantics. Lean checks examples with distinct tree
layouts and distinguishes absent paths from null and different array lengths.
The addition of new keys and general-case merge behavior are checked by Go
conformance tests, not a complete formal specification proof. All merge
functions have checked termination.

Random generation is bounded (depth parameter 4, seven key candidates, a
finite atom sample); the test does not prove equivalence for all inputs.

The reserved `$super` namespace, `$super*`, error behavior, expression
evaluation, file resolution and non-object roots are outside this first
model. The test checks the default merge policy only.
