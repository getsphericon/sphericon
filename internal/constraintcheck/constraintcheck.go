// Package constraintcheck holds the declarations of the database's constraints (ADR 0106) to the
// migrated schema, for the tests of the core and of an Edition.
package constraintcheck

import (
	"database/sql"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/db"
)

// module is the import path of the core's Go module, which the owners in entityaccess are named from.
const module = "github.com/getsphericon/sphericon/"

// Module is the Go module whose declarations a test checks: its import path, and its directory from the
// test's own. An Edition may be a module of its own.
type Module struct {
	Path string
	Dir  string
}

// Problems is what is wrong with the declarations of ADR 0106 (db.Declarations) against the migrated
// schema, for the tables whose owner, a package's path in the repository, owned accepts: the core's
// test asks for the core's, and the Edition's for its own. The caller imports every module it asks
// about, so every declaration is made by the time the test runs, and names the core's directory
// (testhelper.ProjectRoot) and the module they live in.
//
// Each unique index of a table of ours (a primary key aside, and a unique key that
// holds the primary key's columns, as the Workspace's (workspace_id, id) does: the id comes from a
// sequence, so neither can be broken) is declared exactly once, by the package that owns the table in
// entityaccess's ownership map; declared foreign keys also belong to their table owner, no
// declaration names a constraint the schema lacks; and each declared refusal is asserted with ErrorIs
// in a test of its owner, which breaks the constraint through the module's interface (or, a refusal
// that never leaves its owner, unexported, is caught there with errors.Is and turned into the outcome
// its tests assert). The tables of river, the job queue, are no entity of ours and have no owner
// here.
func Problems(t *testing.T, core string, in Module, sqlDB *sql.DB, owned func(owner string) bool) []string {
	t.Helper()
	declarations := lo.Filter(db.Declarations(), func(d db.Declaration, _ int) bool {
		return owned(strings.TrimPrefix(d.Owner, module))
	})
	owners := tableOwners(t, core)
	names := lo.Map(declarations, func(d db.Declaration, _ int) string { return d.Constraint })
	constraints := lo.OmitBy(constraintTables(t, sqlDB, names), func(_, table string) bool {
		owner, ok := owners[table]
		return ok && !owned(owner)
	})
	return append(schemaProblems(constraints, owners, declarations), refusalProblems(t, in, declarations)...)
}

// constraintTables maps each declared foreign key and each unique index of the public schema that is no
// primary key, and holds no primary key's columns either, to its table: such a key (the Workspace's
// (workspace_id, id)) can no more be broken than the primary key. A unique constraint is an index too,
// and Postgres reports a violation by the index's name.
func constraintTables(t *testing.T, sqlDB *sql.DB, declared []string) map[string]string {
	t.Helper()
	// raw sql: reads the PostgreSQL catalogs for indexes and foreign keys.
	rows, err := sqlDB.QueryContext(t.Context(), `
		SELECT i.relname, c.relname FROM pg_index x
		JOIN pg_class i ON i.oid = x.indexrelid
		JOIN pg_class c ON c.oid = x.indrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE x.indisunique AND NOT x.indisprimary AND n.nspname = 'public'
		  AND NOT EXISTS (SELECT 1 FROM pg_index p WHERE p.indrelid = x.indrelid AND p.indisprimary
		    AND p.indkey::int2[] <@ x.indkey::int2[])
		UNION ALL
		SELECT f.conname, c.relname FROM pg_constraint f
		JOIN pg_class c ON c.oid = f.conrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE f.contype = 'f' AND n.nspname = 'public' AND f.conname::text = ANY($1::text[])`, declared)
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()
	out := map[string]string{}
	for rows.Next() {
		var index, table string
		require.NoError(t, rows.Scan(&index, &table))
		out[index] = table
	}
	require.NoError(t, rows.Err())
	require.NotEmpty(t, out)
	return out
}

// schemaProblems is what is wrong between the schema's checked constraints (constraint to table), the owners
// of the tables (table to package) and the declarations: an index of a table without an owner, one
// declared other than once or outside its owner, and a declaration of an index the schema lacks.
func schemaProblems(constraints, ownerOf map[string]string, declarations []db.Declaration) []string {
	byName := map[string][]db.Declaration{}
	for _, d := range declarations {
		byName[d.Constraint] = append(byName[d.Constraint], d)
	}
	var problems []string
	for name, table := range constraints {
		owner, owned := ownerOf[table]
		ds := byName[name]
		switch {
		case !owned && !strings.HasPrefix(table, "river_"):
			problems = append(problems, fmt.Sprintf("the table %s of %s has no owner in entityaccess", table, name))
		case !owned:
		case len(ds) != 1:
			problems = append(problems, fmt.Sprintf("the constraint %s of %s is declared %d times; its owner %s declares it once (db.Refusal or db.Fault)", name, table, len(ds), owner))
		case ds[0].Owner != module+owner:
			problems = append(problems, fmt.Sprintf("the constraint %s of %s is declared by %s, not by its owner %s", name, table, ds[0].Owner, owner))
		}
	}
	for name, ds := range byName {
		if _, exists := constraints[name]; !exists {
			problems = append(problems, fmt.Sprintf("%s declares %s, which the schema does not have", ds[0].Owner, name))
		}
	}
	slices.Sort(problems)
	return problems
}

// refusalProblems is what is wrong with the declarations themselves: a fault that gives no reason,
// a refusal with no named sentinel, an exported refusal no test of its owner asserts with ErrorIs,
// and an unexported one its owner never catches with errors.Is (a refusal that never leaves its
// owner, which turns it into the outcome its tests assert, such as a recorded reason).
func refusalProblems(t *testing.T, in Module, declarations []db.Declaration) []string {
	t.Helper()
	var problems []string
	for _, d := range declarations {
		if d.Refusal == nil {
			if d.Reason == "" {
				problems = append(problems, fmt.Sprintf("the fault %s of %s gives no reason", d.Constraint, d.Owner))
			}
			continue
		}
		dir := filepath.Join(in.Dir, strings.TrimPrefix(d.Owner, in.Path))
		sentinel := refusalSentinel(t, dir, d.Constraint)
		switch {
		case sentinel == "":
			problems = append(problems, fmt.Sprintf("%s declares the refusal of %s with no named sentinel", d.Owner, d.Constraint))
		case !ast.IsExported(sentinel) && !calls(t, dir, false, "errors", "Is", sentinel):
			problems = append(problems, fmt.Sprintf("%s declares the unexported refusal %s of %s and never catches it with errors.Is", d.Owner, sentinel, d.Constraint))
		case ast.IsExported(sentinel) && !calls(t, dir, true, "", "ErrorIs", sentinel):
			problems = append(problems, fmt.Sprintf("no test of %s asserts %s with ErrorIs: break %s through the module and assert the refusal", d.Owner, sentinel, d.Constraint))
		}
	}
	return problems
}

// tableOwners maps each table of an ent entity to the package that owns it: the ownership map of
// the entityaccess analyzer (a module of its own, so it is read as source), joined with the Table
// constant ent generates for each entity.
func tableOwners(t *testing.T, core string) map[string]string {
	t.Helper()
	f := parse(t, filepath.Join(core, "tools", "analyzers", "entityaccess", "entityaccess.go"))
	consts := stringConsts(t, f)
	var owners map[string]string
	ast.Inspect(f, func(n ast.Node) bool {
		spec, ok := n.(*ast.ValueSpec)
		if !ok || len(spec.Names) != 1 || spec.Names[0].Name != "owners" {
			return true
		}
		owners = map[string]string{}
		for _, elt := range as[*ast.CompositeLit](t, spec.Values[0]).Elts {
			kv := as[*ast.KeyValueExpr](t, elt)
			owners[unquote(t, kv.Key)] = valueOf(t, kv.Value, consts)
		}
		return false
	})
	require.NotEmpty(t, owners, "entityaccess declares no owners map")

	out := map[string]string{}
	for entity, owner := range owners {
		kind, ok := ent.Kinds[entity]
		require.True(t, ok, "entityaccess names %s, which is no entity", entity)
		out[kind.Table] = owner
	}
	return out
}

// refusalSentinel is the name of the sentinel the package in dir declares as the refusal of the
// constraint: the second argument of its db.Refusal call.
func refusalSentinel(t *testing.T, dir, constraint string) string {
	t.Helper()
	var name string
	for _, f := range parseDir(t, dir, false) {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) != 2 || !isSelector(call.Fun, "db", "Refusal") {
				return true
			}
			if lit, ok := call.Args[0].(*ast.BasicLit); ok && unquote(t, lit) == constraint {
				name = identName(call.Args[1])
			}
			return true
		})
	}
	return name
}

// calls reports whether a file of the package in dir (its tests, or the files that are no test)
// calls pkg.name (any receiver when pkg is empty, as testify's assert and require) with the
// sentinel as its last argument but one or its last: errors.Is(err, target), ErrorIs(t, err, target).
func calls(t *testing.T, dir string, tests bool, pkg, name, sentinel string) bool {
	t.Helper()
	found := false
	for _, f := range parseDir(t, dir, tests) {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) < 2 {
				return !found
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != name || (pkg != "" && !isSelector(call.Fun, pkg, name)) {
				return !found
			}
			target := call.Args[1]
			if pkg == "" && len(call.Args) > 2 {
				target = call.Args[2]
			}
			if identName(target) == sentinel {
				found = true
			}
			return !found
		})
	}
	return found
}

func parse(t *testing.T, path string) *ast.File {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	require.NoError(t, err)
	return f
}

// parseDir parses the Go files of dir: its tests, or the files that are no test.
// parsedDirs keeps each directory parseDir read: every refusal reads its owner's directory twice.
var parsedDirs = map[parsedDir][]*ast.File{}

type parsedDir struct {
	dir   string
	tests bool
}

func parseDir(t *testing.T, dir string, tests bool) []*ast.File {
	t.Helper()
	if files, ok := parsedDirs[parsedDir{dir, tests}]; ok {
		return files
	}
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	var files []*ast.File
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") != tests {
			continue
		}
		files = append(files, parse(t, filepath.Join(dir, name)))
	}
	parsedDirs[parsedDir{dir, tests}] = files
	return files
}

func isSelector(e ast.Expr, pkg, name string) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	x, ok := sel.X.(*ast.Ident)
	return ok && x.Name == pkg
}

// identName is the name an identifier or a qualified identifier ends in.
func identName(e ast.Expr) string {
	switch v := e.(type) {
	case *ast.Ident:
		return v.Name
	case *ast.SelectorExpr:
		return v.Sel.Name
	}
	return ""
}

// stringConsts maps each string constant declared at the top of the file to its value, so a value
// of the owners map may name one (a package that owns several tables).
func stringConsts(t *testing.T, f *ast.File) map[string]string {
	t.Helper()
	consts := map[string]string{}
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, s := range gen.Specs {
			spec := as[*ast.ValueSpec](t, s)
			for i, name := range spec.Names {
				if i < len(spec.Values) {
					if lit, ok := spec.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
						consts[name.Name] = unquote(t, lit)
					}
				}
			}
		}
	}
	return consts
}

// valueOf is a string literal's value, or the value of the string constant an identifier names.
func valueOf(t *testing.T, e ast.Expr, consts map[string]string) string {
	t.Helper()
	if id, ok := e.(*ast.Ident); ok {
		v, ok := consts[id.Name]
		require.True(t, ok, "%s names no string constant of the file", id.Name)
		return v
	}
	return unquote(t, e)
}

func unquote(t *testing.T, e ast.Expr) string {
	t.Helper()
	lit, ok := e.(*ast.BasicLit)
	require.True(t, ok, "not a literal: %T", e)
	s, err := strconv.Unquote(lit.Value)
	require.NoError(t, err)
	return s
}

// as is the node as the kind the source is known to have there.
func as[T ast.Node](t *testing.T, n ast.Node) T {
	t.Helper()
	node, ok := n.(T)
	require.True(t, ok, "the node is a %T", n)
	return node
}
