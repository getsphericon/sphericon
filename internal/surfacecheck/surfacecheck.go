// Package surfacecheck inventories imports and symbols that cross HTTP driver boundaries.
package surfacecheck

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"
)

const module = "github.com/getsphericon/sphericon/"

var driverOwners = map[string]string{
	"internal/api/collect":          "collect",
	"internal/api/problem/external": "external",
	"internal/api/external":         "external",
	"internal/api/site":             "site",
	"internal/api/staff":            "staff",
	"internal/api/forms":            "forms",
	"internal/mcpserver":            "external", // MCP projects the external contract (ADR 0016).
}

var sourceRoots = []string{
	"internal/api",
	"internal/mcpserver",
}

// intakeRecord is no surface's driver: it records the calls of the surfaces that take Events, so it
// reads the generated contract of each (ADR 0331). It still imports no surface's driver.
const intakeRecord = "internal/api/intakerecord"

var intakeContracts = []string{"gen/collect", "gen/external"}

func ownerOf(name string) string {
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

func dependencies(name string, source []byte) ([]string, error) {
	fset := token.NewFileSet()
	// Deprecated parser object resolution leaves qualified package names unresolved, but
	// marks locally shadowed names with their declaration. Cross-file shadowing of an
	// import is already a Go compile error.
	file, err := parser.ParseFile(fset, name, source, parser.ParseComments)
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
		contractOfRecorded := path.Dir(name) == intakeRecord && slices.Contains(intakeContracts, imported)
		if !local || target == "" || target == owner || contractOfRecorded {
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

// Dependencies lists the cross-surface imports and selected symbols in the repository.
func Dependencies(repo fs.FS) ([]string, error) {
	var out []string
	for _, root := range sourceRoots {
		err := fs.WalkDir(repo, root, func(name string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() && entry.Name() == "testdata" {
				return fs.SkipDir
			}
			if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				return nil
			}
			source, err := fs.ReadFile(repo, name)
			if err != nil {
				return err
			}
			found, err := dependencies(name, source)
			out = append(out, found...)
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	slices.Sort(out)
	return out, nil
}
