package testwrites_test

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/tools/analyzers/testwrites"
	"github.com/getsphericon/sphericon/tools/analyzers/tier"
)

// TestEachServerImportsTheClientItServes keeps testwrites.Servers in step with the code: a handler named there
// imports the generated package of the API it serves, so a renamed or moved one fails here.
func TestEachServerImportsTheClientItServes(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	for client, handler := range testwrites.Servers {
		t.Run(client, func(t *testing.T) {
			imports := importsOf(t, filepath.Join(root, handler))
			assert.Contains(t, imports, tier.Module+client)
		})
	}
}

// importsOf is the import paths of the Go files, tests aside, in the directory.
func importsOf(t *testing.T, dir string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	require.NoError(t, err)
	files = slices.DeleteFunc(files, func(f string) bool { return strings.HasSuffix(f, "_test.go") })
	require.NotEmpty(t, files, dir)
	var paths []string
	for _, f := range files {
		parsed, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
		require.NoError(t, err)
		for _, imp := range parsed.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			require.NoError(t, err)
			paths = append(paths, path)
		}
	}
	return paths
}
