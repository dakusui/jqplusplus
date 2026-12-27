## Why

A YAML mapping key may be a number, a boolean, a timestamp, `null`, a binary value, or even a sequence or a mapping, but a JSON object key is always a string. `jq++` already turns such keys into strings when it reads YAML, but no specification says how, so users cannot rely on it, and one case loses data: a key that is `null` (`~: a`) is dropped together with its value, without a word. That breaks the promise of Principle 2 (JSON Data-Model Compatibility) and the `yq++` promise to add, drop, or rename nothing: the value is gone before `yq++` ever sees it.

## What Changes

- The input-documents specification states how every mapping key of a YAML input becomes a JSON string: a scalar key becomes the text it is written as (`1.50` stays `"1.50"`, `0x1F` stays `"0x1F"`), a `!!binary` key becomes the text it encodes, and an alias used as a key becomes the text of the scalar it refers to.
- **BREAKING** A `null` key, written `~`, `null`, or left empty, is an error that names its line, as a sequence or mapping used as a key already is. Today such a key is dropped with its value.
- Two keys of one mapping that read as the same string, such as `1` and `"1"`, are an error, as they already are today; this is now specified.
- The yaml-front-end specification shows the visible effect: `1: a` is emitted by `yq++` as `'1': a`.
- Principle 2 in `tools/etc/docs/concepts/design-principles.adoc`, and Stage 1 in `evaluation-model.adoc`, state that a YAML construct with no counterpart in the JSON data model is either carried over without loss or rejected, never dropped.

Not part of this change:

- Keeping the type of a non-string key, for example through an option or a type tag in the output. JSON has no such key.
- Normalising the spelling of a key (`1.50` to `1.5`, `0x1F` to `31`).
- Non-string keys in other input formats: JSON, JSON5, TOML, and HOCON keys are always strings.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `commands/input-documents`: how the keys of a YAML input are read.
- `commands/yaml-front-end`: a scenario showing a non-string key emitted as a quoted string.

## Impact

- `internal/json.go`: `stringYAMLKey` reports a `null` key as an error instead of dropping it; the unit test in `internal/yamldocs_test.go` that expects the drop changes.
- `tools/etc/autotest/input-documents/` and `tools/etc/autotest/yq/`: new cases for the scenarios.
- Documentation: the concepts documentation (in this plan); `CHANGELOG.md` (in the phase).
