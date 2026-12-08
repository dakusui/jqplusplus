# inheritance/local-node-scope Specification

## Purpose

Defines which local node a name in `$extends` or `$includes` refers to, where `$local` may be written, and how local nodes from several files combine, so that the meaning of a file never depends on the order in which files are loaded.

## Requirements

### Requirement: A name is looked up in the context of the file it is written in

The system SHALL look up a name in `$extends` or `$includes` among the local nodes of the context of the file in which the name is written, as Principle 6 in `tools/etc/docs/concepts/design-principles.adoc` defines it. The order in which files are loaded SHALL NOT change which local node a name refers to.

#### Scenario: A file uses its own local node
- **GIVEN** `r.json++` is `{"$local": {"x": {"v": 1}}, "k": {"$extends": ["x"]}}`
- **WHEN** `r.json++` is evaluated
- **THEN** the result is `{"k": {"v": 1}}`

#### Scenario: A pulled-in file uses a local node of its puller
- **GIVEN** `c.json++` is `{"k": {"$extends": ["x"]}}`
- **AND** `r.json++` is `{"$local": {"x": {"v": 1}}, "$extends": ["c.json++"]}`
- **WHEN** `r.json++` is evaluated
- **THEN** the result is `{"k": {"v": 1}}`

#### Scenario: A file uses a local node it inherits
- **GIVEN** `p.json++` is `{"$local": {"x": {"v": 1}}}`
- **AND** `r.json++` is `{"$extends": ["p.json++"], "k": {"$extends": ["x"]}}`
- **WHEN** `r.json++` is evaluated
- **THEN** the result is `{"k": {"v": 1}}`

#### Scenario: A file pulled in at a nested node does not add to the scope
- **GIVEN** `p.json++` is `{"$local": {"X": {"x": 1}}}`
- **AND** `r.json++` is `{"i": {"$extends": ["p.json++"], "Y": {"$extends": ["X"]}}}`
- **WHEN** `r.json++` is evaluated
- **THEN** it fails with an error saying that `X` is not found

### Requirement: Siblings do not see each other's local nodes

Files pulled in at the same pulling node are siblings. The system SHALL NOT let a name in a file find a local node that only reaches the puller through a sibling, whatever the order of the siblings.

#### Scenario: A sibling's local node is not found in either order
- **GIVEN** `a.json++` is `{"$local": {"x": {"v": 1}}, "a": 1}`
- **AND** `b.json++` is `{"b": {"$extends": ["x"]}}`
- **WHEN** a file `{"$extends": ["a.json++", "b.json++"]}` is evaluated, and when a file `{"$extends": ["b.json++", "a.json++"]}` is evaluated
- **THEN** both fail with an error saying that `x` is not found

#### Scenario: Names at a pulling node do not see what arrives there
- **GIVEN** `a.json++` is `{"$local": {"x": {"v": 1}}}`
- **WHEN** a file `{"$extends": ["a.json++", "x"]}` is evaluated
- **THEN** it fails with an error saying that `x` is not found

### Requirement: A file has one context for each pulling node

The system SHALL resolve a file pulled in at several pulling nodes in the context of each, so that the same name in it can refer to a different local node at each pulling node.

#### Scenario: One file used from three places
- **GIVEN** `common.json++` is `{"$extends": ["x"]}`
- **AND** `a.json++` is `{"$local": {"x": {"v": "a"}}, "a": {"$extends": ["common.json++"]}}`
- **AND** `b.json++` is `{"$local": {"x": {"v": "b"}}, "b": {"$extends": ["common.json++"]}}`
- **AND** `r.json++` is `{"$extends": ["a.json++", "b.json++"], "c": {"$extends": ["common.json++"]}}`
- **WHEN** `r.json++` is evaluated
- **THEN** the result is `{"a": {"v": "a"}, "b": {"v": "b"}, "c": {"v": "a"}}`, where `.c` uses the `x` that `r.json++` inherits from `a.json++`, the first entry of its `$extends`

### Requirement: Local nodes merge with the precedence of content

The system SHALL merge local nodes with the same name from a file and from the files it pulls in at its root, with the precedence that content has: a file's own local node overrides one inherited through `$extends`, and one brought by `$includes` overrides the file's own. Local nodes of a puller's context and of a pulled file SHALL merge the same way: the puller's take precedence through `$extends`, and the pulled file's through `$includes`.

#### Scenario: An own local node merges with an inherited one
- **GIVEN** `p.json++` is `{"$local": {"x": {"host": "h", "port": 5432}}}`
- **AND** `r.json++` is `{"$extends": ["p.json++"], "$local": {"x": {"port": 6543}}, "db": {"$extends": ["x"]}}`
- **WHEN** `r.json++` is evaluated
- **THEN** the result is `{"db": {"host": "h", "port": 6543}}`

#### Scenario: An override in the puller reaches an inherited structure
- **GIVEN** `a.json++` is `{"$local": {"db": {"host": "a-db", "port": 5432}}, "conn": {"$extends": ["db"]}}`
- **AND** `r.json++` is `{"$extends": ["a.json++"], "$local": {"db": {"host": "r-db"}}}`
- **WHEN** `a.json++` is evaluated, and when `r.json++` is evaluated
- **THEN** the results are `{"conn": {"host": "a-db", "port": 5432}}` and `{"conn": {"host": "r-db", "port": 5432}}`

#### Scenario: An included file's local node wins over its puller's
- **GIVEN** `i.json++` is `{"$local": {"x": {"v": "i"}}, "k": {"$extends": ["x"]}}`
- **AND** `r.json++` is `{"$includes": ["i.json++"], "$local": {"x": {"v": "r"}}}`
- **WHEN** `r.json++` is evaluated
- **THEN** the result is `{"k": {"v": "i"}}`

### Requirement: A local node is found before a file

The system SHALL look a name up among local nodes before looking for a file with that name.

#### Scenario: A local node shadows a file with the same name
- **GIVEN** a file `x` next to `r.json++`, holding `{"from": "file"}`
- **AND** `r.json++` is `{"$local": {"x": {"from": "local"}}, "k": {"$extends": ["x"]}}`
- **WHEN** `r.json++` is evaluated
- **THEN** the result is `{"k": {"from": "local"}}`

### Requirement: Names inside a local node are looked up where it is defined

The system SHALL look up a name written inside a local node in the context of the file that defines the local node. Inside the definition of a local node, its own name SHALL be a circular reference, reported as an error.

#### Scenario: A local node extends another local node of the same file
- **GIVEN** `r.json++` is `{"$local": {"A": {"a": 1}, "C": {"$extends": ["A"], "c": 3}}, "D": {"$extends": ["C"]}}`
- **WHEN** `r.json++` is evaluated
- **THEN** the result is `{"D": {"a": 1, "c": 3}}`

#### Scenario: A local node that names itself is an error
- **GIVEN** `r.json++` is `{"$local": {"x": {"$extends": ["x"]}}, "k": {"$extends": ["x"]}}`
- **WHEN** `r.json++` is evaluated
- **THEN** it fails with an error reporting a circular reference through `x`

### Requirement: `$local` is allowed only at the root of a file

The system SHALL report an error for a `$local` key anywhere but at the root of a file, including inside a local node. `raw:$local` SHALL still produce a literal `$local` key at any depth.

#### Scenario: A nested `$local` is an error
- **GIVEN** `r.json++` is `{"k": {"$local": {"x": {"v": 1}}}}`
- **WHEN** `r.json++` is evaluated
- **THEN** it fails with an error saying that `$local` is allowed only at the root of a file

#### Scenario: An escaped nested `$local` is data
- **GIVEN** `r.json++` is `{"k": {"raw:$local": {"x": 1}}}`
- **WHEN** `r.json++` is evaluated
- **THEN** the result is `{"k": {"$local": {"x": 1}}}`
