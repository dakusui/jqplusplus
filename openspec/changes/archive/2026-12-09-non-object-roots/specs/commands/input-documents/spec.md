## ADDED Requirements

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

## REMOVED Requirements

### Requirement: An error names the input document
**Reason**: Its only example, a document whose root is not a mapping, is no longer an error. OpenSpec does not let a modified requirement drop a scenario, so the rule is restated, unchanged, as "A failing input document is named in the error" with a different example.
**Migration**: None; the behaviour is the same for every input document that fails.
