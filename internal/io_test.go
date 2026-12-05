package internal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSearchPaths(t *testing.T) {
	t.Setenv("JF_PATH", "/tmp/p1"+string(os.PathListSeparator)+"/tmp/p2")
	searchPaths := SearchPaths()
	if len(searchPaths) != 2 {
		t.Fatalf("expected 2 search paths, got %d", len(searchPaths))
	}
	if searchPaths[0] != "/tmp/p1" {
		t.Fatalf("expected /tmp/p1, got %s", searchPaths[0])
	}
	if searchPaths[1] != "/tmp/p2" {
		t.Fatalf("expected /tmp/p2, got %s", searchPaths[1])
	}
}

func TestSessionSubdirectory(t *testing.T) {
	base := filepath.Join("session", "dir")
	cases := []struct {
		name     string
		elements []string
		want     string
	}{
		{"relative", []string{"a", "b.json"}, filepath.Join(base, "a", "b.json")},
		{"absolute base dir", []string{filepath.FromSlash("/x/y"), "b.json"}, filepath.Join(base, "x", "y", "b.json")},
		{"absolute target", []string{"", filepath.FromSlash("/x/b.json")}, filepath.Join(base, "x", "b.json")},
		{"empty", []string{"", ""}, base},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := SessionSubdirectory(base, c.elements...)
			if got != c.want {
				t.Fatalf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestSessionSubdirectoryStaysInsideSession(t *testing.T) {
	dir := t.TempDir()
	// t.TempDir() is absolute: on Windows it carries a drive letter, which
	// used to end up as a "C:" path component and make MkdirAll fail.
	got := SessionSubdirectory(filepath.Join(dir, "session"), dir, "f.json")
	if err := os.MkdirAll(got, 0o755); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got, filepath.Join(dir, "session")+string(filepath.Separator)) {
		t.Fatalf("%q escapes the session directory", got)
	}
}

func TestSearchPathsUsesPlatformSeparator(t *testing.T) {
	a, b := filepath.Join(t.TempDir(), "a"), filepath.Join(t.TempDir(), "b")
	t.Setenv("JF_PATH", a+string(os.PathListSeparator)+b)
	got := SearchPaths()
	if len(got) != 2 || got[0] != a || got[1] != b {
		t.Fatalf("got %q", got)
	}
}
