## Why

A YAML stream can hold several documents separated by `---`. `jq++` reads only the first and drops the rest without a word (#68), whether the stream comes from a file or from standard input. Kubernetes bundles are the main case: a `Deployment`, a `Service`, and a `ServiceAccount` in one file is idiomatic, and it is what `kustomize build` and `helm template` print. Such a file cannot be processed as it is, and a check such as `diff <(jq++ original.yml) <(jq++ refactored.yaml++)` compares only the first resource and can report a match while the others were never looked at.

`yq++` inherits the loss, and it fails outright whenever `jq++` prints more than one value: given several file operands, which its usage line accepts, it prints a Ruby or Python JSON parse traceback instead of YAML (#157).

## What Changes

- `jq++` evaluates every input document of a YAML input, from a file or from standard input, and prints one JSON value per input document, in order. This is the shape it already uses for several input files, so the output of `jq++` is always a stream of JSON values.
- Each input document is evaluated on its own: it is a separate JSON{plus}{plus} document whose `$local`, `$extends`, `$includes`, and references see nothing of its siblings in the same stream.
- Empty documents, such as the one after a trailing `---` or one holding only comments, are skipped. A YAML input with no non-empty document is still one empty object, `{}`, as today.
- An error in an input document names the input and the number of the document. As with several files today, the values of the input documents before it have been printed and `jq++` exits non-zero.
- A file or a local node pulled in by `$extends` or `$includes` must hold at most one non-empty document; one with more is an error, where today all but the first are dropped silently. **BREAKING** for a parent that relied on that.
- `yq++` emits one YAML document per value `jq++` prints, so a multi-document input and several file operands both work.
- The concepts documentation states the rule: the "Parse" and "Output" stages of the evaluation pipeline in `evaluation-model.adoc`, Principle 2 in `design-principles.adoc`, the "YAML?" section of `overview.adoc`, and the term *input document* in `terminology.adoc`.

Not part of this change:

- Roots that are not mappings (#159, with #54 and #55). What such a root means in JSON++ is not decided, so each input document must still be a mapping; a sequence or a scalar fails as it does today, now with the number of the document in the message, instead of being given a meaning ahead of that decision.
- Several values in one JSON, JSON5, TOML, or HOCON input. Only YAML has documents.
- Letting an input document pull in a sibling document of the same stream.
- Re-implementing `yq++` in Go, or a YAML output option in `jq++`.

## Capabilities

### New Capabilities

- `commands/input-documents`: How `jq++` splits an input into input documents, evaluates them, and prints their values.

### Modified Capabilities

- `commands/yaml-front-end`: `yq++` emits every value `jq++` prints, one YAML document per value.

## Impact

- `internal/json.go`: YAML is decoded as a stream of documents instead of one mapping.
- `internal/inheritance.go` and `cmd/jqplusplus/main.go`: the top-level input is split into input documents, each resolved and evaluated with its own node pool; a pulled-in file or local node with several documents is an error.
- `tools/bin/yq++`: reads a stream of JSON values and emits a YAML stream.
- `tools/bin/_autotest.sh`: the `normal` and `negative` test types accept an input named `input.<ext>` and an expected stream of values; the `yq` test type reads a YAML stream back and takes its operands or standard input from `test.json`. New cases under `tools/etc/autotest/`.
- Documentation: the concepts pages (in this plan); the README's `yq++` section and `CHANGELOG.md` (in the phases).
- Answers #68 and #157.
