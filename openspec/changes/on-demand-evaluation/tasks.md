## 1. On-demand evaluator

- [x] 1.1 Add autotest cases pinning today's behaviour that must not change: reference chains (including `templating/nested-templating/many`), references to objects whose members do not depend on their position, relative references built from `parent`, `parentof`, and `$cur`, and `raw:` values whose remainder is not an expression; verify they pass on the unchanged implementation
- [x] 1.2 Introduce an evaluator in `internal/` that evaluates value-side positions on demand against an unchanged source document, caches finished positions by path, treats expression results and `raw:` remainders as final, and copies the evaluated document once when it hands it to its caller; verify with unit tests for `$cur` at nested positions, caching (a position referenced from two places is evaluated once, observed through a test hook), final results at every depth, that using a referenced value does not change its target, and that changing the returned document does not change the evaluator's memory of finished positions
- [x] 1.3 Route `ref`, `refexpr`, and `reftag` through the evaluator so that each returns its target's value evaluated at the target's position; remove `resolveComposite` and the unevaluated-object return; verify with unit tests covering a jq module function that calls `ref`
- [x] 1.4 Replace `ProcessValueSide` in `cmd/jqplusplus/main.go` with the evaluator and remove the value-side time-to-live; verify `make test`, `make build`, and `tools/bin/autotest` pass, and that every changed expected output in existing autotest cases is one of the breaking changes listed in the proposal
- [x] 1.5 Add autotest cases for each scenario of every requirement in `specs/expression-evaluation/value-evaluation/spec.md` except circular references; verify each scenario maps to one case
- [x] 1.6 Update the `ref`, `refexpr`, `reftag`, and `readfile` entries in `tools/etc/docs/reference/builtins.adoc` to say they return final values, add a template example using `$extends` instead of `ref`, and record the breaking changes and the `raw:eval:` fix in `CHANGELOG.md`; verify `tools/bin/gendoc` renders the pages

## 2. Diagnostics

- [ ] 2.1 Report a circular reference with the ordered chain of positions taken from the evaluator's pending chain; verify with negative autotest cases for a two-position cycle and a cycle through `reftag`
- [ ] 2.2 Remove the "entries left unevaluated" diagnostic and any code left unused by the evaluator; verify `make test`, `make build`, `tools/bin/autotest`, and `openspec validate --all --strict` pass
