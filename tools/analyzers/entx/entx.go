// Package entx holds what the analyzers share about the generated ent package and the scoped client
// above it (ent/scoped): finding the method a selector calls on one of their types, and reading the
// manifest of roles the generator declares beside them (ent/template/roles.tmpl): what a type is, the
// entity it belongs to, the role of a method and the state field a method writes, with the form of that
// field. Nothing here guesses from a name: a type or a method the manifest does not describe has no kind
// and no role.
package entx

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"iter"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/getsphericon/sphericon/tools/analyzers/analysisx"
)

// Path is the import path of the generated ent package.
const Path = "github.com/getsphericon/sphericon/ent"

// ScopedPath is the import path of the generated scoped client, the one package beside ent that
// declares types of the manifest.
const ScopedPath = Path + "/scoped"

// Method returns the method a selector names and the named type it is declared on, when that type
// belongs to the ent package (the raw client, a transaction, a builder) or to the scoped client's (a
// scope or one of its wrappers). The pointer of a pointer receiver is unwrapped.
func Method(info *types.Info, sel *ast.SelectorExpr) (*types.Func, *types.Named, bool) {
	fn, ok := info.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Signature().Recv() == nil {
		return nil, nil, false
	}
	named, ok := Named(fn.Signature().Recv().Type())
	return fn, named, ok
}

// Named returns the named type of the ent package, or of the scoped client's, t is or points to.
func Named(t types.Type) (*types.Named, bool) {
	named, ok := analysisx.Deref(t).(*types.Named)
	if !ok || named.Obj().Pkg() == nil || !Declares(named.Obj().Pkg().Path()) {
		return nil, false
	}
	return named, true
}

// Declares reports whether the package at path declares types of the manifest: ent or the scoped
// client.
func Declares(path string) bool { return path == Path || path == ScopedPath }

// Chain yields the selector of each call of a receiver chain, outermost first:
// `a.B().C()` yields `.C` then `.B`. It stops at the first link that is not a method call.
func Chain(e ast.Expr) iter.Seq[*ast.SelectorExpr] {
	return func(yield func(*ast.SelectorExpr) bool) {
		for {
			call, ok := e.(*ast.CallExpr)
			if !ok {
				return
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || !yield(sel) {
				return
			}
			e = sel.X
		}
	}
}

// ResultKind is the kind of the ent type fn's first result is or points to, NoKind for any other.
func ResultKind(fn *types.Func) Kind {
	res := fn.Signature().Results()
	if res.Len() == 0 {
		return NoKind
	}
	named, ok := Named(res.At(0).Type())
	if !ok {
		return NoKind
	}
	return KindOf(named)
}

// Role is what a method does to rows (RoleOf_<Type>_<Method>).
type Role int

const (
	// Unlisted: the manifest names no role for the method (a method of ent's own types that starts
	// neither a read nor a write).
	Unlisted Role = iota
	// Read starts a read of rows.
	Read
	// Start starts a write: it returns the builder of one, or writes at once.
	Start
	// Step carries on a write already started: a setter, a condition, the execution.
	Step
	// None reads and writes no row.
	None
)

var roles = map[string]Role{"RoleRead": Read, "RoleStart": Start, "RoleStep": Step, "RoleNone": None}

// Kind is what a type is (TypeOf_<Type>).
type Kind int

const (
	// NoKind: the manifest does not describe the type.
	NoKind Kind = iota
	Entity
	Client
	Query
	Create
	Update
	Delete
	Upsert
	Wrapper
	ScopedCreate
	ScopedUpdate
	ScopedDelete
	ScopedUpsert
	VersionedStore
	Other
)

var kinds = map[string]Kind{
	"TypeEntity": Entity, "TypeClient": Client, "TypeQuery": Query,
	"TypeCreate": Create, "TypeUpdate": Update, "TypeDelete": Delete, "TypeUpsert": Upsert,
	"TypeWrapper": Wrapper, "TypeScopedCreate": ScopedCreate, "TypeScopedUpdate": ScopedUpdate,
	"TypeScopedDelete": ScopedDelete, "TypeScopedUpsert": ScopedUpsert,
	"TypeVersionedStore": VersionedStore, "TypeOther": Other,
}

// Builds reports whether a type of the kind builds a write: a create, an update, a delete, an upsert
// (the raw builders and the scoped ones) or a Versioned definition's store.
func (k Kind) Builds() bool {
	switch k {
	case Create, Update, Delete, Upsert, ScopedCreate, ScopedUpdate, ScopedDelete, ScopedUpsert, VersionedStore:
		return true
	case NoKind, Entity, Client, Query, Wrapper, Other:
		return false
	}
	return false
}

// value reads the string constant name of the package.
func value(pkg *types.Package, name string) (string, bool) {
	c, ok := pkg.Scope().Lookup(name).(*types.Const)
	if !ok || c.Val().Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(c.Val()), true
}

// entOf is the ent package as pkg, ent itself or the scoped client, sees it: the vocabulary of the
// manifest and the forms of the state fields are declared there alone. The scoped client without it is
// a broken load, and no answer would read as a manifest that names no role, so it panics.
func entOf(pkg *types.Package) *types.Package {
	if pkg.Path() == Path {
		return pkg
	}
	for _, imported := range pkg.Imports() {
		if imported.Path() == Path {
			return imported
		}
	}
	panic("entx: " + pkg.Path() + " does not import " + Path)
}

// word maps the value of an entry of pkg to the vocabulary constant of the ent package that holds it.
func word[T comparable](pkg *types.Package, entry string, vocabulary map[string]T) T {
	var zero T
	v, ok := value(pkg, entry)
	if !ok {
		return zero
	}
	ent := entOf(pkg)
	for name, w := range vocabulary {
		if wv, ok := value(ent, name); ok && wv == v {
			return w
		}
	}
	return zero
}

// KindOf is what the manifest says the type is.
func KindOf(named *types.Named) Kind {
	return word(named.Obj().Pkg(), "TypeOf_"+named.Obj().Name(), kinds)
}

// RoleOf is the role the manifest gives the method of the type.
func RoleOf(named *types.Named, method string) Role {
	return word(named.Obj().Pkg(), "RoleOf_"+named.Obj().Name()+"_"+method, roles)
}

// EntityOf is the entity the type belongs to (`TagScopedCreate` is `Tag`, the scope is its
// Workspace), or "" for a type of no entity.
func EntityOf(named *types.Named) string {
	e, _ := value(named.Obj().Pkg(), "EntityOf_"+named.Obj().Name())
	return e
}

// EdgeReads yields the additional entities an entity package's generated edge helper reads.
// The predicate or ordering can use a join table, the target table, or both.
func EdgeReads(fn *types.Func) iter.Seq[string] {
	names, _ := value(fn.Pkg(), "ReadsOf_"+fn.Name())
	return strings.FieldsFuncSeq(names, func(r rune) bool { return r == ',' })
}

// StateForm is the form the schema declares for the entity's state field (StateForm<Entity><Field>:
// "machine" or "latch"), or "" for a field of neither form. named is the type the write is made on.
func StateForm(named *types.Named, entity, field string) string {
	form, _ := value(entOf(named.Obj().Pkg()), "StateForm"+entity+field)
	return form
}

// StateWrite returns the machine or latch field a method of an update or upsert builder sets or
// clears (SetsState_ and ClearsState_ of the manifest).
func StateWrite(named *types.Named, method string) (field string, clears, ok bool) {
	key := named.Obj().Name() + "_" + method
	if f, ok := value(named.Obj().Pkg(), "SetsState_"+key); ok {
		return f, false, true
	}
	if f, ok := value(named.Obj().Pkg(), "ClearsState_"+key); ok {
		return f, true, true
	}
	return "", false, false
}

// WorkspaceOwned is the package fact of the ent package: the entities its manifest of kinds
// (`Kinds`, ent/template/kinds.tmpl) marks Workspace-owned. `Kinds` is a variable, so go/types cannot
// read its value from a dependent package; an analyzer that declares this fact has it exported when
// the ent package is analysed (ExportWorkspaceOwned) and reads it in every package that imports it
// (OwnedEntities).
type WorkspaceOwned struct{ Entities map[string]bool }

// AFact marks WorkspaceOwned as an analysis fact.
func (*WorkspaceOwned) AFact() {}

// ExportWorkspaceOwned reads the `Kinds` declaration of the ent package under analysis and exports
// the Workspace-owned entities as a fact. It does nothing in any other package.
func ExportWorkspaceOwned(pass *analysis.Pass) {
	if pass.Pkg.Path() != Path {
		return
	}
	owned := make(map[string]bool)
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.VAR {
				continue
			}
			for _, spec := range gen.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok || len(vs.Names) != 1 || vs.Names[0].Name != "Kinds" || len(vs.Values) != 1 {
					continue
				}
				if lit, ok := vs.Values[0].(*ast.CompositeLit); ok {
					collectOwned(lit, owned)
				}
			}
		}
	}
	pass.ExportPackageFact(&WorkspaceOwned{Entities: owned})
}

// collectOwned reads each `"Entity": {..., WorkspaceOwned: true, ...}` element of the Kinds literal.
func collectOwned(lit *ast.CompositeLit, owned map[string]bool) {
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		name, ok := kv.Key.(*ast.BasicLit)
		if !ok || name.Kind != token.STRING {
			continue
		}
		if mentionsOwned(kv.Value) {
			owned[strings.Trim(name.Value, `"`)] = true
		}
	}
}

func mentionsOwned(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		kv, ok := n.(*ast.KeyValueExpr)
		if !ok {
			return !found
		}
		key, _ := kv.Key.(*ast.Ident)
		val, _ := kv.Value.(*ast.Ident)
		if key != nil && val != nil && key.Name == "WorkspaceOwned" && val.Name == "true" {
			found = true
		}
		return !found
	})
	return found
}

// OwnedEntities returns the Workspace-owned entities of the ent package pkg, the package that
// declares the type a selection is made on, or nil when its fact is not known. The package under
// analysis need not import it: a file that reaches `env.DB.Contact` through another package's struct
// is read by the fact of the package that declares `DB`'s type.
func OwnedEntities(pass *analysis.Pass, pkg *types.Package) map[string]bool {
	if pkg == nil || pkg.Path() != Path {
		return nil
	}
	var fact WorkspaceOwned
	if pass.ImportPackageFact(pkg, &fact) {
		return fact.Entities
	}
	return nil
}
