# Changelog

## Unreleased

### Compatibility

- **BREAKING** Value-side evaluation is now on demand: each position is evaluated the first time its value is needed, and the result is remembered, so results no longer depend on the order of fields or of evaluation passes ([#128](https://github.com/dakusui/jqplusplus/issues/128)).
- **BREAKING** `ref` and `refexpr` return the value their target has in the output, evaluated at the target's own position, as `reftag` already did.
  Using `ref` to reuse an object as a template, so that its expressions are evaluated where it is referenced, no longer works; use `$extends` or `$includes` instead.
- **BREAKING** The input (`.`) of every value-side expression is the document before value-side evaluation.
  Use `ref` to obtain evaluated values.
- **BREAKING** The result of an `eval:` expression is final at every depth: strings in it that start with `eval:` or `raw:` are no longer evaluated again.
  This also applies to expressions built in jq and to content read with `readfile`.
- References return copies, so two positions never share one object.

### Fixes

- The remainder of a `raw:` value is final, so `raw:eval:...` now yields the literal string `eval:...` instead of failing.
- Circular references are reported with the chain of positions involved, for example `.a -> .b -> .a`.

## v0.0.50

### Compatibility

- A direct array element whose literal value is `$super` or `$super*` is now interpreted as an array-composition marker.
  Write `raw:$super` or `raw:$super*` when either literal string must remain data.
