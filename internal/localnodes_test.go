package internal

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/dakusui/jqplusplus/internal/testutil"
)

func TestCombineContexts_ExtendsPullerWins(t *testing.T) {
	scope := map[string]any{"x": map[string]any{"host": "pulled", "port": 1.0}}
	puller := &Context{id: "p", nodes: map[string]any{"x": map[string]any{"host": "puller"}}}
	got, err := combineContexts(scope, puller, Extends)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"x": map[string]any{"host": "puller", "port": 1.0}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("want %v, got %v", want, got)
	}
}

func TestCombineContexts_IncludesPulledWins(t *testing.T) {
	scope := map[string]any{"x": map[string]any{"host": "pulled"}}
	puller := &Context{id: "p", nodes: map[string]any{"x": map[string]any{"host": "puller", "port": 1.0}}}
	got, err := combineContexts(scope, puller, Includes)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"x": map[string]any{"host": "pulled", "port": 1.0}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("want %v, got %v", want, got)
	}
}

func TestCombineContexts_DoesNotChangeItsInputs(t *testing.T) {
	scope := map[string]any{"x": map[string]any{"a": 1.0}}
	puller := &Context{id: "p", nodes: map[string]any{"x": map[string]any{"b": 2.0}}}
	if _, err := combineContexts(scope, puller, Extends); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(scope, map[string]any{"x": map[string]any{"a": 1.0}}) {
		t.Errorf("scope changed: %v", scope)
	}
	if !reflect.DeepEqual(puller.nodes, map[string]any{"x": map[string]any{"b": 2.0}}) {
		t.Errorf("puller changed: %v", puller.nodes)
	}
}

func TestCheckNoNestedLocal(t *testing.T) {
	err := checkNoNestedLocal(map[string]any{"k": map[string]any{"$local": map[string]any{}}}, nil)
	if err == nil || !strings.Contains(err.Error(), "only at the root of a file") || !strings.Contains(err.Error(), ".k") {
		t.Errorf("unexpected error: %v", err)
	}
	if err := checkNoNestedLocal(map[string]any{"k": map[string]any{"raw:$local": 1.0}}, nil); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func resolve(t *testing.T, dir, file string) (map[string]any, error) {
	t.Helper()
	result, err := LoadAndResolveInheritances(dir, file, []string{})
	if err != nil {
		return nil, err
	}
	return result.Value.(map[string]any), nil
}

func TestPullChainScope_SiblingsDoNotSeeEachOther(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteTempJSON(t, dir, "a.json", `{"$local": {"x": {"v": 1}}, "a": 1}`)
	testutil.WriteTempJSON(t, dir, "b.json", `{"b": {"$extends": ["x"]}}`)
	testutil.WriteTempJSON(t, dir, "r.json", `{"$extends": ["a.json", "b.json"]}`)
	testutil.WriteTempJSON(t, dir, "r2.json", `{"$extends": ["b.json", "a.json"]}`)
	for _, f := range []string{"r.json", "r2.json"} {
		if got, err := resolve(t, dir, f); err == nil || !strings.Contains(err.Error(), `file not found: "x"`) {
			t.Errorf("%s: expected x not to be found, got %v, %v", f, got, err)
		}
	}
}

func TestPullChainScope_NamesAtPullingNodeDoNotSeeWhatArrivesThere(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteTempJSON(t, dir, "a.json", `{"$local": {"x": {"v": 1}}}`)
	testutil.WriteTempJSON(t, dir, "r.json", `{"$extends": ["a.json", "x"]}`)
	if got, err := resolve(t, dir, "r.json"); err == nil || !strings.Contains(err.Error(), `file not found: "x"`) {
		t.Errorf("expected x not to be found, got %v, %v", got, err)
	}
}

func TestPullChainScope_OneContextPerPullingNode(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteTempJSON(t, dir, "common.json", `{"$extends": ["x"]}`)
	testutil.WriteTempJSON(t, dir, "a.json", `{"$local": {"x": {"v": "a"}}, "a": {"$extends": ["common.json"]}}`)
	testutil.WriteTempJSON(t, dir, "b.json", `{"$local": {"x": {"v": "b"}}, "b": {"$extends": ["common.json"]}}`)
	testutil.WriteTempJSON(t, dir, "r.json", `{"$extends": ["a.json", "b.json"], "c": {"$extends": ["common.json"]}}`)
	got, err := resolve(t, dir, "r.json")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"a": map[string]any{"v": "a"},
		"b": map[string]any{"v": "b"},
		"c": map[string]any{"v": "a"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("want %v, got %v", want, got)
	}
}

// A file reached by two routes keeps, at each place, the context of the route
// it arrived by; content precedence picks the copy that survives.
func TestPullChainScope_TwoRoutes(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteTempJSON(t, dir, "u.json", `{"k": {"$extends": ["x"]}}`)
	testutil.WriteTempJSON(t, dir, "a.json", `{"$local": {"x": {"v": "a"}}, "$extends": ["u.json"]}`)
	testutil.WriteTempJSON(t, dir, "r.json", `{"$local": {"x": {"w": "r"}}, "$extends": ["a.json", "u.json"]}`)
	got, err := resolve(t, dir, "r.json")
	if err != nil {
		t.Fatal(err)
	}
	// Through a.json, u.json sees x merged from a.json and r.json (r wins as the
	// puller of a.json); directly, u.json sees r.json's x only. a.json is the
	// first entry, so its copy of .k wins.
	want := map[string]any{"k": map[string]any{"v": "a", "w": "r"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("want %v, got %v", want, got)
	}
}

func TestPullChainScope_EqualContextsShareTheCache(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteTempJSON(t, dir, "common.json", `{"$extends": ["x"]}`)
	r := testutil.WriteTempJSON(t, dir, "r.json", `{"$local": {"x": {"v": 1}}, "a": {"$extends": ["common.json"]}, "b": {"$extends": ["common.json"]}}`)
	pool := NewNodePool(dir, []string{})
	if _, err := pool.readEntry(filepath.Base(r), emptyContext(dir), Extends, nil); err != nil {
		t.Fatal(err)
	}
	n := 0
	for k := range pool.cache {
		if filepath.Base(k.absPath) == "common.json" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("common.json was resolved %d times, want 1", n)
	}
}

func TestPullChainScope_LocalNodeNamingItselfIsCircular(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteTempJSON(t, dir, "r.json", `{"$local": {"x": {"$extends": ["x"]}}, "k": {"$extends": ["x"]}}`)
	if got, err := resolve(t, dir, "r.json"); err == nil || !strings.Contains(err.Error(), "circular inheritance detected") || !strings.Contains(err.Error(), `local node "x"`) {
		t.Errorf("expected a circular reference through x, got %v, %v", got, err)
	}
}

func TestPullChainScope_StringLocalNodeIsReadByItsExtension(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteTempJSON(t, dir, "r.json", `{"$local": {"x.yaml": "a: 1\nb: two\n"}, "k": {"$extends": ["x.yaml"]}}`)
	got, err := resolve(t, dir, "r.json")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"k": map[string]any{"a": 1, "b": "two"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("want %v, got %v", want, got)
	}
}
