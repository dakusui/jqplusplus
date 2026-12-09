# expression-evaluation/document-root Specification

## Purpose

Defines what the root of a JSON++ document may be, how a root that is not an object is evaluated, and how the root position is written. The principle behind it is that the root is a position like any other; the *root position* is defined in `tools/etc/docs/concepts/terminology.adoc`.

## Requirements

### Requirement: A root of any kind is evaluated like a value at any other position

The system SHALL accept a JSON++ document whose root is an object, an array, a string, a number, a boolean, or `null`, and SHALL evaluate a root that is not an object exactly as it evaluates a value of the same kind at any other position, at the root position.

#### Scenario: A root array whose elements use JSON++ syntax
- **GIVEN** `p.json++` holds `{"base": 1}`, and `t.json++` holds `[{"$extends": ["p.json++"], "x": 2}, "eval:array:$cur", "raw:eval:no", ["eval:number:1+1"], {"eval:string:\"k\"": "v"}]`
- **WHEN** `jq++ t.json++` runs
- **THEN** it prints `[{"base": 1, "x": 2}, [1], "eval:no", [2], {"k": "v"}]`

#### Scenario: A root `eval:` string
- **GIVEN** `servers.json` holds `[{"name": "a", "enabled": true}, {"name": "b", "enabled": false}]`, and `n.json++` holds `"eval:array:readfile(\"servers.json\") | map(select(.enabled) | .name)"`
- **WHEN** `jq++ n.json++` runs
- **THEN** it prints `["a"]`

#### Scenario: The input of a root expression is the document as written
- **GIVEN** `d.json++` holds `"eval:string:."`
- **WHEN** `jq++ d.json++` runs
- **THEN** it prints `"eval:string:."`

#### Scenario: A root `raw:` string
- **GIVEN** `r.json++` holds `"raw:eval:not evaluated"`
- **WHEN** `jq++ r.json++` runs
- **THEN** it prints `"eval:not evaluated"`

#### Scenario: Roots that need no evaluation pass through
- **GIVEN** four files hold `[1, 2]`, `"text"`, `42`, and `null`
- **WHEN** `jq++` runs on each of them
- **THEN** it prints `[1, 2]`, `"text"`, `42`, and `null` respectively

#### Scenario: The root position has no parent
- **GIVEN** `p.json++` holds `"eval:array:parent"`
- **WHEN** `jq++ p.json++` runs
- **THEN** it fails with an error, and exits with a non-zero status

### Requirement: A root that is not an object has no local nodes and no file-level inheritance

The system SHALL give a document whose root is not an object no local nodes and no file-level inheritance, so that a name written in it is looked up only as a file and `reflocal` finds no local node.

#### Scenario: A name in a root array is found as a file
- **GIVEN** `base.json++` holds `{"x": 1}`, and `a.json++` holds `[{"$extends": ["base.json++"], "y": 2}]`
- **WHEN** `jq++ a.json++` runs
- **THEN** it prints `[{"x": 1, "y": 2}]`

#### Scenario: `reflocal` at a root that is not an object finds nothing
- **GIVEN** `l.json++` holds `"eval:string:reflocal(\"env\")"`
- **WHEN** `jq++ l.json++` runs
- **THEN** it reports that `env` is not found, and exits with a non-zero status

#### Scenario: `$local` inside an element of a root array
- **GIVEN** `e.json++` holds `[{"$local": {"x": 1}}]`
- **WHEN** `jq++ e.json++` runs
- **THEN** it fails, saying that `$local` is allowed only at the root of a file

### Requirement: The root position is written `.`

The system SHALL write the path of the root position as the path expression `.`, in `$curexpr`, in the result of `topathexpr`, and in diagnostics, and SHALL read the path expression `.` as the path of the root position.

#### Scenario: `topathexpr` of the empty path
- **GIVEN** a document `{"a": "eval:string:topathexpr([])"}`
- **WHEN** it is evaluated
- **THEN** the result is `{"a": "."}`

#### Scenario: `topatharray` of `.`
- **GIVEN** a document `{"a": "eval:array:topatharray(\".\")"}`
- **WHEN** it is evaluated
- **THEN** the result is `{"a": []}`

#### Scenario: `$curexpr` at the root position
- **GIVEN** `c.json++` holds `"eval:string:$curexpr"`
- **WHEN** `jq++ c.json++` runs
- **THEN** it prints `"."`

#### Scenario: A circular reference through the root names it `.`
- **GIVEN** a document `{"a": "eval:object:ref([])"}`
- **WHEN** it is evaluated
- **THEN** it fails with an error reporting a circular reference whose chain names `.a` and `.`
