## Context

See `proposal.md` for the motivation, #141 for the reproductions, and Principle 6 in `tools/etc/docs/concepts/design-principles.adoc` for the rule. The requirements are in `specs/inheritance/local-node-scope/spec.md` and `specs/expression-evaluation/local-node-values/spec.md`.

Today `LoadAndResolveInheritancesRecursively` (`internal/inheritance.go`) writes the root `$local` of each file it reads into a subdirectory of a session directory (`MaterializeLocalNodes`, `internal/io.go`) and pushes that directory onto the node pool's search path with `Enter`. A local-node name is then found as a file. Two defects follow (#141):

- `ReadNodeEntryValue` (`internal/nodepool.go`) never pops the directories it pushed, because its loop compares against the length of a path string and never changes its index. Every local node loaded so far stays visible, including those of siblings.
- The node cache is keyed by `NodeEntryKey{filename, baseDir}`, which does not say which local nodes were visible, so the first resolution of a file is reused in every context.

Value-side expressions are evaluated on demand by `Evaluator` (`internal/evaluator.go`) against the composed document, which no longer records which file a string came from.

## Goals / Non-Goals

**Goals:**

- One lookup procedure for local-node names, used by `$extends`, `$includes`, and `reflocal`.
- Results that do not depend on load order, and a cache that is correct for a file used in several contexts.
- No temporary files for local nodes.

**Non-Goals:**

- `reflocal` on the key side, which stays an error while `ProcessKeySide` runs in passes.
- Changing how files are found on disk: after local nodes, the lookup is the same as today.
- #127 (one jq module per document); module functions keep today's limitation.

## Decisions

### 1. A context is an in-memory table, built from the lookup context of the pulling node

A context maps names to local-node definitions. Definitions are kept as values in memory, never written to files.

The context a pulled file is combined with is exactly the context in which its name was looked up, the *lookup context* of the pulling node:

- at a node-level pulling node in file F, the lookup context is `context(F)`;
- at the root of F, it is F's own local nodes combined with the context F was pulled into, without the scopes of the files pulled in at the root.

The second case is what makes siblings invisible to each other and to the names next to them (scenario "Names at a pulling node do not see what arrives there").

```text
resolve(F, lookupCtx, direction):
    own      := F's root $local, taken out of F      // nested $local -> error
    rootCtx  := combine(own, lookupCtx, direction)
    for each name N at F's root ($extends, then $includes):
        P := find(N, rootCtx)                       // local node first, then file
        resolve(P, rootCtx, kind of N)
    scope(F)   := merge(scopes of $extends files < own < scopes of $includes files)
    context(F) := combine(scope(F), lookupCtx, direction)
    node-level names in F are found in context(F)
```

`combine(scope, ctx, $extends)` merges `ctx` over `scope`, so the puller wins; `combine(scope, ctx, $includes)` merges `scope` over `ctx`, so the pulled file wins. For the file that is run, `lookupCtx` is empty. Merging uses `mergeObjects`, so local nodes with the same name merge as content does.

A file reached by two routes is resolved once for each pulling node, with that node's lookup context, so each copy keeps the context of its route. Content precedence then picks the copy that survives.

**Alternative: keep the session directory and fix the push and pop.** This would fix the first defect of #141 but not the second, and still could not express precedence between a puller's local node and a pulled file's, because a search path only orders directories. Rejected.

### 2. Strings that use a context carry it

After composition, a string no longer says which file it came from. The strings whose meaning depends on a context are wrapped when a file is read in its context:

- every entry of `$extends` and `$includes` below the root, which node-level resolution looks up later, and
- every value-side `eval:` string, which `reflocal` reads from.

```text
type contextString struct {
    text string
    ctx  *Context
}
```

Merging treats a `contextString` as an atom, so it moves with its value and content precedence picks the surviving copy. `raw:` strings, keys, and array-composition markers are not wrapped, so marker matching and key-side evaluation see plain strings.

The wrappers are removed at every boundary where a plain document is needed: the input (`.`) of an expression, the input of key-side evaluation, and the output. The evaluator builds the plain input once.

**Alternative: a side table from position to context.** Positions change during composition, through merging and key-side renaming, so the table would have to be rebuilt after each step. Rejected: carrying the context with the string needs no bookkeeping when values move.

### 3. The node cache is keyed by file and context

Contexts are interned: two contexts with the same names bound to the same definitions share one identifier. The node cache key becomes `(absolute path, context identifier)`. A file used from several places with equal contexts is still resolved once. Circular-inheritance detection keeps tracking absolute paths along the current chain.

### 4. Name lookup: local nodes first, then files

`find(N, ctx)` returns the local node `N` of `ctx` if there is one; otherwise it resolves `N` as a file with today's procedure (current file's directory, then `JF_PATH`), without any local-node directories. The optional suffix `?` applies to both.

A string-valued local node whose name has a file extension, such as `util.jq`, is read from memory with the reader for that extension, as it is read from its temporary file today.

Inside the definition of `x`, looking up `x` is reported as a circular reference: while a local node is being resolved, its `(context, name)` is on the chain that circular-inheritance detection already keeps.

### 5. `reflocal` evaluates a local node by context and name

`reflocal` and `reflocalexpr` are created per expression, as `ref` is, and receive the context of the expression's `contextString`. A jq module function that calls `reflocal` therefore uses the context of the calling expression without further work.

The evaluator gains a second kind of entry beside positions:

```text
localValue(ctx, name):
    key := (ctx id, name)
    if key in values:   return values[key]
    if key in pending:  error circular(...)      // chain names positions and local nodes
    push key
    v := definition of name in ctx, each eval:/raw: string evaluated with no position,
         in the context its contextString carries; results are final
    values[key] = v; pop key
    return v
```

`reflocal(p)` returns the value at `p[1:]` in `localValue(ctx, p[0])`, and reports an error when a step is missing; `null` is a value, not a missing step.

Expressions of a local node are compiled without a position. `$cur` and `$curexpr` are not bound, and the compiler error for them is reported as "a local node has no position". `parent` with no argument and `reftag` are registered to fail with the same message. `parentof`, `ref` with a path from the root, and `refexpr` work as elsewhere.

Key-side expressions register `reflocal` and `reflocalexpr` as functions that fail with "reflocal cannot be used in a key".

### 6. String dispatch

`reflocal` accepts an array or a string. A string is passed to `reflocalexpr`, which converts the path expression with `topatharray` and calls `reflocal`. `ref` keeps rejecting a string in this change.

## Risks / Trade-offs

- [A wrapped string reaches code that expects `string`, such as a type switch in merging or output] → Unwrap at the boundaries listed in Decision 2. Unit-test merging, marker grounding, key-side evaluation, and output with wrapped values, and search `internal/` for `.(string)` assertions on values while implementing.
- [A file used from many pulling nodes with different contexts is resolved many times] → Interning contexts makes equal contexts share work. Different contexts must be resolved separately, because their results can differ.
- [Existing configurations rely on sibling local nodes, on a file shadowing a local node, or on nested `$local` as data] → These are listed as breaking in the proposal and the changelog. Autotest cases whose expected output changes must each be one of those breaking changes.
- [Compiler errors for `$cur` are matched by message text from gojq] → Keep the match in one function with a unit test, so a gojq upgrade that changes the text fails a test, not a user.

## Migration Plan

- A configuration that used a sibling's local node moves the definition to the common puller, or pulls in the defining file itself.
- A configuration with a file and a local node of the same name renames one of them.
- A configuration that used, inside a node, a local node of a file pulled in at that node pulls the file in at the root instead.
- A nested `$local` that was meant as data is written `raw:$local`.
