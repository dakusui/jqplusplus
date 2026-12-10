# commands/yaml-front-end Specification

## Purpose

Defines what `yq++`, the YAML front end of `jq++`, emits: the output of `jq++`, unchanged, as YAML.

## Requirements

### Requirement: `yq++` emits the output of `jq++` unchanged as YAML

The system SHALL make `yq++` emit, as YAML, the same values that `jq++` produces for the same arguments, one YAML document per value in the same order, without adding, removing, or renaming any key or value at any depth, whatever the name of a key.

#### Scenario: Keys that start with an underscore are kept
- **GIVEN** `t.yaml++` holds `{"_id": "keep-me", "name": "svc", "meta": {"_note": "n"}}` written as YAML
- **WHEN** `yq++ t.yaml++` runs
- **THEN** it emits YAML whose value is `{"_id": "keep-me", "name": "svc", "meta": {"_note": "n"}}`

#### Scenario: An auxiliary value in a local node is used but not emitted
- **GIVEN** `t.yaml++` holds `{"$local": {"port": 8080}, "url": "eval:string:\"http://h:\" + (reflocal([\"port\"]) | tostring)"}` written as YAML
- **WHEN** `yq++ t.yaml++` runs
- **THEN** it emits YAML whose value is `{"url": "http://h:8080"}`

#### Scenario: A multi-document input
- **GIVEN** `m.yaml++` holds the documents `{"a": 1}`, `{"b": 2}`, and `{"c": 3}` separated by `---`
- **WHEN** `yq++ m.yaml++` runs
- **THEN** it emits a YAML stream of three documents whose values are `{"a": 1}`, `{"b": 2}`, and `{"c": 3}`, in that order

#### Scenario: Several file operands
- **GIVEN** `a.yaml++` holds `{"a": 1}` and `b.yaml++` holds `{"b": 2}`
- **WHEN** `yq++ a.yaml++ b.yaml++` runs
- **THEN** it emits a YAML stream of two documents whose values are `{"a": 1}` and `{"b": 2}`, in that order, and exits with status 0

#### Scenario: Several documents from standard input
- **GIVEN** standard input holds the documents `{"a": 1}` and `{"b": 2}` separated by `---`
- **WHEN** `yq++` runs with no file operand
- **THEN** it emits a YAML stream of two documents whose values are `{"a": 1}` and `{"b": 2}`, in that order

#### Scenario: Documents whose roots are not mappings
- **GIVEN** `k.yaml++` holds the documents `[1, 2]`, `"text"`, `42`, and `~`, separated by `---`
- **WHEN** `yq++ k.yaml++` runs
- **THEN** it emits a YAML stream of four documents whose values are `[1, 2]`, `"text"`, `42`, and `null`, in that order

#### Scenario: A null value is emitted as an explicit null
- **GIVEN** `z.yaml++` holds the single document `~`
- **WHEN** `yq++ z.yaml++` runs and its output is given to `jq++` as a YAML input
- **THEN** `jq++` prints the single JSON value `null`, not `{}`

#### Scenario: A key that is not a string in the input is emitted as a quoted string
- **GIVEN** `n.yaml++` holds `1: a`, `true: b`, and `1.50: c`
- **WHEN** `yq++ n.yaml++` runs
- **THEN** it emits YAML whose value is `{"1": "a", "true": "b", "1.50": "c"}`, with every key quoted, such as `'1': a`, so that a YAML reader reads `1.50` back as the string `"1.50"`, not the number 1.5
