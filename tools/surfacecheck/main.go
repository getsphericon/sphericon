// Command surfacecheck inventories imports and symbols that cross HTTP driver boundaries.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const module = "github.com/getsphericon/sphericon/"

var driverOwners = map[string]string{
	"internal/api/collect":          "collect",
	"internal/api/external":         "external",
	"internal/api/site":             "site",
	"internal/api/staff":            "staff",
	"ee/api/staff":                  "staffee",
	"internal/server/formresources": "forms",
	"internal/server/forms.go":      "forms",
	"internal/mcpserver":            "external", // MCP projects the external contract (ADR 0016).
}

var sourceRoots = []string{
	"internal/api",
	"ee/api",
	"internal/mcpserver",
	"internal/server/formresources",
	"internal/server/forms.go",
}

func ownerOf(name string) string {
	if _, service := strings.CutPrefix(name, "ee/api/staff/service"); service {
		return "service"
	}
	for prefix, owner := range driverOwners {
		if name == prefix || strings.HasPrefix(name, prefix+"/") {
			return owner
		}
	}
	return ""
}

func importedOwner(name string) string {
	if generated, ok := strings.CutPrefix(name, "gen/"); ok {
		owner, _, _ := strings.Cut(generated, "/")
		return owner
	}
	return ownerOf(name)
}

func dependencies(name string) ([]string, error) {
	fset := token.NewFileSet()
	// Deprecated parser object resolution leaves qualified package names unresolved, but
	// marks locally shadowed names with their declaration. Cross-file shadowing of an
	// import is already a Go compile error.
	file, err := parser.ParseFile(fset, name, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	// Converters are checked at their hand-written declarations, which the generator reads.
	if ast.IsGenerated(file) {
		return nil, nil
	}
	owner := ownerOf(name)
	imports := make(map[string]string)
	findings := make(map[string]struct{})
	for _, spec := range file.Imports {
		qualified, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, err
		}
		imported, local := strings.CutPrefix(qualified, module)
		target := importedOwner(imported)
		if !local || target == "" || target == owner {
			continue
		}
		alias := path.Base(imported)
		if strings.HasPrefix(imported, "gen/") {
			alias += "api"
		}
		if spec.Name != nil {
			alias = spec.Name.Name
		}
		imports[alias] = imported
		findings[name+" -> "+imported] = struct{}{}
	}
	ast.Inspect(file, func(node ast.Node) bool {
		selector, ok := node.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		pkg, ok := selector.X.(*ast.Ident)
		//nolint:staticcheck // The parser resolves shadowing without importing or type-checking the application.
		if ok && pkg.Obj == nil && imports[pkg.Name] != "" {
			findings[name+" -> "+imports[pkg.Name]+"#"+selector.Sel.Name] = struct{}{}
		}
		return true
	})
	out := make([]string, 0, len(findings))
	for finding := range findings {
		out = append(out, finding)
	}
	return out, nil
}

func run() error {
	var out []string
	for _, root := range sourceRoots {
		err := filepath.WalkDir(root, func(name string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() && entry.Name() == "testdata" {
				return fs.SkipDir
			}
			if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				return nil
			}
			found, err := dependencies(filepath.ToSlash(name))
			out = append(out, found...)
			return err
		})
		if err != nil {
			return err
		}
	}
	slices.Sort(out)
	for _, dependency := range out {
		if _, err := fmt.Fprintln(os.Stdout, dependency); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	log.SetFlags(0)
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
