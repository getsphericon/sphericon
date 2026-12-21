// Package testwrites enforces rule 10 of docs/standards/review-rules.md: a test creates, changes or deletes
// rows itself only when that write is the operation under test. These calls in a `_test.go` file must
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
//     does;
//   - a call of any other function of the domain or the use case tier that writes rows (Writes, below),
//     made from a test of another package: a test exercises its own package, so a write through a
//     module it does not test prepares state;
//   - a call of a generated API client's operation that is not a GET (`gen/...`), made from a test of a
//     package other than the handler that serves that API;
//   - either of the two above made by a test of the package's own module or handler, when the call
//     sits outside a test function (`TestXxx`, `BenchmarkXxx`, `FuzzXxx`, `ExampleXxx`): a helper of
//     the test file that writes through the package under test prepares state for its callers
//     unless the write is what they check, and names that reason once for all of them;
//   - a call of a helper of the test harness that writes rows.
//
// Whether a function writes is a fact (Writes) the analyzer exports for the functions of the domain and
// the use case tiers, the generated API clients and the test harness: a function writes when its body
// starts an ent write, carries one on through an interface of ent (a method of `ent.VersionedStore` the
// manifest gives the role Step, such as CompareAndSwap), builds a request with a method other than GET
// (a client's operation), or calls, statically, a function that writes. Any other call through an
// interface or a function value is not followed: the analysis reads a package before the packages
// that implement its interfaces or hand it its functions.
//
// Generated files (moq's mocks) are not checked. The test harness (internal/testhelper) is checked like
// a test: a helper writes a row only when that write is what its caller checks, and names that reason.
// The end-to-end suite sits behind the `e2e` build tag, which the lint run sets (`.golangci.yml`), so it
// is read here.
package testwrites

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/getsphericon/sphericon/tools/analyzers/analysisx"
	"github.com/getsphericon/sphericon/tools/analyzers/entx"
	"github.com/getsphericon/sphericon/tools/analyzers/reason"
	"github.com/getsphericon/sphericon/tools/analyzers/rule"
	"github.com/getsphericon/sphericon/tools/analyzers/tier"
)

const marker = "test writes:"

const fix = "add or change a fixture row (see internal/AGENTS.md); if the write is the operation under test, write `// " +
	marker + " <reason>` on the line above"

// Path is the way a function that writes rows reaches them.
type Path string

const (
	// Module is a function of the domain or the use case tier.
	Module Path = "module"
	// API is an operation of a generated API client that is not a GET.
	API Path = "api"
	// Helper is a helper of the test harness.
	Helper Path = "helper"
)

// Writes marks a function that writes rows.
type Writes struct{ Path Path }

// AFact marks Writes as a fact.
func (*Writes) AFact() {}

func (w *Writes) String() string { return "writes through " + string(w.Path) }

// Analyzer reports an inline write in a test that gives no reason.
var Analyzer = &analysis.Analyzer{
	Name:      "testwrites",
	Doc:       "refuses a write in a test (through ent, a module of another package, an API of another handler or a harness helper) without a `test writes:` reason comment",
	Requires:  []*analysis.Analyzer{inspect.Analyzer},
	FactTypes: []analysis.Fact{new(Writes)},
	Run:       run,
}

func run(pass *analysis.Pass) (any, error) {
	exportWrites(pass)
	insp, err := analysisx.Inspector(pass)
	if err != nil {
		return nil, err
	}
	for fileCur, file := range analysisx.Files(insp) {
		if !inScope(pass, file) {
			continue
		}
		inTest := analysisx.InTestFile(pass, file.FileStart)
		for cur := range fileCur.Preorder((*ast.CallExpr)(nil)) {
			call, isNode := cur.Node().(*ast.CallExpr)
			if !isNode {
				continue
			}
			message := ""
			if isWrite(pass, call) {
				message = "a test writes a row inline and gives no reason that the write is the operation under test"
			} else if path, own, ok := foreignWrite(pass, call, inTest, inTestFunc(cur)); ok {
				message = "a test writes rows through " + describe(path) + " and gives no reason that the write is the operation under test"
				if own {
					message = "a helper of the test file writes rows through the " + map[Path]string{Module: "module", API: "API"}[path] + " under test and gives no reason that the write is what its callers check"
				}
			}
			if message == "" || reason.Given(pass.Fset, cur, marker) {
				continue
			}
			rule.Report(pass, call.Pos(), 10, message, fix)
		}
	}
	return nil, nil
}

// inTestFunc reports whether the call sits in a test function (`TestXxx`, `BenchmarkXxx`, `FuzzXxx`,
// `ExampleXxx`), a closure within one included, rather than in a helper of the test file.
func inTestFunc(cur inspector.Cursor) bool {
	fd, ok := analysisx.Enclosing[*ast.FuncDecl](cur)
	if !ok || fd.Recv != nil {
		return false
	}
	for _, prefix := range []string{"Test", "Benchmark", "Fuzz", "Example"} {
		if strings.HasPrefix(fd.Name.Name, prefix) {
			return true
		}
	}
	return false
}

func describe(path Path) string {
	switch path {
	case Module:
		return "a module of another package"
	case API:
		return "an API operation another handler serves"
	default:
		return "a helper of the test harness"
	}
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
	return startsEntWrite(pass.TypesInfo, sel) || stepsEntWrite(pass.TypesInfo, sel) || isModuleCreate(pass, sel)
}

// startsEntWrite reports whether the selector names a method the manifest gives the role Start that
// returns a create, an update or a delete builder, raw or scoped.
func startsEntWrite(info *types.Info, sel *ast.SelectorExpr) bool {
	fn, named, ok := entx.Method(info, sel)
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

// stepsEntWrite reports whether the selector names a method of an interface of ent that the manifest
// gives the role Step: an interface that carries on a write started where its value was bound, such
// as `ent.VersionedStore`'s CompareAndSwap. Its implementations are ent's, which this analysis does not
// read, so the manifest stands for them.
func stepsEntWrite(info *types.Info, sel *ast.SelectorExpr) bool {
	_, named, ok := entx.Method(info, sel)
	if !ok {
		return false
	}
	_, isInterface := named.Underlying().(*types.Interface)
	return isInterface && entx.RoleOf(named, sel.Sel.Name) == entx.Step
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

// foreignWrite reports whether the call reaches a function that writes rows by a path the test does
// not exercise as its own: a module of another package, an API another handler serves, a helper of
// the harness (from a test). The package's own module or handler is exercised only by a test
// function (inTestFunc); a helper of the test file that writes through it prepares state.
// own reports that the call writes through the package's own module or handler.
func foreignWrite(pass *analysis.Pass, call *ast.CallExpr, inTest, inTestFunc bool) (path Path, own, ok bool) {
	callee := calleeOf(pass.TypesInfo, call)
	if callee == nil || callee.Pkg() == nil {
		return "", false, false
	}
	var w Writes
	if !pass.ImportObjectFact(callee, &w) {
		return "", false, false
	}
	switch w.Path {
	case Module:
		own = strings.TrimPrefix(callee.Pkg().Path(), tier.Module) == ownPath(pass)
	case API:
		own = Servers[strings.TrimPrefix(callee.Pkg().Path(), tier.Module)] == ownPath(pass)
	default:
		return Helper, false, inTest
	}
	return w.Path, own, !own || !inTestFunc
}

// Servers names, for each generated API client, the handler that serves its API: a test of that
// handler exercises the API, and a write through it is the operation under test. The test of a
// handler is an external test package that reaches it through the harness's server, so the
// handler is not one of its imports.
var Servers = map[string]string{
	"gen/site":     "internal/api/site",
	"gen/external": "internal/api/external",
	"gen/collect":  "internal/api/collect",
	"gen/forms":    "internal/api/forms",
	"gen/staff":    "internal/api/staff",
	"gen/staffee":  "ee/api/staff",
	"gen/service":  "ee/api/service",
}

// Outside names the generated clients whose server is not in this repository: the Instance is the
// client of an API that another service answers (gen/telemetry), so a call through it leaves no row
// of ours and no handler here serves it. Such a package is no API of ours: pathOf skips it, and a
// call of its operation is no write.
var Outside = map[string]string{
	"gen/telemetry": "the Telemetry receiver, a service outside this repository",
}

// ownPath is the import path, relative to the module, of the package a test exercises: the
// package itself, or the one an external test package (`x_test`) is the test of.
func ownPath(pass *analysis.Pass) string {
	return strings.TrimPrefix(strings.TrimSuffix(pass.Pkg.Path(), "_test"), tier.Module)
}

// pathOf is the Path of the functions of the package at the import path, if they carry Writes.
func pathOf(path string) (Path, bool) {
	switch {
	case tier.IsCore(path):
		return Module, true
	case strings.HasPrefix(path, tier.Module+"gen/"):
		if _, outside := Outside[strings.TrimPrefix(path, tier.Module)]; outside {
			return "", false
		}
		return API, true
	case path == harness:
		return Helper, true
	default:
		return "", false
	}
}

// exportWrites marks, in a package whose functions carry Writes, each function declared outside a
// test file that writes rows: directly, or through a function of its own package or another that
// writes. A helper of the harness writes whatever path its write takes.
func exportWrites(pass *analysis.Pass) {
	path, ok := pathOf(pass.Pkg.Path())
	if !ok {
		return
	}
	decls := map[*types.Func]*ast.FuncDecl{}
	for _, file := range pass.Files {
		if analysisx.InTestFile(pass, file.FileStart) {
			continue
		}
		for _, d := range file.Decls {
			if fd, isFunc := d.(*ast.FuncDecl); isFunc && fd.Body != nil {
				if obj, isObj := pass.TypesInfo.Defs[fd.Name].(*types.Func); isObj {
					decls[obj] = fd
				}
			}
		}
	}
	writes := map[*types.Func]bool{}
	for changed := true; changed; {
		changed = false
		for obj, fd := range decls {
			if !writes[obj] && bodyWrites(pass, path, fd.Body, writes) {
				writes[obj] = true
				changed = true
			}
		}
	}
	for obj := range writes {
		pass.ExportObjectFact(obj, &Writes{Path: path})
	}
}

// bodyWrites reports whether the body writes rows by the package's path, or calls a function that
// does: one of its own package already found to write, or one of another package that carries
// Writes of the same path (any path, for a helper of the harness).
func bodyWrites(pass *analysis.Pass, path Path, body *ast.BlockStmt, local map[*types.Func]bool) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		call, isCall := n.(*ast.CallExpr)
		if found || !isCall {
			return !found
		}
		if writesDirectly(pass, path, call) {
			found = true
			return false
		}
		callee := calleeOf(pass.TypesInfo, call)
		if callee == nil || callee.Pkg() == nil {
			return true
		}
		if callee.Pkg() == pass.Pkg {
			found = local[callee]
			return !found
		}
		var w Writes
		found = pass.ImportObjectFact(callee, &w) && (path == Helper || w.Path == path)
		return !found
	})
	return found
}

// writesDirectly reports whether the call writes rows by the package's path: an ent write in the
// domain, the use case tier or the harness, a request other than a GET in a generated client.
func writesDirectly(pass *analysis.Pass, path Path, call *ast.CallExpr) bool {
	if path == API {
		return mutatingRequest(pass.TypesInfo, call)
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return ok && (startsEntWrite(pass.TypesInfo, sel) || stepsEntWrite(pass.TypesInfo, sel))
}

// mutatingRequest reports whether the call builds an ogen request (`ht.NewRequest(ctx, method, u)`)
// whose method is not GET or HEAD.
func mutatingRequest(info *types.Info, call *ast.CallExpr) bool {
	fn := calleeOf(info, call)
	if fn == nil || fn.Name() != "NewRequest" || len(call.Args) < 2 {
		return false
	}
	tv, ok := info.Types[call.Args[1]]
	if !ok || tv.Value == nil || tv.Value.Kind() != constant.String {
		return false
	}
	method := constant.StringVal(tv.Value)
	return method != "GET" && method != "HEAD"
}

// calleeOf is the function a call names statically (its generic origin), or nil for a call of a
// function value, a conversion or a builtin.
func calleeOf(info *types.Info, call *ast.CallExpr) *types.Func {
	fun := ast.Unparen(call.Fun)
	switch f := fun.(type) {
	case *ast.IndexExpr:
		fun = f.X
	case *ast.IndexListExpr:
		fun = f.X
	}
	var id *ast.Ident
	switch f := fun.(type) {
	case *ast.Ident:
		id = f
	case *ast.SelectorExpr:
		id = f.Sel
	default:
		return nil
	}
	fn, ok := info.Uses[id].(*types.Func)
	if !ok {
		return nil
	}
	return fn.Origin()
}
