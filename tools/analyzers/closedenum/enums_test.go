package closedenum_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/tools/analyzers/closedenum"
	"github.com/getsphericon/sphericon/tools/analyzers/tier"
)

// root is the repository the analyzer checks, from this package's directory.
const root = "../../.."

// TestEveryListedEnumResolves reads each package of the list: it declares the type the list names,
// so a moved or renamed enum fails here instead of passing every decision over it.
func TestEveryListedEnumResolves(t *testing.T) {
	for _, e := range closedenum.Enums() {
		dir := filepath.Join(root, strings.TrimPrefix(e.Path, tier.Module))
		declared := declaredTypes(t, dir)
		assert.Contains(t, declared, e.Name, "%s declares no type %s", e.Path, e.Name)
	}
}

// declaredTypes is the names of the types the non-test files of dir declare.
func declaredTypes(t *testing.T, dir string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	require.NoError(t, err)
	var names []string
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		require.NoError(t, err)
		ast.Inspect(f, func(n ast.Node) bool {
			if spec, ok := n.(*ast.TypeSpec); ok {
				names = append(names, spec.Name.Name)
			}
			return true
		})
	}
	return names
}
