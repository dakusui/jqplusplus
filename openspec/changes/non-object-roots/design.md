## Context

See proposal.md for the motivation; the language rule is in `tools/etc/docs/concepts/evaluation-model.adoc` ("Document root") and the requirements are in the delta.

Today the object root is assumed along the whole path from loading to output (#55):

- Loading: `ReadFileAsJSONObject` rejects any other root, and `parseYAMLDocuments` rejects a YAML document whose root is not a mapping.
- Resolution: the file that is run goes through `NodePool.readEntry` → `resolveFile` → `resolveContent` → `resolveDocument`, the same route as a file pulled in by `$extends` or `$includes`. `resolvedFile.obj`, `NodeEntryValue.Obj`, `finishEntry`, `expandNodeLevelInheritances` and `Paths` all take `map[string]any`.
- Evaluation: `ProcessKeySide` and `NewEvaluator`/`Evaluate` take and return `map[string]any`. The evaluator itself already starts at position `[]` and handles arrays and scalars at every position.
- Output: `cmd/jqplusplus/main.go` marshals the map.

Below the root, arrays and scalars are already handled everywhere: node-level inheritance, key-side evaluation and value-side evaluation all reach into arrays.

## Goals / Non-Goals

**Goals:**

- Carry the document root as a value of any kind from loading to output, with the object-only steps applied only to an object root.
- Keep a single route for files that are pulled in, which still requires an object root.
- Make the root position's path expression `.` in one place, so that `$curexpr`, `topathexpr` and diagnostics follow.

**Non-Goals:**

- Changing how arrays and scalars below the root are processed.
- Any change to TOML or HOCON decoding: their decoders produce an object, and this change does not inspect whether they could produce anything else.

## Decisions

### Decision 1: Split the run entry from the pull entry

The file that is run, or each input document of a YAML stream, gets its own entry, `resolveRoot`, instead of going through `readEntry`. It reads the root as a value of any kind (`ReadFileAsJSONElement`, or the decoded YAML document):

```
resolveRoot(value)
  |
  +-- object  --> resolveDocument, as today (take $local out, file-level
  |               inheritance, scope, node-level inheritance)
  |
  +-- other   --> node-level inheritance over the value, in an empty context
                  (no $local, no file-level inheritance, no jq module
                  of its own; modules pulled in below it are kept)
```

`readEntry`, used for every pulled-in name, keeps requiring an object root; its error now names the file or local node and the kind of the root (Decision 3).

*Alternative rejected:* wrap a non-object root as `{"$root": R}`, run the existing object pipeline, and unwrap at output. It needs no type changes, but every path seen by users would carry the extra segment: `$cur`, `$curexpr`, `parent`, `ref` paths, and every diagnostic. Hiding it means rewriting paths at every boundary, which is where the wrapper would leak. The requirement that the root is a position like any other is easier to meet by not inventing a hidden one.

### Decision 2: Widen the document types to `any` (#55)

The root of an input document is carried as a new `Document` (`Value any` and its jq modules), returned by `LoadAndResolveInheritances` and `InputDocument.Resolve`; `finishEntry` becomes `finishDocument` over it. `NodeEntryValue` and `resolvedFile` keep `map[string]any`, because what they hold is always a pulled-in object or an object root. Node-level inheritance gets `expandNodeLevelInheritancesIn`, which works on a value of any kind, and `Paths`, `ProcessKeySide` and `Evaluator` take and return `any`.

Node-level inheritance today scans the object for nested objects holding `$extends` or `$includes`, outermost first. Over a root array, the scan is the same with the root itself never a candidate: its elements at depth 1 are the outermost nodes.

This is done first, as a phase that changes no behaviour: non-object roots are still rejected at the entry, so every existing test must pass unchanged.

### Decision 3: The error for a pulled-in root that is not an object

`ReadFileAsJSONObject` and `pullLocalNode` report, for example:

```
cannot pull in arr.json++: its root is an array, but only an object can be pulled in: at '.a'
cannot pull in local node "INT": its root is an atom (number), ...
```

The kind names follow the terminology (*object*, *array*, *atom*), with the JSON type of an atom in parentheses. The check is on the value as read, before any expression is evaluated, which is already the case today. The existing negative autotest `inheritance/nodelevel/negative` matches `expected JSON object`; its expected text is updated to the new wording.

### Decision 4: The root path expression

`PathArrayToPathExpression([])` returns `"."`, and `PathExpressionToPathArray` returns `[]` for both `"."` and `""`, so `refexpr("")` keeps working. `toPathExpression`, which every diagnostic uses, and `$curexpr` follow without further change. A non-empty path keeps its current form (`.a`, not `..a`).

### Decision 5: YAML documents of any kind

`yamlDocument.Value` becomes `any`, and the mapping check in `parseYAMLDocuments` goes away. `isEmptyYAMLDocument` already tells an empty document from an explicit `null` or `~`, so an explicit null becomes an input document whose value is `nil`.

### Decision 6: `yq++` writes `null` explicitly

The Ruby branch of `tools/bin/yq++` prints `YAML.dump(nil)`, which is `---` followed by an empty line; read back by `jq++`, that is an empty document and is skipped. The Ruby branch writes `--- null` for a `nil` value instead. The Python branch already writes `--- null`.

## Risks / Trade-offs

- [The type change touches most of `internal/`] → it is a phase of its own with no behaviour change, checked by the full unit and autotest suites before any new behaviour is added.
- [Code that type-asserts `map[string]any` on the root panics on a non-object root] → the phase that accepts non-object roots adds an autotest for each kind at the root (array, string, number, boolean, null), so every assertion on the route is exercised.
- [`topathexpr([])` changes from `""` to `"."`] → **BREAKING** for string-built paths; recorded in `CHANGELOG.md` with the migration (build paths as arrays, or use `topathexpr` on the whole path).
- [Error messages for pulled-in roots change] → only the wording; the cases that fail are the same.

## Migration Plan

No configuration that works today changes its output, except an expression that relies on `topathexpr([])` being `""`. Inputs that failed because their root was not an object now succeed.
