package driverops

import (
	"go/ast"
	"go/types"
	"strings"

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
func (c *checker) reads(files []*ast.File) {
	if tier.IsHandler(c.pass.Pkg.Path()) {
		return
	}
	for _, file := range files {
		var stack []ast.Node
		var names []string
		ast.Inspect(file, func(n ast.Node) bool {
			if n == nil {
				switch stack[len(stack)-1].(type) {
				case *ast.FuncDecl, *ast.FuncLit:
					names = names[:len(names)-1]
				}
				stack = stack[:len(stack)-1]
				return true
			}
			stack = append(stack, n)
			switch n := n.(type) {
			case *ast.FuncDecl:
				names = append(names, n.Name.Name)
			case *ast.FuncLit:
				names = append(names, "a function literal")
			case *ast.CallExpr:
				if len(names) > 0 {
					c.read(stack, names[len(names)-1])
				}
			}
			return true
		})
	}
}

func (c *checker) read(stack []ast.Node, in string) {
	call, ok := stack[len(stack)-1].(*ast.CallExpr)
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
	if sel.Sel.Name == "Query" && entx.KindOf(named) == entx.Client && c.scopeLookup(stack, strings.ToLower(entity)) {
		return
	}
	rule.Report(c.pass, call.Pos(), 5, in+" reads "+entity+" through ent ("+sel.Sel.Name+")", readFix)
}

// scopeLookup holds when the chain from the Query at the top of stack is
// `.Where(<entity>.ID(...)).Select(<entity>.FieldWorkspaceID).Only(...)`, <entity> being the package
// of the entity's own generated package.
func (c *checker) scopeLookup(stack []ast.Node, pkg string) bool {
	i := len(stack) - 1
	where, ok := c.next(stack, &i, "Where")
	if !ok || len(where.Args) != 1 || !c.names(where.Args[0], pkg, "ID") {
		return false
	}
	sel, ok := c.next(stack, &i, "Select")
	if !ok || len(sel.Args) != 1 || !c.names(sel.Args[0], pkg, "FieldWorkspaceID") {
		return false
	}
	// The terminal call is the outermost of the chain.
	_, last, ok := c.nextAny(stack, &i)
	return ok && scopeTerminals[last]
}

// next moves *i to the call that invokes the method name on the call at *i.
func (c *checker) next(stack []ast.Node, i *int, name string) (*ast.CallExpr, bool) {
	call, method, ok := c.nextAny(stack, i)
	if !ok || method != name {
		return nil, false
	}
	return call, true
}

func (c *checker) nextAny(stack []ast.Node, i *int) (*ast.CallExpr, string, bool) {
	if *i < 2 {
		return nil, "", false
	}
	sel, ok := stack[*i-1].(*ast.SelectorExpr)
	if !ok || sel.X != stack[*i] {
		return nil, "", false
	}
	call, ok := stack[*i-2].(*ast.CallExpr)
	if !ok || call.Fun != sel {
		return nil, "", false
	}
	*i -= 2
	return call, sel.Sel.Name, true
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
