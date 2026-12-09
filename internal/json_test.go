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

func TestPathExpressionToPathArray_ReadsBracketQuotedKeys(t *testing.T) {
	for _, c := range []struct {
		expr string
		want []any
	}{
		{`[""]`, []any{""}},
		{`["a b"]`, []any{"a b"}},
		{`[""].x`, []any{"", "x"}},
		{`.a["b c"][1]`, []any{"a", "b c", 1}},
		{`["q\"k"]`, []any{`q"k`}},
		{`["s\\l"]`, []any{`s\l`}},
		{`["a.b[0]"]`, []any{"a.b[0]"}},
		{`["]"]`, []any{"]"}},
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

func TestPathExpressionToPathArray_RejectsMalformedBrackets(t *testing.T) {
	for _, expr := range []string{`["a"`, `["a"x]`, `["a"\x]`, `["a""b"]`, `[x]`, `["a`, `[1`} {
		if got, err := PathExpressionToPathArray(expr); err == nil {
			t.Errorf("PathExpressionToPathArray(%q) = %#v, want an error", expr, got)
		}
	}
}

func TestPathExpression_RoundTrip(t *testing.T) {
	for _, path := range [][]any{
		{},
		{""},
		{"", "x"},
		{"a b"},
		{"a", 0, "b c", 2},
		{`q"k`},
		{`s\l`},
		{`\"`},
		{"a.b[0]"},
		{"]["},
		{"日本"},
		{"x", ""},
	} {
		expr, err := PathArrayToPathExpression(path)
		if err != nil {
			t.Fatalf("PathArrayToPathExpression(%#v) failed: %v", path, err)
		}
		got, err := PathExpressionToPathArray(expr)
		if err != nil {
			t.Fatalf("PathExpressionToPathArray(%q) failed: %v", expr, err)
		}
		if !reflect.DeepEqual(got, path) {
			t.Errorf("round trip of %#v via %q = %#v", path, expr, got)
		}
	}
}
