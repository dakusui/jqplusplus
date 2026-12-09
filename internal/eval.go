package internal

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/itchyny/gojq"
)

type JSONType int

const (
	Null = iota
	Bool
	String
	Number
	Array
	Object
)

func (t JSONType) String() string {
	switch t {
	case Null:
		return "null"
	case Bool:
		return "bool"
	case String:
		return "string"
	case Number:
		return "number"
	case Array:
		return "array"
	case Object:
		return "object"
	default:
		return "unknown"
	}
}

// EvaluateExpression applies a jq expression to the provided input object, validates the result type,
// and returns it in the specified type.
// EvaluateExpression applies a jq expression to the provided input object, validates the result type,
// and returns it in the specified type.
//
// NOTE: Custom jq functions/modules are enabled by compiling the parsed query with compiler options
// (e.g., gojq.WithFunction, gojq.WithModuleLoader, ...).
func EvaluateExpression(
	input any,
	expression string,
	expectedTypes []JSONType,
	invocationSpec InvocationSpec,
) (any, error) {
	// Parse the jq expression
	expressionWithImportStatements := composeExpressionString(expression, invocationSpec.ModuleNames())
	query, err := gojq.Parse(expressionWithImportStatements)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate jq expression: '%v' error: %w", expressionWithImportStatements, err)
	}

	var options []gojq.CompilerOption
	options = append(options, invocationSpec.CompilerOptions()...)
	for _, f := range invocationSpec.Functions() {
		options = append(options, gojq.WithFunction(f.Name, f.MinArity, f.MaxArity, f.Func))
	}

	// Compile the jq query (this is where custom functions/modules are wired in)
	code, err := gojq.Compile(query, append(options, gojq.WithVariables(invocationSpec.VariableNames()))...)
	if err != nil {
		return nil, fmt.Errorf("failed to compile jq expression: %w", err)
	}

	// Run the compiled jq code
	var values []any
	values = invocationSpec.VariableValues()

	iter := code.Run(input, values...)
	result, ok := iter.Next()
	if !ok {
		return nil, fmt.Errorf("no result produced by jq expression")
	}

	// Check if the result is an error
	if err, isErr := result.(error); isErr {
		return nil, err
	}

	// Validate and return the result based on the expected type
	expected := isExpected(result, expectedTypes...)
	if !expected {
		return nil, fmt.Errorf("result type mismatch: expected one of %s but got %T(%v)", expectedTypes, result, marshal(result))
	}
	return result, nil
}

func composeExpressionString(expression string, moduleNames []string) string {
	joinedModuleNames := Map(moduleNames, func(each string) string {
		return fmt.Sprintf(`import "%s" as %s`, each, each)
	})
	expressionString := strings.Join(append(joinedModuleNames, expression), "; ")
	return expressionString
}

func isExpected(v any, expectedTypes ...JSONType) bool {
	for _, each := range expectedTypes {
		switch each {
		case String:
			if _, ok := v.(string); ok {
				return true
			}
		case Array:
			k := reflect.TypeOf(v).Kind()
			if k == reflect.Slice || k == reflect.Array {
				return true
			}
		case Object:
			if _, ok := v.(map[string]any); ok {
				return true
			}
		case Number:
			switch v.(type) {
			case float64:
				return true
			case int:
				return true
			case int64:
				return true
			default:
				continue
			}
		case Bool:
			if _, ok := v.(bool); ok {
				return true
			}
		case Null:
			if v == nil {
				return true
			}
		default:
			continue
		}
	}
	return false
}

func toStringArray(v any) []string {
	switch x := v.(type) {
	case string:
		return []string{v.(string)}
	case []string:
		return v.([]string)
	case []any:
		ret := make([]string, len(x))
		for i, each := range x {
			s, ok := each.(string)
			if !ok {
				panic(fmt.Sprintf("Unexpected element type: %T (%v)", each, each))
			}
			ret[i] = s
		}
		return ret
	default:
		panic(fmt.Sprintf("Unexpected type: %v (%v)", x, v))
	}
}

// ProcessKeySide evaluates the eval: and raw: keys of every object in obj_, a
// document whose root may be a value of any kind.
func ProcessKeySide(obj_ any, ttl int, invocationSpec InvocationSpec, dir string, paths []string) (any, error) {
	ret := DeepCopyAs(obj_)
	keyHavingPrefixForProcessing := func(path []any) bool {
		last := path[len(path)-1]
		switch last.(type) {
		case string:
			break
		default:
			return false
		}
		key := last.(string)
		return strings.HasPrefix(key, "eval:") || strings.HasPrefix(key, "raw:")
	}
	type keyChange struct {
		// The last element must be a string
		Before []any
		// An array each of which should replace the last element of Before.
		After []string
	}
	// Process keys
	pathsToBeProcessed := Paths(ret, keyHavingPrefixForProcessing)
	if len(pathsToBeProcessed) == 0 {
		return ret, nil
	}
	if ttl <= 0 {
		panic(fmt.Sprintf("ttl is 0, %v entries left.(%v)", len(pathsToBeProcessed), pathsToBeProcessed))
	}
	// Expressions read the document with every ContextString replaced by its text.
	input := plainCopy(ret)
	var keyChanges []keyChange
	for _, p := range pathsToBeProcessed {
		str := p[len(p)-1]
		if strings.HasPrefix(str.(string), "raw:") {
			keyChanges = append(keyChanges, keyChange{
				Before: p,
				After:  []string{str.(string)[len("raw:"):]},
			})
			continue
		} else if strings.HasPrefix(str.(string), "eval:") {
			expr, t := extractExpressionAndExpectedType(str.(string)[len("eval:"):])
			if t != String && t != Array {
				panic(fmt.Sprintf("Last element of path must be a string or an array: %v", p))
			}
			builder := FromSpec(&invocationSpec).
				AddVariable("$cur", p[0:len(p)-1])
			for _, f := range CreateKeySideRefLocalFuncs() {
				builder = builder.AddFunction(f[0].(string), f[1].(int), f[2].(int), f[3].(func(any, []any) any))
			}
			v, err := EvaluateExpression(input, expr, []JSONType{String, Array}, *builder.Build())
			if err != nil {
				if errors.Is(err, errRefLocalInKey) {
					return nil, fmt.Errorf("%v: in key: %v at: %v", err, str, toPathExpression(p[0:len(p)-1]))
				}
				panic(fmt.Sprintf("Failed to evaluate jq expression: %v", err))
			}
			keyChanges = append(keyChanges, keyChange{
				Before: p,
				After:  toStringArray(v),
			})
			continue
		}
		panic(fmt.Sprintf("Last element of path must start with eval: or raw: %v", p))
	}
	for _, c := range keyChanges {
		var v any
		v, ok := GetAtPath(ret, c.Before)
		if !ok {
			panic(fmt.Sprintf("failed to find key: %v", c.Before))
		}
		if !RemovePath(ret, c.Before) {
			panic(fmt.Sprintf("Missing path: %v", c.Before))
		}
		for _, l := range c.After {
			p := DeepCopyAs(c.Before)
			p[len(p)-1] = l
			PutAtPath(ret, p, DeepCopyAs(v))
		}
	}
	return ProcessKeySide(ret, ttl-1, invocationSpec, "", nil)
}

const prefixRaw = "raw:"
const prefixEval = "eval:"

func extractExpressionAndExpectedType(expr string) (string, JSONType) {
	i := strings.IndexRune(expr, ':')
	if i < 0 {
		return expr, String
	}
	typeToken := expr[0:i]
	exprToken := expr[i+1:]
	switch typeToken {
	case "string":
		return exprToken, String
	case "number":
		return exprToken, Number
	case "null":
		return exprToken, Null
	case "bool":
		return exprToken, Bool
	case "object":
		return exprToken, Object
	case "array":
		return exprToken, Array
	default:
		return expr, String
	}
}

func EmptyInvocationSpec() InvocationSpec {
	return InvocationSpec{}
}
