package entityaccess_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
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

// TestAnOwnerHasOnePackageOfBounds reads the generated bounds: where an entity's table is written
// by a package, the package of bounds is named after the entity or after the package, never both, so
// one owner does not have two (visitorbounds and visitorsbounds).
func TestAnOwnerHasOnePackageOfBounds(t *testing.T) {
	twice := ownersWithTwoPackagesOfBounds(t, entityaccess.Owners())
	assert.Empty(t, twice)
}

// TestNoPackageImportsTheBoundsOfAnotherOwner reads the imports of the non-test code: a package of
// bounds is imported by an owner of one of its bounds, and by the vocabulary and the ent schema
// that size the columns they store (ADR 0264). easement sees a package of bounds as one component,
// not whose it is, so this pairing is held here, where the owners are mapped.
func TestNoPackageImportsTheBoundsOfAnotherOwner(t *testing.T) {
	imports := importsOfAnotherOwnersBounds(t, entityaccess.Owners())
	assert.Equal(t, foreignImports, imports)
}

// foreignImports are the imports of another owner's bounds that exist and are not yet removed, each
// with what removes it; a new one is a failure of TestNoPackageImportsTheBoundsOfAnotherOwner, and
// one removed is a failure too, so the list only shrinks.
var foreignImports = []string{
	// A contact import checks the columns of the contacts and the consent it imports into itself:
	// the writes should go through those modules' own checks.
	"internal/domain/contacts/contactimports imports confirmationbounds",
	"internal/domain/contacts/contactimports imports contactbounds",
	// The retention of the frequency cap's counters reads the longest period the Workspace sets.
	"internal/domain/sending/frequencycap imports frequencycapbounds",
	// The catalogue of the date offsets of a relative date reads the vocabulary's own bounds.
	"internal/kernel/validation imports localcalendarbounds",
}

// readers are the packages that read the bounds of the columns they size without owning the field
// (ADR 0253, ADR 0264).
var readers = []string{"ent/schema", "internal/vocabulary/emailaddress"}

// ownersWithTwoPackagesOfBounds lists, as "<owner>: <package>, <package>", each package that an
// entity's table is written by when a package of bounds exists under the entity's name and another
// under its own.
func ownersWithTwoPackagesOfBounds(t *testing.T, tables map[string]string) []string {
	t.Helper()
	names := map[string]bool{}
	for _, bounds := range boundPackages(t) {
		names[bounds.name] = true
	}
	var out []string
	for entity, pkg := range tables {
		byEntity, byPackage := strings.ToLower(entity)+"bounds", strings.ToLower(path.Base(pkg))+"bounds"
		if byEntity != byPackage && names[byEntity] && names[byPackage] {
			out = append(out, pkg+": "+byEntity+", "+byPackage)
		}
	}
	slices.Sort(out)
	return out
}

// importsOfAnotherOwnersBounds lists, as "<package> imports <bounds>", every import of a package of
// bounds by non-test code that neither owns one of its bounds nor is one of the readers.
func importsOfAnotherOwnersBounds(t *testing.T, tables map[string]string) []string {
	t.Helper()
	allowed := map[string][]string{}
	for _, bounds := range boundPackages(t) {
		allowed[bounds.name] = slices.Clone(readers)
		for _, named := range bounds.owners {
			for _, owner := range named {
				allowed[bounds.name] = append(allowed[bounds.name], ownerPackage(tables, owner))
			}
		}
	}
	const prefix = "github.com/getsphericon/sphericon/internal/kernel/bounds/"
	var out []string
	for _, top := range []string{"internal", "ent", "ee", "cmd", "libs"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(file string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
				return err
			}
			f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			pkg, err := filepath.Rel(root, filepath.Dir(file))
			if err != nil {
				return err
			}
			for _, imp := range f.Imports {
				importPath := unquoted(imp.Path.Value)
				bounds, isBounds := strings.CutPrefix(importPath, prefix)
				if strings.HasPrefix(importPath, "github.com/getsphericon/sphericon/libs/") && strings.HasSuffix(importPath, "bounds") {
					bounds, isBounds = path.Base(importPath), true
				}
				if isBounds && !slices.Contains(allowed[bounds], filepath.ToSlash(pkg)) {
					out = append(out, filepath.ToSlash(pkg)+" imports "+bounds)
				}
			}
			return nil
		})
		require.NoError(t, err)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func unquoted(lit string) string {
	s, err := strconv.Unquote(lit)
	if err != nil {
		return lit
	}
	return s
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
	libraryFiles, err := filepath.Glob(filepath.Join(root, "libs", "*", "*bounds", "bounds_gen.go"))
	require.NoError(t, err)
	files = append(files, libraryFiles...)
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
