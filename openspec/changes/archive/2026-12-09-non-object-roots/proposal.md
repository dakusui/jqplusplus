## Why

`jq++` rejects every input whose root is not an object: an array, a string, a number, a boolean, or `null` (#159). No JSON++ input can therefore produce such a value, so Principle 1 (every JSON value can be produced) does not hold at the root. Data that is legitimately a top-level list, such as the test files of yaml/yaml-test-suite (#54), cannot be put through `jq++` or `yq++` at all, not even unchanged. Since multi-document YAML input landed, one such document in a stream stops the whole run with an error that was left in place on purpose until the language decided what a non-object root means.

The language now decides it. JSON++ syntax already works inside arrays (`{"a": [{"b": "eval:..."}]}` is evaluated today), so a top-level array cannot simply be called plain JSON. The answer is that the root is a position like any other.

## What Changes

- A JSON++ document may have a root of any kind. A root that is not an object means exactly what the same value means at any other position: `eval:` and `raw:` strings are evaluated, objects inside a root array get node-level `$extends` and `$includes` and key-side evaluation, and other values pass through. The position of the root is the *root position*.
- Features that are keys of the root object (`$local`, file-level `$extends` and `$includes`) need a root object. A document whose root is not an object has no local nodes and no file-level inheritance, so a root expression or a root array sees no jq module or local node that such keys would bring. This follows from the evaluation pipeline and is permanent, not a gap to fill later.
- A file or local node pulled in by `$extends` or `$includes` must have an object root as written. One that does not is an error naming it and the kind of its root, as Principle 4 (same-kind merge) requires; a root `"eval:object:..."` is still a string when structural composition sees it.
- The root position is written `.`. `topathexpr([])` returns `"."` (today `""`), `topatharray(".")` returns `[]` (today `null`), and diagnostics name the root as `.`. **BREAKING** for an expression that relies on `topathexpr([])` being `""`, for example one that builds a path by string concatenation such as `topathexpr(parent) + ".b"` at a top-level key.
- An input document of a YAML stream may have a root of any kind; the placeholder error for a document that is not a mapping is removed. An explicit `null` document (`null` or `~`) is the value `null`, while an empty document is still skipped.
- `yq++` emits a `null` value as an explicit `null`, so that reading its output back with `jq++` does not mistake it for an empty document.
- The concepts documentation states the rule: Principle 1 in `design-principles.adoc`, a new "Document root" part of the evaluation pipeline in `evaluation-model.adoc` with Stages 2, 3, 6 and 7 adjusted, and the term *root position* in `terminology.adoc`.

Not part of this change:

- Any way to give a document whose root is not an object local nodes, file-level inheritance, or jq modules other than those that the objects in it pull in.
- Pulling in a file whose root is not an object, for example to splice a top-level array into another array with `$super`.
- Formats whose syntax cannot express a non-object root, such as TOML.

## Capabilities

### New Capabilities

- `expression-evaluation/document-root`: What the root of a JSON++ document may be, how a root that is not an object is evaluated, and how the root position is written.

### Modified Capabilities

- `commands/input-documents`: an input document may have a root of any kind, an explicit `null` document is `null`, a pulled-in file or local node must have an object root, and the rule that an error names the failing input document is restated with a new example, because its old example is no longer an error.
- `commands/yaml-front-end`: `yq++` emits values of every kind, `null` as an explicit `null`.

## Impact

- `internal/inheritance.go`, `internal/json.go`, `internal/eval.go`, `internal/evaluator.go`, `internal/obj.go`, `cmd/jqplusplus/main.go`: the document root is carried as a value of any kind from loading to output, instead of `map[string]any` (#55); the object-only steps run only for an object root.
- `internal/json.go` (`PathArrayToPathExpression`, `PathExpressionToPathArray`) and `internal/builtins.go`: the root position is written `.`.
- `tools/bin/yq++`: the Ruby emitter writes `null` explicitly.
- Autotest cases under `tools/etc/autotest/`; the existing negative case `inheritance/nodelevel/negative` keeps failing, with the new message.
- Documentation: the concepts pages (in this plan); `reference/builtins.adoc`, the README and `CHANGELOG.md` (in the phases).
- Answers #159, #54 and #55.
