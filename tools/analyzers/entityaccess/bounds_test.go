package entityaccess_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/tools/analyzers/entityaccess"
)

// boundsDir holds the generated packages of the contract's bounds, one per owner (tools/boundgen,
// ADR 0107, ADR 0264).
var boundsDir = filepath.Join(root, "internal", "kernel", "bounds")

// boundsPackage is a generated package of bounds: its name and the Owners of its constants.
type boundsPackage struct {
	name   string
	owners map[string][]string
}

// TestEveryBoundIsCheckedByItsOwner reads the generated bounds and their Owners: each bound is used
// by the non-test code of every owner of its field, the package that owns the entity's table in
// the ownership map, or the package the bound names when no column holds the value, through the
// package of bounds it is generated into. A bound no owner checks is one only ogen applies, which
// is what the generated bounds are there to end.
func TestEveryBoundIsCheckedByItsOwner(t *testing.T) {
	packages := boundPackages(t)
	require.NotEmpty(t, packages, "the generated bounds name no owner")
	tables := entityaccess.Owners()

	for _, bounds := range packages {
		for bound, named := range bounds.owners {
			for _, owner := range named {
				pkg := ownerPackage(tables, owner)
				used := usedIn(t, filepath.Join(root, pkg), bounds.name, bound)
				assert.Truef(t, used,
					"no non-test code of %s (the owner of %s) uses %s.%s: check the write against it", pkg, owner, bounds.name, bound)
			}
		}
	}
}

// TestEveryTypeScriptBoundIsUsedByItsPackage reads the constants tools/boundgen writes for the
// TypeScript package that owns bounds of its own (the tracker): a source file of the package that is
// not the generated one uses each of them. It has no Go package of bounds to check.
func TestEveryTypeScriptBoundIsUsedByItsPackage(t *testing.T) {
	dir := filepath.Join(root, "packages", "analytics", "src")
	src, err := os.ReadFile(filepath.Join(dir, "bounds.gen.ts"))
	require.NoError(t, err)
	names := regexp.MustCompile(`(?m)^export const (\w+) =`).FindAllStringSubmatch(string(src), -1)
	require.NotEmpty(t, names, "the generated bounds of the tracker name no constant")

	for _, m := range names {
		used := usedIn(t, dir, "", m[1])
		assert.Truef(t, used, "no source of packages/analytics/src uses %s: check the value against it", m[1])
	}
}

// ownerPackage is the package an owner names: the owner of the entity's table, or the package
// itself when no column holds the value.
func ownerPackage(tables map[string]string, owner string) string {
	if pkg, isEntity := tables[owner]; isEntity {
		return pkg
	}
	return owner
}

// boundPackages reads the Owners map literal of every generated package of bounds.
func boundPackages(t *testing.T) []boundsPackage {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(boundsDir, "*", "bounds_gen.go"))
	require.NoError(t, err)
	out := make([]boundsPackage, 0, len(files))
	for _, file := range files {
		out = append(out, boundsPackage{name: filepath.Base(filepath.Dir(file)), owners: boundOwners(t, file)})
	}
	return out
}

// boundOwners reads the Owners map literal of a generated package: each bound and what owns it.
func boundOwners(t *testing.T, file string) map[string][]string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
	require.NoError(t, err)
	owners := map[string][]string{}
	ast.Inspect(f, func(n ast.Node) bool {
		spec, ok := n.(*ast.ValueSpec)
		if !ok || len(spec.Names) != 1 || spec.Names[0].Name != "Owners" || len(spec.Values) != 1 {
			return true
		}
		lit, ok := spec.Values[0].(*ast.CompositeLit)
		require.True(t, ok, "Owners is a map literal")
		for _, elt := range lit.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			require.True(t, ok)
			owners[unquote(t, kv.Key)] = values(t, kv.Value)
		}
		return false
	})
	return owners
}

func values(t *testing.T, e ast.Expr) []string {
	t.Helper()
	lit, ok := e.(*ast.CompositeLit)
	require.True(t, ok, "an owner list is a slice literal")
	out := make([]string, 0, len(lit.Elts))
	for _, el := range lit.Elts {
		out = append(out, unquote(t, el))
	}
	return out
}

func unquote(t *testing.T, e ast.Expr) string {
	t.Helper()
	lit, ok := e.(*ast.BasicLit)
	require.True(t, ok, "a string literal")
	s, err := strconv.Unquote(lit.Value)
	require.NoError(t, err)
	return s
}

// usedIn reports whether a source file directly in dir mentions the bound: a non-test Go file
// mentions <pkg>.<bound>, pkg the package of bounds it is generated into, a TypeScript file of a package boundgen writes bounds for mentions the
// constant itself (its generated bounds.gen.ts is not read).
func usedIn(t *testing.T, dir, pkg, bound string) bool {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err, "the owner %s is no directory", dir)
	for _, e := range entries {
		ref, ok := referenceIn(e, pkg, bound)
		if !ok {
			continue
		}
		src, err := os.ReadFile(filepath.Join(dir, e.Name()))
		require.NoError(t, err)
		// A whole name: a bound whose name another's begins with is not used by the other.
		mentions := regexp.MustCompile(regexp.QuoteMeta(ref) + `\b`)
		if mentions.Match(src) {
			return true
		}
	}
	return false
}

// referenceIn is how a source file names the bound, and false for a file that is not read.
func referenceIn(e os.DirEntry, pkg, bound string) (string, bool) {
	name := e.Name()
	switch {
	case e.IsDir(), strings.HasSuffix(name, "_test.go"), strings.HasSuffix(name, ".test.ts"),
		strings.HasSuffix(name, ".gen.ts"):
		return "", false
	case strings.HasSuffix(name, ".go"):
		return pkg + "." + bound, true
	case strings.HasSuffix(name, ".ts"):
		return bound, true
	}
	return "", false
}
