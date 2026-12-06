## Why

Value-side evaluation runs in repeated evaluation passes, a design inherited from jq-front's bash implementation, where building a dependency graph was impractical. Combined with references that evaluate an unevaluated target at the caller's position, and with referenced objects being shared rather than copied, this makes some results depend on when an expression happens to run (#128). jq++ is written in Go, so it can evaluate on demand instead.

## What Changes

- Replace multi-pass value-side evaluation with on-demand evaluation: each position is evaluated the first time its value is needed and the result is remembered; dependencies are discovered while evaluating.
- **BREAKING** `ref` and `refexpr` return the target's value as it appears in the output, evaluated at the target's own position, instead of evaluating an unevaluated target at the caller's position. `reftag` already behaves this way. Reusing an object as a template through `ref`, so that its expressions are evaluated at the referring position, no longer works; `$extends` and `$includes` express that.
- **BREAKING** The input (`.`) of every value-side expression is the document before value-side evaluation, in every case. Today a later evaluation pass may see some values already evaluated.
- References return copies, so two positions never share one object.
- A chain of expressions that produce further expressions is evaluated at its position to any depth within a fixed limit, which is reported as an error instead of a panic; the seven-pass limit disappears.
- Circular references are reported with the chain of positions involved.
- State the order-independent evaluation principle in the concepts documentation, and define *position*, *reference*, and *on-demand evaluation*.

Key-side evaluation, which has its own pass loop, is unchanged by this change.

## Capabilities

### New Capabilities

- `expression-evaluation/value-evaluation`: How value-side `eval:` expressions are evaluated: their position, their input, what a reference returns, order independence, re-evaluation of expression results, and circular-reference diagnostics.

### Modified Capabilities

None.

## Impact

- `internal/eval.go` (`ProcessValueSide`, `evaluateString`) and `internal/builtins.go` (`ref`, `refexpr`, `reftag`, `resolveRef`).
- Autotest cases that reference position-dependent targets or rely on a later pass; new cases for every scenario in the delta.
- Documentation: the builtins reference for `ref`, `refexpr`, and `reftag`, the evaluation model, design principles, terminology, and the changelog.
- Prerequisite for #108, whose local definitions would be evaluated at the position where they are used.
