package internal

import (
	"reflect"
	"testing"
)

func TestEval_a(t *testing.T) {
	input := map[string]any{"a": "Hello", "b": "X", "c": 1.0, "d": 234, "e": 12345678901234567}
	expression := `.a|gsub("l"; "X")`
	expected := "HeXXo"
	v, err := EvaluateExpression(input, expression, []JSONType{String}, EmptyInvocationSpec())
	if err != nil {
		t.Errorf("Failed to apply '%s' to '%s': %s", input, expression, err)
	}
	if v != "HeXXo" {
		t.Errorf("Expected '%s' but got '%s'", expected, v)
	}
}

func TestEval_c(t *testing.T) {
	input := map[string]any{"a": "Hello", "b": "X", "c": 1.0, "d": 234, "e": 12345678901234567}
	expression := `.c`
	expected := 1.0
	v, err := EvaluateExpression(input, expression, []JSONType{Number}, EmptyInvocationSpec())
	if err != nil {
		t.Errorf("Failed to apply '%s' to '%s': %s", input, expression, err)
	}
	if v != expected {
		t.Errorf("Expected '%f' but got '%s'", expected, v)
	}
}
func TestEval_d(t *testing.T) {
	input := map[string]any{"a": "Hello", "b": "X", "c": 1.0, "d": 234, "e": 12345678901234567}
	expression := `.d`
	expected := 234
	v, err := EvaluateExpression(input, expression, []JSONType{Number}, EmptyInvocationSpec())
	if err != nil {
		t.Errorf("Failed to apply '%s' to '%s': %s", input, expression, err)
	}
	if v != expected {
		t.Errorf("Expected '%d' but got '%s'", expected, v)
	}
}
func TestEval_e(t *testing.T) {
	input := map[string]any{"a": "Hello", "b": "X", "c": 1.0, "d": 234, "e": 12345678901234567}
	expression := `.e`
	expected := 12345678901234567
	v, err := EvaluateExpression(input, expression, []JSONType{Number}, EmptyInvocationSpec())
	if err != nil {
		t.Errorf("Failed to apply '%s' to '%s': %s", input, expression, err)
	}
	if v != expected {
		t.Errorf("Expected '%d' but got '%s'", expected, v)
	}
}

func TestEvaluator_ExpressionReadsSource(t *testing.T) {
	input := map[string]any{"a": "Hello", "X": "eval:.a"}
	//expected := "processedKey" // Replace this with the expected outcome of the input

	result, err := NewEvaluator(input, EmptyInvocationSpec(), "", nil).Evaluate()
	if err != nil {
		t.Errorf("evaluation failed for input %s with error: %s", input, err)
	}

	expected := map[string]any{"a": "Hello", "X": "Hello"}
	if !reflect.DeepEqual(expected, result) {
		t.Errorf("Expected '%s', but got '%s'", expected, result)
	}
}

func TestGivenEvalInArray_WhenEvaluate_ThenProcessed(t *testing.T) {
	input := map[string]any{
		"arr": []any{
			map[string]any{
				"k": map[string]any{
					"v": "eval:string:ref(parentof($cur;2) + [\"content\"]) | tostring",
				},
				"content": map[string]any{
					"k1": "v1",
					"k2": "v2",
				},
			}}}

	result, err := NewEvaluator(input, EmptyInvocationSpec(), "", nil).Evaluate()
	if err != nil {
		t.Errorf("evaluation failed for input %s with error: %s", input, err)
	}

	expected := map[string]any{
		"arr": []any{
			map[string]any{
				"k": map[string]any{
					"v": "{\"k1\":\"v1\",\"k2\":\"v2\"}",
				},
				"content": map[string]any{
					"k1": "v1",
					"k2": "v2",
				},
			}}}
	if !reflect.DeepEqual(expected, result) {
		t.Errorf("Expected '%s', but got '%s'", expected, result)
	}
}

func TestEvaluator_CurAsString(t *testing.T) {
	input := map[string]any{"a": "Hello", "X": "eval:string:$cur|tostring"}
	//expected := "processedKey" // Replace this with the expected outcome of the input

	result, err := NewEvaluator(input, EmptyInvocationSpec(), "", nil).Evaluate()
	if err != nil {
		t.Errorf("evaluation failed for input %s with error: %s", input, err)
	}

	expected := map[string]any{"a": "Hello", "X": `["X"]`}
	if !reflect.DeepEqual(expected, result) {
		t.Errorf("Expected '%s', but got '%s'", expected, result)
	}
}

func TestProcessKeySide(t *testing.T) {
	input := map[string]any{"a": "Hello", "eval:.a": "X"}
	//expected := "processedKey" // Replace this with the expected outcome of the input

	result, err := ProcessKeySide(input, 7, EmptyInvocationSpec(), "", nil)
	if err != nil {
		t.Errorf("ProcessKeySide failed for input '%s' with error: %s", input, err)
	}

	expected := map[string]any{"Hello": "X", "a": "Hello"}
	if !reflect.DeepEqual(expected, result) {
		t.Errorf("Expected '%s', but got '%s'", expected, result)
	}
}

func TestProcessKeySide_2(t *testing.T) {
	input := map[string]any{"a": []string{"Hello", "Howdy"}, "eval:.a": "X"}
	//expected := "processedKey" // Replace this with the expected outcome of the input

	result, err := ProcessKeySide(input, 7, EmptyInvocationSpec(), "", nil)
	if err != nil {
		t.Errorf("ProcessKeySide failed for input '%s' with error: %s", input, err)
	}

	expected := map[string]any{"Hello": "X", "Howdy": "X", "a": []string{"Hello", "Howdy"}}
	if !reflect.DeepEqual(expected, result) {
		t.Errorf("Expected '%s', but got '%s'", expected, result)
	}
}
