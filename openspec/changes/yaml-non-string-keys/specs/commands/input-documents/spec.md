## ADDED Requirements

### Requirement: Every key of a YAML mapping is read as a string

The system SHALL read every key of every mapping in a YAML input or a pulled-in YAML file, at any depth, as a JSON string: a scalar key that is not `null` as the text it is written as, without normalising it; a key tagged `!!binary` as the text it encodes; and an alias used as a key as the text of the scalar it refers to, while that scalar keeps its own type where it appears as a value.

#### Scenario: Scalar keys keep the text they are written as
- **GIVEN** `k.yaml++` holds the mapping `1: a`, `1.50: b`, `0x1F: c`, `true: d`, `2026-12-09: e`, `n: {2: f}` written as YAML
- **WHEN** `jq++ k.yaml++` runs
- **THEN** it prints `{"1": "a", "1.50": "b", "0x1F": "c", "true": "d", "2026-12-09": "e", "n": {"2": "f"}}` and exits with status 0

#### Scenario: A binary key becomes the text it encodes
- **GIVEN** `b.yaml++` holds a mapping whose only key is `!!binary aGVsbG8=` and whose value is `x`
- **WHEN** `jq++ b.yaml++` runs
- **THEN** it prints `{"hello": "x"}`

#### Scenario: An alias used as a key
- **GIVEN** `a.yaml++` holds `a: &k 7` followed by `b: {*k : v}`
- **WHEN** `jq++ a.yaml++` runs
- **THEN** it prints `{"a": 7, "b": {"7": "v"}}`

#### Scenario: A quoted null is an ordinary string key
- **GIVEN** `q.yaml++` holds `"~": a` and `"null": b`
- **WHEN** `jq++ q.yaml++` runs
- **THEN** it prints `{"~": "a", "null": "b"}`

### Requirement: A YAML key that cannot be read as a distinct string is an error

The system SHALL fail, reporting an error that names the line of the key, when a key of a mapping in a YAML input or a pulled-in YAML file is `null` (written `~`, `null`, or left empty, or an alias to such a scalar), is a sequence or a mapping, or reads as the same string as another key of the same mapping; the system SHALL NOT drop such a key or its value.

#### Scenario: A null key
- **GIVEN** `z.yaml++` holds `a: 1` followed by a nested mapping `b: {~: x, c: y}`
- **WHEN** `jq++ z.yaml++` runs
- **THEN** it reports an error that names line 2 and the null key, and exits with a non-zero status

#### Scenario: A sequence used as a key
- **GIVEN** `s.yaml++` holds `a:` followed, on line 2, by the sequence item `- [1, 2]: x`
- **WHEN** `jq++ s.yaml++` runs
- **THEN** it reports an error that names line 2 and says a sequence cannot be a mapping key, and exits with a non-zero status

#### Scenario: Two keys that read as the same string
- **GIVEN** `d.yaml++` holds `1: a` followed by `"1": b`
- **WHEN** `jq++ d.yaml++` runs
- **THEN** it reports an error that names line 2 and the key `1`, and exits with a non-zero status
