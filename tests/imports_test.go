package tests

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/tools/modules"
)

// TestServicesStandAlone is AC2, the star in the module graph (SC10, NFR-13, NFR-14). It reads what a service's own code
// holds: its go.mod file, the imports of its files that are neither tests nor generated, and what they construct. A
// deliberate violation in a scratch branch fails here; one run of it is recorded in the specification's run log.
func TestServicesStandAlone(t *testing.T) {
	all := modulesOf(t)
	for _, service := range slices.DeleteFunc(slices.Clone(all), func(m moduleOf) bool { return !m.at.IsService() }) {
		t.Run(service.at.Name(), func(t *testing.T) {
			t.Run("requires no other service", func(t *testing.T) {
				for _, r := range service.mod.Require {
					if other(r.Path, service.at.Module) {
						t.Errorf("requires %s, a service's module", r.Path)
					}
				}
				for _, replace := range service.mod.Replace {
					if other(replace.Old.Path, service.at.Module) {
						t.Errorf("replaces %s, a service's module", replace.Old.Path)
					}
				}
			})
			t.Run("imports no other service's generated package", func(t *testing.T) {
				for file, imports := range service.imports(t) {
					for _, path := range imports {
						prefix := modules.Root + "/proto/"
						if !strings.HasPrefix(path, prefix) {
							continue
						}
						own := "common/ or " + service.at.Name() + "/"
						if rest := strings.TrimPrefix(path, prefix); !strings.HasPrefix(rest, "common/") && !strings.HasPrefix(rest, service.at.Name()+"/") {
							t.Errorf("%s imports %s; a service's own generated packages are %s", file, path, own)
						}
					}
				}
			})
			t.Run("brings no dialer, resolver or client of its own", func(t *testing.T) {
				for file, uses := range service.ownOutboundOf(t) {
					for _, use := range uses {
						t.Errorf("%s: %s; a service's outbound traffic goes through internal/labnet", file, use)
					}
				}
			})
		})
	}
	// And the root, whose tools would otherwise join a service's graph, requires no service module.
	for _, root := range all {
		if root.at.Path != "." {
			continue
		}
		for _, r := range root.mod.Require {
			if other(r.Path, "") {
				t.Errorf("the root module requires %s, a service's module", r.Path)
			}
		}
	}
}

// other says whether path is the module of a service other than the one named by except (a module path).
func other(path, except string) bool {
	service := strings.TrimPrefix(path, modules.Root+"/")
	return slices.Contains(modules.Services, service) && path != except
}

// sources lists a module's Go files that are its own code: not tests, not generated, not under a directory whose name
// starts with a dot. They are relative to the module's directory, with forward slashes.
func (m moduleOf) sources(t *testing.T) []string {
	t.Helper()
	dir := filepath.Join(m.root, filepath.FromSlash(m.at.Path))
	var list []string
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case entry.IsDir():
			if strings.HasPrefix(entry.Name(), ".") {
				return filepath.SkipDir
			}
		case strings.HasSuffix(entry.Name(), ".go") && !strings.HasSuffix(entry.Name(), "_test.go"):
			if rel, err := filepath.Rel(dir, path); err == nil && !generated(t, path) {
				list = append(list, filepath.ToSlash(rel))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return list
}

// generated says whether a Go file says of itself that it was written by a command.
func generated(t *testing.T, path string) bool {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	head := make([]byte, 512)
	n, _ := file.Read(head)
	text := string(head[:n])
	return strings.Contains(text, "Code generated") && strings.Contains(text, "DO NOT EDIT")
}

// parse reads a module's own files.
func (m moduleOf) parse(t *testing.T) map[string]*ast.File {
	t.Helper()
	fset := token.NewFileSet()
	files := map[string]*ast.File{}
	for _, name := range m.sources(t) {
		path := filepath.Join(m.root, filepath.FromSlash(m.at.Path), filepath.FromSlash(name))
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		files[m.at.Path+"/"+name] = file
	}
	return files
}

// imports lists, for each of a module's own files, what it imports.
func (m moduleOf) imports(t *testing.T) map[string][]string {
	t.Helper()
	found := map[string][]string{}
	for name, file := range m.parse(t) {
		for _, spec := range file.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
			found[name] = append(found[name], path)
		}
	}
	return found
}

// An outbound is what a service may not make or use of its own, from one package: a value of a type, the package's
// default, or a package function. internal/labnet exists for all three: its dialer and resolver record what they are
// asked for, and its client guards the address.
type outbound struct {
	construct, useDefault, call []string
}

var ownOutbound = map[string]outbound{
	"net": {
		construct:  []string{"Dialer", "Resolver"},
		useDefault: []string{"DefaultResolver"},
		call:       []string{"Dial", "DialTimeout", "LookupAddr", "LookupCNAME", "LookupHost", "LookupIP", "LookupMX", "LookupTXT"},
	},
	"http": {
		construct:  []string{"Client"},
		useDefault: []string{"DefaultClient", "DefaultTransport"},
		call:       []string{"Get", "Head", "Post", "PostForm"},
	},
}

// ownOutboundOf lists, for each of a module's own files, the dialer, resolver or HTTP client it makes or uses of its own.
func (m moduleOf) ownOutboundOf(t *testing.T) map[string][]string {
	t.Helper()
	found := map[string][]string{}
	for name, file := range m.parse(t) {
		imported := map[string]string{} // the identifier a file gives net or http, and which of the two it is
		var uses []string
		for _, spec := range file.Imports {
			path, _ := strconv.Unquote(spec.Path.Value)
			if _, ok := ownOutbound[path]; !ok {
				continue
			}
			local := path
			if spec.Name != nil {
				local = spec.Name.Name
			}
			imported[local] = path
			if local == "." {
				uses = append(uses, "imports "+path+" into the file's own names")
			}
		}
		member := func(sel *ast.SelectorExpr, of func(outbound) []string) (string, bool) {
			x, ok := sel.X.(*ast.Ident)
			if !ok {
				return "", false
			}
			path, ok := imported[x.Name]
			if !ok || !slices.Contains(of(ownOutbound[path]), sel.Sel.Name) {
				return "", false
			}
			return path + "." + sel.Sel.Name, true
		}
		construct := func(o outbound) []string { return o.construct }
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.CompositeLit:
				if sel, ok := node.Type.(*ast.SelectorExpr); ok {
					if use, ok := member(sel, construct); ok {
						uses = append(uses, use+"{}")
					}
				}
			case *ast.SelectorExpr:
				if use, ok := member(node, func(o outbound) []string { return o.useDefault }); ok {
					uses = append(uses, use)
				}
			case *ast.CallExpr:
				if sel, ok := node.Fun.(*ast.SelectorExpr); ok {
					if use, ok := member(sel, func(o outbound) []string { return o.call }); ok {
						uses = append(uses, use+"()")
					}
				}
				if ident, ok := node.Fun.(*ast.Ident); ok && ident.Name == "new" && len(node.Args) == 1 {
					if sel, ok := node.Args[0].(*ast.SelectorExpr); ok {
						if use, ok := member(sel, construct); ok {
							uses = append(uses, "new("+use+")")
						}
					}
				}
			}
			return true
		})
		if len(uses) > 0 {
			found[name] = uses
		}
	}
	return found
}
