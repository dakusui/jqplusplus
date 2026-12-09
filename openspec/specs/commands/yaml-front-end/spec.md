# commands/yaml-front-end Specification

## Purpose

Defines what `yq++`, the YAML front end of `jq++`, emits: the output of `jq++`, unchanged, as YAML.

## Requirements

### Requirement: `yq++` emits the output of `jq++` unchanged as YAML

The system SHALL make `yq++` emit, as YAML, the same value that `jq++` produces for the same arguments, without adding, removing, or renaming any key or value at any depth, whatever the name of a key.

#### Scenario: Keys that start with an underscore are kept
- **GIVEN** `t.yaml++` holds `{"_id": "keep-me", "name": "svc", "meta": {"_note": "n"}}` written as YAML
- **WHEN** `yq++ t.yaml++` runs
- **THEN** it emits YAML whose value is `{"_id": "keep-me", "name": "svc", "meta": {"_note": "n"}}`

#### Scenario: An auxiliary value in a local node is used but not emitted
- **GIVEN** `t.yaml++` holds `{"$local": {"port": 8080}, "url": "eval:string:\"http://h:\" + (reflocal([\"port\"]) | tostring)"}` written as YAML
- **WHEN** `yq++ t.yaml++` runs
- **THEN** it emits YAML whose value is `{"url": "http://h:8080"}`
