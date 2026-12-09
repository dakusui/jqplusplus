package internal

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// LoadAndResolveInheritances loads the file that is run, filename, as one
// input document and resolves its inheritances.
func LoadAndResolveInheritances(baseDir string, filename string, searchPaths []string) (*Document, error) {
	if strings.HasSuffix(filename, "?") {
		name := filename[:len(filename)-1]
		if _, err := ResolveFilePath(filepath.Clean(name), baseDir, searchPaths); errors.Is(err, fs.ErrNotExist) {
			return &Document{Value: map[string]any{}, CompilerOptions: []*JqModule{}}, nil
		}
		filename = name
	}
	absPath, err := ResolveFilePath(filepath.Clean(filename), baseDir, searchPaths)
	if err != nil {
		return nil, composeFileNotFoundError(filename)
	}
	return NewNodePool(baseDir, searchPaths).resolveRoot(absPath, emptyContext(baseDir), func() (any, *JqModule, error) {
		v, module, err := ReadFileAsJSONElement(absPath)
		if err != nil {
			return nil, nil, fmt.Errorf("%v: failed to read file: %s", err, absPath)
		}
		return v, module, nil
	})
}

// resolveRoot resolves the root of an input document, the value that read
// returns from the file at absPath, in ctx, the empty context of the file
// that is run. Unlike a file that is pulled in, its root may be a value of
// any kind.
func (p *NodePool) resolveRoot(absPath string, ctx *Context, read func() (any, *JqModule, error)) (*Document, error) {
	v, module, err := read()
	if err != nil {
		return nil, err
	}
	obj, ok := v.(map[string]any)
	if !ok {
		return p.resolveNonObjectRoot(absPath, ctx, v, module)
	}
	resolved, err := p.resolveContent(absPath, ctx, Extends, func() (map[string]any, *JqModule, error) {
		return obj, module, nil
	})
	if err != nil {
		return nil, err
	}
	return finishDocument(&Document{Value: DeepCopy(resolved.obj), CompilerOptions: appendModules([]*JqModule{}, resolved.modules)})
}

// resolveNonObjectRoot resolves v, a root that is not an object, of the file
// at absPath, pulled into lookup. It has no $local and no file-level
// inheritance, so its context has no local nodes; only the objects below it
// can pull in files.
func (p *NodePool) resolveNonObjectRoot(absPath string, lookup *Context, v any, module *JqModule) (*Document, error) {
	if err := checkNoNestedLocal(v, nil); err != nil {
		return nil, err
	}
	fileCtx := &Context{
		id:      p.contexts.intern("file|" + absPath + "|" + lookup.id + "|" + Extends.String()),
		nodes:   map[string]any{},
		baseDir: filepath.Dir(absPath),
		pool:    p,
	}
	wrapNames(v, fileCtx, false)
	v = wrapExpressions(v, fileCtx)
	modules, err := expandNodeLevelInheritancesIn(v, compilerOptions(module), p, fileCtx)
	if err != nil {
		return nil, composeInheritanceResolutionErr(err, "node")
	}
	return finishDocument(&Document{Value: DeepCopy(v), CompilerOptions: appendModules([]*JqModule{}, modules)})
}

func finishDocument(doc *Document) (*Document, error) {
	unwrapNames(doc.Value)
	if err := GroundMarkers(doc.Value); err != nil {
		return nil, err
	}
	return doc, nil
}

// InputDocument is one input document of an input given to jq++. Number
// counts the documents of a YAML stream from 1, empty ones included; it is 0
// when the input was not split into several documents.
type InputDocument struct {
	Number  int
	resolve func() (*Document, error)
}

// Resolve resolves the inheritances of the input document, with a node pool
// of its own, so that nothing resolved for another input document is reused.
func (d InputDocument) Resolve() (*Document, error) {
	return d.resolve()
}

// LoadInputDocuments splits the input named filename, found as
// LoadAndResolveInheritances finds it, into its input documents. Only a YAML
// stream of more than one document is split: its non-empty documents become
// input documents, and if it has none, one input document holds an empty
// object. Any other input is one input document, resolved exactly as
// LoadAndResolveInheritances resolves it.
func LoadInputDocuments(baseDir string, filename string, searchPaths []string) []InputDocument {
	whole := []InputDocument{{resolve: func() (*Document, error) {
		return LoadAndResolveInheritances(baseDir, filename, searchPaths)
	}}}
	absPath, err := ResolveFilePath(filepath.Clean(filename), baseDir, searchPaths)
	if err != nil {
		return whole
	}
	if ft, ok := detectFileType(absPath); !ok || ft != YAML {
		return whole
	}
	data, err := os.ReadFile(absPath)
	if err != nil {
		return whole
	}
	docs := parseYAMLDocuments(data)
	if len(docs) <= 1 {
		return whole
	}
	var ret []InputDocument
	for _, d := range docs {
		if d.Empty {
			continue
		}
		ret = append(ret, InputDocument{Number: d.Number, resolve: resolveYAMLDocument(baseDir, absPath, d, searchPaths)})
	}
	if len(ret) == 0 {
		ret = append(ret, InputDocument{Number: docs[0].Number, resolve: resolveYAMLDocument(baseDir, absPath, yamlDocument{Value: map[string]any{}}, searchPaths)})
	}
	return ret
}

func resolveYAMLDocument(baseDir string, absPath string, doc yamlDocument, searchPaths []string) func() (*Document, error) {
	return func() (*Document, error) {
		if doc.Err != nil {
			return nil, doc.Err
		}
		return NewNodePool(baseDir, searchPaths).resolveRoot(absPath, emptyContext(baseDir), func() (any, *JqModule, error) {
			return DeepCopy(doc.Value), nil, nil
		})
	}
}

// readEntry finds name in ctx, first as a local node and then as a file, and
// returns it with its inheritances resolved. A file is resolved in the
// context it is pulled into, ctx, through kind. compilerOptions are the jq
// modules known so far; the modules of the entry are appended to them.
func (p *NodePool) readEntry(name string, ctx *Context, kind InheritType, compilerOptions []*JqModule) (*NodeEntryValue, error) {
	optional := false
	if strings.HasSuffix(name, "?") {
		optional = true
		name = name[:len(name)-1]
	}
	if def, ok := ctx.Lookup(name); ok {
		obj, modules, err := p.pullLocalNode(name, def, ctx)
		if err != nil {
			return nil, err
		}
		return &NodeEntryValue{Obj: obj, CompilerOptions: appendModules(compilerOptions, modules)}, nil
	}
	absPath, err := ResolveFilePath(filepath.Clean(name), ctx.baseDir, p.SearchPaths())
	if optional && errors.Is(err, fs.ErrNotExist) {
		return &NodeEntryValue{Obj: map[string]any{}, CompilerOptions: appendModules(compilerOptions, nil)}, nil
	}
	if err != nil {
		return nil, composeFileNotFoundError(name)
	}
	resolved, err := p.resolveFile(absPath, ctx, kind)
	if err != nil {
		return nil, err
	}
	return &NodeEntryValue{Obj: DeepCopyAs(resolved.obj), CompilerOptions: appendModules(compilerOptions, resolved.modules)}, nil
}

func appendModules(a, b []*JqModule) []*JqModule {
	ret := make([]*JqModule, 0, len(a)+len(b))
	ret = append(ret, a...)
	return append(ret, b...)
}

// resolveFile reads the file at absPath and resolves it in the context it is
// pulled into, lookup, through kind. The result is cached by all three.
func (p *NodePool) resolveFile(absPath string, lookup *Context, kind InheritType) (*resolvedFile, error) {
	key := nodeCacheKey{absPath: absPath, lookup: lookup.id, kind: kind}
	if resolved, ok := p.cache[key]; ok {
		slog.Debug("NodePool:CacheHit", "file", absPath, "lookup", lookup.id)
		return resolved, nil
	}
	resolved, err := p.resolveContent(absPath, lookup, kind, func() (map[string]any, *JqModule, error) {
		return ReadFileAsJSONObject(absPath)
	})
	if err != nil {
		return nil, err
	}
	p.cache[key] = resolved
	return resolved, nil
}

// resolveContent resolves the content that read returns, the content of the
// file at absPath, in the context it is pulled into, lookup, through kind.
func (p *NodePool) resolveContent(absPath string, lookup *Context, kind InheritType, read func() (map[string]any, *JqModule, error)) (*resolvedFile, error) {
	resolvedBaseDir := filepath.Dir(absPath)
	if loop := p.enter("file:"+absPath, absPath); loop != nil {
		return nil, fmt.Errorf("circular inheritance detected: [%s]", formatCirculatingFileLoop(loop, resolvedBaseDir))
	}
	defer p.leave()

	obj, compilerOption, err := read()
	if err != nil {
		return nil, err
	}
	return p.resolveDocument(obj, compilerOptions(compilerOption), lookup, kind, resolvedBaseDir, absPath)
}

// resolveDocument resolves the inheritances of obj, the content of a file in
// baseDir, pulled into lookup through kind, as Principle 6 describes:
//
//   - the $local object at the root is taken out of obj;
//   - names at the root are looked up in the file's own local nodes combined
//     with lookup, so they never see what the files pulled in at the root bring;
//   - the scope of the file is its own local nodes merged with the scopes of
//     the files pulled in at the root, with the precedence of content;
//   - names below the root are looked up in the context of the file, its
//     scope combined with lookup.
func (p *NodePool) resolveDocument(obj map[string]any, modules []*JqModule, lookup *Context, kind InheritType, baseDir string, derivation string) (*resolvedFile, error) {
	own := map[string]any{}
	if v, ok := obj["$local"]; ok && v != nil {
		m, ok := v.(map[string]any)
		if !ok {
			return nil, fmt.Errorf(`"$local" must be an object (map[string]any), got %T`, v)
		}
		own = m
	}
	delete(obj, "$local")
	if err := checkNoNestedLocal(obj, nil); err != nil {
		return nil, err
	}
	for _, name := range sortedKeys(own) {
		if err := checkNoNestedLocal(own[name], []any{"$local", name}); err != nil {
			return nil, err
		}
	}

	suffix := "|" + derivation + "|" + lookup.id + "|" + kind.String()
	fileCtx := &Context{baseDir: baseDir, pool: p}
	wrapNames(obj, fileCtx, true)
	wrapExpressions(obj, fileCtx)
	for name, def := range own {
		if text, ok := def.(string); ok {
			own[name] = localSource{text: text, ctx: fileCtx}
			continue
		}
		wrapNames(def, fileCtx, false)
		own[name] = wrapExpressions(def, fileCtx)
	}
	rootNodes, err := combineContexts(own, lookup, kind)
	if err != nil {
		return nil, err
	}
	rootCtx := &Context{id: p.contexts.intern("root" + suffix), nodes: rootNodes, baseDir: baseDir, pool: p}

	scope, err := p.scopeOf(obj, own, rootCtx)
	if err != nil {
		return nil, composeInheritanceResolutionErr(err, "file")
	}
	fileNodes, err := combineContexts(scope, lookup, kind)
	if err != nil {
		return nil, err
	}
	fileCtx.id = p.contexts.intern("file" + suffix)
	fileCtx.nodes = fileNodes

	var nodeEntryValue *NodeEntryValue
	{
		slog.Debug("BEGIN: File-level inheritance: ", "file", derivation)
		nodeEntryValue, err = resolveBothInheritances(obj, modules, p, rootCtx)
		if err != nil {
			return nil, composeInheritanceResolutionErr(err, "file")
		}
		slog.Debug("END:   File-level inheritance: ", "file", derivation)
	}
	{
		nodeEntryValue, err = expandNodeLevelInheritances(nodeEntryValue.Obj, nodeEntryValue.CompilerOptions, p, fileCtx)
		if err != nil {
			return nil, composeInheritanceResolutionErr(err, "node")
		}
	}
	return &resolvedFile{obj: nodeEntryValue.Obj, modules: nodeEntryValue.CompilerOptions, scope: scope}, nil
}

// scopeOf merges own with the scopes of the files named at the root of obj,
// looked up in rootCtx: $extends entries below own, the first entry winning,
// and $includes entries above own, the last entry winning.
func (p *NodePool) scopeOf(obj map[string]any, own map[string]any, rootCtx *Context) (map[string]any, error) {
	scopes := func(kind InheritType) ([]map[string]any, error) {
		v, ok := obj[kind.String()]
		if !ok {
			return nil, nil
		}
		names, err := parseInheritsField(v, kind, rootCtx)
		if err != nil {
			return nil, err
		}
		Reverse(names) // parseInheritsField returns the entries last first
		var ret []map[string]any
		for _, n := range names {
			name := strings.TrimSuffix(n.Name, "?")
			if _, ok := n.Ctx.Lookup(name); ok {
				continue // a local node has no scope of its own
			}
			absPath, err := ResolveFilePath(filepath.Clean(name), n.Ctx.baseDir, p.SearchPaths())
			if err != nil {
				continue // reported when the content is resolved
			}
			resolved, err := p.resolveFile(absPath, n.Ctx, kind)
			if err != nil {
				return nil, fmt.Errorf("%v: parent: %v", err, n.Name)
			}
			ret = append(ret, resolved.scope)
		}
		return ret, nil
	}
	extended, err := scopes(Extends)
	if err != nil {
		return nil, err
	}
	included, err := scopes(Includes)
	if err != nil {
		return nil, err
	}
	scope := map[string]any{}
	for i := len(extended) - 1; i >= 0; i-- {
		if scope, err = mergeObjects(scope, DeepCopyAs(extended[i])); err != nil {
			return nil, err
		}
	}
	if scope, err = mergeObjects(scope, DeepCopyAs(own)); err != nil {
		return nil, err
	}
	for _, s := range included {
		if scope, err = mergeObjects(scope, DeepCopyAs(s)); err != nil {
			return nil, err
		}
	}
	return scope, nil
}

// localSource is a local node whose value is a string: the text of a
// document in the format that the extension of its name selects, as if it
// were a file with that name. ctx is the context of the file defining it.
type localSource struct {
	text string
	ctx  *Context
}

// pullLocalNode returns the definition def of the local node name, found in
// ctx, with its inheritances resolved. Names in the definition are looked up
// in the context of the file that defines it.
func (p *NodePool) pullLocalNode(name string, def any, ctx *Context) (map[string]any, []*JqModule, error) {
	if loop := p.enter("local:"+ctx.id+":"+name, fmt.Sprintf("local node %q", name)); loop != nil {
		return nil, nil, fmt.Errorf("circular inheritance detected: [%s]", formatCirculatingFileLoop(loop, ""))
	}
	defer p.leave()

	var obj map[string]any
	var modules []*JqModule
	switch d := def.(type) {
	case map[string]any:
		obj = DeepCopyAs(d)
	case localSource:
		v, module, err := parseBytes(name, []byte(d.text))
		if err != nil {
			return nil, nil, fmt.Errorf("%v: failed to read local node %q", err, name)
		}
		m, ok := v.(map[string]any)
		if !ok {
			return nil, nil, fmt.Errorf("cannot pull in local node %q: its root is %s, but only an object can be pulled in", name, describeKind(v))
		}
		if err := checkNoNestedLocal(m, []any{"$local", name}); err != nil {
			return nil, nil, err
		}
		wrapNames(m, d.ctx, false)
		wrapExpressions(m, d.ctx)
		obj = m
		modules = compilerOptions(module)
	default:
		return nil, nil, fmt.Errorf("cannot pull in local node %q: its root is %s, but only an object can be pulled in", name, describeKind(def))
	}
	nodeEntryValue, err := resolveBothInheritances(obj, modules, p, ctx)
	if err != nil {
		return nil, nil, err
	}
	nodeEntryValue, err = expandNodeLevelInheritances(nodeEntryValue.Obj, nodeEntryValue.CompilerOptions, p, ctx)
	if err != nil {
		return nil, nil, err
	}
	return nodeEntryValue.Obj, nodeEntryValue.CompilerOptions, nil
}

func composeFileNotFoundError(filename string) error {
	return fmt.Errorf("file not found: %q", filename)
}

func compilerOptions(compilerOption *JqModule) []*JqModule {
	if compilerOption == nil {
		return []*JqModule{}
	}
	return []*JqModule{compilerOption}
}

// expandNodeLevelInheritances resolves $extends and $includes below the root
// of obj, outermost first. Their entries carry the context they are looked up
// in; ctx is used for an entry that does not.
func expandNodeLevelInheritances(obj map[string]any, compilerOptions []*JqModule, nodepool *NodePool, ctx *Context) (*NodeEntryValue, error) {
	compilerOptions, err := expandNodeLevelInheritancesIn(obj, compilerOptions, nodepool, ctx)
	if err != nil {
		return nil, err
	}
	return &NodeEntryValue{Obj: obj, CompilerOptions: compilerOptions}, nil
}

// expandNodeLevelInheritancesIn resolves, in place, $extends and $includes in
// every object below the root of v, a value of any kind, outermost first, and
// returns compilerOptions with the jq modules they bring.
func expandNodeLevelInheritancesIn(v any, compilerOptions []*JqModule, nodepool *NodePool, ctx *Context) ([]*JqModule, error) {
	for _, nodepath := range DistinctBy(Map(Sort(Paths(v, lastElementIsOneOf("$extends", "$includes")), lessPathArrays), DropLast[any]), pathKey) {
		if len(nodepath) == 0 {
			continue
		}
		slog.Debug("BEGIN: Node-level inheritance: ", "nodepath", nodepath)
		internal, ok := GetAtPath(v, ToAnySlice(nodepath))
		if !ok {
			continue
		}
		internalObj, ok := internal.(map[string]any)
		if !ok {
			continue
		}
		nodeEntryValue, err := resolveBothInheritances(internalObj, compilerOptions, nodepool, ctx)
		if err != nil {
			np := toPathExpression(nodepath)
			return nil, fmt.Errorf("%s: at '%v'", err, np)
		}
		internalObj = nodeEntryValue.Obj
		compilerOptions = nodeEntryValue.CompilerOptions
		PutAtPath(v, ToAnySlice(nodepath), internalObj)
		slog.Debug("END: Node-level inheritance: ", "nodepath", nodepath)
	}
	return compilerOptions, nil
}

func resolveBothInheritances(obj map[string]any, compilerOptions []*JqModule, nodepool *NodePool, ctx *Context) (*NodeEntryValue, error) {
	ret := &NodeEntryValue{Obj: obj, CompilerOptions: compilerOptions}
	ret, err := resolveInheritances(ret.Obj, ret.CompilerOptions, nodepool, ctx, Extends)
	if err != nil {
		return nil, err
	}
	ret, err = resolveInheritances(ret.Obj, ret.CompilerOptions, nodepool, ctx, Includes)
	if err != nil {
		return nil, err
	}
	return ret, nil
}

func resolveInheritances(obj map[string]any, compilerOptions []*JqModule, nodepool *NodePool, ctx *Context, mergeType InheritType) (*NodeEntryValue, error) {
	tmpCompilerOptions := compilerOptions
	// Check for $extends or $includes
	inherits, ok := obj[mergeType.String()]
	if ok {
		parents, err := parseInheritsField(inherits, mergeType, ctx)
		if err != nil {
			return nil, err
		}
		if mergeType.IsOrderReversed() {
			Reverse(parents)
		}
		var mergedParents map[string]any
		for i, parent := range parents {
			nodeEntryValue, err := nodepool.readEntry(parent.Name, parent.Ctx, mergeType, tmpCompilerOptions)
			if err != nil {
				return nil, fmt.Errorf("%v: parent: %v", err, parent.Name)
			}
			if i == 0 {
				mergedParents = nodeEntryValue.Obj
			} else {
				mergedParents, err = mergeObjects(mergedParents, nodeEntryValue.Obj)
				if err != nil {
					return nil, fmt.Errorf("%v: parent: %v", err, parent.Name)
				}
			}
			tmpCompilerOptions = append(tmpCompilerOptions, nodeEntryValue.CompilerOptions...)
		}
		if !mergeType.IsOrderReversed() {
			obj, err = mergeObjects(mergedParents, obj)
		} else {
			obj, err = mergeObjects(obj, mergedParents)
		}
		if err != nil {
			return nil, err
		}
		delete(obj, mergeType.String())
	}
	return &NodeEntryValue{Obj: obj, CompilerOptions: tmpCompilerOptions}, nil
}

// parseInheritsField parses the value of $extends or $includes, which must
// be an array of names, and returns the names last first. An entry without a
// context is looked up in ctx.
func parseInheritsField(val any, inherits InheritType, ctx *Context) ([]ContextName, error) {
	switch v := val.(type) {
	case []any:
		var result []ContextName
		for _, item := range v {
			var name ContextName
			switch x := item.(type) {
			case string:
				name = ContextName{Name: x, Ctx: ctx}
			case ContextName:
				name = x
			default:
				return nil, fmt.Errorf("%s array must contain only strings: %v", inherits.String(), unwrapNames(DeepCopy(v)))
			}
			result = Insert(result, 0, name)
		}
		return result, nil
	default:
		return nil, fmt.Errorf("%s must be an array of strings", inherits.String())
	}
}

type InheritType int

const (
	Includes InheritType = iota
	Extends
)

func (m InheritType) String() string {
	switch m {
	case Includes:
		return "$includes"
	case Extends:
		return "$extends"
	default:
		panic("unknown merge type")
	}
}

func (m InheritType) IsOrderReversed() bool {
	switch m {
	case Includes:
		return true
	case Extends:
		return false
	default:
		panic(fmt.Sprintf("unknown merge type: %s", m))
	}
}

// ReadFileAsJSONObject loads and parses a file (JSON, YAML, etc.) into a gojq-compatible object.
func ReadFileAsJSONObject(path string) (map[string]any, *JqModule, error) {
	ret, jqModuel, err := ReadFileAsJSONElement(path)
	if err != nil {
		return nil, nil, fmt.Errorf("%v: failed to read file: %s", err, path)
	}
	m, ok := ret.(map[string]any)
	if !ok {
		return nil, nil, fmt.Errorf("cannot pull in %s: its root is %s, but only an object can be pulled in", path, describeKind(ret))
	}
	return m, jqModuel, nil
}

func ReadFileAsJSONElement(path string) (any, *JqModule, error) {
	ft, ok := detectFileType(path)
	if !ok {
		return nil, nil, fmt.Errorf("unsupported file type: %q (%s); supported extensions are: %s", filepath.Ext(path), path, SupportedExtensions)
	}

	switch ft {
	case JSON:
		return readJSON(path)
	case JQ:
		return readJQ(path)
	case YAML:
		return readYAML(path)
	case TOML:
		return readTOML(path)
	case JSON5:
		return readJSON5(path)
	case HCL:
		return nil, nil, fmt.Errorf("unsupported file type: %q (%s)", ft, path)
	case HOCON:
		return readHOCON(path)
	default:
		return nil, nil, fmt.Errorf("unsupported file type: %q (%s)", ft, path)
	}
}

// describeKind names the kind of v, as the terminology does: an object, an
// array, or an atom, with the JSON type of an atom.
func describeKind(v any) string {
	switch v.(type) {
	case map[string]any:
		return "an object"
	case []any:
		return "an array"
	case nil:
		return "an atom (null)"
	case string, ContextString, localSource:
		return "an atom (string)"
	case bool:
		return "an atom (boolean)"
	default:
		return "an atom (number)"
	}
}

func lastElementIsOneOf(v ...string) func(p []any) bool {
	return func(p []any) bool {
		if len(p) == 0 {
			return false
		}
		s, ok := p[len(p)-1].(string)
		if !ok {
			return false
		}
		for _, v := range v {
			if s == v {
				return true
			}
		}
		return false
	}
}

func lessPathArrays(a []any, b []any) bool {
	pea, e := PathArrayToPathExpression(a)
	if e != nil {
		panic(e)
	}
	peb, e := PathArrayToPathExpression(b)
	if e != nil {
		panic(e)
	}
	return pea > peb
}

func pathKey(p []any) string {
	var b strings.Builder
	for _, v := range p {
		switch x := v.(type) {
		case string:
			b.WriteString("s:")
			b.WriteString(x)
		case int:
			b.WriteString("i:")
			b.WriteString(strconv.Itoa(x))
		default:
			panic("unsupported type in path")
		}
		b.WriteByte('|')
	}
	return b.String()
}

func toPathExpression(nodepath []any) string {
	np, err := PathArrayToPathExpression(nodepath)
	if err != nil {
		return fmt.Sprintf("%v", nodepath)
	}
	return np
}
