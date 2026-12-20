# commands/input-documents Specification

## Purpose

Defines how `jq++` splits an input into input documents, reads the keys of their YAML mappings, evaluates each of them, and prints their values as a stream of JSON values.

## Requirements

### Requirement: Every input document of a YAML input is evaluated

The system SHALL evaluate each non-empty document of a YAML input, read from a file or from standard input, as a separate input document, and SHALL print one JSON value per input document, in the order of the documents and, for several inputs, in the order of the inputs.

#### Scenario: A file holding three documents
- **GIVEN** `m.yaml++` holds the documents `{"a": 1}`, `{"b": 2}`, and `{"c": 3}` separated by `---`
- **WHEN** `jq++ m.yaml++` runs
- **THEN** it prints the JSON values `{"a": 1}`, `{"b": 2}`, and `{"c": 3}`, in that order, and exits with status 0

#### Scenario: Several documents from standard input
- **GIVEN** standard input holds the documents `{"a": 1}` and `{"b": 2}` separated by `---`
- **WHEN** `jq++ --input yaml` runs
- **THEN** it prints the JSON values `{"a": 1}` and `{"b": 2}`, in that order

#### Scenario: Several inputs, some holding several documents
- **GIVEN** `p.yaml++` holds the documents `{"a": 1}` and `{"b": 2}`, and `q.yaml++` holds the single document `{"c": 3}`
- **WHEN** `jq++ p.yaml++ q.yaml++` runs
- **THEN** it prints the JSON values `{"a": 1}`, `{"b": 2}`, and `{"c": 3}`, in that order

### Requirement: Empty documents are skipped

The system SHALL skip a YAML document that holds no node, such as the one after a trailing `---` or one holding only comments, and SHALL treat a YAML input with no non-empty document as one input document whose value is an empty object.

#### Scenario: A trailing document separator
- **GIVEN** `t.yaml++` holds the document `{"a": 1}` followed by a line `---` and nothing else
- **WHEN** `jq++ t.yaml++` runs
- **THEN** it prints the single JSON value `{"a": 1}`

#### Scenario: An empty document between two others
- **GIVEN** `e.yaml++` holds the document `{"a": 1}`, a document holding only a comment, and the document `{"b": 2}`, separated by `---`
- **WHEN** `jq++ e.yaml++` runs
- **THEN** it prints the JSON values `{"a": 1}` and `{"b": 2}`, in that order

#### Scenario: An input holding only a comment
- **GIVEN** `c.yaml++` holds only a comment line
- **WHEN** `jq++ c.yaml++` runs
- **THEN** it prints the single JSON value `{}`

### Requirement: Input documents are evaluated independently

The system SHALL evaluate each input document as a separate JSON++ document, so that the local nodes defined in one input document, and the values it holds, are not visible to the other input documents of the same input.

#### Scenario: Each input document uses its own local node of the same name
- **GIVEN** `l.yaml++` holds the document `{"$local": {"base": {"x": 1}}, "$extends": ["base"]}` followed by the document `{"$local": {"base": {"x": 2}}, "$extends": ["base"]}`, separated by `---`
- **WHEN** `jq++ l.yaml++` runs
- **THEN** it prints the JSON values `{"x": 1}` and `{"x": 2}`, in that order

#### Scenario: A local node of a sibling document is not found
- **GIVEN** `s.yaml++` holds the document `{"$local": {"base": {"x": 1}}, "a": 1}` followed by the document `{"$extends": ["base"]}`, separated by `---`, and no file named `base` exists
- **WHEN** `jq++ s.yaml++` runs
- **THEN** it reports that `base` is not found and exits with a non-zero status

### Requirement: A pulled-in file or local node holds at most one document

The system SHALL fail, naming the file or the local node, when a file or a local node pulled in by `$extends` or `$includes` holds more than one non-empty YAML document; one with no non-empty document SHALL contribute an empty object.

#### Scenario: A parent file holding two documents
- **GIVEN** `base.yaml++` holds the documents `{"x": 1}` and `{"y": 2}` separated by `---`, and `child.yaml++` holds `{"$extends": ["base.yaml++"], "z": 3}`
- **WHEN** `jq++ child.yaml++` runs
- **THEN** it reports an error that names `base.yaml++` as holding more than one document, and exits with a non-zero status

#### Scenario: A parent file with a trailing document separator
- **GIVEN** `base.yaml++` holds the document `{"x": 1}` followed by a line `---` and nothing else, and `child.yaml++` holds `{"$extends": ["base.yaml++"], "z": 3}`
- **WHEN** `jq++ child.yaml++` runs
- **THEN** it prints the single JSON value `{"x": 1, "z": 3}`

#### Scenario: A local node whose text holds two documents
- **GIVEN** `ln.yaml++` holds `{"$local": {"base.yaml++": "x: 1\n---\ny: 2\n"}, "$extends": ["base.yaml++"]}`
- **WHEN** `jq++ ln.yaml++` runs
- **THEN** it reports an error that names the local node `base.yaml++` as holding more than one document, and exits with a non-zero status

### Requirement: An input document may have a root of any kind

The system SHALL evaluate an input document whose root is an array, a string, a number, a boolean, or `null` as it evaluates any JSON++ document, and SHALL treat a YAML document holding an explicit `null`, written `null` or `~`, as an input document whose value is `null`, unlike an empty document.

#### Scenario: A stream whose documents have roots of different kinds
- **GIVEN** `k.yaml++` holds the documents `{"a": 1}`, `[1, 2]`, and `"text"`, separated by `---`
- **WHEN** `jq++ k.yaml++` runs
- **THEN** it prints the JSON values `{"a": 1}`, `[1, 2]`, and `"text"`, in that order, and exits with status 0

#### Scenario: An explicit null document is not an empty document
- **GIVEN** `z.yaml++` holds the document `{"a": 1}`, a document holding only `~`, and a document holding only a comment, separated by `---`
- **WHEN** `jq++ z.yaml++` runs
- **THEN** it prints the JSON values `{"a": 1}` and `null`, in that order

#### Scenario: A sequence document from yaml-test-suite
- **GIVEN** `s.yaml++` holds the single document `[{"name": "Example", "yaml": "foo: bar\n"}]` written as a block sequence
- **WHEN** `jq++ s.yaml++` runs
- **THEN** it prints `[{"name": "Example", "yaml": "foo: bar\n"}]`

### Requirement: A pulled-in file or local node has an object root

The system SHALL fail, naming the file or the local node and the kind of its root, when a file or a local node pulled in by `$extends` or `$includes` has a root that is not an object as written, before any expression in it is evaluated.

#### Scenario: A parent file whose root is an array
- **GIVEN** `arr.json++` holds `[1, 2]`, and `child.json++` holds `{"a": {"$extends": ["arr.json++"]}}`
- **WHEN** `jq++ child.json++` runs
- **THEN** it reports an error that names `arr.json++` and the kind array, and exits with a non-zero status

#### Scenario: A parent file whose root is an expression yielding an object
- **GIVEN** `e.json++` holds `"eval:object:{\"x\": 1}"`, and `child.json++` holds `{"$extends": ["e.json++"]}`
- **WHEN** `jq++ child.json++` runs
- **THEN** it reports an error that names `e.json++` and the kind string, and exits with a non-zero status

#### Scenario: A local node whose value is a number
- **GIVEN** `n.json++` holds `{"$local": {"INT": 123}, "a": {"$extends": ["INT"]}}`
- **WHEN** `jq++ n.json++` runs
- **THEN** it reports an error that names the local node `INT`, and exits with a non-zero status

### Requirement: A failing input document is named in the error

When an input document cannot be evaluated, the system SHALL report an error naming the input and the number of the document, counted from 1 over every document of the input including empty ones, SHALL print the values of the input documents before it, and SHALL exit with a non-zero status.

#### Scenario: The second document pulls in a file that does not exist
- **GIVEN** `n.yaml++` holds the document `{"a": 1}` followed by the document `{"$extends": ["missing.yaml++"]}`, separated by `---`, and no file named `missing.yaml++` exists
- **WHEN** `jq++ n.yaml++` runs
- **THEN** it prints the JSON value `{"a": 1}`, reports an error that names `n.yaml++` and document 2, and exits with a non-zero status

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
