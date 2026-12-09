package internal

import (
	"encoding/json"
	"errors"
	"fmt"
)

// CreateToPathArrayFunc returns a builtin function descriptor for "topatharray".
// The builtin takes one argument: a path expression string (e.g. "$.foo.bar[0]").
// It returns the path as a slice of path segments (path array), or an error if
// the expression is invalid. The returned tuple is (name, minArgs, maxArgs, impl).
func CreateToPathArrayFunc() (string, int, int, func(any, []any) any) {
	return "topatharray", 1, 1, func(input any, args []any) any {
		ret, err := PathExpressionToPathArray(args[0].(string))
		if err != nil {
			return err
		}
		return ret
	}
}

// CreateToPathExprFunc returns a builtin function descriptor for "topathexpr".
// The builtin takes one argument: a path array (slice of path segments).
// It returns the path as an expression string (e.g. "$.foo.bar[0]"), or an error
// if the path is invalid. The returned tuple is (name, minArgs, maxArgs, impl).
func CreateToPathExprFunc() (string, int, int, func(any, []any) any) {
	return "topathexpr", 1, 1, func(input any, args []any) any {
		ret, err := PathArrayToPathExpression(args[0].([]any))
		if err != nil {
			return err
		}
		return ret
	}
}

// CreateParentOfFunc returns a builtin function descriptor for "parentof".
// The builtin takes a path array and an optional level count (default 1), and
// returns the path with the last level(s) removed. currentPath and expression
// are used for error reporting. The returned tuple is (name, minArgs, maxArgs, impl).
func CreateParentOfFunc(currentPath []any, expression string) (string, int, int, func(any, []any) any) {
	return "parentof", 1, 2, func(input any, args []any) any {
		return resolveParent(args, expression, currentPath)
	}
}

// CreateParentFunc returns a builtin function descriptor for "parent".
// The builtin takes zero or one argument (parent level count; default 1) and
// returns the parent of the current path. currentPath and expression are used
// for error reporting. The returned tuple is (name, minArgs, maxArgs, impl).
func CreateParentFunc(currentPath []any, expression string) (string, int, int, func(any, []any) any) {
	return "parent", 0, 1, func(input any, args []any) any {
		return resolveParent(append([]any{currentPath}, args...), expression, currentPath)
	}
}

// resolveParent is the shared implementation for "parent" and "parentof".
// args[0] must be a path array; args[1] if present must be the number of
// levels to go up. Returns the path with the last levels segments removed, or an error.
func resolveParent(args []any, expression string, currentPath []any) any {
	levels := 1

	expressionAndLocation := fmt.Sprintf("in expression: '%v'; at '%v'", expression, toPathExpression(currentPath))

	if len(args) == 2 {
		// Check if args[2] is an int
		v := args[1]
		levelArgs, ok := v.(int)
		if !ok {
			return fmt.Errorf("an int expected but got '%v': %v", v, expressionAndLocation)
		}
		levels = levelArgs
	}

	pathArg := args[0]
	path, ok := pathArg.([]any)
	if !ok {
		return fmt.Errorf("an array expected but got '%v': %v", pathArg, expressionAndLocation)
	}

	if len(path) < levels {
		return fmt.Errorf("value less than or equal to %v expected but got '%v': %v", len(path), levels, expressionAndLocation)
	}
	return path[0 : len(path)-levels]
}

// CreateRefFunc returns a builtin function descriptor for "ref".
// The builtin takes one argument: a path array. It returns the value of the
// position at that path, evaluated at that position, as it appears in the output.
// currentPath and expression are used for error reporting.
// The returned tuple is (name, minArgs, maxArgs, impl).
func CreateRefFunc(evaluator *Evaluator, currentPath []any, expression string) (string, int, int, func(any, []any) any) {
	return "ref", 1, 1, func(input any, args []any) any {
		pathArg := args[0]
		path, ok := pathArg.([]any)
		if !ok {
			return fmt.Errorf("expression: %s at %v; ret(%v); %v must be an array", expression, currentPath, args, pathArg)
		}
		return resolveRef(evaluator, path, expression)
	}
}

// CreateRefExprFunc returns a builtin function descriptor for "refexpr".
// The builtin takes one argument: a path expression string (e.g. "$.foo.bar").
// It returns the value of the position at that path, like "ref".
// The returned tuple is (name, minArgs, maxArgs, impl).
func CreateRefExprFunc(evaluator *Evaluator, currentPath []any, expression string) (string, int, int, func(any, []any) any) {
	return "refexpr", 1, 1, func(input any, args []any) any {
		pathArg := args[0]
		pathexp, ok := pathArg.(string)
		if !ok {
			return fmt.Errorf("expression: %s at %v; ret(%v); %v must be a string", expression, currentPath, args, pathArg)
		}
		path, err := PathExpressionToPathArray(pathexp)
		if err != nil {
			return err
		}
		return resolveRef(evaluator, path, expression)
	}
}

// CreateRefTagFunc returns a builtin function descriptor for "reftag".
// The builtin takes one argument: a tag name (string). It searches upward from
// the current path for the nearest enclosing object that has the tag as a key,
// and returns the value of that position, like "ref".
// The returned tuple is (name, minArgs, maxArgs, impl).
func CreateRefTagFunc(evaluator *Evaluator, currentPath []any, expression string) (string, int, int, func(any, []any) any) {
	return "reftag", 1, 1, func(input any, args []any) any {
		tagArg := args[0]
		tag, ok := tagArg.(string)
		if !ok {
			return fmt.Errorf("expression: %s at %v; ret(%v); %v must be a string", expression, currentPath, args, tagArg)
		}
		for i := len(currentPath) - 1; i >= 0; i-- {
			p := appendPath(currentPath[0:i], tag)
			if evaluator.Has(p) {
				return resolveRef(evaluator, p, expression)
			}
		}
		return fmt.Errorf("tag: '%v' cannot be found from path: %v in obect: %v", tag, currentPath, marshal(evaluator.source))
	}
}

// CreateReadFileFunc returns a builtin function descriptor for "readfile".
// The builtin takes one argument: a filename (string). The file is resolved
// relative to baseDir and searchPaths, read, and parsed as JSON. currentPath
// and expression are used for error reporting. The returned tuple is (name, minArgs, maxArgs, impl).
func CreateReadFileFunc(self any, currentPath []any, expression string, baseDir string, searchPaths []string) (string, int, int, func(any, []any) any) {
	return "readfile", 1, 1, func(input any, args []any) any {
		filenameArg := args[0]
		targetFile, ok := filenameArg.(string)
		if !ok {
			return fmt.Errorf("expression: %s at %v; ret(%v); %v must be an array", expression, currentPath, args, filenameArg)
		}
		absPath, err := ResolveFilePath(targetFile, baseDir, searchPaths)
		if err != nil {
			return err
		}
		ret, _, err := ReadFileAsJSONElement(absPath)
		if err != nil {
			return fmt.Errorf("%v: failed to read file: %s", err, absPath)
		}
		return ret
	}
}

// resolveRef returns the value of the position path, evaluated at that position.
// Returns an error if the position does not exist, if it is part of a circular
// reference, or if its evaluation fails.
func resolveRef(evaluator *Evaluator, path []any, expression string) any {
	if !evaluator.Has(path) {
		return fmt.Errorf("path: %v in expression: %v not found in object: %s", toPathExpression(path), expression, marshal(evaluator.source))
	}
	ret, err := evaluator.ValueAt(path)
	if err != nil {
		return err
	}
	return ret
}

func marshal(v any) any {
	ret, err := json.Marshal(v)
	if err != nil {
		return v
	}
	return string(ret)
}

// CreateRefLocalFunc returns a builtin function descriptor for "reflocal".
// The builtin takes one argument: a path array whose first element is the
// name of a local node, or a path expression string, which it passes to
// "reflocalexpr". It returns the value at the rest of the path in the value
// of that local node, found in ctx, the context of the file in which the
// expression is written. The returned tuple is (name, minArgs, maxArgs, impl).
func CreateRefLocalFunc(evaluator *Evaluator, ctx *Context, expression string) (string, int, int, func(any, []any) any) {
	return "reflocal", 1, 1, func(input any, args []any) any {
		switch p := args[0].(type) {
		case []any:
			return resolveRefLocal(evaluator, ctx, p, expression)
		case string:
			return resolveRefLocalExpr(evaluator, ctx, p, expression)
		default:
			return fmt.Errorf("expression: %s; reflocal(%v): the argument must be an array or a string", expression, marshal(args[0]))
		}
	}
}

// CreateRefLocalExprFunc returns a builtin function descriptor for
// "reflocalexpr". The builtin takes one argument: a path expression string
// (e.g. ".db.host") whose first segment is the name of a local node, and
// returns the value at that path, like "reflocal".
// The returned tuple is (name, minArgs, maxArgs, impl).
func CreateRefLocalExprFunc(evaluator *Evaluator, ctx *Context, expression string) (string, int, int, func(any, []any) any) {
	return "reflocalexpr", 1, 1, func(input any, args []any) any {
		pathexp, ok := args[0].(string)
		if !ok {
			return fmt.Errorf("expression: %s; reflocalexpr(%v): the argument must be a string", expression, marshal(args[0]))
		}
		return resolveRefLocalExpr(evaluator, ctx, pathexp, expression)
	}
}

// errRefLocalInKey is returned by reflocal and reflocalexpr in a key-side
// expression.
var errRefLocalInKey = errors.New("reflocal cannot be used in a key")

// CreateKeySideRefLocalFuncs returns descriptors for "reflocal" and
// "reflocalexpr" that fail, because key-side expressions cannot read local
// nodes.
func CreateKeySideRefLocalFuncs() [][4]any {
	f := func(any, []any) any {
		return errRefLocalInKey
	}
	return [][4]any{{"reflocal", 1, 1, f}, {"reflocalexpr", 1, 1, f}}
}

func resolveRefLocalExpr(evaluator *Evaluator, ctx *Context, pathexp string, expression string) any {
	path, err := PathExpressionToPathArray(pathexp)
	if err != nil {
		return err
	}
	return resolveRefLocal(evaluator, ctx, path, expression)
}

// resolveRefLocal returns the value at path[1:] in the value of the local
// node path[0] in ctx. A missing name or step is an error; null is a value.
func resolveRefLocal(evaluator *Evaluator, ctx *Context, path []any, expression string) any {
	if len(path) == 0 {
		return fmt.Errorf("expression: %s; reflocal: the path is empty", expression)
	}
	name, ok := path[0].(string)
	if !ok {
		return fmt.Errorf("expression: %s; reflocal(%v): the first element must be the name of a local node", expression, marshal(path))
	}
	v, err := evaluator.LocalValue(ctx, name)
	if err != nil {
		return err
	}
	rest := normalizePath(path[1:])
	ret, ok := GetAtPath(v, rest)
	if !ok {
		p, _ := PathArrayToPathExpression(path)
		return fmt.Errorf("%s is not found in local node %q", p, name)
	}
	return DeepCopy(ret)
}
