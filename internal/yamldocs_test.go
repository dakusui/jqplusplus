package internal

import (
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

func stringify(m map[string]any) string {
	return strings.Join(sortedKeys(m), ",")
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
		{"sequence root", "a: 1\n---\n- 1\n---\nc: 3\n", []string{"1:a", "2:err"}},
		{"explicit null is not empty", "a: 1\n---\nnull\n", []string{"1:a", "2:err"}},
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

func TestParseYAMLDocuments_NonMappingMessage(t *testing.T) {
	docs := parseYAMLDocuments([]byte("a: 1\n---\n- 1\n"))
	if len(docs) != 2 || docs[1].Err == nil || !strings.Contains(docs[1].Err.Error(), "sequence") {
		t.Fatalf("expected an error naming a sequence for document 2, got %v", docs)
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
