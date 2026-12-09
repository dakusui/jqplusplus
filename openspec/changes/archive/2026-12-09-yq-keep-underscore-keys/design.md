## Context

`tools/bin/yq++` is a bash wrapper: it runs `jq++`, pipes the JSON through a recursive `jq` filter (`_strip`) that drops object keys starting with `_`, and converts the result to YAML with ruby or python3. Nothing in the autotest suite runs `yq++` today.

## Goals / Non-Goals

**Goals:** `yq++` emits exactly the data `jq++` produces; the suite checks `yq++` output.

**Non-Goals:** a Go re-implementation of `yq++`; changing how YAML is emitted (key order, styles, the leading `---`); a compatibility option.

## Decisions

### 1. Remove the filter, keep the pipeline

Delete `_strip` and pipe the `jq++` output straight into the YAML emitter. `jq` stops being a runtime dependency of `yq++` once nothing else in the script calls it; the `command -v jq` check and the README's requirement line go with it.

### 2. Test `yq++` by reading its output back

Add an autotest `testType` (`yq`) that runs `tools/bin/yq++` on the case's input file, with the directory of the `jq++` under test first on `PATH`, reads the emitted YAML back with a plain YAML parser (ruby, or python3 with PyYAML), and diffs the JSON against `expected.json` as `normal` cases do. Comparing values rather than YAML text keeps the cases independent of which emitter a machine has and of its formatting. The output is not read back with `jq++`, which would evaluate `eval:`, `raw:`, and reserved keywords that are data in the output.

Cases live in `tools/etc/autotest/yq/`, one per scenario, with the input as `input.yaml++` so the YAML path is exercised.

## Risks / Trade-offs

- **Silent change for holder users.** Documents that relied on the convention will now emit their `_` fields, with no error. Mitigation: a **BREAKING** changelog entry and a README note showing the move to `$local` and `reflocal`.
- **CI needs a YAML emitter.** The GitHub-hosted Ubuntu and macOS runners ship ruby; the autotest job does not run on Windows. If a runner lacks both ruby and python3 with PyYAML, `yq` cases fail loudly rather than being skipped.

## Rejected Alternatives

- **An opt-in flag (`--strip-underscore`) or a configurable prefix.** Keeps a name-based convention that cannot tell holders from data, which is the problem; anyone who wants the old result can filter the output of `jq++` with `jq` before converting it.
- **Warning when `_` keys appear.** Legitimate `_` keys would produce noise forever.
