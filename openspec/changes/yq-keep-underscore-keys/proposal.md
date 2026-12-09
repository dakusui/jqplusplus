## Why

`yq++` removes every object key that starts with `_`, at any depth, before it emits YAML, and says nothing (#146). The removal served a naming convention: `_`-prefixed keys were *holder* fields that carried values for expressions and were not meant for the output. A name cannot tell a holder from real data, so a legitimate field such as `_id` disappears, no JSON{plus}{plus} input can produce YAML that contains an `_`-prefixed key, and `jq++` and `yq++` give the same document different results. This breaks Principle 1 (Completeness and Compatibility).

Local nodes read with `reflocal` (landed with the `local-node-scope` change, #108) now give auxiliary values a home that never reaches the output, so the convention is no longer needed.

## What Changes

- **BREAKING** `yq++` emits the output of `jq++` unchanged, as YAML: keys that start with `_` are kept like any other key.
- Principle 1 in `tools/etc/docs/concepts/design-principles.adoc` states that `yq++` carries the same data as `jq++`, and that auxiliary values belong in local nodes rather than in fields marked by their names.
- The README and the changelog say how to move holder fields into `$local` and read them with `reflocal`.

Not part of this change:

- Re-implementing `yq++` in Go, or a YAML output option in `jq++`.
- An option that keeps the old removal. Users who need it can filter the output of `jq++` themselves.
- Multi-document YAML input (#68) and top-level sequences (#54), which `yq++` inherits from `jq++`.

## Capabilities

### New Capabilities

- `commands/yaml-front-end`: What `yq++` emits for a given input.

### Modified Capabilities

None.

## Impact

- `tools/bin/yq++`: the `_strip` filter goes away.
- `tools/bin/_autotest.sh`: a test type that runs `yq++`, so its output is checked by the suite for the first time; new cases under `tools/etc/autotest/yq/`.
- Documentation: Principle 1 (in this plan); the README's `yq++` section and `CHANGELOG.md` (in the phase).
- Answers #146.
