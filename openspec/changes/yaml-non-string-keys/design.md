## Context

Every YAML read, whether of an input or of a pulled-in file, goes through `parseYAMLDocuments` in `internal/json.go`. Before decoding a document, it calls `stringifyYAMLKeys`, which walks the node tree once and rewrites each mapping key through `stringYAMLKey`:

- a `!!str` or `!!merge` key is kept;
- a `!!binary` key is replaced by a `!!str` node holding its decoded text;
- an alias key is replaced by a `!!str` copy of the scalar it refers to, so the anchored value keeps its type;
- any other scalar key is retagged `!!str`, keeping its text;
- a sequence or mapping key returns an error naming its line;
- a `!!null` key returns `nil`, and the caller drops the key and its value.

Keys that collide after this rewrite are caught by the YAML decoder itself (`mapping key "1" already defined at line 1`), because a decode into `map[string]any` rejects duplicate keys.

All of this is already in place except the null case.

## Goals / Non-Goals

**Goals:** make a null key an error naming its line, keep everything else as it is, and cover every rule with an autotest case.

**Non-Goals:** changing the text a scalar key becomes; changing how the decoder reports duplicate keys.

## Decisions

### 1. A null key is reported where it is found

`stringYAMLKey` returns an error for `!!null`, worded like the collection-key error: `yaml: line N: a null cannot be a mapping key`. Using the line of the key node (`k.Line`), not of the alias target, means an alias to a null scalar is reported where it is used as a key. `stringYAMLKey` no longer returns `nil`, so the `key != nil` branch in `stringifyYAMLKeys` and the in-place filtering of `node.Content` go away.

### 2. Duplicates stay with the decoder

The decoder already rejects keys that read as the same string, names the line, and its check runs after our rewrite, so `1` and `"1"` collide as intended. Re-implementing the check in `stringifyYAMLKeys` would duplicate it.

## Alternatives considered

- **Read a null key as the string `"null"`.** It matches how `true` becomes `"true"`, but `~`, `null`, and an empty key would all collide on `"null"`, and the result depends on a spelling the author probably did not mean as data. Rejected.
- **Keep dropping it, but warn.** A warning on stderr is easy to miss in a pipeline, and the output still lacks data. Rejected.

## Risks / Trade-offs

- **Breaking for inputs that rely on the drop.** Such inputs are almost certainly mistakes (for example an empty key left by an editor). The error names the line, and the changelog records the change.
