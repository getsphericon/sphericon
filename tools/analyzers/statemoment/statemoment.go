// Package statemoment enforces rule 7 of docs/standards/review-rules.md (ADR 0109): a state field is a
// machine or a latch, ent/schema declares which (schema.Form), and it is written only through the
// `lifecycle` primitives.
//
//   - A machine field is set or cleared only inside the Write of a `lifecycle.Storage{...}` literal,
//     and that update carries a Where: the compare-and-swap on the state the move leaves.
//   - A latch field is set only inside the closure passed to `lifecycle.Latch`, conditioned on
//     `<Field>IsNil()`, and is never cleared.
//
// The form of a field is read from the constants the generation writes into the ent package
// (`ent.StateForm<Entity><Field>`), and the field a builder method writes from its manifest of roles
// (`ent.SetsState_<Type>_<Method>` and `ent.ClearsState_<Type>_<Method>`, read through entx), so a new
// state column or builder method is covered by the generator, not by a list kept here. The generator
// declares them for the update and upsert builders only, not creation: a row created in its first
// state makes no move. Test code is not read, as by entityaccess: test files, the test harness
// (internal/testhelper, which builds a fixture's state directly) and the end-to-end suite (e2e/). The
// generated ent package is not read either: its Archive, Unarchive and Discard and a Versioned
// definition's CompareAndSwap are compare-and-swaps written by the templates.
package statemoment

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/edge"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/getsphericon/sphericon/tools/analyzers/analysisx"
	"github.com/getsphericon/sphericon/tools/analyzers/entx"
	"github.com/getsphericon/sphericon/tools/analyzers/rule"
	"github.com/getsphericon/sphericon/tools/analyzers/tier"
)

// lifecyclePath is the package of the machine and latch primitives.
const lifecyclePath = tier.Module + "internal/kernel/lifecycle"

const (
	formMachine = "machine"
	formLatch   = "latch"
)

// Analyzer reports writes of a machine or latch field outside the lifecycle primitives.
var Analyzer = &analysis.Analyzer{
	Name:     "statemoment",
	Doc:      "refuses a write of a machine or latch field (schema.Form) outside the lifecycle primitives",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

// write is one builder method that writes a declared state field.
type write struct {
	method string // SetVerifiedAt
	clears bool   // ClearVerifiedAt
	field  string // VerifiedAt
	entity string // SendingDomain
	form   string // machine or latch
}

func run(pass *analysis.Pass) (any, error) {
	if tier.IsTestOrGenerated(pass.Pkg.Path()) {
		return nil, nil
	}
	insp, err := analysisx.Inspector(pass)
	if err != nil {
		return nil, err
	}
	fenced := map[*ast.FuncDecl]map[types.Object]bool{}
	for cur := range insp.Root().Preorder((*ast.SelectorExpr)(nil)) {
		sel, isSel := cur.Node().(*ast.SelectorExpr)
		if !isSel {
			continue
		}
		w, ok := declaredWrite(pass, sel)
		if !ok || analysisx.InTestFile(pass, sel.Pos()) {
			continue
		}
		switch w.form {
		case formLatch:
			checkLatch(pass, sel, w, cur)
		case formMachine:
			checkMachine(pass, sel, w, cur, fenced)
		}
	}
	return nil, nil
}

func checkLatch(pass *analysis.Pass, sel *ast.SelectorExpr, w write, cur inspector.Cursor) {
	if w.clears {
		rule.Report(pass, sel.Sel.Pos(), 7,
			fmt.Sprintf("%s clears the latch %s.%s, and a latch is never cleared", w.method, w.entity, w.field),
			"a fact recorded once stays recorded: a new fact is a new row, or the field is a machine (schema.Machine)")
		return
	}
	closure := enclosing(pass, cur, isLatchClosure)
	if closure == nil {
		rule.Report(pass, sel.Sel.Pos(), 7,
			fmt.Sprintf("%s writes the latch %s.%s outside lifecycle.Latch", w.method, w.entity, w.field),
			fmt.Sprintf("write it inside lifecycle.Latch(ctx, func(ctx) (bool, error) {...}), conditioned on %sIsNil()", w.field))
		return
	}
	if !callsPredicate(pass, closure.Body, w.field+"IsNil") {
		rule.Report(pass, sel.Sel.Pos(), 7,
			fmt.Sprintf("%s writes the latch %s.%s without %sIsNil() in its condition", w.method, w.entity, w.field, w.field),
			fmt.Sprintf("add %sIsNil() to the update's Where, so a second write misses and lifecycle.Latch answers ErrInvalidTransition", w.field))
	}
}

func checkMachine(pass *analysis.Pass, sel *ast.SelectorExpr, w write, cur inspector.Cursor, fenced map[*ast.FuncDecl]map[types.Object]bool) {
	if enclosing(pass, cur, isStorageWrite) == nil {
		rule.Report(pass, sel.Sel.Pos(), 7,
			fmt.Sprintf("%s writes the machine field %s.%s outside a lifecycle.Storage Write", w.method, w.entity, w.field),
			"fire a trigger on the entity's machine (lifecycle.New); the compare-and-swap Write of its lifecycle.Storage{...} is the one place the column is set")
		return
	}
	if chainHasWhere(pass.TypesInfo, sel.X) {
		return
	}
	if decl, ok := analysisx.Enclosing[*ast.FuncDecl](cur); ok {
		roots, seen := fenced[decl]
		if !seen {
			roots = fencedRoots(pass, decl.Body)
			fenced[decl] = roots
		}
		if root := rootObject(pass, sel.X); root != nil && roots[root] {
			return
		}
	}
	rule.Report(pass, sel.Sel.Pos(), 7,
		fmt.Sprintf("%s writes the machine field %s.%s without a condition on the state it leaves", w.method, w.entity, w.field),
		"add .Where(...) on the state the move leaves, so the write lands only while the row is still in it")
}

// declaredWrite reports whether sel names a writing method of an update or upsert builder whose field
// the schema declares a machine or a latch.
func declaredWrite(pass *analysis.Pass, sel *ast.SelectorExpr) (write, bool) {
	_, named, ok := entx.Method(pass.TypesInfo, sel)
	if !ok {
		return write{}, false
	}
	field, clears, ok := entx.StateWrite(named, sel.Sel.Name)
	if !ok {
		return write{}, false
	}
	entity := entx.EntityOf(named)
	form := entx.StateForm(named.Obj().Pkg(), entity, field)
	if form == "" {
		return write{}, false
	}
	return write{method: sel.Sel.Name, clears: clears, field: field, entity: entity, form: form}, true
}

// enclosing returns the innermost function literal around cur that ok accepts.
func enclosing(pass *analysis.Pass, cur inspector.Cursor, ok func(*analysis.Pass, inspector.Cursor) bool) *ast.FuncLit {
	for c := range cur.Enclosing((*ast.FuncLit)(nil)) {
		if lit, isLit := c.Node().(*ast.FuncLit); isLit && ok(pass, c) {
			return lit
		}
	}
	return nil
}

// isStorageWrite reports whether the literal at lit is the Write of a lifecycle.Storage composite
// literal.
func isStorageWrite(pass *analysis.Pass, lit inspector.Cursor) bool {
	if lit.ParentEdgeKind() != edge.KeyValueExpr_Value {
		return false
	}
	kvCur := lit.Parent()
	kv, ok := kvCur.Node().(*ast.KeyValueExpr)
	if !ok {
		return false
	}
	key, ok := kv.Key.(*ast.Ident)
	if !ok || key.Name != "Write" {
		return false
	}
	storage, ok := kvCur.Parent().Node().(*ast.CompositeLit)
	return ok && analysisx.IsNamed(pass.TypesInfo.TypeOf(storage), lifecyclePath, "Storage")
}

// isLatchClosure reports whether the literal at lit is an argument of a call to lifecycle.Latch.
func isLatchClosure(pass *analysis.Pass, lit inspector.Cursor) bool {
	if lit.ParentEdgeKind() != edge.CallExpr_Args {
		return false
	}
	call, ok := lit.Parent().Node().(*ast.CallExpr)
	return ok && analysisx.Calls(pass.TypesInfo, call, lifecyclePath, "Latch")
}

// callsPredicate reports whether body calls a function of an entity package of ent with the name.
func callsPredicate(pass *analysis.Pass, body *ast.BlockStmt, name string) bool {
	for n := range ast.Preorder(body) {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != name {
			continue
		}
		if fn, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Func); ok && fn.Pkg() != nil &&
			strings.HasPrefix(fn.Pkg().Path(), entx.Path+"/") {
			return true
		}
	}
	return false
}

// fencedRoots collects the variables a builder's Where is called on anywhere in the function body, and those
// assigned a builder whose chain carries one.
func fencedRoots(pass *analysis.Pass, body *ast.BlockStmt) map[types.Object]bool {
	fenced := map[types.Object]bool{}
	if body == nil {
		return fenced
	}
	for n := range ast.Preorder(body) {
		switch n := n.(type) {
		case *ast.AssignStmt:
			if len(n.Lhs) != len(n.Rhs) {
				continue
			}
			for i, rhs := range n.Rhs {
				if id, ok := n.Lhs[i].(*ast.Ident); ok && chainHasWhere(pass.TypesInfo, rhs) {
					if obj := pass.TypesInfo.ObjectOf(id); obj != nil {
						fenced[obj] = true
					}
				}
			}
		case *ast.CallExpr:
			if sel, ok := n.Fun.(*ast.SelectorExpr); ok && isWhere(pass.TypesInfo, sel) {
				if root := rootObject(pass, sel.X); root != nil {
					fenced[root] = true
				}
			}
		}
	}
	return fenced
}

// isWhere reports whether sel names the Where of a type of the ent package: a builder's condition.
func isWhere(info *types.Info, sel *ast.SelectorExpr) bool {
	if sel.Sel.Name != "Where" {
		return false
	}
	_, _, ok := entx.Method(info, sel)
	return ok
}

// chainHasWhere reports whether a builder's Where sits in the receiver chain.
func chainHasWhere(info *types.Info, e ast.Expr) bool {
	for sel := range entx.Chain(e) {
		if isWhere(info, sel) {
			return true
		}
	}
	return false
}

// rootObject is the variable a call chain starts from, or nil when it starts from anything else.
func rootObject(pass *analysis.Pass, e ast.Expr) types.Object {
	root := e
	for sel := range entx.Chain(e) {
		root = sel.X
	}
	if id, ok := root.(*ast.Ident); ok {
		return pass.TypesInfo.Uses[id]
	}
	return nil
}
