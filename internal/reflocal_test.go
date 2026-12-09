package internal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dakusui/jqplusplus/internal/testutil"
)

// runFile resolves, key-side evaluates, and value-side evaluates file in dir,
// as the command does.
func runFile(t *testing.T, dir, file string, hook func(e *Evaluator)) (map[string]any, error) {
	t.Helper()
	nev, err := LoadAndResolveInheritances(dir, file, []string{})
	if err != nil {
		return nil, err
	}
	spec := NewInvocationSpecBuilder().AddModules(nev.CompilerOptions...).Build()
	obj, err := ProcessKeySide(nev.Value, 7, *spec, dir, nil)
	if err != nil {
		return nil, err
	}
	e := NewEvaluator(obj, *spec, dir, nil)
	if hook != nil {
		hook(e)
	}
	v, err := e.Evaluate()
	if err != nil {
		return nil, err
	}
	return v.(map[string]any), nil
}

func TestContextString_MergesAsAnAtom(t *testing.T) {
	ctx := &Context{id: "c"}
	parent := map[string]any{"a": ContextString{Text: "eval:string:\"p\"", Ctx: ctx}, "b": 1.0}
	child := map[string]any{"a": ContextString{Text: "eval:string:\"c\"", Ctx: ctx}}
	got, err := mergeObjects(parent, child)
	if err != nil {
		t.Fatal(err)
	}
	if got["a"].(ContextString).Text != "eval:string:\"c\"" || got["b"] != 1.0 {
		t.Errorf("unexpected merge result: %v", got)
	}
}

func TestContextString_IsNotAMarker(t *testing.T) {
	ctx := &Context{id: "c"}
	obj := map[string]any{"arr": []any{ContextString{Text: "eval:string:\"x\"", Ctx: ctx}, "y"}}
	if err := GroundMarkers(obj); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	got, err := mergeObjects(map[string]any{"arr": []any{"z"}}, obj)
	if err != nil {
		t.Fatal(err)
	}
	if len(got["arr"].([]any)) != 2 {
		t.Errorf("an array of ContextStrings must replace the inherited array: %v", got)
	}
}

func TestPlainCopy_ReplacesContextStrings(t *testing.T) {
	ctx := &Context{id: "c"}
	src := map[string]any{"a": []any{ContextString{Text: "eval:x", Ctx: ctx}}}
	got := plainCopy(src).(map[string]any)
	if got["a"].([]any)[0] != "eval:x" {
		t.Errorf("unexpected copy: %v", got)
	}
	if _, ok := src["a"].([]any)[0].(ContextString); !ok {
		t.Errorf("plainCopy changed its input: %v", src)
	}
}

func TestRefLocal_LocalNodeReadTwiceIsEvaluatedOnce(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteTempJSON(t, dir, "r.json", `{
	  "$local": {"n": "eval:number:1 + 1"},
	  "a": "eval:number:reflocal([\"n\"])",
	  "b": "eval:number:reflocal(\".n\")"
	}`)
	count := 0
	got, err := runFile(t, dir, "r.json", func(e *Evaluator) {
		e.onEvaluateLocal = func(_ *Context, name string) {
			if name == "n" {
				count++
			}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, `{"a": 2, "b": 2}`, got)
	if count != 1 {
		t.Errorf("n was evaluated %d times, want 1", count)
	}
}

func TestRefLocal_CycleThroughTwoLocalNodesNamesBoth(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteTempJSON(t, dir, "r.json", `{
	  "$local": {"x": "eval:reflocal([\"y\"])", "y": "eval:reflocal([\"x\"])"},
	  "a": "eval:reflocal([\"x\"])"
	}`)
	_, err := runFile(t, dir, "r.json", nil)
	if err == nil {
		t.Fatal("expected a circular reference")
	}
	for _, s := range []string{"circular reference detected", `local node "x" -> local node "y" -> local node "x"`} {
		if !strings.Contains(err.Error(), s) {
			t.Errorf("error %q does not contain %q", err, s)
		}
	}
}

func TestRefLocal_PositionBuiltinsAreErrors(t *testing.T) {
	for _, expr := range []string{`$cur`, `$curexpr`, `parent`, `reftag(\"a\")`} {
		dir := t.TempDir()
		testutil.WriteTempJSON(t, dir, "r.json", `{"$local": {"t": "eval:array:[`+expr+`]"}, "a": "eval:array:reflocal([\"t\"])"}`)
		_, err := runFile(t, dir, "r.json", nil)
		if err == nil || !strings.Contains(err.Error(), "a local node has no position") {
			t.Errorf("%s: unexpected error: %v", expr, err)
		}
	}
}

func TestRefLocal_ParentofAndAbsoluteRefWork(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteTempJSON(t, dir, "r.json", `{
	  "$local": {"t": "eval:array:[parentof([\"a\", \"b\"]), ref([\"v\"])]"},
	  "v": 1,
	  "a": "eval:array:reflocal([\"t\"])"
	}`)
	got, err := runFile(t, dir, "r.json", nil)
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, `{"v": 1, "a": [["a"], 1]}`, got)
}

func TestRefLocal_ModuleFunctionUsesCallersContext(t *testing.T) {
	dir := t.TempDir()
	if err := writeFile(filepath.Join(dir, "util.jq"), `def endpoint: "http://" + reflocal(["db", "host"]);`); err != nil {
		t.Fatal(err)
	}
	testutil.WriteTempJSON(t, dir, "a.json", `{"$extends": ["util.jq"], "$local": {"db": {"host": "a-db"}}, "url": "eval:string:util::endpoint"}`)
	got, err := runFile(t, dir, "a.json", nil)
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, `{"url": "http://a-db"}`, got)
}

func TestRefLocal_InheritedExpressionUsesOverride(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteTempJSON(t, dir, "a.json", `{"$local": {"db": {"host": "a-db"}}, "url": "eval:string:reflocal([\"db\", \"host\"])"}`)
	testutil.WriteTempJSON(t, dir, "r.json", `{"$extends": ["a.json"], "$local": {"db": {"host": "r-db"}}}`)
	got, err := runFile(t, dir, "r.json", nil)
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, `{"url": "r-db"}`, got)
}

func TestRefLocal_KeySideIsAnError(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteTempJSON(t, dir, "r.json", `{"$local": {"k": "name"}, "eval:string:reflocal([\"k\"])": 1}`)
	_, err := runFile(t, dir, "r.json", nil)
	if err == nil || !strings.Contains(err.Error(), "reflocal cannot be used in a key") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestRefLocal_ReadfileUsesTheDirectoryOfTheFileThatIsRun(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{filepath.Join(dir, "d.json"): `"top"`, filepath.Join(sub, "d.json"): `"sub"`} {
		if err := writeFile(path, content); err != nil {
			t.Fatal(err)
		}
	}
	testutil.WriteTempJSON(t, sub, "p.json", `{"$local": {"t": "eval:string:readfile(\"d.json\")"}, "v": "eval:string:readfile(\"d.json\")", "w": "eval:string:reflocal([\"t\"])"}`)
	testutil.WriteTempJSON(t, dir, "r.json", `{"$extends": ["sub/p.json"]}`)
	got, err := runFile(t, dir, "r.json", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got["v"] != got["w"] {
		t.Errorf("readfile in a local node and at a position read different files: %v", got)
	}
}

func writeFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}
