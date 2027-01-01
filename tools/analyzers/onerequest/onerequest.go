// Package onerequest enforces "An API test is one request, then checks in the database" of
// CODING_STANDARDS.md: in a `_test.go` file of a handler in packages (below), a test, and each of its
// subtests, sends one request through a generated API client. A request before it prepares state, which
// is a fixture's work (rule 10 of REVIEW.md), and a request after it reads what the ent client reads.
//
// A request is a call of an operation of a generated client (a method of the `Client` or the `Invoker`
// of a package in testwrites.Servers), or of a function that sends one: a helper of the same package, or
// of the test harness, for which the analyzer exports a fact (Sends). So a request cannot hide in a
// helper.
//
// What is counted for a test is the most requests that one run of it sends:
//
//   - a subtest (`t.Run`) sends its own, after those its parent sends outside of subtests;
//   - a request in a loop outside of a subtest is sent more than once;
//   - of the branches of an `if`, a `switch` or a `select`, the one that sends most counts;
//   - a closure that a variable holds sends where it is called;
//   - the functions that are values of a table, one the package declares included, are alternatives, of which a case
//     calls one.
//
// A call through another function value or an interface other than the Invoker is not followed, nor is a request
// that a test builds by hand (net/http).
//
// Where the sequence is itself the rule under test (a second use of a link that is spent, a page that a
// write meets on its way), the comment of the test function says why: `// request sequence: <why>`.
package onerequest

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/getsphericon/sphericon/tools/analyzers/analysisx"
	"github.com/getsphericon/sphericon/tools/analyzers/reason"
	"github.com/getsphericon/sphericon/tools/analyzers/rule"
	"github.com/getsphericon/sphericon/tools/analyzers/testwrites"
	"github.com/getsphericon/sphericon/tools/analyzers/tier"
)

const marker = "request sequence:"

const fix = "start from fixture rows and read what the request changed through the ent client " +
	"(CODING_STANDARDS.md, \"An API test is one request\"); if the sequence is the rule under test, write `// " +
	marker + " <why>` in the comment of the test function"

// many is where counting stops: a test that sends two requests and one that sends nine are the same finding.
const many = 2

// harness is the import path of the test harness, whose helpers carry Sends.
const harness = tier.Module + "internal/testhelper"

// packages are the import paths of the handlers whose tests the analyzer reads. A handler joins the list in the
// change that gives its tests one request each.
var packages = []string{
	tier.Module + "internal/api/auth",
	tier.Module + "internal/api/collect",
	tier.Module + "internal/api/external",
	tier.Module + "internal/api/hooks",
	tier.Module + "internal/api/oauth",
	tier.Module + "internal/api/site",
	tier.Module + "internal/api/sources",
	tier.Module + "internal/api/staff",
	tier.Module + "internal/api/tracking",
}

// Sends marks a function that sends Requests requests, many at most, through a generated API client.
type Sends struct{ Requests int }

// AFact marks Sends as a fact.
func (*Sends) AFact() {}

func (s *Sends) String() string { return fmt.Sprintf("sends %d", s.Requests) }

// Analyzer reports an API test that sends more than one request and gives no reason.
var Analyzer = &analysis.Analyzer{
	Name:      "onerequest",
	Doc:       "refuses a second request in an API test or a subtest, one sent by a helper included, without a `request sequence:` reason comment",
	Requires:  []*analysis.Analyzer{inspect.Analyzer},
	FactTypes: []analysis.Fact{new(Sends)},
	Run:       run,
}

func run(pass *analysis.Pass) (any, error) {
	isHarness := pass.Pkg.Path() == harness
	if !isHarness && !slices.Contains(packages, strings.TrimSuffix(pass.Pkg.Path(), "_test")) {
		return nil, nil
	}
	c := &counter{pass: pass, bodies: bodies(pass), closures: closures(pass), tables: tables(pass), sent: map[ast.Node]requests{}}
	if isHarness {
		for fn, fd := range c.bodies {
			if own := c.body(fd.Body).own; own > 0 {
				pass.ExportObjectFact(fn, &Sends{Requests: min(own, many)})
			}
		}
		return nil, nil
	}
	insp, err := analysisx.Inspector(pass)
	if err != nil {
		return nil, err
	}
	for fileCur, file := range analysisx.Files(insp) {
		if !analysisx.InTestFile(pass, file.FileStart) || ast.IsGenerated(file) {
			continue
		}
		for cur := range fileCur.Preorder((*ast.FuncDecl)(nil)) {
			fd, isNode := cur.Node().(*ast.FuncDecl)
			if !isNode || fd.Recv != nil || fd.Body == nil || !strings.HasPrefix(fd.Name.Name, "Test") {
				continue
			}
			if c.body(fd.Body).most() < many || reason.Given(pass.Fset, cur, marker) {
				continue
			}
			rule.Report(pass, fd.Name.Pos(), 10, fd.Name.Name+" sends more than one request in one run", fix)
		}
	}
	return nil, nil
}

// bodies maps each function the package declares to its declaration.
func bodies(pass *analysis.Pass) map[*types.Func]*ast.FuncDecl {
	decls := map[*types.Func]*ast.FuncDecl{}
	for _, file := range pass.Files {
		for _, d := range file.Decls {
			if fd, isFunc := d.(*ast.FuncDecl); isFunc && fd.Body != nil {
				if fn, isObj := pass.TypesInfo.Defs[fd.Name].(*types.Func); isObj {
					decls[fn] = fd
				}
			}
		}
	}
	return decls
}

// counter counts the requests that code of one package sends.
type counter struct {
	pass     *analysis.Pass
	bodies   map[*types.Func]*ast.FuncDecl
	closures map[types.Object]*ast.FuncLit
	tables   map[types.Object]*ast.CompositeLit
	sent     map[ast.Node]requests
}

// requests is what one run of a piece of code sends: its own requests, those of the alternative it may take, and
// those of the subtest that sends most.
type requests struct{ own, alternative, subtest int }

// most is the most requests one run sends, its subtests included.
func (r requests) most() int { return r.own + r.alternative + r.subtest }

// body is what the body of a function sends; a recursive call adds nothing.
func (c *counter) body(body *ast.BlockStmt) requests {
	if r, known := c.sent[body]; known {
		return r
	}
	c.sent[body] = requests{}
	c.sent[body] = c.in(body)
	return c.sent[body]
}

// in counts the requests in the code under the roots, which run one after another.
func (c *counter) in(roots ...ast.Node) requests {
	var r requests
	for _, root := range roots {
		if root != nil {
			r = r.with(c.under(root))
		}
	}
	return r
}

func (c *counter) under(root ast.Node) requests {
	var r requests
	ast.Inspect(root, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.BlockStmt:
			r = r.with(c.statements(x.List))
			return false
		case *ast.ForStmt:
			r = r.with(c.in(x.Init)).with(c.in(x.Cond, x.Post, x.Body).repeated())
			return false
		case *ast.RangeStmt:
			r = r.with(c.in(x.X)).with(c.in(x.Body).repeated())
			return false
		case *ast.IfStmt:
			r = r.with(c.in(x.Init, x.Cond)).with(c.in(x.Body).or(c.in(x.Else)))
			return false
		case *ast.SwitchStmt:
			r = r.with(c.in(x.Init, x.Tag)).with(c.branches(x.Body))
			return false
		case *ast.TypeSwitchStmt:
			r = r.with(c.in(x.Init, x.Assign)).with(c.branches(x.Body))
			return false
		case *ast.SelectStmt:
			r = r.with(c.branches(x.Body))
			return false
		case *ast.CompositeLit:
			r = r.with(c.choice(x))
			return false
		case *ast.Ident:
			if table, declared := c.tables[c.pass.TypesInfo.Uses[x]]; declared {
				r = r.with(c.choice(table))
			}
		case *ast.AssignStmt:
			// A closure that a variable holds sends where it is called.
			return len(x.Rhs) != 1 || !isFunc(x.Rhs[0])
		case *ast.ValueSpec:
			return len(x.Values) != 1 || !isFunc(x.Values[0])
		case *ast.CallExpr:
			if body, ok := c.subtest(x); ok {
				r.subtest = max(r.subtest, c.body(body).most())
				return false
			}
			r = r.with(c.byCall(x))
		}
		return true
	})
	return r
}

// statements counts a list of statements. After an if whose body ends in a return, the rest of the list runs
// only when that body does not, so the two are branches.
func (c *counter) statements(list []ast.Stmt) requests {
	var r requests
	for i, stmt := range list {
		if x, isIf := stmt.(*ast.IfStmt); isIf && x.Else == nil && returns(x.Body) {
			return r.with(c.in(x.Init, x.Cond)).with(c.in(x.Body).or(c.statements(list[i+1:])))
		}
		r = r.with(c.in(stmt))
	}
	return r
}

// returns reports whether the block ends in a return.
func returns(block *ast.BlockStmt) bool {
	if len(block.List) == 0 {
		return false
	}
	_, ok := block.List[len(block.List)-1].(*ast.ReturnStmt)
	return ok
}

// branches is what the clause of a switch or a select that sends most sends.
func (c *counter) branches(body *ast.BlockStmt) requests {
	var r requests
	for _, clause := range body.List {
		r = r.or(c.in(clause))
	}
	return r
}

// with adds code that runs beside the rest.
func (r requests) with(other requests) requests {
	return requests{
		own:         r.own + other.own,
		alternative: max(r.alternative, other.alternative),
		subtest:     max(r.subtest, other.subtest),
	}
}

// or is what runs when one of two branches does.
func (r requests) or(other requests) requests {
	return requests{
		own:         max(r.own, other.own),
		alternative: max(r.alternative, other.alternative),
		subtest:     max(r.subtest, other.subtest),
	}
}

// repeated is what the body of a loop sends: its own requests are repeated, while its subtests are runs of
// their own.
func (r requests) repeated() requests {
	r.own *= many
	return r
}

// choice counts a composite literal: a function among its values is an alternative, and everything else in it
// runs where it stands.
func (c *counter) choice(lit *ast.CompositeLit) requests {
	var r requests
	ast.Inspect(lit, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit:
			r.alternative = max(r.alternative, c.body(x.Body).most())
			return false
		case *ast.CallExpr:
			r = r.with(c.byCall(x))
		}
		return true
	})
	return r
}

// subtest is the body of the function that the call passes to testing.T.Run.
func (c *counter) subtest(call *ast.CallExpr) (*ast.BlockStmt, bool) {
	fn := callee(c.pass.TypesInfo, call)
	if fn == nil || fn.Name() != "Run" || fn.Pkg() == nil || fn.Pkg().Path() != "testing" || len(call.Args) != 2 {
		return nil, false
	}
	switch x := call.Args[1].(type) {
	case *ast.FuncLit:
		return x.Body, true
	case *ast.Ident:
		if lit, held := c.closures[c.pass.TypesInfo.Uses[x]]; held {
			return lit.Body, true
		}
	}
	return nil, false
}

// byCall is what the call itself sends: one request for an operation of a client or a helper of the harness
// that sends, and what its body sends for a function of the package or a closure that a variable holds.
func (c *counter) byCall(call *ast.CallExpr) requests {
	if id, isIdent := call.Fun.(*ast.Ident); isIdent {
		if lit, held := c.closures[c.pass.TypesInfo.Uses[id]]; held {
			return c.body(lit.Body)
		}
	}
	fn := callee(c.pass.TypesInfo, call)
	if fn == nil || fn.Pkg() == nil {
		return requests{}
	}
	if fd, own := c.bodies[fn]; own {
		return c.body(fd.Body)
	}
	if isOperation(fn) {
		return requests{own: 1}
	}
	var sends Sends
	if fn.Pkg().Path() == harness && c.pass.ImportObjectFact(fn, &sends) {
		return requests{own: sends.Requests}
	}
	return requests{}
}

// closures maps each variable that a statement gives one function literal to that literal.
func closures(pass *analysis.Pass) map[types.Object]*ast.FuncLit {
	held := map[types.Object]*ast.FuncLit{}
	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			var name, value ast.Expr
			switch x := n.(type) {
			case *ast.AssignStmt:
				if len(x.Lhs) == 1 && len(x.Rhs) == 1 {
					name, value = x.Lhs[0], x.Rhs[0]
				}
			case *ast.ValueSpec:
				if len(x.Names) == 1 && len(x.Values) == 1 {
					name, value = x.Names[0], x.Values[0]
				}
			}
			id, isIdent := name.(*ast.Ident)
			lit, isLit := value.(*ast.FuncLit)
			if isIdent && isLit {
				held[pass.TypesInfo.ObjectOf(id)] = lit
			}
			return true
		})
	}
	return held
}

// tables maps each variable that the package declares as one composite literal to that literal.
func tables(pass *analysis.Pass) map[types.Object]*ast.CompositeLit {
	declared := map[types.Object]*ast.CompositeLit{}
	for _, file := range pass.Files {
		for _, d := range file.Decls {
			decl, isDecl := d.(*ast.GenDecl)
			if !isDecl {
				continue
			}
			for _, spec := range decl.Specs {
				value, isValue := spec.(*ast.ValueSpec)
				if !isValue || len(value.Names) != 1 || len(value.Values) != 1 {
					continue
				}
				if lit, isLit := value.Values[0].(*ast.CompositeLit); isLit {
					declared[pass.TypesInfo.Defs[value.Names[0]]] = lit
				}
			}
		}
	}
	return declared
}

// isFunc reports whether e is a function literal.
func isFunc(e ast.Expr) bool {
	_, ok := e.(*ast.FuncLit)
	return ok
}

// isOperation reports whether fn is an operation of a generated API client: an exported method of its Client
// or its Invoker that takes a context.
func isOperation(fn *types.Func) bool {
	path := fn.Pkg().Path()
	if _, served := testwrites.Servers[strings.TrimPrefix(path, tier.Module)]; !served || !fn.Exported() {
		return false
	}
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Recv() == nil || sig.Params().Len() == 0 {
		return false
	}
	recv := analysisx.Deref(sig.Recv().Type())
	return slices.ContainsFunc([]string{"Client", "Invoker"}, func(name string) bool { return analysisx.IsNamed(recv, path, name) }) &&
		analysisx.IsNamed(sig.Params().At(0).Type(), "context", "Context")
}

// callee is the function a call names statically (its generic origin), or nil.
func callee(info *types.Info, call *ast.CallExpr) *types.Func {
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok {
		return nil
	}
	return fn.Origin()
}
