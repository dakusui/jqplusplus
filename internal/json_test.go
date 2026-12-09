package internal

import (
	"github.com/dakusui/jqplusplus/internal/testutil"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadAndResolveInheritancesWithYaml_NoExtends(t *testing.T) {
	dir := t.TempDir()
	file := testutil.WriteTempJSON(t, dir, "base.yaml", `
a: 1
b: 2
`)
	result, err := LoadAndResolveInheritances(filepath.Dir(file), filepath.Base(file), []string{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := map[string]interface{}{"a": int(1), "b": int(2)}
	if !reflect.DeepEqual(result.Value, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestLoadAndResolveInheritancesWithToml_NoExtends(t *testing.T) {
	dir := t.TempDir()
	file := testutil.WriteTempJSON(t, dir, "base.toml", `
	a = 1
	b = 2
	`)
	result, err := LoadAndResolveInheritances(filepath.Dir(file), filepath.Base(file), []string{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := map[string]interface{}{"a": int64(1), "b": int64(2)}
	if !reflect.DeepEqual(result.Value, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestLoadAndResolveInheritancesWithJSON5_NoExtends(t *testing.T) {
	dir := t.TempDir()
	file := testutil.WriteTempJSON(t, dir, "base.json5", `
	{
	  a: 1,
	  b: 2,
	}`)
	result, err := LoadAndResolveInheritances(filepath.Dir(file), filepath.Base(file), []string{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := map[string]interface{}{"a": float64(1), "b": float64(2)}
	if !reflect.DeepEqual(result.Value, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestLoadAndResolveInheritancesWithHOCON_NoExtends(t *testing.T) {
	dir := t.TempDir()
	file := testutil.WriteTempJSON(t, dir, "base.hocon", `
a = 1
b = 2
`)
	result, err := LoadAndResolveInheritances(filepath.Dir(file), filepath.Base(file), []string{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := map[string]interface{}{"a": int(1), "b": int(2)}
	if !reflect.DeepEqual(result.Value, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestMergeObjects_DeepMerge(t *testing.T) {
	parent := map[string]interface{}{
		"a": 1,
		"b": map[string]interface{}{
			"x": 10,
			"y": 20,
		},
	}
	child := map[string]interface{}{
		"b": map[string]interface{}{
			"y": 200,
			"z": 300,
		},
		"c": 3,
	}
	expected := map[string]interface{}{
		"a": 1,
		"b": map[string]interface{}{
			"x": 10,
			"y": 200,
			"z": 300,
		},
		"c": 3,
	}
	result, err := mergeObjects(parent, child)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestMergeObjects(t *testing.T) {
	t.Run("shallow merge", func(t *testing.T) {
		a := map[string]interface{}{"a": 1, "b": 2}
		b := map[string]interface{}{"b": 3, "c": 4}
		expected := map[string]interface{}{"a": 1, "b": 3, "c": 4}
		result, err := MergeObjects(a, b, MergePolicyDefault)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !reflect.DeepEqual(result, expected) {
			t.Errorf("expected %v, got %v", expected, result)
		}
	})

	t.Run("deep merge", func(t *testing.T) {
		a := map[string]interface{}{
			"a": 1,
			"b": map[string]interface{}{"x": 10, "y": 20},
		}
		b := map[string]interface{}{
			"b": map[string]interface{}{"y": 200, "z": 300},
			"c": 3,
		}
		expected := map[string]interface{}{
			"a": 1,
			"b": map[string]interface{}{"x": 10, "y": 200, "z": 300},
			"c": 3,
		}
		result, err := MergeObjects(a, b, MergePolicyDefault)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !reflect.DeepEqual(result, expected) {
			t.Errorf("expected %v, got %v", expected, result)
		}
	})

	t.Run("primitive overwrite", func(t *testing.T) {
		a := map[string]interface{}{"a": 1, "b": 2}
		b := map[string]interface{}{"b": 100}
		expected := map[string]interface{}{"a": 1, "b": 100}
		result, err := MergeObjects(a, b, MergePolicyDefault)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !reflect.DeepEqual(result, expected) {
			t.Errorf("expected %v, got %v", expected, result)
		}
	})

	t.Run("empty maps", func(t *testing.T) {
		a := map[string]interface{}{}
		b := map[string]interface{}{"a": 1}
		expected := map[string]interface{}{"a": 1}
		result, err := MergeObjects(a, b, MergePolicyDefault)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !reflect.DeepEqual(result, expected) {
			t.Errorf("expected %v, got %v", expected, result)
		}

		a2 := map[string]interface{}{"a": 1}
		b2 := map[string]interface{}{}
		expected2 := map[string]interface{}{"a": 1}
		result2, err := MergeObjects(a2, b2, MergePolicyDefault)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !reflect.DeepEqual(result2, expected2) {
			t.Errorf("expected %v, got %v", expected2, result2)
		}
	})
}

func TestPathArrayToPathExpression_RootPositionIsDot(t *testing.T) {
	for _, c := range []struct {
		path []any
		want string
	}{
		{[]any{}, "."},
		{nil, "."},
		{[]any{"a", 0}, ".a[0]"},
		{[]any{""}, `[""]`},
		{[]any{"a b"}, `["a b"]`},
	} {
		got, err := PathArrayToPathExpression(c.path)
		if err != nil {
			t.Fatalf("PathArrayToPathExpression(%v) failed: %v", c.path, err)
		}
		if got != c.want {
			t.Errorf("PathArrayToPathExpression(%v) = %q, want %q", c.path, got, c.want)
		}
	}
}

func TestPathExpressionToPathArray_DotAndEmptyAreTheRootPosition(t *testing.T) {
	for _, c := range []struct {
		expr string
		want []any
	}{
		{".", []any{}},
		{"", []any{}},
		{".a[0]", []any{"a", 0}},
	} {
		got, err := PathExpressionToPathArray(c.expr)
		if err != nil {
			t.Fatalf("PathExpressionToPathArray(%q) failed: %v", c.expr, err)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("PathExpressionToPathArray(%q) = %#v, want %#v", c.expr, got, c.want)
		}
	}
}
