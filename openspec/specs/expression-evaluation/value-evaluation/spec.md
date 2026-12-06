# Value-Side Evaluation Specification

## Purpose

Defines how value-side `eval:` expressions are evaluated after structural composition and key-side evaluation: the position at which each expression is evaluated, its input, what a reference (`ref`, `refexpr`, `reftag`) returns, independence from evaluation order, the finality of expression results and `raw:` remainders, and how circular references are reported.

Positions are evaluated on demand: a position is evaluated the first time its value is needed and the result is remembered. The principle behind these requirements is Principle 5, Order-Independent Evaluation, in `tools/etc/docs/concepts/design-principles.adoc`; *position*, *reference*, and *on-demand evaluation* are defined in `tools/etc/docs/concepts/terminology.adoc`.

## Requirements

### Requirement: Expressions are evaluated at their own position

A **position** is the path at which a value appears in the composed document. The system SHALL evaluate every value-side `eval:` expression at its own position, so that `$cur`, `$curexpr`, `parent`, `parentof`, and paths built from them refer to that position.

#### Scenario: `$cur` holds the expression's position
- **GIVEN** a document `{"a": {"b": "eval:array:$cur"}}`
- **WHEN** it is evaluated
- **THEN** the result is `{"a": {"b": ["a", "b"]}}`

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

The system SHALL produce results that depend only on the document: neither the order of fields nor the order in which positions happen to be evaluated SHALL change any value.

#### Scenario: Field order does not matter
- **GIVEN** two documents with the same fields `{"a": "A", "b": "eval:ref([\"c\"])", "c": "eval:ref([\"a\"])"}` written in different orders
- **WHEN** each is evaluated
- **THEN** both results are `{"a": "A", "b": "A", "c": "A"}`

### Requirement: Using a referenced value never changes its target

The system SHALL make a value obtained by a reference equal to its target, and SHALL NOT let an expression that uses such a value change the target or any other position.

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

### Requirement: Expression results are final

The system SHALL use the result of an `eval:` expression as it is, at every depth, and SHALL NOT evaluate a string in it again, even when the string starts with `eval:` or `raw:`, so that data obtained by a reference stays data.

#### Scenario: A string result that looks like an expression is kept
- **GIVEN** a document `{"a": "eval:string:\"eval:array:$cur\""}`
- **WHEN** it is evaluated
- **THEN** the result is `{"a": "eval:array:$cur"}`

#### Scenario: Members of an object result are kept
- **GIVEN** a document `{"t": "eval:object:{\"p\": \"eval:array:$cur\"}"}`
- **WHEN** it is evaluated
- **THEN** the result is `{"t": {"p": "eval:array:$cur"}}`

#### Scenario: A reference to an escaped value returns it unchanged
- **GIVEN** a document `{"a": "raw:eval:not", "b": "eval:string:ref([\"a\"])"}`
- **WHEN** it is evaluated
- **THEN** the result is `{"a": "eval:not", "b": "eval:not"}`

### Requirement: Escaped values are final

The system SHALL use the remainder of a `raw:` value, after the prefix is removed, as that position's final value, and SHALL NOT evaluate it, even when it starts with `eval:` or `raw:`.

#### Scenario: An escaped expression is output literally
- **GIVEN** a document `{"a": "raw:eval:not", "b": "raw:raw:x"}`
- **WHEN** it is evaluated
- **THEN** the result is `{"a": "eval:not", "b": "raw:x"}`

### Requirement: Circular references are reported with their chain

The system SHALL reject a document in which evaluating a position needs that position's own value, with a diagnostic that names every position in the cycle in order.

#### Scenario: Two positions referring to each other
- **GIVEN** a document `{"a": "eval:ref([\"b\"])", "b": "eval:ref([\"a\"])"}`
- **WHEN** it is evaluated
- **THEN** evaluation fails with a circular-reference diagnostic naming `.a` and `.b`
