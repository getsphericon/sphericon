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
//   - a closure that a variable holds sends where it is called;
//   - the functions that are values of a table are alternatives, of which a case calls one.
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
var packages = []string{tier.Module + "internal/api/site"}

// Sends marks a function that sends a request through a generated API client.
type Sends struct{}

// AFact marks Sends as a fact.
func (*Sends) AFact() {}

func (*Sends) String() string { return "sends a request" }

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
	c := &counter{pass: pass, bodies: bodies(pass), closures: closures(pass), sent: map[ast.Node]requests{}}
	if isHarness {
		for fn, fd := range c.bodies {
			if c.body(fd.Body).own > 0 {
				pass.ExportObjectFact(fn, &Sends{})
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
			rule.Report(pass, fd.Name.Pos(), 10, fmt.Sprintf("%s sends more than one request in one run", fd.Name.Name), fix)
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

// in counts the requests in the code under root.
func (c *counter) in(root ast.Node) requests {
	var r requests
	ast.Inspect(root, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ForStmt:
			r.loop(c.in(x.Body))
			return false
		case *ast.RangeStmt:
			r.add(c.in(x.X))
			r.loop(c.in(x.Body))
			return false
		case *ast.CompositeLit:
			r.add(c.choice(x))
			return false
		case *ast.AssignStmt:
			// A closure that a variable holds sends where it is called.
			return len(x.Rhs) != 1 || !isFunc(x.Rhs[0])
		case *ast.CallExpr:
			if body, ok := c.subtest(x); ok {
				r.subtest = max(r.subtest, c.body(body).most())
				return false
			}
			r.add(c.byCall(x))
		}
		return true
	})
	return r
}

// add adds code that runs once beside the rest.
func (r *requests) add(other requests) {
	r.own += other.own
	r.alternative = max(r.alternative, other.alternative)
	r.subtest = max(r.subtest, other.subtest)
}

// loop adds what the body of a loop sends: its own requests are repeated, while its subtests are runs of
// their own.
func (r *requests) loop(body requests) {
	body.own *= many
	r.add(body)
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
			r.add(c.byCall(x))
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
	if isOperation(fn) || (fn.Pkg().Path() == harness && c.pass.ImportObjectFact(fn, new(Sends))) {
		return requests{own: 1}
	}
	return requests{}
}

// closures maps each variable that a statement gives one function literal to that literal.
func closures(pass *analysis.Pass) map[types.Object]*ast.FuncLit {
	held := map[types.Object]*ast.FuncLit{}
	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			assign, ok := n.(*ast.AssignStmt)
			if !ok || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
				return true
			}
			id, isIdent := assign.Lhs[0].(*ast.Ident)
			lit, isLit := assign.Rhs[0].(*ast.FuncLit)
			if isIdent && isLit {
				held[pass.TypesInfo.ObjectOf(id)] = lit
			}
			return true
		})
	}
	return held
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
