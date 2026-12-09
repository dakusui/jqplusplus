## Context

`parseYAML` in `internal/json.go` calls `yaml.Unmarshal` into a `map[string]any`. That decodes the first document of the stream only, and needs it to be a mapping. Every YAML source goes through it: an input file, standard input (which `cmd/jqplusplus/main.go` copies to a temporary file first), a parent file, and a local node whose value is the text of a document (`localSource`). An empty stream decodes to a nil map, which is printed as `{}`.

`main.go` already handles several inputs: `processNodeEntryKeys` resolves and evaluates each `NodeEntryKey` in turn, prints its value, and stops at the first error. Each input gets its own `NodePool` from `LoadAndResolveInheritances`.

`tools/bin/yq++` captures the output of `jq++` and passes all of it to one `JSON.parse` (Ruby) or `json.load` (Python), which fails on more than one value.

## Goals / Non-Goals

**Goals:**

- Every non-empty document of a YAML input becomes an input document that is resolved and evaluated like a whole input file today.
- A pulled-in YAML source with more than one non-empty document fails instead of losing documents.
- `yq++` turns a stream of JSON values into a YAML stream.
- The autotest suite can express every scenario of the delta.

**Non-Goals:**

- Roots that are not mappings (#159, with #54 and #55).
- Several values in one non-YAML input.

## Decisions

### Decision 1: Decode YAML as a list of documents

`parseYAMLDocuments(data) ([]yamlDocument, error)` reads the stream with `yaml.NewDecoder` until `io.EOF`, decoding each document into a `yaml.Node` first. A document whose node is empty (`Kind == 0`, or a `DocumentNode` with no content) is recorded as empty and keeps its number, so that error messages count documents as the user sees them. A non-empty document is decoded from its node into `map[string]any`; a failure there carries the document number.

`parseYAML`, used for pulled-in sources, calls it and applies the pulled-in rule: no non-empty document gives an empty map, one gives that map, and more than one is an error naming the source. The message names the file path, or for a `localSource` the local node, as `pullLocalNode` already does for parse errors.

Rejected: decoding straight into `map[string]any` with the decoder. An empty document then decodes to a nil map and cannot be told from `{}` written out, and a document whose root is a sequence fails before its number is known.

### Decision 2: Split the top-level input into input documents before resolving

`LoadAndResolveInheritances(baseDir, filename, searchPaths)` keeps its signature for one-document use. A new `LoadInputDocuments(baseDir, filename, searchPaths) ([]InputDocument, error)` reads the top-level file; for a YAML file it splits the stream with `parseYAMLDocuments`, and for any other format it returns the single value. An input with no non-empty document yields one input document whose value is an empty map.

Each `InputDocument` holds its number and its parsed value. `main.go` resolves and evaluates them one at a time, each with a fresh `NodePool` built by a variant of `LoadAndResolveInheritances` that takes the parsed object instead of reading the file. A fresh pool per input document gives the independence the delta requires: no cached parent, local node, or evaluation result is shared, which is what several input files already get. The cost is reading a shared parent once per input document; Kubernetes bundles are small, so this is not worth a shared cache whose keys would have to include the document.

The file-level loop detection uses the path of the input file, as now, so an input document that pulls in its own file fails as circular inheritance would, before the "more than one document" check is reached.

### Decision 3: Error messages and partial output

`processNodeEntryKeys` keeps its order and its stop-at-first-error behaviour, now over input documents. When an input file holds more than one document, the error line names `<file>: document <n>`; for a single-document input the message stays as it is today, so existing negative cases do not change.

### Decision 4: `yq++` reads a stream

`yq++` splits the output of `jq++` into values and dumps each one as a YAML document starting with `---`.

- Python: `json.JSONDecoder().raw_decode` in a loop, which is built for reading a stream of values.
- Ruby: the standard `JSON` library has no stream reader, but `jq++` prints every value with `json.MarshalIndent`, so a value starts at column 0 and only its closing bracket returns to column 0. `yq++` collects lines and, after each line that starts at column 0, tries `JSON.parse` on what it has collected; on success it emits the value and starts again. This holds for any root, so it keeps working when #54 lands.

The empty-output case (`jq++` printed nothing) still emits nothing.

Rejected: adding a compact or NUL-separated output option to `jq++` for `yq++` to split on. It adds a user-visible option to solve an internal problem; the Go rewrite of `yq++` will remove the parsing altogether.

### Decision 5: Autotest support

- `run_normal_test` and `run_negative_test` use the single file in the case directory named `input.<ext>` (`input.json` today, so existing cases are unchanged). `expected.json` may hold several values; `jq -S .` already normalises a stream, so the diff compares the streams value by value and in order.
- A `test.json` may set `"stdin": true` with `"args": ["--input", "yaml"]`, so the runner feeds `input.<ext>` on standard input and passes `args` as the operands.
- A `test.json` may set `"inputs": ["a.yaml++", "b.yaml++"]` to pass several operands in that order.
- `run_yq_test` reads the emitted YAML with `YAML.load_stream` / `yaml.safe_load_all` and prints one JSON value per document, then compares with `expected.json` as above; it honours `stdin` and `inputs` the same way.
- A negative case can also check standard output through an optional `expected.json`, for the scenario that prints the values before the failing document.

## Risks / Trade-offs

- [A parent file that today silently uses its first document starts failing] → Called out as **BREAKING** in the proposal and the changelog; the fix is to split the file, and the message names it.
- [The Ruby branch of `yq++` depends on how `jq++` indents its output] → Both live in this repository and the multi-value `yq` cases cover it; the Go rewrite of `yq++` removes the parsing altogether.
- [Partial output before an error] → Matches several input files today; a caller who needs all-or-nothing checks the exit status, as now.
