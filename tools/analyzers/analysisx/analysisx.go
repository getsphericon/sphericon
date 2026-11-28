// Package analysisx holds the plumbing the analyzers of this module share: the result of an analyzer
// a pass requires, the files and the enclosing nodes of the inspector's cursors, whether a node stands
// in a test file, and the questions they ask of a type or a call (is it this named type, does it take
// a context, does it call this function).
package analysisx

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"iter"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

// Result is the result of the analyzer a, which the analyzer of the pass requires. A missing one is
// an error: without it the package would pass unread.
func Result[T any](pass *analysis.Pass, a *analysis.Analyzer) (T, error) {
	r, ok := pass.ResultOf[a].(T)
	if !ok {
		return r, fmt.Errorf("no result of %s for %s", a.Name, pass.Pkg.Path())
	}
	return r, nil
}

// Inspector is the result of inspect.Analyzer, which the analyzer of the pass requires.
func Inspector(pass *analysis.Pass) (*inspector.Inspector, error) {
	return Result[*inspector.Inspector](pass, inspect.Analyzer)
}

// Files yields each file of the inspector with its cursor, whose Preorder walks that file alone.
func Files(insp *inspector.Inspector) iter.Seq2[inspector.Cursor, *ast.File] {
	return func(yield func(inspector.Cursor, *ast.File) bool) {
		for cur := range insp.Root().Children() {
			if file, ok := cur.Node().(*ast.File); ok && !yield(cur, file) {
				return
			}
		}
	}
}

// Enclosing is the innermost node of type N around cur, cur itself included. N may be an interface
// (ast.Stmt), which the type filter of Cursor.Enclosing does not take.
func Enclosing[N ast.Node](cur inspector.Cursor) (N, bool) {
	for c := range cur.Enclosing() {
		if n, ok := c.Node().(N); ok {
			return n, true
		}
	}
	var zero N
	return zero, false
}

// Deref is the type a pointer points to, or t itself.
func Deref(t types.Type) types.Type {
	if p, ok := t.(*types.Pointer); ok {
		return p.Elem()
	}
	return t
}

// InTestFile reports whether pos stands in a `_test.go` file.
func InTestFile(pass *analysis.Pass, pos token.Pos) bool {
	return strings.HasSuffix(pass.Fset.File(pos).Name(), "_test.go")
}

// SkippedFiles tells whether a position stands in a test file or a generated one, the files an
// analyzer of product code does not read. Each file of the pass is classified once.
func SkippedFiles(pass *analysis.Pass) func(token.Pos) bool {
	skipped := make(map[*token.File]bool, len(pass.Files))
	for _, f := range pass.Files {
		tf := pass.Fset.File(f.FileStart)
		skipped[tf] = strings.HasSuffix(tf.Name(), "_test.go") || ast.IsGenerated(f)
	}
	return func(pos token.Pos) bool { return skipped[pass.Fset.File(pos)] }
}

// IsNamed reports whether t, under any alias, is the named type name of the package at path.
func IsNamed(t types.Type, path, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == path && obj.Name() == name
}

// TakesContext reports whether a parameter of sig is a context.Context: what makes a function of
// the core an operation.
func TakesContext(sig *types.Signature) bool {
	for v := range sig.Params().Variables() {
		if IsNamed(v.Type(), "context", "Context") {
			return true
		}
	}
	return false
}

// IsFunc reports whether obj is the function or method name of the package at path.
func IsFunc(obj types.Object, path, name string) bool {
	f, ok := obj.(*types.Func)
	return ok && f.Pkg() != nil && f.Pkg().Path() == path && f.Name() == name
}

// Calls reports whether call calls the function or method name of the package at path, a generic
// one through any instance.
func Calls(info *types.Info, call *ast.CallExpr, path, name string) bool {
	return IsFunc(typeutil.Callee(info, call), path, name)
}
