package internal

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/itchyny/gojq"
)

func parseJSONObject(t *testing.T, s string) map[string]any {
	t.Helper()
	var ret map[string]any
	if err := json.Unmarshal([]byte(s), &ret); err != nil {
		t.Fatalf("invalid JSON in test: %v: %s", err, s)
	}
	return ret
}

func evaluateJSON(t *testing.T, s string, spec InvocationSpec) map[string]any {
	t.Helper()
	ret, err := NewEvaluator(parseJSONObject(t, s), spec, "", nil).Evaluate()
	if err != nil {
		t.Fatalf("evaluation failed: %v", err)
	}
	return ret
}

func assertJSONEqual(t *testing.T, expected string, actual any) {
	t.Helper()
	var e any
	if err := json.Unmarshal([]byte(expected), &e); err != nil {
		t.Fatalf("invalid expected JSON: %v", err)
	}
	// Round-trip actual so that numeric types compare equal.
	b, err := json.Marshal(actual)
	if err != nil {
		t.Fatalf("cannot marshal actual value: %v", err)
	}
	var a any
	_ = json.Unmarshal(b, &a)
	if !reflect.DeepEqual(e, a) {
		t.Errorf("expected %s but got %s", expected, string(b))
	}
}

func TestEvaluator_CurAtNestedPositions(t *testing.T) {
	ret := evaluateJSON(t, `{
	  "a": {"b": {"c": "eval:array:$cur"}},
	  "arr": ["x", "eval:array:$cur", {"d": "eval:string:$curexpr"}]
	}`, EmptyInvocationSpec())
	assertJSONEqual(t, `{
	  "a": {"b": {"c": ["a", "b", "c"]}},
	  "arr": ["x", ["arr", 1], {"d": ".arr[2].d"}]
	}`, ret)
}

func TestEvaluator_ReferenceReturnsValueAtTargetPosition(t *testing.T) {
	ret := evaluateJSON(t, `{
	  "x": "eval:array:ref([\"y\"])",
	  "y": "eval:array:$cur",
	  "z": "eval:array:refexpr(\".y\")"
	}`, EmptyInvocationSpec())
	assertJSONEqual(t, `{"x": ["y"], "y": ["y"], "z": ["y"]}`, ret)
}

func TestEvaluator_ReftagReturnsValueAtTargetPosition(t *testing.T) {
	ret := evaluateJSON(t, `{
	  "tag": "eval:array:$cur",
	  "a": {"b": "eval:array:reftag(\"tag\")"}
	}`, EmptyInvocationSpec())
	assertJSONEqual(t, `{"tag": ["tag"], "a": {"b": ["tag"]}}`, ret)
}

func TestEvaluator_PositionReferencedTwiceIsEvaluatedOnce(t *testing.T) {
	e := NewEvaluator(parseJSONObject(t, `{
	  "x": "eval:string:ref([\"t\"])",
	  "t": "eval:string:\"T\"",
	  "y": "eval:string:ref([\"t\"])"
	}`), EmptyInvocationSpec(), "", nil)
	counts := map[string]int{}
	e.onEvaluate = func(path []any) { counts[positionKey(path)]++ }
	ret, err := e.Evaluate()
	if err != nil {
		t.Fatalf("evaluation failed: %v", err)
	}
	assertJSONEqual(t, `{"x": "T", "t": "T", "y": "T"}`, ret)
	for _, p := range [][]any{{}, {"x"}, {"t"}, {"y"}} {
		if counts[positionKey(p)] != 1 {
			t.Errorf("position %v evaluated %d times; want 1 (all counts: %v)", p, counts[positionKey(p)], counts)
		}
	}
}

func TestEvaluator_ExpressionResultsAreFinal(t *testing.T) {
	ret := evaluateJSON(t, `{
	  "s": "eval:string:\"eval:array:$cur\"",
	  "o": "eval:object:{\"p\": {\"q\": \"eval:array:$cur\", \"r\": \"raw:x\"}}",
	  "a": "eval:array:[\"eval:array:$cur\", [\"raw:y\"]]",
	  "escaped": "raw:eval:not",
	  "r": "eval:string:ref([\"escaped\"])",
	  "ro": "eval:object:ref([\"holder\"])",
	  "holder": {"e": "raw:eval:not", "n": {"e": "raw:raw:x"}}
	}`, EmptyInvocationSpec())
	assertJSONEqual(t, `{
	  "s": "eval:array:$cur",
	  "o": {"p": {"q": "eval:array:$cur", "r": "raw:x"}},
	  "a": ["eval:array:$cur", ["raw:y"]],
	  "escaped": "eval:not",
	  "r": "eval:not",
	  "ro": {"e": "eval:not", "n": {"e": "raw:x"}},
	  "holder": {"e": "eval:not", "n": {"e": "raw:x"}}
	}`, ret)
}

func TestEvaluator_InputIsSourceBeforeValueSideEvaluation(t *testing.T) {
	ret := evaluateJSON(t, `{
	  "a": "eval:string:\"A\"",
	  "b": "eval:number:.a | length",
	  "c": "eval:string:ref([\"a\"])"
	}`, EmptyInvocationSpec())
	assertJSONEqual(t, `{"a": "A", "b": 15, "c": "A"}`, ret)
}

func TestEvaluator_UsingReferencedValueKeepsTarget(t *testing.T) {
	ret := evaluateJSON(t, `{
	  "a": {"name": "s", "n": 1},
	  "b": "eval:object:ref([\"a\"]) | .n = 2",
	  "c": "eval:object:ref([\"a\"]) + {\"extra\": true}",
	  "d": "eval:object:ref([\"a\"])"
	}`, EmptyInvocationSpec())
	assertJSONEqual(t, `{
	  "a": {"name": "s", "n": 1},
	  "b": {"name": "s", "n": 2},
	  "c": {"name": "s", "n": 1, "extra": true},
	  "d": {"name": "s", "n": 1}
	}`, ret)
}

func TestEvaluator_ReturnedDocumentIsIndependentOfItsMemory(t *testing.T) {
	e := NewEvaluator(parseJSONObject(t, `{
	  "a": {"name": "s", "n": 1},
	  "c": "eval:object:ref([\"a\"])"
	}`), EmptyInvocationSpec(), "", nil)
	ret, err := e.Evaluate()
	if err != nil {
		t.Fatalf("evaluation failed: %v", err)
	}
	assertJSONEqual(t, `{"a": {"name": "s", "n": 1}, "c": {"name": "s", "n": 1}}`, ret)

	// Inside the evaluator, .c and .a may be one value; in what it hands out,
	// changing one changes neither the other nor what the evaluator remembers.
	ret["c"].(map[string]any)["name"] = "changed"
	ret["a"].(map[string]any)["n"] = 99
	assertJSONEqual(t, `{"name": "s", "n": 99}`, ret["a"])
	assertJSONEqual(t, `{"name": "changed", "n": 1}`, ret["c"])
	for _, p := range [][]any{{"a"}, {"c"}} {
		remembered, err := e.ValueAt(p)
		if err != nil {
			t.Fatalf("ValueAt failed: %v", err)
		}
		assertJSONEqual(t, `{"name": "s", "n": 1}`, remembered)
	}
	again, err := e.Evaluate()
	if err != nil {
		t.Fatalf("evaluation failed: %v", err)
	}
	assertJSONEqual(t, `{"a": {"name": "s", "n": 1}, "c": {"name": "s", "n": 1}}`, again)
}

func TestEvaluator_ResultDoesNotDependOnFieldOrder(t *testing.T) {
	forward := evaluateJSON(t, `{
	  "a": "eval:string:ref([\"b\"]) + \"!\"",
	  "b": "eval:string:ref([\"c\"]) + \"?\"",
	  "c": "C"
	}`, EmptyInvocationSpec())
	backward := evaluateJSON(t, `{
	  "c": "C",
	  "b": "eval:string:ref([\"c\"]) + \"?\"",
	  "a": "eval:string:ref([\"b\"]) + \"!\""
	}`, EmptyInvocationSpec())
	assertJSONEqual(t, `{"a": "C?!", "b": "C?", "c": "C"}`, forward)
	assertJSONEqual(t, `{"a": "C?!", "b": "C?", "c": "C"}`, backward)
}

func TestEvaluator_CircularReferenceNamesTheChain(t *testing.T) {
	_, err := NewEvaluator(parseJSONObject(t, `{
	  "a": "eval:refexpr(\".b\")",
	  "b": "eval:refexpr(\".a\")"
	}`), EmptyInvocationSpec(), "", nil).Evaluate()
	if err == nil {
		t.Fatal("expected an error")
	}
	// Members are visited in no particular order, so the cycle may be entered
	// at either position.
	msg := err.Error()
	if !strings.Contains(msg, "circular reference detected: .a -> .b -> .a") &&
		!strings.Contains(msg, "circular reference detected: .b -> .a -> .b") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestEvaluator_CircularReferenceThroughReftag(t *testing.T) {
	_, err := NewEvaluator(parseJSONObject(t, `{
	  "tag": "eval:string:ref([\"a\", \"b\"])",
	  "a": {"b": "eval:string:reftag(\"tag\")"}
	}`), EmptyInvocationSpec(), "", nil).Evaluate()
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "circular reference detected: .a.b -> .tag -> .a.b") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestEvaluator_MissingReference(t *testing.T) {
	_, err := NewEvaluator(parseJSONObject(t, `{"a": "eval:ref([\"b\"])"}`), EmptyInvocationSpec(), "", nil).Evaluate()
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, s := range []string{"path: .b", `in expression: eval:ref(["b"])`, "not found in"} {
		if !strings.Contains(err.Error(), s) {
			t.Errorf("error %q does not contain %q", err.Error(), s)
		}
	}
}

func TestEvaluator_ModuleFunctionCallingRef(t *testing.T) {
	query, err := gojq.Parse(`def peer: ref(["y"]);`)
	if err != nil {
		t.Fatalf("cannot parse module: %v", err)
	}
	module := &JqModule{Name: "m", CompilerOption: gojq.WithModuleLoader(newModuleLoader("m", query))}
	spec := NewInvocationSpecBuilder().AddModules(module).Build()
	ret := evaluateJSON(t, `{
	  "x": "eval:array:m::peer",
	  "y": "eval:array:$cur"
	}`, *spec)
	assertJSONEqual(t, `{"x": ["y"], "y": ["y"]}`, ret)
}
