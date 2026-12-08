package internal

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Evaluator performs value-side evaluation on demand.
//
// Each position (the path at which a value appears in the source document) is
// evaluated the first time its value is needed, either because the output needs
// it or because a reference asks for it, and the result is remembered.
//
//   - A "raw:" string evaluates to the rest of the string; that remainder is final.
//   - An "eval:" string is run as a jq expression at its own position, with the
//     unchanged source document as its input; the result is final at every depth.
//   - An object or array evaluates each member at the member's own position.
//   - Anything else evaluates to itself.
//
// Values are never changed once they are built, so finished positions may
// share structure with each other and with the source document. Evaluate
// copies the whole result once, when it hands it to its caller, so that code
// outside the evaluator cannot change what the evaluator remembers.
type Evaluator struct {
	source map[string]any
	// input is source with every ContextString replaced by its text: the
	// input (.) of every expression.
	input          map[string]any
	invocationSpec InvocationSpec
	baseDir        string
	searchPaths    []string
	// values holds finished positions, keyed by positionKey, and finished
	// local nodes, keyed by localKey.
	values map[string]any
	// pending holds the positions and local nodes being evaluated, in order:
	// the current chain.
	pending []pendingEntry
	// onEvaluate, when set, is called each time a position starts being evaluated
	// (that is, when its value is not cached yet). It exists for tests.
	onEvaluate func(path []any)
	// onEvaluateLocal, when set, is called each time a local node starts being
	// evaluated. It exists for tests.
	onEvaluateLocal func(ctx *Context, name string)
}

type pendingEntry struct {
	key   string
	label string
}

// NewEvaluator creates an evaluator for source, the document after key-side
// evaluation and before value-side evaluation.
func NewEvaluator(source map[string]any, invocationSpec InvocationSpec, baseDir string, searchPaths []string) *Evaluator {
	return &Evaluator{
		source:         source,
		input:          plainCopy(source).(map[string]any),
		invocationSpec: invocationSpec,
		baseDir:        baseDir,
		searchPaths:    searchPaths,
		values:         map[string]any{},
	}
}

// Evaluate returns the whole document with every value-side position
// evaluated, as a deep copy that the caller may change freely.
func (e *Evaluator) Evaluate() (map[string]any, error) {
	v, err := e.ValueAt([]any{})
	if err != nil {
		return nil, err
	}
	return DeepCopy(v).(map[string]any), nil
}

// ValueAt returns the value of the position path, evaluating it if needed.
// The value may share structure with other positions and must not be changed.
func (e *Evaluator) ValueAt(path []any) (any, error) {
	return e.evaluate(normalizePath(path))
}

// Has tells whether path names a position in the source document.
func (e *Evaluator) Has(path []any) bool {
	_, ok := GetAtPath(e.source, normalizePath(path))
	return ok
}

// evaluate returns the value of the position path. The returned value may be
// shared with the cache and must not be changed.
func (e *Evaluator) evaluate(path []any) (any, error) {
	key := positionKey(path)
	if v, ok := e.values[key]; ok {
		return v, nil
	}
	src, ok := GetAtPath(e.source, path)
	if !ok {
		return nil, fmt.Errorf("path: %v not found in object: %s", toPathExpression(path), marshal(e.source))
	}
	if err := e.enter(key, toPathExpression(path)); err != nil {
		return nil, err
	}
	defer e.leave()
	if e.onEvaluate != nil {
		e.onEvaluate(path)
	}

	var ret any
	switch x := src.(type) {
	case ContextString:
		v, err := e.evaluateString(x.Text, path, x.Ctx)
		if err != nil {
			return nil, err
		}
		ret = v
	case string:
		v, err := e.evaluateString(x, path, nil)
		if err != nil {
			return nil, err
		}
		ret = v
	case map[string]any:
		m := make(map[string]any, len(x))
		// Members are visited in key order so that diagnostics, such as the
		// chain of a circular reference, do not vary from run to run.
		for _, k := range sortedKeys(x) {
			v, err := e.evaluate(appendPath(path, k))
			if err != nil {
				return nil, err
			}
			m[k] = v
		}
		ret = m
	case []any:
		a := make([]any, len(x))
		for i := range x {
			v, err := e.evaluate(appendPath(path, i))
			if err != nil {
				return nil, err
			}
			a[i] = v
		}
		ret = a
	default:
		ret = x
	}
	e.values[key] = ret
	return ret, nil
}

// evaluateString evaluates a string found in the source at path. ctx is the
// context of the file in which the string is written.
func (e *Evaluator) evaluateString(str string, path []any, ctx *Context) (any, error) {
	if strings.HasPrefix(str, prefixRaw) {
		return str[len(prefixRaw):], nil
	}
	if !strings.HasPrefix(str, prefixEval) {
		return str, nil
	}
	pathexpr, err := PathArrayToPathExpression(path)
	if err != nil {
		return nil, err
	}
	expr, expectedType := extractExpressionAndExpectedType(str[len(prefixEval):])
	spec := FromSpec(&e.invocationSpec).
		AddVariable("$cur", path).
		AddVariable("$curexpr", pathexpr).
		AddFunction(CreateToPathArrayFunc()).
		AddFunction(CreateToPathExprFunc()).
		AddFunction(CreateParentOfFunc(path, str)).
		AddFunction(CreateParentFunc(path, str)).
		AddFunction(CreateRefFunc(e, path, str)).
		AddFunction(CreateRefExprFunc(e, path, str)).
		AddFunction(CreateRefTagFunc(e, path, str)).
		AddFunction(CreateRefLocalFunc(e, ctx, str)).
		AddFunction(CreateRefLocalExprFunc(e, ctx, str)).
		AddFunction(CreateReadFileFunc(e.source, path, str, e.baseDir, e.searchPaths)).
		Build()
	ret, err := EvaluateExpression(e.input, expr, []JSONType{expectedType}, *spec)
	if err != nil {
		return nil, fmt.Errorf("%v: in expression: %v at: %v", err, str, toPathExpression(path))
	}
	return ret, nil
}

// errNoPosition is reported when an expression in a local node read by
// reflocal uses something that needs a position.
const errNoPosition = "a local node has no position"

// evaluateLocalString evaluates a string of a local node read by reflocal,
// which has no position. ctx is the context of the file in which the string is
// written.
func (e *Evaluator) evaluateLocalString(str string, ctx *Context, name string) (any, error) {
	if strings.HasPrefix(str, prefixRaw) {
		return str[len(prefixRaw):], nil
	}
	if !strings.HasPrefix(str, prefixEval) {
		return str, nil
	}
	expr, expectedType := extractExpressionAndExpectedType(str[len(prefixEval):])
	noPosition := func(fname string, minArity, maxArity int) (string, int, int, func(any, []any) any) {
		return fname, minArity, maxArity, func(any, []any) any {
			return fmt.Errorf("%s: %s cannot be used in it", errNoPosition, fname)
		}
	}
	baseDir := e.baseDir
	if ctx != nil && ctx.baseDir != "" {
		baseDir = ctx.baseDir
	}
	spec := FromSpec(&e.invocationSpec).
		AddFunction(CreateToPathArrayFunc()).
		AddFunction(CreateToPathExprFunc()).
		AddFunction(CreateParentOfFunc(nil, str)).
		AddFunction(noPosition("parent", 0, 1)).
		AddFunction(CreateRefFunc(e, nil, str)).
		AddFunction(CreateRefExprFunc(e, nil, str)).
		AddFunction(noPosition("reftag", 1, 1)).
		AddFunction(CreateRefLocalFunc(e, ctx, str)).
		AddFunction(CreateRefLocalExprFunc(e, ctx, str)).
		AddFunction(CreateReadFileFunc(e.source, nil, str, baseDir, e.searchPaths)).
		Build()
	ret, err := EvaluateExpression(e.input, expr, []JSONType{expectedType}, *spec)
	if err != nil {
		if isUndefinedPositionVariable(err) {
			err = fmt.Errorf("%s: $cur and $curexpr cannot be used in it", errNoPosition)
		}
		return nil, fmt.Errorf("%v: in expression: %v in local node %q", err, str, name)
	}
	return ret, nil
}

// isUndefinedPositionVariable tells whether err is the compiler's report of
// $cur or $curexpr being used where they are not defined.
func isUndefinedPositionVariable(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "variable not defined: $cur")
}

// LocalValue returns the value of the local node name in ctx, evaluated once
// for each context. The value may share structure with other values and must
// not be changed.
func (e *Evaluator) LocalValue(ctx *Context, name string) (any, error) {
	def, ok := ctx.Lookup(name)
	if !ok {
		return nil, fmt.Errorf("local node %q is not found", name)
	}
	key := localKey(ctx, name)
	if v, ok := e.values[key]; ok {
		return v, nil
	}
	if err := e.enter(key, fmt.Sprintf("local node %q", name)); err != nil {
		return nil, err
	}
	defer e.leave()
	if e.onEvaluateLocal != nil {
		e.onEvaluateLocal(ctx, name)
	}

	var v any
	switch d := def.(type) {
	case map[string]any:
		if ctx.pool == nil {
			return nil, fmt.Errorf("local node %q cannot be resolved", name)
		}
		obj, _, err := ctx.pool.pullLocalNode(name, d, ctx)
		if err != nil {
			return nil, err
		}
		v = obj
	case localSource:
		v = wrapExpressions(d.text, d.ctx)
	default:
		v = d
	}
	ret, err := e.evaluateLocal(v, ctx, name)
	if err != nil {
		return nil, err
	}
	e.values[key] = ret
	return ret, nil
}

// evaluateLocal evaluates the strings of v, part of the local node name found
// in ctx, each in the context it carries.
func (e *Evaluator) evaluateLocal(v any, ctx *Context, name string) (any, error) {
	switch x := v.(type) {
	case ContextString:
		return e.evaluateLocalString(x.Text, x.Ctx, name)
	case string:
		return e.evaluateLocalString(x, ctx, name)
	case map[string]any:
		m := make(map[string]any, len(x))
		for _, k := range sortedKeys(x) {
			r, err := e.evaluateLocal(x[k], ctx, name)
			if err != nil {
				return nil, err
			}
			m[k] = r
		}
		return m, nil
	case []any:
		a := make([]any, len(x))
		for i := range x {
			r, err := e.evaluateLocal(x[i], ctx, name)
			if err != nil {
				return nil, err
			}
			a[i] = r
		}
		return a, nil
	default:
		return plainCopy(x), nil
	}
}

// enter pushes key onto the pending chain, or reports a circular reference
// when key is already on it.
func (e *Evaluator) enter(key, label string) error {
	for i, p := range e.pending {
		if p.key == key {
			chain := make([]string, 0, len(e.pending)-i+1)
			for _, q := range e.pending[i:] {
				chain = append(chain, q.label)
			}
			chain = append(chain, label)
			return fmt.Errorf("circular reference detected: %v", strings.Join(chain, " -> "))
		}
	}
	e.pending = append(e.pending, pendingEntry{key: key, label: label})
	return nil
}

func (e *Evaluator) leave() {
	e.pending = e.pending[:len(e.pending)-1]
}

func localKey(ctx *Context, name string) string {
	b, err := json.Marshal([]string{"local", ctx.id, name})
	if err != nil {
		panic(err)
	}
	return string(b)
}

// positionKey returns a string that identifies a position. Unlike a path
// expression, it cannot confuse a key containing a dot with a nested key.
func positionKey(path []any) string {
	b, err := json.Marshal(path)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func appendPath(path []any, seg any) []any {
	ret := make([]any, len(path), len(path)+1)
	copy(ret, path)
	return append(ret, seg)
}

// normalizePath turns integral numbers that jq may hand over as float64 into
// the int segments GetAtPath expects.
func normalizePath(path []any) []any {
	ret := make([]any, len(path))
	for i, seg := range path {
		if f, ok := seg.(float64); ok && f == float64(int(f)) {
			ret[i] = int(f)
			continue
		}
		ret[i] = seg
	}
	return ret
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
