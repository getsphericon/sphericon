package coupling

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/types"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/getsphericon/sphericon/tools/analyzers/entityaccess"
	"github.com/getsphericon/sphericon/tools/analyzers/entx"
	"github.com/getsphericon/sphericon/tools/analyzers/tier"
)

// Code is what the modules import and which tables they read.
type Code struct {
	imports map[Module]map[Module]bool
	reads   map[Module][]read
}

// read is one use of an entity's table by a module: a query, or an identifier of the entity's own
// package that names its schema (a predicate, an ordering, a column). The field of a row a module
// was handed is no read.
type read struct {
	entity string
	place  place
}

// place is a line of a file of the repository.
type place struct {
	file string
	line int
}

func (p place) String() string { return fmt.Sprintf("%s:%d", p.file, p.line) }

func (p place) compare(other place) int {
	return cmp.Or(cmp.Compare(p.file, other.file), cmp.Compare(p.line, other.line))
}

// Load reads the packages the patterns name in the repository at root, without their tests and
// generated files. A package that does not compile fails it: its reads would be missing.
func Load(ctx context.Context, root string, patterns ...string) (Code, error) {
	pkgs, err := packages.Load(&packages.Config{
		Context: ctx, Dir: root,
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes |
			packages.NeedTypesInfo | packages.NeedImports,
	}, patterns...)
	if err != nil {
		return Code{}, fmt.Errorf("load the packages: %w", err)
	}
	found := Code{imports: map[Module]map[Module]bool{}, reads: map[Module][]read{}}
	var broken []error
	for _, pkg := range pkgs {
		for _, e := range pkg.Errors {
			broken = append(broken, e)
		}
		m := ModuleOf(strings.TrimPrefix(pkg.PkgPath, tier.Module))
		if m == "" {
			continue
		}
		if found.imports[m] == nil {
			found.imports[m] = map[Module]bool{}
		}
		for path := range pkg.Imports {
			if to := ModuleOf(strings.TrimPrefix(path, tier.Module)); to != "" && to != m {
				found.imports[m][to] = true
			}
		}
		found.reads[m] = append(found.reads[m], readsOf(pkg)...)
	}
	return found, errors.Join(broken...)
}

func readsOf(pkg *packages.Package) []read {
	var reads []read
	dir := strings.TrimPrefix(pkg.PkgPath, tier.Module)
	for _, file := range pkg.Syntax {
		if ast.IsGenerated(file) {
			continue
		}
		for n := range ast.Preorder(file) {
			id, ok := n.(*ast.Ident)
			if !ok {
				continue
			}
			for _, entity := range entitiesRead(pkg.TypesInfo.Uses[id]) {
				pos := pkg.Fset.Position(id.Pos())
				reads = append(reads, read{entity: entity, place: place{file: dir + "/" + filepath.Base(pos.Filename), line: pos.Line}})
			}
		}
	}
	return reads
}

// entities name each entity by the import path of its generated package.
var entities = func() map[string]string {
	byPath := map[string]string{}
	for entity := range entityaccess.Owners() {
		byPath[entx.Path+"/"+strings.ToLower(entity)] = entity
	}
	return byPath
}()

// entitiesRead are the entities whose tables a use of obj reads.
func entitiesRead(obj types.Object) []string {
	if obj == nil || obj.Pkg() == nil {
		return nil
	}
	fn, isFunc := obj.(*types.Func)
	if entity, ok := entities[obj.Pkg().Path()]; ok {
		if _, isType := obj.(*types.TypeName); isType {
			return nil
		}
		read := []string{entity}
		if isFunc {
			read = slices.AppendSeq(read, entx.EdgeReads(fn))
		}
		return read
	}
	if !isFunc || !entx.Declares(obj.Pkg().Path()) || fn.Signature().Recv() == nil {
		return nil
	}
	named, ok := entx.Named(fn.Signature().Recv().Type())
	if !ok || !queries(entx.KindOf(named)) || entx.RoleOf(named, fn.Name()) == entx.Start {
		return nil
	}
	if entity := entx.EntityOf(named); entity != "" {
		return []string{entity}
	}
	return nil
}

// queries holds for the types a read of rows goes through.
func queries(kind entx.Kind) bool {
	return kind == entx.Client || kind == entx.Query || kind == entx.Wrapper || kind == entx.Other
}
