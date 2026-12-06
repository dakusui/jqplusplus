## 1. On-demand evaluator

- [ ] 1.1 Add autotest cases pinning today's position-independent behaviour that must not change: reference chains (including `templating/nested-templating/many`), references to objects, `readfile` results, `raw:` values, and produced expressions; verify they pass on the unchanged implementation
- [ ] 1.2 Introduce an evaluator in `internal/` that evaluates value-side positions on demand against an unchanged source document, caches finished positions by path, evaluates members of produced objects and arrays at their own positions, and returns deep copies; verify with unit tests for `$cur` at nested positions, members of a produced object, caching (a position referenced from two places is evaluated once, observed through a test hook), and copy independence
- [ ] 1.3 Route `ref`, `refexpr`, and `reftag` through the evaluator so that each returns its target's value evaluated at the target's position; remove `resolveComposite` and the unevaluated-object return; verify with unit tests covering a jq module function that calls `ref`
- [ ] 1.4 Replace `ProcessValueSide` in `cmd/jqplusplus/main.go` with the evaluator; verify `make test`, `make build`, and `tools/bin/autotest` pass, and that every changed expected output in existing autotest cases is a position-dependent reference listed in the change's breaking notes
- [ ] 1.5 Add autotest cases for each scenario of the requirements "Expressions are evaluated at their own position", "A reference returns the target's value", "Results do not depend on evaluation order", "Referenced values are independent copies", and "Expression input is the document before value-side evaluation"; verify each scenario maps to one case
- [ ] 1.6 Update the `ref`, `refexpr`, and `reftag` entries in `tools/etc/docs/reference/builtins.adoc` to say they return the target's value, add a template example using `$extends` instead of `ref`, and record the breaking change in `CHANGELOG.md`; verify `tools/bin/gendoc` renders the pages

## 2. Diagnostics

- [ ] 2.1 Report a circular reference with the ordered chain of positions taken from the evaluator's pending chain; verify with negative autotest cases for a two-position cycle and a cycle through `reftag`
- [ ] 2.2 Bound the re-evaluation of produced expressions at one position and report exceeding the bound as an error naming the position; verify with a negative autotest case for `{"a": "eval:string:.a"}`
- [ ] 2.3 Remove the value-side time-to-live parameter and the "entries left unevaluated" diagnostic; verify `make test`, `make build`, `tools/bin/autotest`, and `openspec validate --all --strict` pass
