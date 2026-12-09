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
