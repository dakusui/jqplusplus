## ADDED Requirements

### Requirement: Expressions are evaluated at their own position

A **position** is the path at which a value appears in the composed document. The system SHALL evaluate every value-side `eval:` expression at its own position, so that `$cur`, `$curexpr`, `parent`, `parentof`, and paths built from them refer to that position.

#### Scenario: `$cur` holds the expression's position
- **GIVEN** a document `{"a": {"b": "eval:array:$cur"}}`
- **WHEN** it is evaluated
- **THEN** the result is `{"a": {"b": ["a", "b"]}}`

#### Scenario: Members of an object produced by an expression are evaluated where they land
- **GIVEN** a document `{"t": "eval:object:{\"p\": \"eval:array:$cur\"}"}`
- **WHEN** it is evaluated
- **THEN** the result is `{"t": {"p": ["t", "p"]}}`

### Requirement: A reference returns the target's value

A **reference** is a use of `ref`, `refexpr`, or `reftag` to obtain the value at another position. The system SHALL make a reference return the value that its target position has in the output, evaluated at the target's own position, regardless of whether the target has been evaluated when the reference is made.

#### Scenario: References to a position-dependent target agree with the target
- **GIVEN** a document `{"x": "eval:array:ref([\"y\"])", "y": "eval:array:$cur", "z": "eval:array:ref([\"y\"])"}`
- **WHEN** it is evaluated
- **THEN** the result is `{"x": ["y"], "y": ["y"], "z": ["y"]}`

#### Scenario: A referenced object is returned with its members evaluated at the target
- **GIVEN** a document `{"s": {"name": "eval:string:$cur[-2]"}, "a": "eval:object:ref([\"s\"])"}`
- **WHEN** it is evaluated
- **THEN** `.a` is `{"name": "s"}`, equal to `.s`

#### Scenario: `refexpr` follows the same rule
- **GIVEN** a document `{"x": "eval:array:refexpr(\".y\")", "y": "eval:array:$cur"}`
- **WHEN** it is evaluated
- **THEN** the result is `{"x": ["y"], "y": ["y"]}`

### Requirement: Results do not depend on evaluation order

The system SHALL produce results that depend only on the document: neither the order of fields nor whether a reference is made directly or by an expression that an earlier expression produced SHALL change any value.

#### Scenario: A reference produced by another expression sees the same value
- **GIVEN** a document `{"y": "eval:array:$cur", "z": "eval:string:\"eval:array:ref([\\\"y\\\"])\""}`
- **WHEN** it is evaluated
- **THEN** the result is `{"y": ["y"], "z": ["y"]}`

#### Scenario: Field order does not matter
- **GIVEN** two documents with the same fields `{"a": "A", "b": "eval:ref([\"c\"])", "c": "eval:ref([\"a\"])"}` written in different orders
- **WHEN** each is evaluated
- **THEN** both results are `{"a": "A", "b": "A", "c": "A"}`

### Requirement: Referenced values are independent copies

The system SHALL give each position its own value, so that a value obtained by a reference is equal to its target but never shares structure with it or with any other position.

#### Scenario: Adding a field to a referenced object does not change its members
- **GIVEN** a document `{"s": {"name": "eval:string:$cur[-2]"}, "a": "eval:object:ref([\"s\"])", "b": "eval:object:ref([\"s\"]) + {\"n\": 2}"}`
- **WHEN** it is evaluated
- **THEN** `.a.name` and `.b.name` are both `"s"`, and `.b.n` is `2`

### Requirement: Expression input is the document before value-side evaluation

The system SHALL give every value-side expression, as its input (`.`), the document as structural composition and key-side evaluation left it, before any value-side evaluation, so that reading a value directly yields it as written.

#### Scenario: Direct access reads the unevaluated form
- **GIVEN** a document `{"a": "eval:string:\"A\"", "b": "eval:number:.a | length", "c": "eval:string:ref([\"a\"])"}`
- **WHEN** it is evaluated
- **THEN** `.b` is `15`, the length of the unevaluated string `eval:string:"A"`, and `.c` is `"A"`

### Requirement: Expression results that are expressions are evaluated again

When an `eval:` expression produces a string that starts with `eval:` or `raw:`, the system SHALL evaluate that string again at the same position, repeating until the result is not such a string, and SHALL report an error naming the position when the repetition exceeds a fixed limit.

#### Scenario: A produced expression is evaluated at the same position
- **GIVEN** a document `{"a": "eval:string:\"eval:array:$cur\""}`
- **WHEN** it is evaluated
- **THEN** the result is `{"a": ["a"]}`

#### Scenario: Unending re-evaluation is an error
- **GIVEN** a document `{"a": "eval:string:.a"}`, whose expression reads its own unevaluated form and so produces itself every time
- **WHEN** it is evaluated
- **THEN** evaluation fails with a diagnostic naming `.a`

### Requirement: Circular references are reported with their chain

The system SHALL reject a document in which evaluating a position needs that position's own value, with a diagnostic that names every position in the cycle in order.

#### Scenario: Two positions referring to each other
- **GIVEN** a document `{"a": "eval:ref([\"b\"])", "b": "eval:ref([\"a\"])"}`
- **WHEN** it is evaluated
- **THEN** evaluation fails with a circular-reference diagnostic naming `.a` and `.b`
