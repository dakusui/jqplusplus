## Why

JSON++ has no way to hold an auxiliary value: data needed while evaluating expressions that must not reach the output (#108). Local nodes (`$local`) already stay out of the output, but expressions cannot read them, and which local nodes a name finds today depends on the order in which files are loaded (#141). This change fixes the scope of local nodes by one rule, Pull-chain scope, and lets expressions read them.

## What Changes

- Names in `$extends` and `$includes` find local nodes by Pull-chain scope (Principle 6 in `tools/etc/docs/concepts/design-principles.adoc`): a file sees the local nodes it defines, the ones it inherits, and the ones the files that pulled it in can see, but never the local nodes of its siblings. This fixes #141.
- **BREAKING** A file no longer sees a local node that only a sibling defines, even when the sibling is loaded first.
- **BREAKING** Only files pulled in at the root of a file add to its scope. A local node of a file pulled in at a nested node is no longer visible to names written inside that node; today it is.
- **BREAKING** A file pulled in from several places is resolved once per context, so the same name in it can find different local nodes from different places. Today the first resolution is reused everywhere.
- **BREAKING** A local node's own definition and an inherited local node with the same name merge, with the same precedence as content. Today the inherited one wins.
- **BREAKING** A local node is found before a file with the same name. Today a file next to the file being resolved wins.
- **BREAKING** `$local` anywhere but at the root of a file is an error. Today it is emitted as data.
- Inside the definition of a local node, its own name is a circular reference and is reported as an error.
- New builtins `reflocal` and `reflocalexpr` read the value of a local node on the value side: `reflocal(["db", "host"])` with a path array, `reflocal(".db.host")` or `reflocalexpr(".db.host")` with a path expression. The first segment is the name of the local node.
- A local node's value is evaluated once in the context of the file that defines it. It has no position, so `$cur`, `$curexpr`, `parent`, and `reftag` cannot be used in it. A name that is not found is an error.
- A function in a `.jq` module uses the context of the expression that calls it.
- Local nodes are no longer written to a temporary session directory.
- Define *local node*, *pull in*, *puller*, *pulling node*, *sibling*, *scope*, and *context* in the terminology page, and describe the scope in the evaluation model.

Not part of this change:

- `reflocal` in key-side expressions, which stays an error until key-side evaluation is on demand.
- A string argument for `ref` that dispatches to `refexpr`, which is a separate change.
- The `yq++` removal of `_`-prefixed keys, which #108 also describes and which is tracked as #146.
- #127, only one jq module per document.

## Capabilities

### New Capabilities

- `inheritance/local-node-scope`: Which local node a name in `$extends` or `$includes` refers to, where `$local` may be written, and how local nodes merge.
- `expression-evaluation/local-node-values`: Reading the value of a local node from an expression with `reflocal` and `reflocalexpr`: lookup, the value returned, what a local node cannot use, and errors.

### Modified Capabilities

None.

## Impact

- `internal/inheritance.go`, `internal/nodepool.go`, `internal/io.go`: local-node collection, name lookup, and the node cache; the session directory for local nodes goes away.
- `internal/evaluator.go`, `internal/builtins.go`: the new builtins, and carrying each expression's context into evaluation.
- Autotest cases under `tools/etc/autotest/inheritance/local-nodes/` and elsewhere that rely on load order, sibling visibility, or nested `$local`; new cases for every scenario in the deltas.
- Documentation: design principles, evaluation model, terminology (in this plan), and the syntax reference, builtins reference, and changelog (in the phases).
- Answers #108 together with the `yq++` fix for #146; fixes #141.
