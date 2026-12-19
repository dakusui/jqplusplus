# Changelog

## Unreleased

### Features

- The root of a JSON++ document may be a value of any kind: an array, a string, a number, a boolean, or `null`, as well as an object ([#159](https://github.com/dakusui/jqplusplus/issues/159), [#54](https://github.com/dakusui/jqplusplus/issues/54)).
  A root that is not an object means what the same value means at any other position; it has no `$local` and no file-level `$extends` or `$includes`.
  A YAML stream may hold documents of any kind, and an explicit `null` document is the value `null`, while an empty document is still skipped.
- New builtins `reflocal` and `reflocalexpr` read the value of a local node from a value-side expression, so local nodes can hold auxiliary values that never reach the output ([#108](https://github.com/dakusui/jqplusplus/issues/108)).
  The name is looked up in the context of the file in which the expression is written, the value is evaluated once for each context, and a local node's expressions cannot use `$cur`, `$curexpr`, `parent`, or `reftag`.

### Compatibility

- **BREAKING** A YAML mapping key that is `null`, written `~`, `null`, or left empty, is an error that names its line; it was dropped together with its value.
  Quote the key (`"~": a`) to keep it as a string.
  Every other key that is not a string is read, as before, as the text it is written as: `1.50: a` is `{"1.50": "a"}`, and `yq++` emits it as `'1.50': a`.
- A file or local node pulled in by `$extends` or `$includes` whose root is not an object is still an error; the message now names it and the kind of its root.
- **BREAKING** The path of the root position is written `.`: `topathexpr([])` returns `"."` instead of `""`, `topatharray(".")` returns `[]` instead of `null`, and diagnostics name the root as `.` ([#159](https://github.com/dakusui/jqplusplus/issues/159)).
  An expression that builds a path by appending to `topathexpr(parent)` at a top-level key, such as `topathexpr(parent) + ".b"`, now yields `..b`; build the path as an array and convert it once, as in `topathexpr(parent + ["b"])`.
  The empty key is now written `[""]`, so it can no longer be mistaken for the root.
- **BREAKING** Value-side evaluation is now on demand: each position is evaluated the first time its value is needed, and the result is remembered, so results no longer depend on the order of fields or of evaluation passes ([#128](https://github.com/dakusui/jqplusplus/issues/128)).
- **BREAKING** `ref` and `refexpr` return the value their target has in the output, evaluated at the target's own position, as `reftag` already did.
  Using `ref` to reuse an object as a template, so that its expressions are evaluated where it is referenced, no longer works; use `$extends` or `$includes` instead.
- **BREAKING** The input (`.`) of every value-side expression is the document before value-side evaluation.
  Use `ref` to obtain evaluated values.
- **BREAKING** The result of an `eval:` expression is final at every depth: strings in it that start with `eval:` or `raw:` are no longer evaluated again.
  This also applies to expressions built in jq and to content read with `readfile`.
- References return copies, so two positions never share one object.
- **BREAKING** Local nodes are scoped by Pull-chain scope (Principle 6 in the design principles), so the local node a name in `$extends` or `$includes` finds no longer depends on the order files are loaded ([#141](https://github.com/dakusui/jqplusplus/issues/141)):
  - A file no longer sees a local node that only a sibling, a file pulled in at the same node, defines.
  - A file pulled in from several places is resolved once for each context, so the same name in it can find different local nodes from different places.
  - A local node and an inherited local node with the same name merge, as content does, instead of the inherited one winning.
  - A local node is found before a file with the same name.
  - A file pulled in at a nested node no longer makes its local nodes visible to names written inside that node; pull it in at the root instead.
- **BREAKING** `$local` anywhere but at the root of a file is an error; write `raw:$local` for a literal key.
- **BREAKING** `yq++` emits the output of `jq++` unchanged: keys that start with `_` are no longer removed, and `jq` is no longer required ([#146](https://github.com/dakusui/jqplusplus/issues/146)).
  Move a `_`-prefixed field that only held a value for expressions into `$local`, and read it with `reflocal`.
- **BREAKING** A YAML file or local node pulled in by `$extends` or `$includes` that holds more than one non-empty document is an error; it used to contribute its first document and drop the rest silently ([#68](https://github.com/dakusui/jqplusplus/issues/68)).
  Split such a file into one file per document, and pull in the one you need.
  Empty documents are ignored, so a trailing `---` is still fine.
  The same holds for a YAML file read with `readfile`, which used to return its first document.
- **BREAKING** A YAML file (an input, a parent, or one read with `readfile`) or local node whose only document is an explicit null (`~` or `null`) is an error, because its root is not an object; it used to count as `{}`.
  Remove the null, or leave the file empty.
- Local nodes are kept in memory instead of being written to a temporary session directory.

### Fixes

- `yq++` writes a `null` value as an explicit `null`; with Ruby it wrote a bare `---`, which `jq++` reads back as an empty document and skips ([#159](https://github.com/dakusui/jqplusplus/issues/159)).
- `jq++` evaluates every document of a multi-document YAML input, from a file or from stdin, and prints one JSON value per non-empty document, in order; it used to read only the first and drop the rest silently ([#68](https://github.com/dakusui/jqplusplus/issues/68)).
  Each document is evaluated on its own, and an error names the input and the number of the document.
- `yq++` emits one YAML document per value `jq++` prints, so a multi-document input and several file operands both work; several files used to fail with a JSON parse traceback ([#157](https://github.com/dakusui/jqplusplus/issues/157)).
- The remainder of a `raw:` value is final, so `raw:eval:...` now yields the literal string `eval:...` instead of failing.
- Circular references are reported with the chain of positions involved, for example `.a -> .b -> .a`.
- A local node that names itself in its own `$extends` or `$includes` is reported as a circular inheritance.

## v0.0.50

### Compatibility

- A direct array element whose literal value is `$super` or `$super*` is now interpreted as an array-composition marker.
  Write `raw:$super` or `raw:$super*` when either literal string must remain data.
