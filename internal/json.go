package internal

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"github.com/BurntSushi/toml"
	"github.com/gurkankaymak/hocon"
	"github.com/itchyny/gojq"
	"github.com/titanous/json5"
	"gopkg.in/yaml.v3"
)

type FileType string

const (
	JSON  FileType = "json"
	JQ    FileType = "jq"
	YAML  FileType = "yaml"
	TOML  FileType = "toml"
	JSON5 FileType = "json5"
	HCL   FileType = "hcl"
	HOCON FileType = "hocon"
)

// SupportedExtensions lists the file extensions recognized by readfile and the inheritance mechanism.
const SupportedExtensions = ".json, .json++, .jq, .yaml, .yml, .yaml++, .yml++, .toml, .toml++, .json5, .json5++, .conf, .hocon, .conf++, .hocon++ (no extension is treated as JSON)"

// InputTypeToExt maps a user-supplied input type (e.g. "yaml", ".yaml",
// "yaml++") to a canonical file-extension suffix (e.g. ".yaml") recognized by
// detectFileType. It is used to tell jq++ how to parse data read from stdin,
// which otherwise has no filename to detect the type from. It returns ok=false
// when the type is not supported.
func InputTypeToExt(t string) (string, bool) {
	ext := strings.ToLower(t)
	if ext == "" {
		return "", false
	}
	if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	if _, ok := detectFileType("x" + ext); ok {
		return ext, true
	}
	return "", false
}

func detectFileType(name string) (FileType, bool) {
	ext := strings.ToLower(filepath.Ext(name))

	switch ext {
	case ".json", ".json++", "":
		return JSON, true
	case ".jq":
		return JQ, true
	case ".yaml", ".yml", ".yaml++", ".yml++":
		return YAML, true
	case ".toml", ".toml++":
		return TOML, true
	case ".json5", ".json5++":
		return JSON5, true
	case ".hcl", ".hcl++":
		return HCL, true
	case ".conf", ".hocon", ".conf++", ".hocon++":
		return HOCON, true
	default:
		return "", false
	}
}

func readJSON(targetFileAbsPath string) (any, *JqModule, error) {
	data, err := os.ReadFile(targetFileAbsPath)
	if err != nil {
		return nil, nil, err
	}
	return parseJSON(data)
}

func parseJSON(data []byte) (any, *JqModule, error) {
	var obj any
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil, nil, err
	}
	return obj, nil, nil
}

type moduleLoader struct {
	moduleName string
	query      *gojq.Query
}

func (l *moduleLoader) LoadModule(name string) (*gojq.Query, error) {
	if l.moduleName == name {
		return l.query, nil
	}
	return nil, fmt.Errorf("module not found: %s", name)
}

func newModuleLoader(moduleName string, moduleBody *gojq.Query) *moduleLoader {
	return &moduleLoader{moduleName, moduleBody}
}

func readJQ(targetFileAbsPath string) (any, *JqModule, error) {
	data, err := os.ReadFile(targetFileAbsPath)
	if err != nil {
		return nil, nil, err
	}
	return parseJQ(data, targetFileAbsPath)
}

// parseJQ parses jq source as a module named after the base name of name,
// up to its first dot.
func parseJQ(data []byte, name string) (any, *JqModule, error) {
	query, err := gojq.Parse(string(data))
	if err != nil {
		return nil, nil, err
	}
	moduleName := strings.SplitN(filepath.Base(name), ".", 2)[0]
	ret := gojq.WithModuleLoader(newModuleLoader(moduleName, query))
	return map[string]any{}, &JqModule{Name: moduleName, CompilerOption: ret}, nil
}

func readYAML(path string) (any, *JqModule, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	return parseYAML(data)
}

// parseYAML parses data as the content of one file or local node: it may
// hold at most one non-empty document, and with none it is an empty object.
func parseYAML(data []byte) (any, *JqModule, error) {
	var ret any
	found := false
	for _, d := range parseYAMLDocuments(data) {
		switch {
		case d.Err != nil:
			return nil, nil, d.Err
		case d.Empty:
			continue
		case found:
			return nil, nil, fmt.Errorf("the YAML holds more than one document (document %d is the second one that is not empty); split it into one file per document", d.Number)
		default:
			ret, found = d.Value, true
		}
	}
	if !found {
		ret = map[string]any{}
	}
	return ret, nil, nil
}

// yamlDocument is one document of a YAML stream. Number counts every
// document of the stream from 1, empty ones included. A document that holds
// no node is Empty. Otherwise Value is its root, a value of any kind, or Err
// says why it could not be read.
type yamlDocument struct {
	Number int
	Empty  bool
	Value  any
	Err    error
}

// parseYAMLDocuments splits data into its YAML documents, in order. A
// document that cannot be read is returned with its Err set and ends the
// list, so that the documents before it can still be used.
func parseYAMLDocuments(data []byte) []yamlDocument {
	var ret []yamlDocument
	dec := yaml.NewDecoder(bytes.NewReader(data))
	for n := 1; ; n++ {
		var node yaml.Node
		err := dec.Decode(&node)
		if errors.Is(err, io.EOF) {
			return ret
		}
		if err != nil {
			return append(ret, yamlDocument{Number: n, Err: err})
		}
		if isEmptyYAMLDocument(&node) {
			ret = append(ret, yamlDocument{Number: n, Empty: true})
			continue
		}
		root := node.Content[0]
		var v any
		if err := stringifyYAMLKeys(root); err != nil {
			return append(ret, yamlDocument{Number: n, Err: err})
		}
		if err := root.Decode(&v); err != nil {
			return append(ret, yamlDocument{Number: n, Err: err})
		}
		ret = append(ret, yamlDocument{Number: n, Value: v})
	}
}

// stringifyYAMLKeys makes every key of every mapping in the tree of node, at
// any depth, a string, so that one decode gives map[string]any for each
// mapping: left alone, the decoder gives a mapping with a key that is not a
// string as a map[any]any, which cannot be written as JSON. A scalar key
// becomes the string it is written as (1.5 stays "1.5"; a binary key becomes
// the text it encodes), a key that is null is dropped, and a collection used
// as a key is an error that names its line. This is how the decoder treats
// the keys of a mapping decoded into map[string]any. The tree is changed in
// place, and each node is visited once: aliases are not followed, since the
// nodes they refer to are in the tree too, so the decoder alone expands them
// and keeps its checks against cycles and excessive aliasing.
func stringifyYAMLKeys(node *yaml.Node) error {
	if node.Kind == yaml.MappingNode {
		kept := node.Content[:0]
		for i := 0; i+1 < len(node.Content); i += 2 {
			k, v := node.Content[i], node.Content[i+1]
			if err := stringifyYAMLKeys(v); err != nil {
				return err
			}
			key, err := stringYAMLKey(k)
			if err != nil {
				return err
			}
			if key != nil {
				kept = append(kept, key, v)
			}
		}
		node.Content = kept
		return nil
	}
	for _, c := range node.Content {
		if err := stringifyYAMLKeys(c); err != nil {
			return err
		}
	}
	return nil
}

// stringYAMLKey returns k as a key the decoder reads as a string, or nil for
// a key that is null. A key that is an alias is replaced by a copy of the
// scalar it refers to, so that the anchored value itself keeps its type.
func stringYAMLKey(k *yaml.Node) (*yaml.Node, error) {
	target := k
	if k.Kind == yaml.AliasNode {
		target = k.Alias
	}
	if target.Kind != yaml.ScalarNode {
		return nil, fmt.Errorf("yaml: line %d: a %s cannot be a mapping key", k.Line, yamlKindName(target.Kind))
	}
	ret := *target
	switch target.ShortTag() {
	case "!!null":
		return nil, nil
	case "!!str", "!!merge":
		return k, nil
	case "!!binary":
		// The decoder reads a mapping as map[string]any only when its keys
		// are !!str, so a binary key is replaced by the text it encodes.
		if err := target.Decode(&ret.Value); err != nil {
			return nil, err
		}
	}
	ret.Tag, ret.Anchor, ret.Style = "!!str", "", yaml.DoubleQuotedStyle
	ret.Line, ret.Column = k.Line, k.Column
	return &ret, nil
}

func yamlKindName(k yaml.Kind) string {
	switch k {
	case yaml.MappingNode:
		return "mapping"
	case yaml.SequenceNode:
		return "sequence"
	}
	return "node"
}

// isEmptyYAMLDocument tells whether node, a decoded document, holds no node:
// the decoder reports such a document as a plain null scalar with no text,
// unlike an explicit null written as "null" or "~".
func isEmptyYAMLDocument(node *yaml.Node) bool {
	if node.Kind != yaml.DocumentNode || len(node.Content) == 0 {
		return true
	}
	c := node.Content[0]
	return c.Kind == yaml.ScalarNode && c.Tag == "!!null" && c.Value == "" && c.Style == 0
}

func readTOML(path string) (any, *JqModule, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	return parseTOML(data)
}

func parseTOML(data []byte) (any, *JqModule, error) {
	var m map[string]any
	if _, err := toml.Decode(string(data), &m); err != nil {
		return nil, nil, err
	}
	return m, nil, nil
}

func readJSON5(path string) (any, *JqModule, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	return parseJSON5(b)
}

func parseJSON5(b []byte) (any, *JqModule, error) {
	var m map[string]any
	if err := json5.Unmarshal(b, &m); err != nil {
		return nil, nil, err
	}
	return m, nil, nil
}

// readHOCON reads a HOCON file and returns it as a JSON-compatible map.
// Top-level must be an object.
func readHOCON(path string) (any, *JqModule, error) {
	// hocon.ParseResource does not close the file it opens, which on Windows
	// keeps it locked (and its directory undeletable); read it ourselves.
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	return parseHOCON(data)
}

func parseHOCON(data []byte) (any, *JqModule, error) {
	conf, err := hocon.ParseString(string(data))
	if err != nil {
		return nil, nil, err
	}

	root := conf.GetRoot() // Value
	obj, ok := root.(hocon.Object)
	if !ok {
		return nil, nil, fmt.Errorf("HOCON top-level must be an object")
	}

	return objectToMap(obj), nil, nil
}

// parseBytes parses data in the format that the extension of name selects,
// as ReadFileAsJSONElement does for a file with that name.
func parseBytes(name string, data []byte) (any, *JqModule, error) {
	ft, ok := detectFileType(name)
	if !ok {
		return nil, nil, fmt.Errorf("unsupported file type: %q (%s); supported extensions are: %s", filepath.Ext(name), name, SupportedExtensions)
	}
	switch ft {
	case JSON:
		return parseJSON(data)
	case JQ:
		return parseJQ(data, name)
	case YAML:
		return parseYAML(data)
	case TOML:
		return parseTOML(data)
	case JSON5:
		return parseJSON5(data)
	case HOCON:
		return parseHOCON(data)
	default:
		return nil, nil, fmt.Errorf("unsupported file type: %q (%s)", ft, name)
	}
}

func objectToMap(o hocon.Object) map[string]any {
	out := make(map[string]any, len(o))
	for k, v := range o {
		out[k] = valueToAny(v)
	}
	return out
}

func arrayToSlice(a hocon.Array) []any {
	out := make([]any, 0, len(a))
	for _, v := range a {
		out = append(out, valueToAny(v))
	}
	return out
}

func valueToAny(v hocon.Value) any {
	switch x := v.(type) {
	case hocon.Object:
		return objectToMap(x)
	case hocon.Array:
		return arrayToSlice(x)
	case hocon.String:
		return string(x)
	case hocon.Int:
		return int(x)
	case hocon.Float64:
		return float64(x)
	case hocon.Float32:
		return float32(x)
	case hocon.Boolean:
		return bool(x)
	case hocon.Null:
		return nil
	default:
		// Fallback: keep it JSON-safe as a string (covers substitutions/concatenations, etc.)
		return v.String()
	}
}

// mergeObjects merges parent and child objects, with child values taking precedence.
func mergeObjects(parent, child map[string]any) (map[string]any, error) {
	return MergeObjects(parent, child, MergePolicyDefault)
}

func MergeObjects(a, b map[string]interface{}, policy MergePolicy) (map[string]interface{}, error) {
	return mergeObjectsAt(a, b, policy, nil)
}

func mergeObjectsAt(a, b map[string]interface{}, policy MergePolicy, path []any) (map[string]interface{}, error) {
	// childPath copies rather than appending in place: sibling keys would
	// otherwise share a backing array and overwrite each other's last segment.
	childPath := func(k string) []any {
		p := make([]any, len(path), len(path)+1)
		copy(p, path)
		return append(p, k)
	}
	result := make(map[string]interface{})
	for k, v := range a {
		result[k] = v
	}
	for k, v := range b {
		if av, ok := result[k].(map[string]interface{}); ok {
			if bv, ok := v.(map[string]interface{}); ok {
				merged, err := mergeObjectsAt(av, bv, policy, childPath(k))
				if err != nil {
					return nil, err
				}
				result[k] = merged
				continue
			}
		}
		if child, ok := v.([]any); ok {
			inherited, present := result[k]
			composed, err := composeArrayAt(inherited, present, child, policy, childPath(k))
			if err != nil {
				return nil, err
			}
			result[k] = composed
			continue
		}
		result[k] = v
	}
	return result, nil
}

// composeArrayAt composes a child array with the array it inherits. An unmarked
// array replaces, exactly as it always has. A marked array is a delta: it
// carries unchanged while the inherited array is absent, and resolves against
// it once one is present.
func composeArrayAt(inherited any, present bool, child []any, policy MergePolicy, path []any) (any, error) {
	kind, at, err := scanArrayMarkers(child)
	if err != nil {
		return nil, fmt.Errorf("%v: at '%s'", err, toPathExpression(path))
	}
	if !kind.IsMarker() {
		return child, nil
	}
	if !present {
		// Nothing to bind to yet. The delta carries, which is what lets a
		// fragment resolved on its own contribute to a document that includes
		// it later.
		return child, nil
	}
	inheritedArray, ok := inherited.([]any)
	if !ok {
		return nil, fmt.Errorf("array composition marker requires an inherited array, but got %T: at '%s'", inherited, toPathExpression(path))
	}
	inheritedKind, _, err := scanArrayMarkers(inheritedArray)
	if err != nil {
		return nil, fmt.Errorf("%v: at '%s'", err, toPathExpression(path))
	}
	if (kind == PairMarker && inheritedKind.IsMarker()) || (inheritedKind == PairMarker && kind.IsMarker()) {
		return nil, fmt.Errorf("array composition markers cannot compose: %q with %q", inheritedKind.String(), kind.String())
	}
	switch kind {
	case SpliceMarker:
		return spliceArray(inheritedArray, child, at), nil
	case PairMarker:
		return pairArray(inheritedArray, child, at, policy, path)
	default:
		panic("unreachable: marked array has no marker kind")
	}
}

// spliceArray substitutes the inherited elements at the marker's position,
// building a fresh slice: the node pool shares backing arrays between every
// document that inherits a file, so appending into one would corrupt them all.
//
// Inherited elements are copied verbatim, markers included. That is what makes
// two splice deltas compose into a third, still-pending delta.
func spliceArray(inherited []any, child []any, at int) []any {
	out := make([]any, 0, len(child)-1+len(inherited))
	out = append(out, child[:at]...)
	out = append(out, inherited...)
	out = append(out, child[at+1:]...)
	return out
}

// pairArray emits the literal prefix before $super*, then combines the queue
// after it with inherited elements at matching offsets. Elements without a
// partner survive in their original order.
func pairArray(inherited, child []any, at int, policy MergePolicy, path []any) ([]any, error) {
	prefix := child[:at]
	queue := child[at+1:]
	maxLen := len(inherited)
	if len(queue) > maxLen {
		maxLen = len(queue)
	}
	out := make([]any, 0, len(prefix)+maxLen)
	out = append(out, prefix...)
	for i := 0; i < maxLen; i++ {
		switch {
		case i >= len(inherited):
			out = append(out, queue[i])
		case i >= len(queue):
			out = append(out, inherited[i])
		default:
			paired, err := pairValues(inherited[i], queue[i], policy, appendPathSegment(path, len(prefix)+i))
			if err != nil {
				return nil, err
			}
			out = append(out, paired)
		}
	}
	return out, nil
}

// pairValues implements the same-kind rule for $super* pairing. A pair of
// objects merges; arrays and atoms are queue-wins overrides. Cross-kind pairs
// are errors because they signal a likely index misalignment.
func pairValues(inherited, queue any, policy MergePolicy, path []any) (any, error) {
	inheritedKind := valueKind(inherited)
	queueKind := valueKind(queue)
	if inheritedKind != queueKind {
		return nil, fmt.Errorf("array composition pair mixes kinds at index %d: inherited %s, but got %s", path[len(path)-1], inheritedKind, queueKind)
	}
	if inheritedObject, ok := inherited.(map[string]any); ok {
		queueObject := queue.(map[string]any)
		return mergeObjectsAt(inheritedObject, queueObject, policy, path)
	}
	return queue, nil
}

type arrayCompositionKind string

const (
	objectKind arrayCompositionKind = "object"
	arrayKind  arrayCompositionKind = "array"
	atomKind   arrayCompositionKind = "atom"
)

func valueKind(v any) arrayCompositionKind {
	switch v.(type) {
	case map[string]any:
		return objectKind
	case []any:
		return arrayKind
	default:
		return atomKind
	}
}

// scanArrayMarkers finds the array's marker, rejecting an undefined spelling in
// the reserved namespace and an array carrying more than one marker.
func scanArrayMarkers(arr []any) (MarkerKind, int, error) {
	kind, at := NotAMarker, -1
	for i, e := range arr {
		k, err := ClassifyMarkerElement(e)
		if err != nil {
			return NotAMarker, -1, err
		}
		if !k.IsMarker() {
			continue
		}
		if at >= 0 {
			return NotAMarker, -1, fmt.Errorf("more than one array composition marker: %v", arr)
		}
		kind, at = k, i
	}
	return kind, at, nil
}

// MergePolicy defines the policy for merging objects.
type MergePolicy int

const (
	MergePolicyDefault MergePolicy = iota
	// Add more policies as needed
)

// PathArrayToPathExpression converts a "path array" to a "path expression"
// string. The empty path array, the path of the root position, is ".".
func PathArrayToPathExpression(pathArray []any) (string, error) {
	if len(pathArray) == 0 {
		return ".", nil
	}
	var result string

	for _, elem := range pathArray {
		switch v := elem.(type) {
		case string:
			// Handle alphanumeric keys directly, quote and escape non-alphanumerical keys
			if v != "" && isAlphanumeric(v) {
				result += fmt.Sprintf(".%s", v)
			} else {
				// Quote keys if they contain special characters
				escaped := escapeString(v)
				result += fmt.Sprintf("[\"%s\"]", escaped)
			}
		case int: // Array index
			result += fmt.Sprintf("[%d]", v)
		default:
			return "", fmt.Errorf("unsupported path array element type: %T", v)
		}
	}

	// Return the constructed path expression
	return result, nil
}

// PathExpressionToPathArray converts a "path expression" string to a "path
// array". Both "." and "" are the path of the root position, [].
//
// It reads every form PathArrayToPathExpression writes: a ".key" segment, an
// "[index]" segment, and a bracket-quoted key such as ["a b"] or [""], in
// which a backslash escapes the character after it.
func PathExpressionToPathArray(pathExpr string) ([]any, error) {
	result := []any{}
	var buffer string
	inBracket := false // between '[' and ']'
	inQuotes := false  // between '"' and '"'
	quotedKey := false // a quoted key was read inside the current bracket
	escaped := false

	for i, r := range pathExpr {
		switch {
		case quotedKey && r != ']':
			// Only ']' may follow the closing quote of a bracket-quoted key.
			return nil, fmt.Errorf("expected ']' after a quoted key at position %d: %s", i, pathExpr)

		case escaped:
			// Handle escaped characters
			buffer += string(r)
			escaped = false

		case r == '\\':
			// Mark next character as escaped
			escaped = true

		case inQuotes:
			// Inside quoted strings
			if r == '"' {
				// End quote. Inside a bracket the key is appended at ']'.
				inQuotes = false
				if inBracket {
					quotedKey = true
				} else {
					result = append(result, buffer)
					buffer = ""
				}
			} else {
				buffer += string(r)
			}

		case inBracket:
			// Inside brackets
			switch {
			case r == ']':
				// End of bracket. Convert buffer contents.
				inBracket = false
				if quotedKey {
					result = append(result, buffer)
					quotedKey = false
				} else if num, err := strconv.Atoi(buffer); err == nil {
					result = append(result, num)
				} else {
					return nil, fmt.Errorf("invalid array index at position %d: %s", i, buffer)
				}
				buffer = ""
			case r == '"' && buffer == "":
				// Start of a bracket-quoted key
				inQuotes = true
			default:
				buffer += string(r)
			}

		default:
			// Outside quotes/brackets
			switch r {
			case '.':
				// Period starts a new segment if buffer has content
				if buffer != "" {
					result = append(result, buffer)
					buffer = ""
				}
			case '[':
				// Start of bracket
				if buffer != "" {
					result = append(result, buffer)
					buffer = ""
				}
				inBracket = true
			case '"':
				// Start of quoted string
				inQuotes = true
			default:
				buffer += string(r)
			}
		}
	}

	if inQuotes || inBracket || escaped {
		return nil, fmt.Errorf("unterminated path expression: %s", pathExpr)
	}

	// Add remaining buffer content to result
	if buffer != "" {
		result = append(result, buffer)
	}

	// Return the constructed path array
	return result, nil
}

// Helper to check if a string is alphanumeric
func isAlphanumeric(s string) bool {
	for _, r := range s {
		if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_') {
			return false
		}
	}
	return true
}

// Helper to escape a string for use in a path expression
func escapeString(s string) string {
	escaped := ""
	for _, r := range s {
		switch r {
		case '\\':
			escaped += `\\`
		case '"':
			escaped += `\"`
		default:
			escaped += string(r)
		}
	}
	return escaped
}
