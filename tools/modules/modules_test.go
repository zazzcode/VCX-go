package modules

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// tree writes files into a fresh directory under t's.
func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o777); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestFindListsTheRootFirstThenTheOthersByPath(t *testing.T) {
	// Five modules in a tree: the root, two shared libraries, proto and a service; a module's directories hold no
	// module of their own, and a directory whose name starts with a dot is not entered.
	dir := tree(t, map[string]string{
		"go.mod":            "module example.invalid/root\n\ngo 1.27\n",
		"zeta/go.mod":       "module example.invalid/zeta\n\ngo 1.27\n",
		"proto/go.mod":      "module example.invalid/proto\n\ngo 1.27\n",
		"proto/b/go.mod":    "module example.invalid/nested\n\ngo 1.27\n", // inside a module: not entered
		"internal/b/go.mod": "module example.invalid/b\n\ngo 1.27\n",
		"internal/a/go.mod": "module example.invalid/a\n\ngo 1.27\n",
		"internal/a/x.go":   "package a\n",
		".hidden/go.mod":    "module example.invalid/hidden\n\ngo 1.27\n",
		"docs/readme.md":    "not a module\n",
	})
	list, err := Find(t.Context(), dir)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	var paths []string
	for _, module := range list {
		paths = append(paths, module.Path)
	}
	if want := []string{".", "internal/a", "internal/b", "proto", "zeta"}; !slices.Equal(paths, want) {
		t.Errorf("Find lists %v; %v was expected", paths, want)
	}
	for _, module := range list {
		if module.Module != "example.invalid/"+module.Name() {
			t.Errorf("%s reads its module path as %q", module.Path, module.Module)
		}
	}
}

func TestReadRefusesADirectoryWithoutAGoMod(t *testing.T) {
	if _, err := Read(t.Context(), t.TempDir()); err == nil {
		t.Errorf("Read answered a module for a directory with no go.mod")
	}
	if _, err := Find(t.Context(), t.TempDir()); err == nil {
		t.Errorf("Find answered modules for a directory with no go.mod")
	}
}

func TestACallWhoseContextHasEndedIsRefused(t *testing.T) {
	// The context comes first in Find and Read: a call whose context has ended answers that error, before the walk
	// starts and before the go command runs. It is the context's error itself, so that a caller can tell it from a fault.
	// The tree given to Find holds no go.mod, so that nothing Read answers can stand in for the walk's own answer.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Find(ctx, tree(t, map[string]string{"docs/readme.md": "not a module\n"})); !errors.Is(err, context.Canceled) {
		t.Errorf("Find with a context that has ended: %v; context.Canceled was expected in it", err)
	}
	dir := tree(t, map[string]string{"go.mod": "module example.invalid/a\n\ngo 1.27\n"})
	if _, err := Read(ctx, dir); !errors.Is(err, context.Canceled) {
		t.Errorf("Read with a context that has ended: %v; context.Canceled was expected in it", err)
	}
}

func TestReadSaysWhatTheGoCommandSaysOfABrokenGoMod(t *testing.T) {
	// A go.mod the go command cannot parse is refused with the command's own line, which names the fault.
	dir := tree(t, map[string]string{"go.mod": "module example.invalid/a\n\ngo 1.27\n\nrequire github.com/example/one v2\n"})
	_, err := Read(t.Context(), dir)
	if err == nil || !strings.Contains(err.Error(), `version "v2.0.0" invalid: should be v0 or v1, not v2`) {
		t.Errorf("Read of a broken go.mod: %v; the go command's line was expected in it", err)
	}
}

func TestModuleKnowsTheServices(t *testing.T) {
	cases := map[string]bool{
		Root:                       false,
		Root + "/accounts":         true,
		Root + "/gateway":          true,
		Root + "/internal/labtest": false,
		Root + "/proto":            false,
	}
	for path, service := range cases {
		if module := (Module{Module: path}); module.IsService() != service {
			t.Errorf("%s: IsService is %t", path, module.IsService())
		}
	}
}
