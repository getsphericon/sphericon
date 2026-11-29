package entityaccess

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/ast/inspector"

	"github.com/getsphericon/sphericon/tools/analyzers/entx"
	"github.com/getsphericon/sphericon/tools/analyzers/tier"
)

// Each entity has its own generated package (e.g. ent/outboundmessage).
var packages = func() map[string]string {
	byPath := make(map[string]string, len(owners))
	for entity := range owners {
		byPath[entx.Path+"/"+strings.ToLower(entity)] = entity
	}
	return byPath
}()

type readSite struct {
	pos    token.Pos
	entity string
}

// readIdent sees a selected identifier and a bare one alike, including an import used under an alias.
func (c checker) readIdent(cur inspector.Cursor, id *ast.Ident) {
	obj := c.pass.TypesInfo.Uses[id]
	if obj == nil || obj.Pkg() == nil {
		return
	}
	if entity, ok := packages[obj.Pkg().Path()]; ok {
		if name, ok := obj.(*types.TypeName); ok && !enum(name) {
			return
		}
		c.read(cur, entity)
		return
	}
	if fn, ok := obj.(*types.Func); ok && fn.Pkg().Path() == entx.Path {
		c.readMethod(cur, fn)
		return
	}
	if _, pkg := obj.(*types.PkgName); !pkg {
		c.readBuilder(cur, obj.Type())
	}
}

// Generated enum types implement Values() []string. A package's other types can be used in a signature.
func enum(t *types.TypeName) bool {
	named, ok := types.Unalias(t.Type()).(*types.Named)
	if !ok {
		return false
	}
	for method := range named.Methods() {
		if method.Name() == "Values" {
			return true
		}
	}
	return false
}

func (c checker) readBuilder(cur inspector.Cursor, t types.Type) {
	named, ok := entx.Named(types.Unalias(t))
	if !ok {
		return
	}
	kind := entx.KindOf(named)
	if kind == entx.Client || kind == entx.Query || kind == entx.Wrapper {
		c.read(cur, entx.EntityOf(named))
	}
}

func (c checker) readMethod(cur inspector.Cursor, fn *types.Func) {
	sig := fn.Signature()
	if sig.Recv() == nil {
		return
	}
	named, ok := entx.Named(sig.Recv().Type())
	if !ok {
		return
	}
	c.readBuilder(cur, sig.Recv().Type())
	if entx.RoleOf(named, fn.Name()) == entx.Read {
		c.read(cur, entx.EntityOf(named))
	}
	if res := sig.Results(); res.Len() > 0 {
		c.readBuilder(cur, res.At(0).Type())
	}
	// An eager load keeps its source query as its result. Its variadic options configure the target query.
	if !sig.Variadic() || entx.KindOf(named) != entx.Query {
		return
	}
	last := sig.Params().At(sig.Params().Len() - 1)
	options, ok := last.Type().(*types.Slice)
	if !ok {
		return
	}
	option, ok := options.Elem().(*types.Signature)
	if ok && option.Params().Len() == 1 {
		c.readBuilder(cur, option.Params().At(0).Type())
	}
}

func (c checker) read(cur inspector.Cursor, entity string) {
	allowed, ok := c.checked[entity]
	if !ok {
		allowed = c.mayRead(entity)
		c.checked[entity] = allowed
	}
	if allowed {
		return
	}
	// A chain names its entity at several points (the client, Query and its fields).
	// Report each forbidden table once per statement or declaration.
	site := readSite{cur.Node().Pos(), entity}
	for parent := range cur.Enclosing() {
		if call, ok := parent.Node().(*ast.CallExpr); ok && c.erase && c.removes(call, entity) {
			return
		}
		switch parent.Node().(type) {
		case ast.Stmt, ast.Spec:
			site.pos = parent.Node().Pos()
		default:
			continue
		}
		break
	}
	if c.diagnosed[site] {
		return
	}
	c.diagnosed[site] = true
	c.report(cur.Node().Pos(), strings.TrimPrefix(c.path, tier.Module)+" reads "+entity+", a table "+owners[entity]+" owns",
		"move the read to its owner, move shared vocabulary below both modules, or compose the operation in a use case (ADR 0102, ADR 0194)")
}

// mayRead checks the data dependency in the same direction as an import.
func (c checker) mayRead(entity string) bool {
	owner, known := owners[entity]
	if !known || entity == "Workspace" || tier.In(c.path, owner) {
		return true
	}
	fullOwner := tier.Module + owner
	if tier.IsEdition(fullOwner) && !tier.IsEdition(c.path) {
		return false
	}
	if tier.In(c.path, "internal/kernel", "internal/infra", "config") {
		return false
	}
	if tier.IsDomain(c.path) && tier.IsDomain(fullOwner) {
		return tier.MayDependOn(tier.ContextOf(c.path), tier.ContextOf(fullOwner))
	}
	return true
}

// removes recognizes a scoped delete or an erase step instantiated with that table's scoped
// delete builder. Only its removal may refer to an Edition table from the Workspace erase.
func (c checker) removes(call *ast.CallExpr, entity string) bool {
	isDelete := func(t types.Type) bool {
		n, ok := entx.Named(t)
		return ok && entx.KindOf(n) == entx.ScopedDelete && entx.EntityOf(n) == entity
	}
	if isDelete(c.pass.TypesInfo.TypeOf(call)) {
		return true
	}
	id, ok := call.Fun.(*ast.Ident)
	if !ok {
		return false
	}
	inst, ok := c.pass.TypesInfo.Instances[id]
	if !ok {
		return false
	}
	for t := range inst.TypeArgs.Types() {
		if isDelete(t) {
			return true
		}
	}
	return false
}
