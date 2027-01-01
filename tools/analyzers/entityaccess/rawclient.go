package entityaccess

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/ast/inspector"

	"github.com/getsphericon/sphericon/tools/analyzers/entx"
	"github.com/getsphericon/sphericon/tools/analyzers/rule"
)

// rawClientRule is the number of the rule the raw client's refusal enforces: a Workspace's data is
// reached only through its scope (ADR 0017, ADR 0242).
const rawClientRule = 18

// rawClient refuses a selector of a Workspace-owned entity on an *ent.Client or an *ent.Tx (ADR 0242):
// the entity is reached through the *scoped.Scoped of its Workspace, or, where no Workspace is known,
// through a *scoped.Unscoped. Which entities are Workspace-owned is the manifest of kinds (`ent.Kinds`),
// read through entx, so a new entity is covered with nothing to declare. Every file is read, test
// files included, and every package of the module but the generated ones, ent and the scoped client.
//
// A *scoped.Unscoped has the entity clients as fields of its own and does not embed or return the
// *ent.Client, so `u.Contact` passes and the raw client is out of its reach.
func (c checker) rawClient(insp *inspector.Inspector) {
	if entx.Declares(c.path) {
		return
	}
	for sel := range inspector.All[*ast.SelectorExpr](insp) {
		holder, entPkg, ok := c.rawHolder(sel)
		if !ok || !entx.OwnedEntities(c.pass, entPkg)[sel.Sel.Name] {
			continue
		}
		rule.Report(c.pass, sel.Sel.Pos(), rawClientRule,
			sel.Sel.Name+" is Workspace-owned and *ent."+holder+" reaches it past the scope of every Workspace (ADR 0242)",
			"take the *scoped.Scoped of the Workspace, or a *scoped.Unscoped where the code has no Workspace up front, and select "+sel.Sel.Name+" on it")
	}
}

// rawHolder returns the name (Client or Tx) of the raw ent type a field selector selects from, and
// the package that declares it. A selector on a *scoped.Unscoped (`u.Contact`) is a field of its own,
// not the client's.
func (c checker) rawHolder(sel *ast.SelectorExpr) (string, *types.Package, bool) {
	s := c.pass.TypesInfo.Selections[sel]
	if s == nil || s.Kind() != types.FieldVal {
		return "", nil, false
	}
	named, ok := entx.Named(s.Recv())
	if !ok || (named.Obj().Name() != "Client" && named.Obj().Name() != "Tx") {
		return "", nil, false
	}
	return named.Obj().Name(), named.Obj().Pkg(), true
}
