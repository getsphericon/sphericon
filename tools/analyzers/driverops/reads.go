package driverops

import (
	"go/ast"

	"golang.org/x/tools/go/ast/inspector"

	"github.com/getsphericon/sphericon/tools/analyzers/analysisx"
	"github.com/getsphericon/sphericon/tools/analyzers/entx"
	"github.com/getsphericon/sphericon/tools/analyzers/rule"
	"github.com/getsphericon/sphericon/tools/analyzers/tier"
)

const readFix = "ask the domain module or the use case that owns the rows for the value; a job scopes to the Workspace its args name"

// reads reports a call of an ent method whose role starts a read, in a driver that is no HTTP
// handler (entityaccess words a handler's read for the handler). A read chain is one finding, at its first call.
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
	rule.Report(c.pass, call.Pos(), 5, in+" reads "+entity+" through ent ("+sel.Sel.Name+")", readFix)
}
