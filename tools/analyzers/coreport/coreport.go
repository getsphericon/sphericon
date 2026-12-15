// Package coreport keeps a port of the core where ADR 0195 allows one: a type of the domain or the
// use case tier (tools/analyzers/tier, core or Enterprise Edition) is converted to an interface of
// those tiers only when both are declared in one package (variants of one module, or an outside
// party's adapter beside the port it fills), when the interface is in the core and the type in the
// Enterprise Edition (the edition boundary, ADR 0014), or when the interface is one that several
// modules implement, named in shared below with its reason. Any other such conversion is a port in
// front of a module of the core (ADR 0112) or one that turns a dependency around (ADR 0102).
//
// Every conversion site is read, in every package of the module (the wiring and the Edition
// included): a call argument, a return, an assignment, a value spec (`var _ I = (*T)(nil)`), a
// struct field and an element of a composite literal, and an explicit conversion `I(v)`. The check is
// on the conversion, not on the interface's signature, which may name no other module.
//
// Not checked: a sealed interface (one with an unexported method), which is a sum type and not a
// port; a type or an interface outside the two tiers (the infrastructure, a driver, the wiring, the
// harness, the kernel, ent); and a conversion in a `_test.go` file, where a test's stub of a port
// that stays is that seam's second side. Generated product code is checked like handwritten wiring.
package coreport

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/getsphericon/sphericon/tools/analyzers/analysisx"
	"github.com/getsphericon/sphericon/tools/analyzers/rule"
	"github.com/getsphericon/sphericon/tools/analyzers/tier"
)

// shared are the interfaces of the core that several modules implement, each with its reason. A new
// one is added here only by a decision, with its reason (ADR 0195).
var shared = map[string]string{
	tier.Module + "internal/domain/orchestration/versioneddefinition.Definition": "the lifecycle every Versioned definition shares: the Automations and the Rules plug into it",
	tier.Module + "internal/domain/orchestration/versioneddefinition.Activating": "Definition with activation, one shared lifecycle with it: the Automations plug into it, the Rules into the Definition it extends",
	tier.Module + "internal/domain/sending/inbound.Adapter":                      "the seam every provider's Inbound adapter implements, one package each (ADR 0254)",
	tier.Module + "internal/domain/identity/login.Store":                         "the sign-in both the User and the Staff member sign-ins implement",
}

// Analyzer reports a type of the core converted to a port of another module of the core.
var Analyzer = &analysis.Analyzer{
	Name:     "coreport",
	Doc:      "refuses a conversion of a type of the domain or the use case tier to an interface of those tiers in another package, but for the edition boundary and the listed shared interfaces (ADR 0195)",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

const fix = "drop the port and use the module itself (ADR 0195), by one of ADR 0102's moves: move the code into the module that needs it, move a shared piece below both, or compose the two above in a use case"

func run(pass *analysis.Pass) (any, error) {
	if !strings.HasPrefix(pass.Pkg.Path(), tier.Module) {
		return nil, nil
	}
	insp, err := analysisx.Inspector(pass)
	if err != nil {
		return nil, err
	}
	c := checker{pass: pass}
	for fileCur, file := range analysisx.Files(insp) {
		if analysisx.InTestFile(pass, file.Pos()) {
			continue
		}
		for cur := range fileCur.Preorder(
			(*ast.CallExpr)(nil), (*ast.ReturnStmt)(nil), (*ast.AssignStmt)(nil),
			(*ast.ValueSpec)(nil), (*ast.CompositeLit)(nil), (*ast.SendStmt)(nil),
		) {
			switch n := cur.Node().(type) {
			case *ast.CallExpr:
				c.call(n)
			case *ast.ReturnStmt:
				c.ret(cur, n)
			case *ast.AssignStmt:
				c.assign(n)
			case *ast.ValueSpec:
				c.valueSpec(n)
			case *ast.CompositeLit:
				c.composite(n)
			case *ast.SendStmt:
				if ch, ok := types.Unalias(c.typeOf(n.Chan)).Underlying().(*types.Chan); ok {
					c.convert(n.Value, ch.Elem())
				}
			}
		}
	}
	return nil, nil
}

type checker struct{ pass *analysis.Pass }

func (c checker) typeOf(e ast.Expr) types.Type { return c.pass.TypesInfo.TypeOf(e) }

// call reads an explicit conversion I(v), and each argument against its parameter.
func (c checker) call(call *ast.CallExpr) {
	if tv, ok := c.pass.TypesInfo.Types[call.Fun]; ok && tv.IsType() {
		if len(call.Args) == 1 {
			c.convert(call.Args[0], tv.Type)
		}
		return
	}
	sig, ok := types.Unalias(c.typeOf(call.Fun)).Underlying().(*types.Signature)
	if !ok {
		return
	}
	if call.Ellipsis.IsValid() {
		// xs... passes the slice itself: only the arguments before it are converted.
		c.args(call.Args[:len(call.Args)-1], sig, false)
		return
	}
	c.args(call.Args, sig, sig.Variadic())
}

// args matches the arguments to the parameters of sig, a single multi-value call spread over them.
func (c checker) args(args []ast.Expr, sig *types.Signature, variadic bool) {
	params := sig.Params()
	param := func(i int) types.Type {
		if variadic && i >= params.Len()-1 {
			if s, ok := params.At(params.Len() - 1).Type().Underlying().(*types.Slice); ok {
				return s.Elem()
			}
			return nil
		}
		if i < params.Len() {
			return params.At(i).Type()
		}
		return nil
	}
	c.spread(args, param)
}

// ret reads a return against the results of the innermost function around it.
func (c checker) ret(cur inspector.Cursor, ret *ast.ReturnStmt) {
	var sig *types.Signature
	for e := range cur.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
		switch fn := e.Node().(type) {
		case *ast.FuncDecl:
			sig, _ = c.pass.TypesInfo.Defs[fn.Name].Type().(*types.Signature)
		case *ast.FuncLit:
			sig, _ = c.typeOf(fn).(*types.Signature)
		}
		break // the innermost function's results
	}
	if sig == nil {
		return
	}
	results := make([]types.Type, sig.Results().Len())
	for i := range results {
		results[i] = sig.Results().At(i).Type()
	}
	c.pairs(ret.Results, results)
}

// assign reads each right side against the left side it is assigned to; a name := declares is of
// the right side's type and converts nothing, one it redeclares keeps its own.
func (c checker) assign(as *ast.AssignStmt) {
	if as.Tok != token.ASSIGN && as.Tok != token.DEFINE {
		return
	}
	lhs := make([]types.Type, len(as.Lhs))
	for i, l := range as.Lhs {
		if id, ok := l.(*ast.Ident); ok && id.Name == "_" {
			continue
		}
		lhs[i] = c.typeOf(l)
	}
	c.pairs(as.Rhs, lhs)
}

// valueSpec reads `var x I = v`, the assertion `var _ I = (*T)(nil)` included.
func (c checker) valueSpec(vs *ast.ValueSpec) {
	if vs.Type == nil {
		return
	}
	t := c.typeOf(vs.Type)
	dst := make([]types.Type, len(vs.Names))
	for i := range dst {
		dst[i] = t
	}
	c.pairs(vs.Values, dst)
}

// pairs matches values to destinations one to one, or a single multi-value call to all of them.
func (c checker) pairs(values []ast.Expr, dst []types.Type) {
	c.spread(values, func(i int) types.Type {
		if i < len(dst) {
			return dst[i]
		}
		return nil
	})
}

// spread matches values to the destinations dst gives by position, nil for none, a single
// multi-value call spread over them.
func (c checker) spread(values []ast.Expr, dst func(i int) types.Type) {
	if len(values) == 1 {
		if tuple, ok := c.typeOf(values[0]).(*types.Tuple); ok {
			for i := range tuple.Len() {
				c.check(values[0].Pos(), tuple.At(i).Type(), dst(i))
			}
			return
		}
	}
	for i, v := range values {
		c.convert(v, dst(i))
	}
}

// composite reads the fields of a struct literal, keyed or positional, and the elements, keys and
// values of an array, slice or map literal.
func (c checker) composite(lit *ast.CompositeLit) {
	t := c.typeOf(lit)
	if t == nil {
		return
	}
	switch u := analysisx.Deref(types.Unalias(t)).Underlying().(type) {
	case *types.Struct:
		for i, elt := range lit.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				if id, ok := kv.Key.(*ast.Ident); ok {
					if f, ok := c.pass.TypesInfo.ObjectOf(id).(*types.Var); ok {
						c.convert(kv.Value, f.Type())
					}
				}
				continue
			}
			if i < u.NumFields() {
				c.convert(elt, u.Field(i).Type())
			}
		}
	case *types.Slice:
		c.elements(lit, nil, u.Elem())
	case *types.Array:
		c.elements(lit, nil, u.Elem())
	case *types.Map:
		c.elements(lit, u.Key(), u.Elem())
	}
}

func (c checker) elements(lit *ast.CompositeLit, key, elem types.Type) {
	for _, elt := range lit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if key != nil {
				c.convert(kv.Key, key)
			}
			c.convert(kv.Value, elem)
			continue
		}
		c.convert(elt, elem)
	}
}

func (c checker) convert(e ast.Expr, dst types.Type) {
	c.check(e.Pos(), c.typeOf(e), dst)
}

// check reports src converted to dst at pos when dst is a port of the core that src, a type of
// another module of the core, may not fill.
func (c checker) check(pos token.Pos, src, dst types.Type) {
	if src == nil || dst == nil || !types.IsInterface(dst) || types.IsInterface(src) {
		return
	}
	iface, ok := coreNamed(dst)
	if !ok || isSealed(dst) {
		return
	}
	impl, ok := coreNamed(analysisx.Deref(src))
	if !ok {
		return
	}
	ipath, tpath := iface.Pkg().Path(), impl.Pkg().Path()
	switch {
	case ipath == tpath:
		return
	case !tier.IsEdition(ipath) && tier.IsEdition(tpath):
		return
	}
	if _, ok := shared[ipath+"."+iface.Name()]; ok {
		return
	}
	what := impl.Pkg().Name() + "." + impl.Name() + " fills " + iface.Pkg().Name() + "." + iface.Name() +
		", a port of another module of the core"
	rule.Report(c.pass, pos, 5, what, fix)
}

// coreNamed is the declared name of t, the origin's for an instance of a generic type, when it is
// declared in a package of the domain or the use case tier.
func coreNamed(t types.Type) (*types.TypeName, bool) {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return nil, false
	}
	obj := named.Obj()
	if obj.Pkg() == nil || !tier.IsCore(obj.Pkg().Path()) {
		return nil, false
	}
	return obj, true
}

// isSealed holds for an interface with an unexported method in its method set: a sum type.
func isSealed(t types.Type) bool {
	iface, ok := t.Underlying().(*types.Interface)
	if !ok {
		return false
	}
	for m := range iface.Methods() {
		if !m.Exported() {
			return true
		}
	}
	return false
}
