// Package entx holds what the analyzers share about the generated ent package: finding the method a
// selector calls on one of its types, and reading the manifest of roles the generator declares there
// (ent/template/roles.tmpl): what a type is, the entity it belongs to, the role of a method and the
// state field a method writes, with the form of that field. Nothing here guesses from a name: a type
// or a method the manifest does not describe has no kind and no role, and ent/schema/roles_test.go
// keeps the manifest complete.
package entx

import (
	"go/ast"
	"go/constant"
	"go/types"
	"iter"
	"strings"

	"github.com/getsphericon/sphericon/tools/analyzers/analysisx"
)

// Path is the import path of the generated ent package.
const Path = "github.com/getsphericon/sphericon/ent"

// Method returns the method a selector names and the named type it is declared on, when that type
// belongs to the ent package (the raw client, a transaction, a builder, the scoped client or one of
// its wrappers). The pointer of a pointer receiver is unwrapped.
func Method(info *types.Info, sel *ast.SelectorExpr) (*types.Func, *types.Named, bool) {
	fn, ok := info.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Signature().Recv() == nil {
		return nil, nil, false
	}
	named, ok := Named(fn.Signature().Recv().Type())
	return fn, named, ok
}

// Named returns the named type of the ent package t is or points to.
func Named(t types.Type) (*types.Named, bool) {
	named, ok := analysisx.Deref(t).(*types.Named)
	if !ok || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != Path {
		return nil, false
	}
	return named, true
}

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

// word maps the value of an entry to the vocabulary constant of the package that holds it.
func word[T comparable](pkg *types.Package, entry string, vocabulary map[string]T) T {
	var zero T
	v, ok := value(pkg, entry)
	if !ok {
		return zero
	}
	for name, w := range vocabulary {
		if wv, ok := value(pkg, name); ok && wv == v {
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
// "machine" or "latch"), or "" for a field of neither form.
func StateForm(pkg *types.Package, entity, field string) string {
	form, _ := value(pkg, "StateForm"+entity+field)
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
