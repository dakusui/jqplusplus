## Why

Value-side evaluation runs in repeated evaluation passes, a design inherited from jq-front's bash implementation, where building a dependency graph was impractical. Combined with references that evaluate an unevaluated target at the caller's position, and with referenced objects being shared rather than copied, this makes some results depend on when an expression happens to run (#128). jq++ is written in Go, so it can evaluate on demand instead.

## What Changes

- Replace multi-pass value-side evaluation with on-demand evaluation: each position is evaluated the first time its value is needed and the result is remembered; dependencies are discovered while evaluating.
- **BREAKING** `ref` and `refexpr` return the target's value as it appears in the output, evaluated at the target's own position, instead of evaluating an unevaluated target at the caller's position. `reftag` already behaves this way. Reusing an object as a template through `ref`, so that its expressions are evaluated at the referring position, no longer works; `$extends` and `$includes` express that.
- **BREAKING** The input (`.`) of every value-side expression is the document before value-side evaluation, in every case. Today a later evaluation pass may see some values already evaluated.
- A referenced value equals its target, and an expression that uses it cannot change the target or any other position.
- **BREAKING** The result of an `eval:` expression is final at every depth: a string in it that starts with `eval:` or `raw:` is no longer evaluated again. Expressions that generate expressions, and templates brought in by `readfile` or built in jq, stop being evaluated where they land; data obtained by a reference stays data. The seven-pass limit disappears.
- The remainder of a `raw:` value is final. This fixes the `raw:eval:` escape for values, which today fails because a later pass evaluates the unescaped string.
- Circular references are reported with the chain of positions involved.
- State the order-independent evaluation principle in the concepts documentation, and define *position*, *reference*, and *on-demand evaluation*.

Key-side evaluation, which has its own pass loop, is unchanged by this change.

## Capabilities

### New Capabilities

- `expression-evaluation/value-evaluation`: How value-side `eval:` expressions are evaluated: their position, their input, what a reference returns, order independence, the finality of expression results and escaped values, and circular-reference diagnostics.

### Modified Capabilities

None.

## Impact

- `internal/eval.go` (`ProcessValueSide`, `evaluateString`) and `internal/builtins.go` (`ref`, `refexpr`, `reftag`, `resolveRef`).
- Autotest cases that reference position-dependent targets, rely on a later pass, or use `raw:` values; new cases for every scenario in the delta.
- Documentation: the builtins reference for `ref`, `refexpr`, and `reftag`, the evaluation model, design principles, terminology, and the changelog.
- Prerequisite for #108, whose local definitions would be evaluated at the position where they are used.
