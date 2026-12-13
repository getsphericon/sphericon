// Package testwrites enforces rule 10 of docs/standards/review-rules.md: a test creates, changes or deletes
// rows itself only when that write is the operation under test. Two kinds of call in a `_test.go` file must
// carry a comment `// test writes: <why the write is the subject>` on the line above the statement that
// holds it, or trailing on its line:
//
//   - a call that starts a create, an update or a delete through ent (`Create`, `CreateBulk`,
//     `MapCreateBulk`, `Update`, `UpdateOne`, `UpdateOneID`, `Delete`, `DeleteOne`, `DeleteOneID` of the
//     raw client, a transaction's, a scoped wrapper's or an entity's own `Update`: a method the manifest
//     of roles, read through entx, gives the role Start and that returns a create, an update or a delete
//     builder);
//   - a call of an exported function or method whose name starts with `Create` in a package of the
//     domain or the use case tier (tier.IsCore): a module's own create, which leaves rows as ent's
//     does.
//
// Generated files (moq's mocks) are not checked. The test harness (internal/testhelper) is checked like
// a test: a helper writes a row only when that write is what its caller checks, and names that reason.
// The end-to-end suite sits behind the `e2e` build tag, which the lint run sets (`.golangci.yml`), so it
// is read here.
package testwrites

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/getsphericon/sphericon/tools/analyzers/analysisx"
	"github.com/getsphericon/sphericon/tools/analyzers/entx"
	"github.com/getsphericon/sphericon/tools/analyzers/reason"
	"github.com/getsphericon/sphericon/tools/analyzers/rule"
	"github.com/getsphericon/sphericon/tools/analyzers/tier"
)

const marker = "test writes:"

const fix = "add or change a fixture row (see internal/AGENTS.md); if the write is the operation under test, write `// " +
	marker + " <reason>` on the line above"

// Analyzer reports an inline write in a test that gives no reason.
var Analyzer = &analysis.Analyzer{
	Name:     "testwrites",
	Doc:      "refuses an ent create, update or delete, or a domain module's Create, in a test without a `test writes:` reason comment",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	insp, err := analysisx.Inspector(pass)
	if err != nil {
		return nil, err
	}
	for fileCur, file := range analysisx.Files(insp) {
		if !inScope(pass, file) {
			continue
		}
		for cur := range fileCur.Preorder((*ast.CallExpr)(nil)) {
			call, isNode := cur.Node().(*ast.CallExpr)
			if !isNode || !isWrite(pass, call) || reason.Given(pass.Fset, cur, marker) {
				continue
			}
			rule.Report(pass, call.Pos(), 10,
				"a test writes a row inline and gives no reason that the write is the operation under test", fix)
		}
	}
	return nil, nil
}

// harness is the import path of the test harness, whose helpers are checked like tests.
const harness = tier.Module + "internal/testhelper"

// inScope reports whether a creation in the file needs a reason: a test file that is not generated,
// or a file of the test harness.
func inScope(pass *analysis.Pass, file *ast.File) bool {
	if ast.IsGenerated(file) {
		return false
	}
	return analysisx.InTestFile(pass, file.FileStart) || pass.Pkg.Path() == harness
}

// isWrite reports whether the call writes rows: it starts a create, an update or a delete through ent,
// or it is a module's create.
func isWrite(pass *analysis.Pass, call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	return startsEntWrite(pass, sel) || isModuleCreate(pass, sel)
}

// startsEntWrite reports whether the selector names a method the manifest gives the role Start that
// returns a create, an update or a delete builder, raw or scoped.
func startsEntWrite(pass *analysis.Pass, sel *ast.SelectorExpr) bool {
	fn, named, ok := entx.Method(pass.TypesInfo, sel)
	if !ok || entx.RoleOf(named, sel.Sel.Name) != entx.Start {
		return false
	}
	switch entx.ResultKind(fn) {
	case entx.Create, entx.ScopedCreate, entx.Update, entx.ScopedUpdate, entx.Delete, entx.ScopedDelete:
		return true
	default:
		return false
	}
}

// isModuleCreate reports whether the selector names an exported function or method whose name starts
// with `Create`, declared in a package of the domain or the use case tier.
func isModuleCreate(pass *analysis.Pass, sel *ast.SelectorExpr) bool {
	fn, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Pkg() == nil || !fn.Exported() || !strings.HasPrefix(fn.Name(), "Create") {
		return false
	}
	return tier.IsCore(fn.Pkg().Path())
}
