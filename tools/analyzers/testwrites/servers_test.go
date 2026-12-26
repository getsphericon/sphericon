package testwrites_test

import (
	"go/parser"
	"go/token"
	"maps"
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
// imports the generated package of the API it serves, so a renamed or moved one fails here. The
// Edition's clients and handlers are in its own module.
func TestEachServerImportsTheClientItServes(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	servers := maps.Clone(testwrites.Servers)
	maps.DeleteFunc(servers, func(client, _ string) bool { return tier.IsEdition(tier.Module + client) })
	for client, handler := range servers {
		t.Run(client, func(t *testing.T) {
			imports := importsOf(t, filepath.Join(root, handler))
			assert.Contains(t, imports, tier.Module+client)
		})
	}
}

// TestEveryGeneratedClientHasAServerOrIsOutside keeps the analyzer from treating a generated client as
// an API without saying who serves it: each package under gen/ is either in Servers, with the handler
// that serves it, or in Outside, with the service that does and is not this repository's, never both.
func TestEveryGeneratedClientHasAServerOrIsOutside(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	files, err := filepath.Glob(filepath.Join(root, "gen", "*", "*.go"))
	require.NoError(t, err)
	require.NotEmpty(t, files)
	for _, file := range files {
		client := "gen/" + filepath.Base(filepath.Dir(file))
		_, served := testwrites.Servers[client]
		_, outside := testwrites.Outside[client]
		assert.NotEqual(t, served, outside, "%s must be in exactly one of Servers (the handler that serves it) and Outside (a server outside this repository)", client)
	}
	for client := range testwrites.Outside {
		assert.NotContains(t, testwrites.Servers, client)
		assert.DirExists(t, filepath.Join(root, client))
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
