# expression-evaluation/local-node-values Specification

## Purpose

Lets a value-side expression read the value of a local node with `reflocal` and `reflocalexpr`, so that auxiliary values can be used in expressions without appearing in the output.

## Requirements

### Requirement: `reflocal` returns the value of a local node

The system SHALL provide `reflocal(p)` on the value side. With an array, `p` is a path whose first element is the name of a local node; with a string, `p` is a path expression, and `reflocal(p)` SHALL equal `reflocalexpr(p)`, whose first segment is the name. Either SHALL return the value at the rest of the path in that local node's value. The name SHALL be looked up as `inheritance/local-node-scope` defines.

#### Scenario: Reading a local node by path array and by path expression
- **GIVEN** `r.json++` is `{"$local": {"db": {"host": "h", "port": 5432}}, "a": "eval:string:reflocal([\"db\", \"host\"])", "b": "eval:number:reflocal(\".db.port\")", "c": "eval:object:reflocalexpr(\".db\")"}`
- **WHEN** `r.json++` is evaluated
- **THEN** the result is `{"a": "h", "b": 5432, "c": {"host": "h", "port": 5432}}`

#### Scenario: A local node does not appear in the output
- **GIVEN** `r.json++` is `{"$local": {"n": 3}, "a": "eval:number:reflocal([\"n\"]) * 2"}`
- **WHEN** `r.json++` is evaluated
- **THEN** the result is `{"a": 6}`

### Requirement: An expression reads local nodes in the context of the file it is written in

The system SHALL look up the name given to `reflocal` or `reflocalexpr` in the context of the file in which the expression is written, wherever the expression lands after structural composition.

#### Scenario: An override reaches an inherited expression
- **GIVEN** `a.json++` is `{"$local": {"db": {"host": "a-db"}}, "url": "eval:string:\"http://\" + reflocal([\"db\", \"host\"])"}`
- **AND** `r.json++` is `{"$extends": ["a.json++"], "$local": {"db": {"host": "r-db"}}}`
- **WHEN** `a.json++` is evaluated, and when `r.json++` is evaluated
- **THEN** the results are `{"url": "http://a-db"}` and `{"url": "http://r-db"}`

#### Scenario: A sibling's local node is not found
- **GIVEN** `a.json++` is `{"$local": {"x": {"v": 1}}}`
- **AND** `b.json++` is `{"k": "eval:object:reflocal([\"x\"])"}`
- **WHEN** a file `{"$extends": ["a.json++", "b.json++"]}` is evaluated
- **THEN** it fails with an error saying that `x` is not found

### Requirement: A function in a jq module reads local nodes of its caller

The system SHALL look up a name given to `reflocal` or `reflocalexpr` inside a function of a `.jq` module in the context of the file in which the calling expression is written.

#### Scenario: One function, two callers
- **GIVEN** `util.jq` is `def endpoint: "http://" + reflocal(["db", "host"]);`
- **AND** `a.json++` is `{"$extends": ["util.jq"], "$local": {"db": {"host": "a-db"}}, "url": "eval:string:util::endpoint"}`
- **AND** `b.json++` is `{"$extends": ["util.jq"], "$local": {"db": {"host": "b-db"}}, "url": "eval:string:util::endpoint"}`
- **WHEN** `a.json++` is evaluated, and when `b.json++` is evaluated
- **THEN** the results are `{"url": "http://a-db"}` and `{"url": "http://b-db"}`

### Requirement: A local node's value is evaluated once in its context

The system SHALL evaluate the `eval:` and `raw:` strings in a local node read by `reflocal` as value-side expressions, each in the context of the file in which it is written, and SHALL return the same value to every expression that reads the local node within one context. The result SHALL be final, as for a reference.

#### Scenario: Two readers get the same value
- **GIVEN** `r.json++` is `{"$local": {"n": "eval:number:1 + 1"}, "a": "eval:number:reflocal([\"n\"])", "b": {"c": "eval:number:reflocal(\".n\")"}}`
- **WHEN** `r.json++` is evaluated
- **THEN** the result is `{"a": 2, "b": {"c": 2}}`

#### Scenario: A local node reads another local node and the document
- **GIVEN** `r.json++` is `{"$local": {"host": "h", "url": "eval:string:\"http://\" + reflocal([\"host\"]) + \":\" + (ref([\"port\"]) | tostring)"}, "port": 80, "u": "eval:string:reflocal([\"url\"])"}`
- **WHEN** `r.json++` is evaluated
- **THEN** the result is `{"port": 80, "u": "http://h:80"}`

### Requirement: A local node has no position

A local node read by `reflocal` has no position in the document. The system SHALL report an error when an expression in it uses `$cur`, `$curexpr`, `parent`, or `reftag`. `parentof` with an explicit path and `ref` with a path from the root SHALL be usable.

#### Scenario: `$cur` in a local node is an error
- **GIVEN** `r.json++` is `{"$local": {"t": "eval:array:$cur"}, "a": "eval:array:reflocal([\"t\"])"}`
- **WHEN** `r.json++` is evaluated
- **THEN** it fails with an error saying that a local node has no position

#### Scenario: The same local node used through `$extends` has a position
- **GIVEN** `r.json++` is `{"$local": {"t": {"p": "eval:array:$cur"}}, "a": {"$extends": ["t"]}}`
- **WHEN** `r.json++` is evaluated
- **THEN** the result is `{"a": {"p": ["a", "p"]}}`

### Requirement: A missing local node is an error

The system SHALL report an error when the name, or the rest of the path, given to `reflocal` or `reflocalexpr` is not found. A local node or member whose value is `null` SHALL be found. The error SHALL be catchable with jq's `try ... catch`.

#### Scenario: A default for a missing local node
- **GIVEN** `r.json++` is `{"$local": {"z": null}, "p": "eval:number:try reflocal([\"port\"]) catch 8000", "q": "eval:bool:reflocal([\"z\"]) == null"}`
- **WHEN** `r.json++` is evaluated
- **THEN** the result is `{"p": 8000, "q": true}`

#### Scenario: A missing local node without a default
- **GIVEN** `r.json++` is `{"p": "eval:number:reflocal([\"port\"])"}`
- **WHEN** `r.json++` is evaluated
- **THEN** it fails with an error saying that `port` is not found

### Requirement: `reflocal` is not available on the key side

The system SHALL report an error when a key-side expression uses `reflocal` or `reflocalexpr`.

#### Scenario: `reflocal` in a key
- **GIVEN** `r.json++` is `{"$local": {"k": "name"}, "eval:string:reflocal([\"k\"])": 1}`
- **WHEN** `r.json++` is evaluated
- **THEN** it fails with an error saying that `reflocal` cannot be used in a key
