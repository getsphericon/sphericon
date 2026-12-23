// Package weakassert enforces rule 11 of docs/standards/review-rules.md and the "Tests select the
// entities they expect" bullet of CODING_STANDARDS.md where a test settles for less than the exact
// figure: a testify `assert` or `require` bound (`Greater`, `GreaterOrEqual`, `Less`, `LessOrEqual`
// and their `f` forms) whose operand is a count or a total, or an `Equal` (`EqualValues`) whose
// expected or actual value is a difference of such quantities (`after - before`). A lower bound on a
// count proves that something happened, not what; a delta proves that a number moved, not which
// entity moved it. Both are what a test turns into when an exact figure over fixtures is loosened to
// make it pass.
//
// A bare `Error` (`Errorf`) is as weak: it passes on any failure, a broken fixture's too, so it does not
// say that the refusal under test is the one that came. `ErrorIs`, `ErrorAs`, `ErrorContains` and
// `EqualError` say which. Where no particular error is the fact, such as whatever a closed database
// answers, the same comment gives the reason.
//
// A quantity is a call, a selector or an identifier whose name has the word Count, Total or Len
// (`Count`, `res.TotalItems`, `sentCount`), or an identifier that a short variable declaration of the
// same file defines from one. A bound and a difference that are right, such as a limit read from the
// operation's own result, carry `// weak assert: <why a bound or a delta is the fact>` on the line
// above the statement, or trailing on it.
//
// What the ast-grep rule `no-go-quantity-assertions` already refuses is left to it: `len(...)`, the
// `QueuedCount` and `Count` of a query, and what a variable holding them is asserted against. This
// analyzer reads the names that rule cannot see by syntax alone, and the type of the assertion call.
// A fuzz target, which has no expected entity, is not read, as in that rule.
package weakassert

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/getsphericon/sphericon/tools/analyzers/analysisx"
	"github.com/getsphericon/sphericon/tools/analyzers/reason"
	"github.com/getsphericon/sphericon/tools/analyzers/rule"
)

const marker = "weak assert:"

const errorFix = "name the error: ErrorIs, ErrorAs or ErrorContains; " +
	"if any error is the fact under test, write `// " + marker + " <why>` on the line above"

const fix = "select the expected entities and assert their identity, or the exact figure the fixtures give; " +
	"if a bound or a delta is the fact under test, write `// " + marker + " <why>` on the line above"

// Analyzer reports a bound on a count, an equality on a difference of counts, or an assertion of any
// error, that gives no reason.
var Analyzer = &analysis.Analyzer{
	Name:     "weakassert",
	Doc:      "refuses a testify bound on a count or total, an Equal on a difference of them, and an Error that names no error, without a `weak assert:` reason comment",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

// bounds are the testify functions that compare by order, equals the ones that compare by value, and
// anyError the one that takes any error.
var (
	bounds   = map[string]bool{"Greater": true, "GreaterOrEqual": true, "Less": true, "LessOrEqual": true}
	equals   = map[string]bool{"Equal": true, "EqualValues": true}
	anyError = map[string]bool{"Error": true}
)

// quantityWords are the words of a name that make its value a quantity.
var quantityWords = map[string]bool{"count": true, "total": true, "len": true}

func run(pass *analysis.Pass) (any, error) {
	insp, err := analysisx.Inspector(pass)
	if err != nil {
		return nil, err
	}
	for fileCur, file := range analysisx.Files(insp) {
		if !analysisx.InTestFile(pass, file.FileStart) || ast.IsGenerated(file) {
			continue
		}
		defs := definitions(pass, fileCur)
		for cur := range fileCur.Preorder((*ast.CallExpr)(nil)) {
			call, isNode := cur.Node().(*ast.CallExpr)
			if !isNode {
				continue
			}
			message, remedy := weakness(pass, defs, call), fix
			if name, ok := testifyFunc(pass.TypesInfo, call); ok && anyError[strings.TrimSuffix(name, "f")] {
				message, remedy = "a test asserts "+name+", which any failure passes", errorFix
			}
			if message == "" || inFuzz(cur) || reason.Given(pass.Fset, cur, marker) {
				continue
			}
			rule.Report(pass, call.Pos(), 11, message, remedy)
		}
	}
	return nil, nil
}

// weakness words what is weak in the assertion call, or is empty when the call asserts nothing weak.
func weakness(pass *analysis.Pass, defs map[types.Object]ast.Expr, call *ast.CallExpr) string {
	name, ok := testifyFunc(pass.TypesInfo, call)
	if !ok || len(call.Args) < 3 {
		return ""
	}
	values := call.Args[1:3]
	q := quantities{info: pass.TypesInfo, defs: defs}
	for _, v := range values {
		switch {
		case q.isDifference(v):
			return "a test asserts " + name + " on a difference of quantities, which cannot say which entity changed"
		case bounds[strings.TrimSuffix(name, "f")] && q.isQuantity(v):
			return "a test asserts a bound (" + name + ") on a count or a total, which cannot say which entities it counted"
		}
	}
	return ""
}

// testifyFunc is the name of the testify assert or require function that the call names, if it is
// one of those this analyzer reads.
func testifyFunc(info *types.Info, call *ast.CallExpr) (string, bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	fn, ok := info.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Pkg() == nil {
		return "", false
	}
	switch fn.Pkg().Path() {
	case "github.com/stretchr/testify/assert", "github.com/stretchr/testify/require":
	default:
		return "", false
	}
	base := strings.TrimSuffix(fn.Name(), "f")
	if !bounds[base] && !equals[base] && !anyError[base] {
		return "", false
	}
	return fn.Name(), true
}

// quantities decides whether an expression is a count or a total.
type quantities struct {
	info *types.Info
	defs map[types.Object]ast.Expr
}

// isDifference reports whether e is a subtraction of which an operand is a quantity.
func (q quantities) isDifference(e ast.Expr) bool {
	b, ok := ast.Unparen(unconvert(q.info, e)).(*ast.BinaryExpr)
	return ok && b.Op == token.SUB && (q.isQuantity(b.X) || q.isQuantity(b.Y))
}

// isQuantity reports whether e is named like a count or a total, or is a variable defined from one.
func (q quantities) isQuantity(e ast.Expr) bool {
	e = ast.Unparen(unconvert(q.info, e))
	switch x := e.(type) {
	case *ast.CallExpr:
		return named(x.Fun)
	case *ast.SelectorExpr:
		return isQuantityName(x.Sel.Name)
	case *ast.Ident:
		if isQuantityName(x.Name) {
			return true
		}
		if rhs, ok := q.defs[q.info.Uses[x]]; ok {
			return named(rhs) || q.isDifference(rhs)
		}
	}
	return false
}

// named reports whether e is a name, a field or a call of one that is a quantity's. `len` is not:
// ast-grep reads it.
func named(e ast.Expr) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.CallExpr:
		return named(x.Fun)
	case *ast.SelectorExpr:
		return isQuantityName(x.Sel.Name)
	case *ast.Ident:
		return x.Name != "len" && isQuantityName(x.Name)
	}
	return false
}

// unconvert strips conversions to a type (`int64(x)`), which keep the quantity.
func unconvert(info *types.Info, e ast.Expr) ast.Expr {
	for {
		call, ok := ast.Unparen(e).(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return e
		}
		if tv, isType := info.Types[call.Fun]; !isType || !tv.IsType() {
			return e
		}
		e = call.Args[0]
	}
}

// isQuantityName reports whether a camel-case name has the word Count, Total or Len.
func isQuantityName(name string) bool {
	for _, w := range words(name) {
		if quantityWords[w] {
			return true
		}
	}
	return false
}

// words splits a camel-case or snake-case name into lower-case words: `TotalItems` is total and
// items, `sentCount` is sent and count, `HTTPCount` is http and count.
func words(name string) []string {
	var out []string
	runes := []rune(name)
	start := 0
	emit := func(end int) {
		if end > start {
			out = append(out, strings.ToLower(string(runes[start:end])))
		}
	}
	for i, r := range runes {
		switch {
		case r == '_':
			emit(i)
			start = i + 1
		case i > start && unicode.IsUpper(r) && (!unicode.IsUpper(runes[i-1]) ||
			(i+1 < len(runes) && unicode.IsLower(runes[i+1]))):
			emit(i)
			start = i
		}
	}
	emit(len(runes))
	return out
}

// definitions maps each variable a short variable declaration of the file defines, one value to one
// name, to the value it is defined from.
func definitions(pass *analysis.Pass, fileCur inspector.Cursor) map[types.Object]ast.Expr {
	defs := map[types.Object]ast.Expr{}
	for cur := range fileCur.Preorder((*ast.AssignStmt)(nil)) {
		assign, isNode := cur.Node().(*ast.AssignStmt)
		if !isNode || assign.Tok != token.DEFINE || len(assign.Lhs) != len(assign.Rhs) {
			continue
		}
		for i, lhs := range assign.Lhs {
			if id, isIdent := lhs.(*ast.Ident); isIdent {
				if obj := pass.TypesInfo.Defs[id]; obj != nil {
					defs[obj] = assign.Rhs[i]
				}
			}
		}
	}
	return defs
}

// inFuzz reports whether the call stands inside the function a fuzz target passes to Fuzz.
func inFuzz(cur inspector.Cursor) bool {
	for c := range cur.Enclosing((*ast.CallExpr)(nil)) {
		call, isNode := c.Node().(*ast.CallExpr)
		if !isNode {
			continue
		}
		if sel, isSel := call.Fun.(*ast.SelectorExpr); isSel && sel.Sel.Name == "Fuzz" {
			return true
		}
	}
	return false
}
