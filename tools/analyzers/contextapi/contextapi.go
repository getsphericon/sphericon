// Package contextapi checks that the API of a domain package names no entity of a higher context
// (ADR 0102, ADR 0194, review rule 5).
//
// A domain package depends on its own context and the ones below it; the order of the contexts is
// the one of `layers` in easement.yml, which tools/analyzers/tier holds to it. A type is no weaker
// than an import: an exported function, method, field, interface method, variable or type of a
// domain package whose signature or shape names an `ent` type of an entity that a higher context
// owns makes that context's rows part of this one's API, so a change to its columns reaches the
// lower module. Which entity belongs to which context is the ownership map of entityaccess (the
// context of the package that owns its table), and which type belongs to which entity is the
// manifest of roles of the ent package (entx), so this analyzer keeps no list of its own. An entity
// owned outside the domain (the infrastructure's) and the Workspace, the tenant root every tier may
// read, never make a finding.
//
// Test files and generated files are not read, and neither is what is unexported: it is no API.
package contextapi

import (
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/getsphericon/sphericon/tools/analyzers/analysisx"
	"github.com/getsphericon/sphericon/tools/analyzers/entityaccess"
	"github.com/getsphericon/sphericon/tools/analyzers/entx"
	"github.com/getsphericon/sphericon/tools/analyzers/rule"
	"github.com/getsphericon/sphericon/tools/analyzers/tier"
)

// Analyzer reports an exported name of a domain package that names an ent entity of a higher context.
var Analyzer = &analysis.Analyzer{
	Name: "contextapi",
	Doc:  "refuses a domain package whose API names an ent entity owned by a higher context (ADR 0194)",
	Run:  run,
}

const fix = "take the neutral values the module needs and let the higher context map its row to them, or move the operation into a use case (ADR 0102: a domain module knows its own context and the ones below)"

func run(pass *analysis.Pass) (any, error) {
	context := tier.ContextOf(pass.Pkg.Path())
	if context == "" {
		return nil, nil
	}
	c := checker{pass: pass, context: context, owners: entityaccess.Owners(), skip: analysisx.SkippedFiles(pass)}
	scope := pass.Pkg.Scope()
	for _, name := range scope.Names() {
		if obj := scope.Lookup(name); obj.Exported() {
			c.object(obj)
		}
	}
	return nil, nil
}

type checker struct {
	pass    *analysis.Pass
	context string
	owners  map[string]string
	skip    func(token.Pos) bool
}

// object reads an exported object of the package scope and what it exposes.
func (c checker) object(obj types.Object) {
	switch obj := obj.(type) {
	case *types.Func, *types.Var:
		c.expose(obj.Pos(), obj.Pkg().Name()+"."+obj.Name(), obj.Type())
	case *types.TypeName:
		c.typeName(obj)
	}
}

func (c checker) typeName(obj *types.TypeName) {
	prefix := obj.Pkg().Name() + "." + obj.Name()
	if obj.IsAlias() {
		c.expose(obj.Pos(), prefix, obj.Type())
		return
	}
	named, ok := obj.Type().(*types.Named)
	if !ok {
		return
	}
	for m := range named.Methods() {
		if m.Exported() {
			c.expose(m.Pos(), prefix+"."+m.Name(), m.Type())
		}
	}
	switch u := named.Underlying().(type) {
	case *types.Struct:
		c.fields(prefix, u)
	case *types.Interface:
		c.interfaceMembers(obj.Pos(), prefix, u)
	default:
		c.expose(obj.Pos(), prefix, u)
	}
}

func (c checker) fields(prefix string, s *types.Struct) {
	for f := range s.Fields() {
		if f.Exported() {
			c.expose(f.Pos(), prefix+"."+f.Name(), f.Type())
		}
	}
}

func (c checker) interfaceMembers(pos token.Pos, prefix string, i *types.Interface) {
	for m := range i.ExplicitMethods() {
		if m.Exported() {
			c.expose(m.Pos(), prefix+"."+m.Name(), m.Type())
		}
	}
	for t := range i.EmbeddedTypes() {
		c.expose(pos, prefix, t)
	}
}

// expose reports each entity of a higher context that t names, at pos, the declaration of what
// exposes it.
func (c checker) expose(pos token.Pos, what string, t types.Type) {
	if c.skip(pos) {
		return
	}
	var seen []string
	for entity := range entities(t) {
		if slices.Contains(seen, entity) {
			continue
		}
		seen = append(seen, entity)
		owner, ok := c.owners[entity]
		if !ok {
			continue
		}
		above := tier.ContextOf(tier.Module + owner)
		if above == "" || tier.MayDependOn(c.context, above) {
			continue
		}
		rule.Report(c.pass, pos, 5,
			what+" names ent."+entity+", an entity of "+above+", a context above "+c.context, fix)
	}
}

// entities yields the entity of each ent type t is built from: through pointers, slices, arrays,
// maps, channels, signatures, anonymous structs and interfaces, and the type arguments of a generic
// type. A named type of another package is not opened: its own package answers for it.
func entities(t types.Type) func(yield func(string) bool) {
	return func(yield func(string) bool) { walk(t, yield) }
}

func walk(t types.Type, yield func(string) bool) bool {
	switch t := types.Unalias(t).(type) {
	case *types.Named:
		if named, ok := entx.Named(t); ok {
			if entity := entx.EntityOf(named); entity != "" && !yield(entity) {
				return false
			}
			return true
		}
		for a := range t.TypeArgs().Types() {
			if !walk(a, yield) {
				return false
			}
		}
	case *types.Pointer:
		return walk(t.Elem(), yield)
	case *types.Slice:
		return walk(t.Elem(), yield)
	case *types.Array:
		return walk(t.Elem(), yield)
	case *types.Chan:
		return walk(t.Elem(), yield)
	case *types.Map:
		return walk(t.Key(), yield) && walk(t.Elem(), yield)
	case *types.Signature:
		for v := range t.Params().Variables() {
			if !walk(v.Type(), yield) {
				return false
			}
		}
		for v := range t.Results().Variables() {
			if !walk(v.Type(), yield) {
				return false
			}
		}
	case *types.Struct:
		for f := range t.Fields() {
			if !walk(f.Type(), yield) {
				return false
			}
		}
	case *types.Interface:
		for m := range t.ExplicitMethods() {
			if !walk(m.Type(), yield) {
				return false
			}
		}
		for e := range t.EmbeddedTypes() {
			if !walk(e, yield) {
				return false
			}
		}
	}
	return true
}
