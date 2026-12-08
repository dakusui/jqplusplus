package internal

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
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
	// pool resolves the inheritances of a local node read by reflocal.
	pool *NodePool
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
	case ContextString:
		return x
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

// ContextString is a value-side "eval:" string, which keeps the context of
// the file it is written in through merging and key-side evaluation, so that
// reflocal in it finds names where the expression was written.
type ContextString struct {
	Text string
	Ctx  *Context
}

func (s ContextString) String() string {
	return s.Text
}

// MarshalJSON renders the string itself, so that diagnostics show the
// document as it was written.
func (s ContextString) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.Text)
}

// MarshalJSON renders the name itself.
func (n ContextName) MarshalJSON() ([]byte, error) {
	return json.Marshal(n.Name)
}

// MarshalJSON renders the text of the local node.
func (s localSource) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.text)
}

// wrapExpressions replaces every "eval:" string value found in v with a
// ContextString carrying ctx. Keys and entries of $extends and $includes are
// left as they are.
func wrapExpressions(v any, ctx *Context) any {
	switch x := v.(type) {
	case map[string]any:
		for k, child := range x {
			if k == Extends.String() || k == Includes.String() {
				continue
			}
			x[k] = wrapExpressions(child, ctx)
		}
		return x
	case []any:
		for i, child := range x {
			x[i] = wrapExpressions(child, ctx)
		}
		return x
	case string:
		if strings.HasPrefix(x, prefixEval) {
			return ContextString{Text: x, Ctx: ctx}
		}
		return x
	default:
		return v
	}
}

// plainCopy returns a deep copy of v in which every ContextString,
// ContextName, and string-valued local node is replaced by its text.
func plainCopy(v any) any {
	switch x := v.(type) {
	case map[string]any:
		m := make(map[string]any, len(x))
		for k, child := range x {
			m[k] = plainCopy(child)
		}
		return m
	case []any:
		a := make([]any, len(x))
		for i, child := range x {
			a[i] = plainCopy(child)
		}
		return a
	case ContextString:
		return x.Text
	case ContextName:
		return x.Name
	case localSource:
		return x.text
	default:
		return v
	}
}
