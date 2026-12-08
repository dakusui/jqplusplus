package internal

import (
	"fmt"
	"strconv"
)

// Context is the set of local nodes that names written in a file can refer
// to, as Principle 6 (Pull-Chain Scope) defines it. A context is never
// changed once it is complete.
type Context struct {
	// id identifies how the context was derived. Two contexts with the same
	// id have the same local nodes.
	id string
	// nodes maps the name of each local node to its definition. Names written
	// inside a definition are ContextNames carrying the context of the file
	// that defines it.
	nodes map[string]any
	// baseDir is the directory of the file whose names are looked up in this
	// context; a name that is not a local node is resolved as a file from it.
	baseDir string
}

// emptyContext is the context the file that is run is pulled into.
func emptyContext(baseDir string) *Context {
	return &Context{id: "-", nodes: map[string]any{}, baseDir: baseDir}
}

// Lookup returns the definition of the local node name, if the context has one.
func (c *Context) Lookup(name string) (any, bool) {
	if c == nil {
		return nil, false
	}
	v, ok := c.nodes[name]
	return v, ok
}

func (c *Context) String() string {
	return "context(" + c.id + ")"
}

// ContextName is an entry of $extends or $includes below the root of a file,
// which keeps the context of the file it is written in through merging, so
// that node-level resolution looks it up where it was written.
type ContextName struct {
	Name string
	Ctx  *Context
}

func (n ContextName) String() string {
	return n.Name
}

// combineContexts combines the scope of a pulled file with the context of
// the place it is pulled into. Through $extends the context of the puller
// wins; through $includes the pulled file's scope wins. Local nodes with the
// same name merge as content does.
func combineContexts(scope map[string]any, lookup *Context, kind InheritType) (map[string]any, error) {
	outer := map[string]any{}
	if lookup != nil {
		outer = lookup.nodes
	}
	if kind == Includes {
		return mergeObjects(DeepCopyAs(outer), DeepCopyAs(scope))
	}
	return mergeObjects(DeepCopyAs(scope), DeepCopyAs(outer))
}

// wrapNames replaces every string entry of $extends and $includes found in v
// with a ContextName carrying ctx. When skipRoot is true, the $extends and
// $includes of v itself are left as they are.
func wrapNames(v any, ctx *Context, skipRoot bool) {
	switch x := v.(type) {
	case map[string]any:
		for k, child := range x {
			if (k == Extends.String() || k == Includes.String()) && !skipRoot {
				if arr, ok := child.([]any); ok {
					for i, e := range arr {
						if s, ok := e.(string); ok {
							arr[i] = ContextName{Name: s, Ctx: ctx}
						}
					}
					continue
				}
			}
			wrapNames(child, ctx, false)
		}
	case []any:
		for _, child := range x {
			wrapNames(child, ctx, false)
		}
	}
}

// unwrapNames replaces every ContextName in v with its name.
func unwrapNames(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for k, child := range x {
			x[k] = unwrapNames(child)
		}
		return x
	case []any:
		for i, child := range x {
			x[i] = unwrapNames(child)
		}
		return x
	case ContextName:
		return x.Name
	default:
		return v
	}
}

// checkNoNestedLocal reports a $local key anywhere in v. path is the path of
// v in its file.
func checkNoNestedLocal(v any, path []any) error {
	switch x := v.(type) {
	case map[string]any:
		for _, k := range sortedKeys(x) {
			p := append(append([]any{}, path...), k)
			if k == "$local" {
				return fmt.Errorf("$local is allowed only at the root of a file: at '%s'", toPathExpression(p))
			}
			if err := checkNoNestedLocal(x[k], p); err != nil {
				return err
			}
		}
	case []any:
		for i, child := range x {
			if err := checkNoNestedLocal(child, append(append([]any{}, path...), i)); err != nil {
				return err
			}
		}
	}
	return nil
}

// contextInterner gives each distinct derivation of a context a short id.
type contextInterner struct {
	ids map[string]string
}

func (in *contextInterner) intern(derivation string) string {
	if id, ok := in.ids[derivation]; ok {
		return id
	}
	id := strconv.Itoa(len(in.ids) + 1)
	in.ids[derivation] = id
	return id
}
