// Package callshape checks the call contract of an operation (review rule 5): the use case tier's
// (ADR 0104) and the domain tier's (ADR 0167), which share their rules. The use case tier adds its
// own: it exports role constructors and the methods of those roles (ADR 0338).
// The forbidigo linter (.golangci.yml) checks wall-clock reads, and nowriter checks writes to an io.Writer.
package callshape

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/getsphericon/sphericon/tools/analyzers/analysisx"
	"github.com/getsphericon/sphericon/tools/analyzers/entx"
	"github.com/getsphericon/sphericon/tools/analyzers/rule"
	"github.com/getsphericon/sphericon/tools/analyzers/tier"
)

// Analyzer reports a use case or domain package that breaks the call contract.
var Analyzer = &analysis.Analyzer{
	Name: "callshape",
	Doc:  "checks the call contract of a use case or domain package (ADR 0104, ADR 0167)",
	Run:  run,
}

// checker checks one package of the use case tier or the domain tier, whose ADR its findings name.
type checker struct {
	pass    *analysis.Pass
	useCase bool
	adr     string
}

func run(pass *analysis.Pass) (any, error) {
	c := &checker{pass: pass}
	path := pass.Pkg.Path()
	switch {
	case tier.IsUseCase(path):
		c.useCase, c.adr = true, "ADR 0104"
	case tier.IsDomain(path):
		c.adr = "ADR 0167"
	default:
		return nil, nil
	}
	for _, file := range pass.Files {
		if analysisx.InTestFile(c.pass, file.Pos()) {
			continue
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok {
				c.checkFunc(fn)
			}
		}
	}
	if !c.useCase {
		c.checkConstructors()
	}
	return nil, nil
}

func (c *checker) checkFunc(fn *ast.FuncDecl) {
	if !fn.Name.IsExported() {
		return
	}
	obj, ok := c.pass.TypesInfo.Defs[fn.Name].(*types.Func)
	if !ok {
		return
	}
	sig := obj.Signature()
	name := fn.Name.Name
	if sig.Recv() == nil {
		c.checkPackageFunc(fn, sig)
		return
	}
	recv := receiverName(sig.Recv().Type())
	if !ast.IsExported(recv) {
		return
	}
	if !c.useCase {
		if analysisx.TakesContext(sig) {
			c.checkResults(fn, sig)
			c.checkParams(fn, sig)
		}
		return
	}
	c.checkResults(fn, sig)
	if !c.hasRoleConstructor(recv) {
		if analysisx.TakesContext(sig) {
			c.report(fn, name+" is a method of "+recv+", an exported type with no role constructor",
				"build the role with New"+recv+" or move the operation to a role with a constructor")
		}
		return
	}
	if sig.Results().Len() > 0 {
		result := sig.Results().At(0).Type()
		role := receiverName(result)
		if c.returnsRolePointer(result, role) && c.hasRoleConstructor(role) {
			c.report(fn, name+" returns *"+role+", a builder",
				"make what it sets a parameter of the role constructor")
			return
		}
	}
	c.checkParams(fn, sig)
}

// checkPackageFunc refuses an exported function that takes a context; a use case package exports
// only role constructors.
func (c *checker) checkPackageFunc(fn *ast.FuncDecl, sig *types.Signature) {
	name := fn.Name.Name
	if isConstructor(name) && takesOptions(sig) {
		c.report(fn, name+" takes functional options",
			"make each dependency a parameter of "+name+"; the wiring passes every one, a test passes its fake")
	}
	if !c.useCase {
		if !isConstructor(name) && analysisx.TakesContext(sig) {
			c.report(fn, name+" is an exported function that takes a context",
				"make the operation a method of a type its constructor New… builds from the dependencies")
		}
		return
	}
	if !isConstructor(name) {
		c.report(fn, name+" is an exported function of a use case package",
			"make the operation a method of a role, a dependency a constructor parameter, and move a helper to the domain module or the driver that needs it")
		return
	}
	role := strings.TrimPrefix(name, "New")
	if name == "New" {
		role = "UseCase"
	}
	if !c.returnsRole(sig, role) {
		c.report(fn, name+" returns something other than *"+role+" alone",
			"return the role alone; the wiring builds and checks a dependency that can fail and hands it in")
	}
}

// checkParams refuses more than two arguments after ctx and the scope, and the time or the clock as
// an argument.
func (c *checker) checkParams(fn *ast.FuncDecl, sig *types.Signature) {
	params := sig.Params()
	name := fn.Name.Name
	rest := 0
	for i := range params.Len() {
		p := params.At(i)
		switch {
		case i == 0 && analysisx.IsNamed(p.Type(), "context", "Context"):
			continue
		case i <= 1 && isScope(p.Type()):
			continue
		}
		rest++
		switch {
		case isClient(p.Type()):
			c.report(fn, name+" takes a client ("+types.TypeString(p.Type(), (*types.Package).Name)+")",
				"take the client as a parameter of the constructor, which the wiring feeds")
		case p.Name() == "now" && analysisx.IsNamed(p.Type(), "time", "Time"):
			c.report(fn, name+" takes now",
				"read the clock the wiring gives to New (app.Clock)")
		case isClock(p.Type()):
			c.report(fn, name+" takes a clock",
				"take the clock as a parameter of New, fed from app.Clock")
		}
	}
	if rest > 2 {
		c.report(fn, fmt.Sprintf("%s takes %d arguments after ctx and the scope", name, rest),
			"keep at most two required arguments and put the rest, and every optional one, into a typed "+name+"Input")
	}
}

// checkConstructors refuses an exported type with operations (exported methods that take a context)
// that no New or New<Type> builds as *Type alone: the constructor takes every dependency and the
// clock, and the wiring builds and checks what can fail before it hands it in. This check is for
// the domain tier; use case constructors are checked by name in checkPackageFunc.
func (c *checker) checkConstructors() {
	scope := c.pass.Pkg.Scope()
	for _, name := range scope.Names() {
		tn, ok := scope.Lookup(name).(*types.TypeName)
		if !ok || !tn.Exported() || tn.IsAlias() || analysisx.InTestFile(c.pass, tn.Pos()) || !hasOperations(tn.Type()) {
			continue
		}
		var returnsMore *types.Func
		returnsAlone := false
		for _, ctor := range []string{"New", "New" + name} {
			f, ok := scope.Lookup(ctor).(*types.Func)
			if !ok {
				continue
			}
			res := f.Signature().Results()
			switch {
			case res.Len() == 1 && isPtrTo(res.At(0).Type(), tn):
				returnsAlone = true
			case res.Len() > 1 && isPtrTo(res.At(0).Type(), tn):
				returnsMore = f
			}
		}
		switch {
		case returnsAlone:
		case returnsMore != nil:
			c.add(returnsMore.Pos(), returnsMore.Name()+" returns more than *"+name,
				"return *"+name+" alone; the wiring builds and checks a dependency that can fail and hands it in")
		default:
			c.add(tn.Pos(), name+" has operations but no constructor New or New"+name+" that returns *"+name,
				"add the constructor, taking every dependency and the clock")
		}
	}
}

// hasOperations holds for a type whose pointer has an exported method that takes a context.
func hasOperations(t types.Type) bool { return hasContextMethod(types.NewPointer(t), true) }

// isPtrTo holds for *T, T being the named type tn.
func isPtrTo(t types.Type, tn *types.TypeName) bool {
	ptr, ok := t.(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := ptr.Elem().(*types.Named)
	return ok && named.Obj() == tn
}

// takesOptions holds for a variadic last parameter of a function type: functional options.
func takesOptions(sig *types.Signature) bool {
	if !sig.Variadic() {
		return false
	}
	last, ok := sig.Params().At(sig.Params().Len() - 1).Type().(*types.Slice)
	if !ok {
		return false
	}
	_, isFunc := last.Elem().Underlying().(*types.Signature)
	return isFunc
}

// isConstructor holds for New and New<Name>: a constructor, not an operation.
func isConstructor(name string) bool {
	rest, ok := strings.CutPrefix(name, "New")
	return ok && (rest == "" || ast.IsExported(rest))
}

// isScope holds for *scoped.Scoped, *scoped.WorkspaceLocked (the scope that stands for the Workspace
// lock), *scoped.DestinationLocked (the one that stands for the Destination locks), *scoped.Unscoped
// (access across Workspaces, ADR 0242) and *ent.Client.
func isScope(t types.Type) bool {
	ptr, ok := t.(*types.Pointer)
	return ok && (analysisx.IsNamed(ptr.Elem(), entx.Path, "Client") ||
		slices.ContainsFunc([]string{"Scoped", "WorkspaceLocked", "DestinationLocked", "Unscoped"},
			func(name string) bool { return analysisx.IsNamed(ptr.Elem(), entx.ScopedPath, name) }))
}

// isClient holds for a dependency that does I/O: a type with a method that takes a context, an
// *http.Client, or an *ent.Client outside the scope's slot. What makes it a client is what it can do,
// not the package that declares it, so a value such as an Actor or a message is an argument. A type
// of the generated ent package is an entity or a scope: an entity carries the raw client, but a write
// through it is rule 18's (entityupdate).
func isClient(t types.Type) bool {
	elem := analysisx.Deref(t)
	if analysisx.IsNamed(elem, "net/http", "Client") || analysisx.IsNamed(elem, entx.Path, "Client") {
		return true
	}
	if _, ok := entx.Named(elem); ok {
		return false
	}
	// The method set of *T holds T's methods too, so a value type is asked through its pointer.
	if _, isPtr := t.(*types.Pointer); !isPtr && !types.IsInterface(t) {
		t = types.NewPointer(t)
	}
	return hasContextMethod(t, false)
}

// hasContextMethod holds for a type with a method that takes a context, an exported one if exported.
func hasContextMethod(t types.Type, exported bool) bool {
	for m := range types.NewMethodSet(t).Methods() {
		if sig, ok := m.Type().(*types.Signature); ok && (!exported || m.Obj().Exported()) && analysisx.TakesContext(sig) {
			return true
		}
	}
	return false
}

// isClock holds for func() time.Time.
func isClock(t types.Type) bool {
	sig, ok := t.Underlying().(*types.Signature)
	return ok && sig.Params().Len() == 0 && sig.Results().Len() == 1 && analysisx.IsNamed(sig.Results().At(0).Type(), "time", "Time")
}

// checkResults refuses a tuple, a second result other than error, named results and a []error.
func (c *checker) checkResults(fn *ast.FuncDecl, sig *types.Signature) {
	res := sig.Results()
	name := fn.Name.Name
	const fix = "return one value, or put two or more into a named result struct"
	switch {
	case res.Len() > 2:
		c.report(fn, fmt.Sprintf("%s returns %d values", name, res.Len()), fix)
	case res.Len() == 2 && !isError(res.At(1).Type()):
		c.report(fn, name+" returns a second value that is not error", fix)
	case res.Len() > 0 && res.At(0).Name() != "":
		c.report(fn, name+" has named results", "drop the names; "+fix)
	}
	for v := range res.Variables() {
		if s, ok := v.Type().(*types.Slice); ok && isError(s.Elem()) {
			c.report(fn, name+" returns []error",
				"return what became of each item as batch.Result (internal/kernel/batch)")
		}
	}
}

func isError(t types.Type) bool {
	return types.Identical(t, types.Universe.Lookup("error").Type())
}

func (c *checker) report(fn *ast.FuncDecl, what, fix string) {
	c.add(fn.Name.Pos(), what, fix)
}

func (c *checker) add(pos token.Pos, what, fix string) {
	rule.Report(c.pass, pos, 5, what, fix+" ("+c.adr+")")
}

// hasRoleConstructor holds when a use case role has a constructor that returns its pointer alone.
func (c *checker) hasRoleConstructor(role string) bool {
	return c.roleConstructorReturns("New"+role, role) ||
		(role == "UseCase" && c.roleConstructorReturns("New", role))
}

func (c *checker) roleConstructorReturns(name, role string) bool {
	fn, ok := c.pass.Pkg.Scope().Lookup(name).(*types.Func)
	return ok && !analysisx.InTestFile(c.pass, fn.Pos()) && c.returnsRole(fn.Signature(), role)
}

func (c *checker) returnsRole(sig *types.Signature, role string) bool {
	res := sig.Results()
	return res.Len() == 1 && c.returnsRolePointer(res.At(0).Type(), role)
}

func (c *checker) returnsRolePointer(t types.Type, role string) bool {
	tn, ok := c.pass.Pkg.Scope().Lookup(role).(*types.TypeName)
	return ok && isPtrTo(t, tn)
}

func receiverName(t types.Type) string {
	if named, ok := analysisx.Deref(t).(*types.Named); ok {
		return named.Obj().Name()
	}
	return ""
}
