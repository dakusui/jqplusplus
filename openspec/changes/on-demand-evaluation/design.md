## Context

See `proposal.md` for the motivation and #128 for the reproductions. The rules are in `specs/expression-evaluation/value-evaluation/spec.md`, and the principle behind them is Principle 5 in `tools/etc/docs/concepts/design-principles.adoc`.

Today `ProcessValueSide` (`internal/eval.go`) deep-copies the object, collects every string starting with `eval:` or `raw:`, evaluates each against that snapshot with `evaluateString`, writes all results back with `PutAtPath`, and recurses with a time-to-live of 7. `ref` and `refexpr` call `resolveRef` (`internal/builtins.go`), which:

- evaluates a string target with the **caller's** path (`currentPath`), and
- returns an object or array target as is, without copying it, so the caller and the target can end up as one Go map.

`reftag` calls `resolveRef` with `resolveComposite=true`, which evaluates the target at its own path through `resolveReferencedValue`. A `visited` map threaded through these calls detects circular references.

## Goals / Non-Goals

**Goals:**

- Evaluate each value-side position at most once, on demand, and reuse the result.
- Make `ref`, `refexpr`, and `reftag` share one resolution path that returns the target's value.
- Never let two positions share a mutable value.
- Report circular references with the chain of positions.

**Non-Goals:**

- Key-side evaluation (`ProcessKeySide`) keeps its own pass loop.
- Static analysis of jq programs to find dependencies in advance.
- Any change to structural composition.

## Decisions

### 1. Discover dependencies while evaluating

`ref(["svc", $name])`, `refexpr("." + $x)`, `reftag`, and jq module functions compute their targets at run time, so a dependency graph cannot be built before evaluation without analysing jq programs. The evaluator therefore discovers it: evaluating a position may ask for the value of another position, which is evaluated then.

```text
type evaluator struct {
    source  map[string]any        // the document before value-side evaluation; never mutated
    values  map[pathKey]any       // finished positions
    pending []pathKey             // positions being evaluated, in order (the current chain)
}

valueAt(p):
    if p in values:   return deepCopy(values[p])
    if p in pending:  error circular(pending from p .. end, p)
    push p
    v := value at p in source
    switch:
      v is a string with "raw:":   v = v without the prefix          // final
      v is a string with "eval:":  v = runExpression(v, at p, input = source)
                                   // ref/refexpr/reftag call valueAt; the result is final
      v is an object or array:     for each member m: v[m] = valueAt(p + [m])
    values[p] = v
    pop p
    return deepCopy(v)

result := valueAt([])   // the whole document
```

**Alternative: keep passes but give references the original expression.** This would keep `ref` evaluating at the caller's position, as a macro, and only remove the dependence on pass order. Rejected: it makes `ref(["y"])` differ from `.y`, keeps two ways to reuse a structure (`ref` and `$extends`), and other lazily evaluated configuration languages (Jsonnet, Pkl, Nix) treat a reference as a value.

**Alternative: reject position-dependent targets reached by a reference.** Considered as a conservative step that defers the choice. Rejected because on-demand evaluation removes the ambiguity rather than forbidding it.

### 2. Expression results are final

Positions come only from the source document. A result is never scanned for `eval:` or `raw:` strings, at any depth, so a value obtained by a reference stays data even when it is an escaped expression (`raw:eval:...` in the target). Any rule that re-evaluated results would break `ref(["a"]) == .a` for such targets, because a result does not record whether a string in it came from data or was built as code.

**Alternative: re-evaluate string results but not members of object results, or the reverse.** Rejected: an object result can contain escaped data just as a string result can, so either variant breaks the same equality one level down.

### 3. The expression input is the unchanged source

Every expression receives `source` as `.`, the document after key-side evaluation and before value-side evaluation. Feeding a partially evaluated document would make `.` depend on evaluation order, which Principle 5 rules out. Expressions that need evaluated values use references.

### 4. Copy on read

`valueAt` returns a deep copy, and `resolveRef` no longer returns a map or slice from the document. This removes the aliasing behind case 2 of #128.

### 5. One resolution path for all references

`ref`, `refexpr`, and `reftag` all end in `valueAt(target)`. `reftag` keeps its upward search to choose the target. `resolveReferencedValue` and the `resolveComposite` flag become unnecessary, and the `visited` map is replaced by the evaluator's `pending` chain.

## Risks / Trade-offs

- **Template use of `ref` changes meaning.** An object reached through `ref` keeps its members' values from the target position. → Mark it **BREAKING** in the changelog, show the `$extends` equivalent, and characterize existing autotest cases before the change so every difference is deliberate.
- **Generated expressions stop being evaluated.** An expression that returns `eval:` text, or `readfile` of a file containing expressions, now yields that text. → No autotest case relies on it; mark it **BREAKING** in the changelog.
- **Deep recursion.** A long reference chain recurses through `valueAt`. → The existing 26-level chain case (`templating/nested-templating/many`) stays in the suite; Go's growable stacks make depth a minor concern.
- **Cost of copying.** Deep copies on every read add allocation. → Configuration documents are small; correctness wins. Revisit only if the benchmark cases regress noticeably.
- **jq module functions calling `ref`.** They reach the evaluator through the function closures created per expression. → Unit tests cover a module function that references a position-dependent target.

## Migration Plan

No data migration. Under the pre-1.0 compatibility policy the behaviour change is documented in the changelog and the builtins reference; no compatibility mode is provided.
