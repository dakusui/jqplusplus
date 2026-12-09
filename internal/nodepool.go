package internal

import (
	"path/filepath"
)

// NodePool is the state shared by every inheritance resolution within one
// jq++ invocation: the cache of resolved files, the chain of files and local
// nodes being resolved, and the search paths for files.
type NodePool struct {
	// baseDir is the directory of the file that is run; files are also
	// searched for there.
	baseDir string
	// baseSearchPaths are the JF_PATH entries.
	baseSearchPaths []string
	// cache maps a file, the context it is pulled into, and how it is pulled
	// in, to its resolution.
	cache map[nodeCacheKey]*resolvedFile
	// chain holds the files and local nodes being resolved, outermost first.
	chain    []chainEntry
	contexts contextInterner
}

type nodeCacheKey struct {
	absPath string
	lookup  string
	kind    InheritType
}

type chainEntry struct {
	key   string
	label string
}

// resolvedFile is a file with its inheritances resolved, together with its
// scope: the local nodes it defines or inherits.
type resolvedFile struct {
	obj     map[string]any
	modules []*JqModule
	scope   map[string]any
}

func NewNodePool(baseDir string, searchPaths []string) *NodePool {
	return &NodePool{
		baseDir:         baseDir,
		baseSearchPaths: searchPaths,
		cache:           map[nodeCacheKey]*resolvedFile{},
		contexts:        contextInterner{ids: map[string]string{}},
	}
}

// SearchPaths returns the directories in which a file name is searched for
// after the directory of the file that names it.
func (p *NodePool) SearchPaths() []string {
	paths := make([]string, 0, 1+len(p.baseSearchPaths))
	if p.baseDir != "" {
		paths = append(paths, p.baseDir)
	}
	paths = append(paths, p.baseSearchPaths...)
	return Filter(paths, func(p string) bool { return p != "" })
}

// enter pushes key onto the chain, or returns the chain from the earlier
// occurrence of key when key is already being resolved.
func (p *NodePool) enter(key, label string) []string {
	for i, e := range p.chain {
		if e.key == key {
			loop := make([]string, 0, len(p.chain)-i+1)
			for _, e := range p.chain[i:] {
				loop = append(loop, e.label)
			}
			return append(loop, label)
		}
	}
	p.chain = append(p.chain, chainEntry{key: key, label: label})
	return nil
}

func (p *NodePool) leave() {
	p.chain = p.chain[:len(p.chain)-1]
}

type NodeEntryKey struct {
	filename string
	baseDir  string
}

// Document is an input document with its inheritances resolved: its root, a
// value of any kind, and the jq modules its expressions can use.
type Document struct {
	Value           any
	CompilerOptions []*JqModule
}

// NodeEntryValue is an object pulled in by $extends or $includes, with its
// inheritances resolved, and the jq modules its expressions can use.
type NodeEntryValue struct {
	Obj             map[string]any
	CompilerOptions []*JqModule
}

func (e NodeEntryKey) BaseDir() string {
	return e.baseDir
}

func (e NodeEntryKey) Filename() string {
	return e.filename
}

func (e NodeEntryKey) String() string {
	return filepath.Join(e.BaseDir(), e.Filename())
}

func NewNodeEntryKey(baseDir, filename string) NodeEntryKey {
	return NodeEntryKey{filename: filename, baseDir: baseDir}
}
