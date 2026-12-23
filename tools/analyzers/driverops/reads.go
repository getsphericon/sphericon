package driverops

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/ast/edge"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/getsphericon/sphericon/tools/analyzers/analysisx"
	"github.com/getsphericon/sphericon/tools/analyzers/entx"
	"github.com/getsphericon/sphericon/tools/analyzers/rule"
	"github.com/getsphericon/sphericon/tools/analyzers/tier"
)

const readFix = "ask the domain module or the use case that owns the rows for the value; a driver keeps one read, a row's Workspace id by its id (`Query().Where(<entity>.ID(...)).Select(<entity>.FieldWorkspaceID)`), to open the scope of a job"

// scopeTerminals end the scope lookup: it takes the one row.
var scopeTerminals = map[string]bool{"Only": true, "OnlyX": true, "First": true, "FirstX": true}

// reads reports a call of an ent method whose role starts a read, in a driver that is no HTTP
// handler (entityaccess words a handler's read for the handler), unless the call begins the scope
// lookup. A read chain is one finding, at its first call.
func (c *checker) reads(insp *inspector.Inspector) {
	if tier.IsHandler(c.pass.Pkg.Path()) {
		return
	}
	for fileCur, file := range analysisx.Files(insp) {
		if analysisx.InTestFile(c.pass, file.Pos()) {
			continue
		}
		for cur := range fileCur.Preorder((*ast.CallExpr)(nil)) {
			if in, ok := enclosingFunc(cur); ok {
				c.read(cur, in)
			}
		}
	}
}

// enclosingFunc names the innermost function around cur, if there is one.
func enclosingFunc(cur inspector.Cursor) (string, bool) {
	for fn := range cur.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
		if decl, ok := fn.Node().(*ast.FuncDecl); ok {
			return decl.Name.Name, true
		}
		return "a function literal", true
	}
	return "", false
}

func (c *checker) read(cur inspector.Cursor, in string) {
	call, ok := cur.Node().(*ast.CallExpr)
	if !ok {
		return
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return
	}
	_, named, ok := entx.Method(c.pass.TypesInfo, sel)
	if !ok || entx.RoleOf(named, sel.Sel.Name) != entx.Read {
		return
	}
	for inner := range entx.Chain(sel.X) {
		if _, n, ok := entx.Method(c.pass.TypesInfo, inner); ok && entx.RoleOf(n, inner.Sel.Name) == entx.Read {
			return
		}
	}
	entity := entx.EntityOf(named)
	if entity == "" {
		entity = named.Obj().Name()
	}
	if sel.Sel.Name == "Query" && entx.KindOf(named) == entx.Client && c.scopeLookup(cur, strings.ToLower(entity)) {
		return
	}
	rule.Report(c.pass, call.Pos(), 5, in+" reads "+entity+" through ent ("+sel.Sel.Name+")", readFix)
}

// scopeLookup holds when the chain from the Query at cur is
// `.Where(<entity>.ID(...)).Select(<entity>.FieldWorkspaceID).Only(...)`, <entity> being the package
// of the entity's own generated package.
func (c *checker) scopeLookup(cur inspector.Cursor, pkg string) bool {
	cur, where, ok := next(cur, "Where")
	if !ok || len(where.Args) != 1 || !c.names(where.Args[0], pkg, "ID") {
		return false
	}
	cur, sel, ok := next(cur, "Select")
	if !ok || len(sel.Args) != 1 || !c.names(sel.Args[0], pkg, "FieldWorkspaceID") {
		return false
	}
	// The terminal call is the outermost of the chain.
	_, last, ok := nextAny(cur)
	return ok && scopeTerminals[last]
}

// next is the call that invokes the method name on the call at cur.
func next(cur inspector.Cursor, name string) (inspector.Cursor, *ast.CallExpr, bool) {
	outer, method, ok := nextAny(cur)
	if !ok || method != name {
		return cur, nil, false
	}
	call, ok := outer.Node().(*ast.CallExpr)
	return outer, call, ok
}

// nextAny is the call that invokes a method on the call at cur, with the method's name.
func nextAny(cur inspector.Cursor) (inspector.Cursor, string, bool) {
	if cur.ParentEdgeKind() != edge.SelectorExpr_X {
		return cur, "", false
	}
	sel := cur.Parent()
	if sel.ParentEdgeKind() != edge.CallExpr_Fun {
		return cur, "", false
	}
	selector, ok := sel.Node().(*ast.SelectorExpr)
	if !ok {
		return cur, "", false
	}
	return sel.Parent(), selector.Sel.Name, true
}

// names holds when e is a call of, or a reference to, the name of the entity's generated package.
func (c *checker) names(e ast.Expr, pkg, name string) bool {
	if call, ok := e.(*ast.CallExpr); ok {
		e = call.Fun
	}
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	obj := c.pass.TypesInfo.Uses[sel.Sel]
	if obj == nil || obj.Pkg() == nil || obj.Name() != name {
		return false
	}
	switch obj.(type) {
	case *types.Func, *types.Const:
		return obj.Pkg().Path() == entx.Path+"/"+pkg
	}
	return false
}
