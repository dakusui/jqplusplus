package internal

import (
	"encoding/json"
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
		return resolveRef(evaluator, path, currentPath, expression)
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
		return resolveRef(evaluator, path, currentPath, expression)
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
				return resolveRef(evaluator, p, currentPath, expression)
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
			return err
		}
		return ret
	}
}

// resolveRef returns the value of the position path, evaluated at that position.
// Returns an error if the position does not exist, if it is part of a circular
// reference, or if its evaluation fails.
func resolveRef(evaluator *Evaluator, path []any, currentPath []any, expression string) any {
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
