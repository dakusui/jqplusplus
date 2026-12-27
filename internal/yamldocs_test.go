package internal

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// summary describes the documents as "n:empty", "n:<value>", or "n:err".
func summary(docs []yamlDocument) []string {
	var ret []string
	for _, d := range docs {
		switch {
		case d.Empty:
			ret = append(ret, strconv.Itoa(d.Number)+":empty")
		case d.Err != nil:
			ret = append(ret, strconv.Itoa(d.Number)+":err")
		default:
			ret = append(ret, strconv.Itoa(d.Number)+":"+stringify(d.Value))
		}
	}
	return ret
}

// stringify describes a document's value: the keys of a mapping, or the JSON
// text of any other value.
func stringify(v any) string {
	if m, ok := v.(map[string]any); ok {
		return strings.Join(sortedKeys(m), ",")
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "unmarshalable"
	}
	return string(b)
}

func TestParseYAMLDocuments(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected []string
	}{
		{"single document", "a: 1\n", []string{"1:a"}},
		{"three documents", "a: 1\n---\nb: 2\n---\nc: 3\n", []string{"1:a", "2:b", "3:c"}},
		{"leading separator", "---\na: 1\n", []string{"1:a"}},
		{"trailing separator", "a: 1\n---\n", []string{"1:a", "2:empty"}},
		{"comment-only document between", "a: 1\n---\n# c\n---\nb: 2\n", []string{"1:a", "2:empty", "3:b"}},
		{"comment-only input", "# only\n", nil},
		{"empty input", "", nil},
		{"sequence root", "a: 1\n---\n- 1\n---\nc: 3\n", []string{"1:a", "2:[1]", "3:c"}},
		{"scalar roots", "text\n---\n42\n---\ntrue\n", []string{"1:\"text\"", "2:42", "3:true"}},
		{"explicit null is not empty", "a: 1\n---\nnull\n---\n~\n", []string{"1:a", "2:null", "3:null"}},
		{"syntax error", "a: 1\n---\nb: [\n", []string{"1:a", "2:err"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actual := summary(parseYAMLDocuments([]byte(c.input)))
			if !reflect.DeepEqual(actual, c.expected) {
				t.Errorf("expected %v, got %v", c.expected, actual)
			}
		})
	}
}

func TestParseYAMLDocuments_SequenceOfMappings(t *testing.T) {
	docs := parseYAMLDocuments([]byte("- name: a\n  n: 1\n"))
	expected := []any{map[string]any{"name": "a", "n": 1}}
	if len(docs) != 1 || !reflect.DeepEqual(docs[0].Value, expected) {
		t.Fatalf("expected %v, got %v", expected, docs)
	}
}

func TestParseYAMLDocuments_ValueMatchesUnmarshal(t *testing.T) {
	input := "a: 1\nb: [x, {c: true}]\nd: {e: 1.5}\n"
	v, _, err := parseYAML([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	docs := parseYAMLDocuments([]byte(input))
	if len(docs) != 1 || !reflect.DeepEqual(docs[0].Value, v) {
		t.Errorf("expected %v, got %v", v, docs)
	}
}

func TestParseYAML_PulledInRule(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected any
		err      string
	}{
		{"one document", "a: 1\n", map[string]any{"a": 1}, ""},
		{"one document and a trailing separator", "a: 1\n---\n", map[string]any{"a": 1}, ""},
		{"empty document first", "---\n# c\n---\na: 1\n", map[string]any{"a": 1}, ""},
		{"no document", "# only\n", map[string]any{}, ""},
		{"two documents", "a: 1\n---\nb: 2\n", nil, "more than one document"},
		{"sequence root", "- 1\n", []any{1}, ""},
		{"explicit null", "~\n", nil, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			v, _, err := parseYAML([]byte(c.input))
			if c.err != "" {
				if err == nil || !strings.Contains(err.Error(), c.err) {
					t.Fatalf("expected an error containing %q, got %v", c.err, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(v, c.expected) {
				t.Errorf("expected %v, got %v", c.expected, v)
			}
		})
	}
}

// A mapping below the root turns its scalar keys into strings, as the root
// mapping does, so that the value can be written as JSON.
func TestParseYAMLDocuments_NonStringKeysBelowRoot(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected any
	}{
		{"root mapping", "1: a\ntrue: b\n", map[string]any{"1": "a", "true": "b"}},
		{"mapping in a sequence below the root", "a: [{1: x, 1.5: y}]\n",
			map[string]any{"a": []any{map[string]any{"1": "x", "1.5": "y"}}}},
		{"mapping below a mapping", "a: {b: {2: w}}\n",
			map[string]any{"a": map[string]any{"b": map[string]any{"2": "w"}}}},
		{"sequence root", "- 1: a\n", []any{map[string]any{"1": "a"}}},
		{"alias", "a: &x {1: v}\nb: *x\n",
			map[string]any{"a": map[string]any{"1": "v"}, "b": map[string]any{"1": "v"}}},
		{"merge key", "a: &x {1: v}\nb: [{<<: *x, 2: w}]\n",
			map[string]any{"a": map[string]any{"1": "v"}, "b": []any{map[string]any{"1": "v", "2": "w"}}}},
		{"alias as a key keeps its anchored value's type", "a: &k 1\nb: [{*k : v}]\n",
			map[string]any{"a": 1, "b": []any{map[string]any{"1": "v"}}}},
		{"binary key", "!!binary aGk=: a\nb: [{!!binary aGk=: x}]\n",
			map[string]any{"hi": "a", "b": []any{map[string]any{"hi": "x"}}}},
		{"alias to a string as a key", "a: &k x\nb: [{*k : v, 1: w}]\n",
			map[string]any{"a": "x", "b": []any{map[string]any{"x": "v", "1": "w"}}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			docs := parseYAMLDocuments([]byte(c.input))
			if len(docs) != 1 || docs[0].Err != nil || !reflect.DeepEqual(docs[0].Value, c.expected) {
				t.Fatalf("expected %v, got %+v", c.expected, docs)
			}
			if _, err := json.Marshal(docs[0].Value); err != nil {
				t.Errorf("value cannot be written as JSON: %v", err)
			}
		})
	}
}

// A key that is null or a collection is rejected below the root as it is at
// the root, with an error that names the line, and so are two keys that read
// as the same string. None of them is dropped.
func TestParseYAMLDocuments_CollectionKeyBelowRoot(t *testing.T) {
	cases := map[string]string{
		"[1, 2]: a\n":                 "line 1: a sequence cannot be a mapping key",
		"a:\n  - [1, 2]: x\n":         "line 2: a sequence cannot be a mapping key",
		"a: &m {b: 1}\nc: {*m : x}\n": "line 2: a mapping cannot be a mapping key",
		"a: [{1: x, '1': y}]\n":       "already defined",
		"~: a\n":                      "line 1: a null cannot be a mapping key",
		"a: 1\nb: {~: x, c: y}\n":     "line 2: a null cannot be a mapping key",
		"b: [{null: x}]\n":            "line 1: a null cannot be a mapping key",
		"? \n: v\n":                   "line 1: a null cannot be a mapping key",
		"a: &n ~\nb: {*n : x}\n":      "line 2: a null cannot be a mapping key",
	}
	for input, expected := range cases {
		docs := parseYAMLDocuments([]byte(input))
		if len(docs) != 1 || docs[0].Err == nil || !strings.Contains(docs[0].Err.Error(), expected) {
			t.Errorf("%q: expected an error containing %q, got %+v", input, expected, docs)
		}
	}
}

// The decoder's own checks still apply to aliases below the root: an anchor
// whose value contains itself, and a document that expands too many aliases.
func TestParseYAMLDocuments_AliasChecks(t *testing.T) {
	bomb := "a: &a [x, x, x, x, x, x, x, x, x, x]\n"
	for i := 1; i < 9; i++ {
		prev, name := string(rune('a'+i-1)), string(rune('a'+i))
		bomb += name + ": &" + name + " [" + strings.Repeat("*"+prev+", ", 9) + "*" + prev + "]\n"
	}
	cases := map[string]string{
		"a: &a\n  b: *a\n": "anchor 'a' value contains itself",
		bomb:               "excessive aliasing",
	}
	for input, expected := range cases {
		docs := parseYAMLDocuments([]byte(input))
		if len(docs) != 1 || docs[0].Err == nil || !strings.Contains(docs[0].Err.Error(), expected) {
			t.Errorf("expected an error containing %q, got %+v", expected, docs)
		}
	}
}
