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
	source         map[string]any
	invocationSpec InvocationSpec
	baseDir        string
	searchPaths    []string
	// values holds finished positions, keyed by positionKey.
	values map[string]any
	// pending holds the positions being evaluated, in order: the current chain.
	pending [][]any
	// onEvaluate, when set, is called each time a position starts being evaluated
	// (that is, when its value is not cached yet). It exists for tests.
	onEvaluate func(path []any)
}

// NewEvaluator creates an evaluator for source, the document after key-side
// evaluation and before value-side evaluation.
func NewEvaluator(source map[string]any, invocationSpec InvocationSpec, baseDir string, searchPaths []string) *Evaluator {
	return &Evaluator{
		source:         source,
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
	for i, p := range e.pending {
		if positionKey(p) == key {
			return nil, e.circularReferenceError(i, path)
		}
	}
	src, ok := GetAtPath(e.source, path)
	if !ok {
		return nil, fmt.Errorf("path: %v not found in object: %s", toPathExpression(path), marshal(e.source))
	}

	e.pending = append(e.pending, path)
	defer func() { e.pending = e.pending[:len(e.pending)-1] }()
	if e.onEvaluate != nil {
		e.onEvaluate(path)
	}

	var ret any
	switch x := src.(type) {
	case string:
		v, err := e.evaluateString(x, path)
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

// evaluateString evaluates a string found in the source at path.
func (e *Evaluator) evaluateString(str string, path []any) (any, error) {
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
		AddFunction(CreateReadFileFunc(e.source, path, str, e.baseDir, e.searchPaths)).
		Build()
	ret, err := EvaluateExpression(e.source, expr, []JSONType{expectedType}, *spec)
	if err != nil {
		return nil, fmt.Errorf("%v: in expression: %v at: %v", err, str, toPathExpression(path))
	}
	return ret, nil
}

// circularReferenceError reports the cycle found when path is asked for while
// it is still being evaluated: the positions of the pending chain from path's
// first occurrence onwards, in the order they were entered, then path again.
func (e *Evaluator) circularReferenceError(from int, path []any) error {
	chain := make([]string, 0, len(e.pending)-from+1)
	for _, p := range e.pending[from:] {
		chain = append(chain, toPathExpression(p))
	}
	chain = append(chain, toPathExpression(path))
	return fmt.Errorf("circular reference detected: %v", strings.Join(chain, " -> "))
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
