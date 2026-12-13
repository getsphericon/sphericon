package schema_test

import (
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/packages"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/ent/workspacestanding"
)

// The manifest of roles (ent/template/roles.tmpl) is what the analyzers of tools/analyzers know of
// the generated ent package: what each type is, the entity it belongs to, the role of each method
// they ask about and the state field an update writes. These tests hold it complete against the
// package itself, and hold the analyzers' stand-ins of the package to the same rules.

// The files ent/template writes: one per template it defines, its helpers aside.
func emittedFiles(t *testing.T) map[string]bool {
	t.Helper()
	paths, err := filepath.Glob("../template/*.tmpl")
	require.NoError(t, err)
	require.NotEmpty(t, paths)
	define := regexp.MustCompile(`\{\{-? define "([^"]+)" -?\}\}`)
	files := map[string]bool{}
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		require.NoError(t, err)
		for _, m := range define.FindAllStringSubmatch(string(raw), -1) {
			if !strings.HasPrefix(m[1], "helper/") {
				files[m[1]+".go"] = true
			}
		}
	}
	require.Contains(t, files, "scoped.go")
	return files
}

// generated loads the generated ent package from its source, so every declaration keeps its file.
func generated(t *testing.T) (*token.FileSet, *types.Package) {
	t.Helper()
	pkgs, err := loadGenerated()
	require.NoError(t, err)
	pkgPaths := lo.Map(pkgs, func(p *packages.Package, _ int) string { return p.PkgPath })
	require.Equal(t, []string{"github.com/getsphericon/sphericon/ent"}, pkgPaths)
	require.Empty(t, pkgs[0].Errors)
	return pkgs[0].Fset, pkgs[0].Types
}

// loadGenerated type-checks the generated package once per process: it takes seconds, and the
// tests only read it.
var loadGenerated = sync.OnceValues(func() ([]*packages.Package, error) {
	cfg := &packages.Config{Mode: packages.NeedName | packages.NeedTypes | packages.NeedSyntax | packages.NeedTypesInfo, Dir: ".."}
	return packages.Load(cfg, ".")
})

// standIn type-checks a stand-in of the ent package that an analyzer's test data carries.
func standIn(t *testing.T, dir string) (*token.FileSet, *types.Package) {
	t.Helper()
	fset := token.NewFileSet()
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	require.NoError(t, err)
	require.NotEmpty(t, paths, dir)
	files := make([]*ast.File, 0, len(paths))
	for _, path := range paths {
		f, err := parser.ParseFile(fset, path, nil, 0)
		require.NoError(t, err)
		files = append(files, f)
	}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	pkg, err := conf.Check("github.com/getsphericon/sphericon/ent", fset, files, nil)
	require.NoError(t, err)
	return fset, pkg
}

// manifest is what a package declares about itself, read from its constants.
type manifest struct {
	pkg    *types.Package
	values map[string]string // every string constant of the package by name
}

func read(pkg *types.Package) manifest {
	m := manifest{pkg: pkg, values: map[string]string{}}
	for _, name := range pkg.Scope().Names() {
		if c, ok := pkg.Scope().Lookup(name).(*types.Const); ok && c.Val().Kind() == constant.String {
			m.values[name] = constant.StringVal(c.Val())
		}
	}
	return m
}

// vocabulary lists the values of the constants named prefix<Word>, the words a family may take.
func (m manifest) vocabulary(prefix string) []string {
	var out []string
	for name, v := range m.values {
		if rest, ok := strings.CutPrefix(name, prefix); ok && rest != "" && !strings.Contains(rest, "_") {
			out = append(out, v)
		}
	}
	return out
}

// entries lists the constants of a family (TypeOf_, RoleOf_, ...) by the rest of their name.
func (m manifest) entries(family string) map[string]string {
	out := map[string]string{}
	for name, v := range m.values {
		if rest, ok := strings.CutPrefix(name, family); ok {
			out[rest] = v
		}
	}
	return out
}

// named is the type of the package with the name, or nil: an alias names another package's type.
func (m manifest) named(name string) *types.Named {
	tn, ok := m.pkg.Scope().Lookup(name).(*types.TypeName)
	if !ok || tn.IsAlias() {
		return nil
	}
	n, _ := tn.Type().(*types.Named)
	return n
}

// methods lists the methods declared on a type, or on the interface it names.
func methods(n *types.Named) []*types.Func {
	if iface, ok := n.Underlying().(*types.Interface); ok {
		return slices.Collect(iface.ExplicitMethods())
	}
	return slices.Collect(n.Methods())
}

func (m manifest) method(typeName, name string) *types.Func {
	n := m.named(typeName)
	if n == nil {
		return nil
	}
	for _, fn := range methods(n) {
		if fn.Name() == name {
			return fn
		}
	}
	return nil
}

// split cuts "<Type>_<Method>".
func split(key string) (typ, method string) {
	typ, method, _ = strings.Cut(key, "_")
	return typ, method
}

// problems lists every way the package and its manifest disagree: an exported type with no TypeOf_
// or EntityOf_, an exported method declared in a file a template emits with no RoleOf_, an entry
// whose type or method does not exist or whose value is not a word of its vocabulary, and a state
// write that names no state field of its entity or sits on a builder that changes no existing row.
func problems(fset *token.FileSet, pkg *types.Package, emitted map[string]bool) []string {
	m := read(pkg)
	out := slices.Concat(m.undescribed(fset, emitted), m.typeEntries(), m.roleEntries(), m.stateEntries())
	slices.Sort(out)
	return out
}

// undescribed lists the exported types without their entries and the exported methods a template
// emits without their role.
func (m manifest) undescribed(fset *token.FileSet, emitted map[string]bool) []string {
	var out []string
	for _, name := range m.pkg.Scope().Names() {
		n := m.named(name)
		if n == nil || !n.Obj().Exported() {
			continue
		}
		for _, family := range []string{"TypeOf_", "EntityOf_"} {
			if _, ok := m.values[family+name]; !ok {
				out = append(out, "type "+name+" has no "+family+name)
			}
		}
		for _, fn := range methods(n) {
			_, ok := m.values["RoleOf_"+name+"_"+fn.Name()]
			if fn.Exported() && emitted[filepath.Base(fset.Position(fn.Pos()).Filename)] && !ok {
				out = append(out, "method "+name+"."+fn.Name()+" has no RoleOf_"+name+"_"+fn.Name())
			}
		}
	}
	return out
}

// typeEntries lists the TypeOf_ and EntityOf_ entries that name no type or hold no word of their
// vocabulary.
func (m manifest) typeEntries() []string {
	var out []string
	typeOf, words := m.entries("TypeOf_"), m.vocabulary("Type")
	for name, v := range typeOf {
		if m.named(name) == nil {
			out = append(out, "TypeOf_"+name+" names no type")
		}
		if !slices.Contains(words, v) {
			out = append(out, "TypeOf_"+name+" is "+v+", no Type word")
		}
	}
	for name, v := range m.entries("EntityOf_") {
		if m.named(name) == nil {
			out = append(out, "EntityOf_"+name+" names no type")
		}
		if v != "" && typeOf[v] != m.values["TypeEntity"] {
			out = append(out, "EntityOf_"+name+" is "+v+", no entity")
		}
	}
	return out
}

// roleEntries lists the RoleOf_ entries that name no method or hold no Role word.
func (m manifest) roleEntries() []string {
	var out []string
	roles := m.vocabulary("Role")
	for key, v := range m.entries("RoleOf_") {
		if m.method(split(key)) == nil {
			out = append(out, "RoleOf_"+key+" names no method")
		}
		if !slices.Contains(roles, v) {
			out = append(out, "RoleOf_"+key+" is "+v+", no Role word")
		}
	}
	return out
}

// changesRows are the kinds of builder that change an existing row, the ones a state write sits on.
func (m manifest) changesRows() []string {
	return m.words("TypeUpdate", "TypeUpsert", "TypeScopedUpdate", "TypeScopedUpsert")
}

// builds are the kinds of type that build a write.
func (m manifest) builds() []string {
	return slices.Concat(m.changesRows(),
		m.words("TypeCreate", "TypeDelete", "TypeScopedCreate", "TypeScopedDelete", "TypeVersionedStore"))
}

// words are the values of the vocabulary constants with the names.
func (m manifest) words(names ...string) []string {
	out := make([]string, 0, len(names))
	for _, name := range names {
		out = append(out, m.values[name])
	}
	return out
}

// stateEntries lists the state writes that name no method, no state field of their entity, or sit
// on a builder that changes no existing row.
func (m manifest) stateEntries() []string {
	var out []string
	typeOf, entityOf := m.entries("TypeOf_"), m.entries("EntityOf_")
	for _, family := range []string{"SetsState_", "ClearsState_"} {
		for key, field := range m.entries(family) {
			typ, _ := split(key)
			if m.method(split(key)) == nil {
				out = append(out, family+key+" names no method")
			}
			if _, ok := m.values["StateForm"+entityOf[typ]+field]; !ok {
				out = append(out, family+key+" names "+field+", no state field of "+entityOf[typ])
			}
			if !slices.Contains(m.changesRows(), typeOf[typ]) {
				out = append(out, family+key+" is on "+typ+", which changes no existing row")
			}
		}
	}
	return out
}

// unlistedStateWrites lists the methods of an update or upsert builder that set or clear a state
// field and that neither SetsState_ nor ClearsState_ names: the generator's list held to the methods.
func unlistedStateWrites(pkg *types.Package) []string {
	m := read(pkg)
	typeOf, entityOf := m.entries("TypeOf_"), m.entries("EntityOf_")
	listed := map[string]bool{}
	for _, family := range []string{"SetsState_", "ClearsState_"} {
		for key := range m.entries(family) {
			listed[key] = true
		}
	}
	var out []string
	for typ, what := range typeOf {
		if !slices.Contains(m.changesRows(), what) {
			continue
		}
		for name := range m.values {
			field, ok := strings.CutPrefix(name, "StateForm"+entityOf[typ])
			if !ok || field == "" {
				continue
			}
			for _, verb := range []string{"Set", "SetNillable", "Clear", "Update"} {
				if m.method(typ, verb+field) != nil && !listed[typ+"_"+verb+field] {
					out = append(out, typ+"."+verb+field)
				}
			}
		}
	}
	slices.Sort(out)
	return out
}

// unstartedBuilders lists the methods that return a write builder of another type than their own
// and whose role is not RoleStart: such a method starts a write whoever generated it, so a new one of
// ent's own (after an ent upgrade) fails here instead of passing the analyzers silently.
func unstartedBuilders(pkg *types.Package) []string {
	m := read(pkg)
	typeOf := m.entries("TypeOf_")
	builds := m.builds()
	var out []string
	for name := range typeOf {
		n := m.named(name)
		if n == nil {
			continue
		}
		for _, fn := range methods(n) {
			res := fn.Signature().Results()
			if !fn.Exported() || res.Len() == 0 {
				continue
			}
			p, ok := res.At(0).Type().(*types.Pointer)
			if !ok {
				continue
			}
			target, ok := p.Elem().(*types.Named)
			if !ok || target.Obj().Pkg() != pkg || target.Obj().Name() == name || !slices.Contains(builds, typeOf[target.Obj().Name()]) {
				continue
			}
			if m.values["RoleOf_"+name+"_"+fn.Name()] != m.values["RoleStart"] {
				out = append(out, name+"."+fn.Name())
			}
		}
	}
	slices.Sort(out)
	return out
}

// entityUpdates lists the types whose Update returns their own <T>UpdateOne: a loaded entity's update,
// which bypasses the Workspace scope (ADR 0017), and the manifest's entities.
func entityUpdates(pkg *types.Package) (byShape, byManifest []string) {
	m := read(pkg)
	for _, name := range pkg.Scope().Names() {
		fn := m.method(name, "Update")
		if fn == nil || fn.Signature().Results().Len() != 1 {
			continue
		}
		if p, ok := fn.Signature().Results().At(0).Type().(*types.Pointer); ok && types.TypeString(p.Elem(), types.RelativeTo(pkg)) == name+"UpdateOne" {
			byShape = append(byShape, name)
		}
	}
	for name, what := range m.entries("TypeOf_") {
		if what == m.values["TypeEntity"] && m.values["RoleOf_"+name+"_Update"] == m.values["RoleStart"] {
			byManifest = append(byManifest, name)
		}
	}
	slices.Sort(byManifest)
	return byShape, byManifest
}

func TestTheManifestOfRolesCoversTheGeneratedPackage(t *testing.T) {
	fset, pkg := generated(t)
	emitted := emittedFiles(t)

	roles := read(pkg).entries("RoleOf_")
	found := problems(fset, pkg, emitted)
	unlisted := unlistedStateWrites(pkg)
	unstarted := unstartedBuilders(pkg)

	assert.Subset(t, roles, map[string]string{
		"Contact_QueryWorkspace": ent.RoleRead,
		"Contact_Update":         ent.RoleStart,
	}, "the manifest is read from the generated package")
	assert.Empty(t, found)
	assert.Empty(t, unlisted)
	assert.Empty(t, unstarted)
}

// Edge reads follow the SQL the helpers generate: a foreign key can reside on either side
// of the edge, and a many-to-many presence or count reads only its join table.
func TestGeneratedEdgeReadsFollowTheForeignKey(t *testing.T) {
	assert.Empty(t, workspacestanding.ReadsOf_HasWorkspace)
	assert.Equal(t, "Workspace", workspacestanding.ReadsOf_HasWorkspaceWith)
	assert.Equal(t, "Workspace", workspacestanding.ReadsOf_ByWorkspaceField)
	assert.Equal(t, "AuditEntry", workspace.ReadsOf_HasAuditEntries)
	assert.Equal(t, "AuditEntry", workspace.ReadsOf_ByAuditEntriesCount)
	assert.Equal(t, "ContactTag", contact.ReadsOf_HasTags)
	assert.Equal(t, "ContactTag", contact.ReadsOf_ByTagsCount)
	assert.Equal(t, "ContactTag,Tag", contact.ReadsOf_HasTagsWith)
	assert.Equal(t, "ContactTag,Tag", contact.ReadsOf_ByTags)
}

// The entity Update rule (tools/analyzers/entityupdate) reads the entities from the manifest; they
// are exactly the types whose Update returns their own update builder, OAuthClient among them,
// whose name ends in Client.
func TestTheManifestNamesEveryEntityWhoseUpdateBypassesTheScope(t *testing.T) {
	_, pkg := generated(t)

	byShape, byManifest := entityUpdates(pkg)

	assert.Contains(t, byShape, "Tag")
	assert.Contains(t, byShape, "OAuthClient")
	assert.Equal(t, byShape, byManifest)
}

// standInProblems lists the problems of each stand-in, one list per directory.
func standInProblems(t *testing.T, dirs []string) [][]string {
	t.Helper()
	emitted := emittedFiles(t)
	found := make([][]string, len(dirs))
	for i, dir := range dirs {
		fset, pkg := standIn(t, dir)
		found[i] = append(problems(fset, pkg, emitted), unlistedStateWrites(pkg)...)
	}
	return found
}

// The analyzers' tests run on stand-ins of the ent package; each carries its manifest, held to the
// same rules.
func TestTheAnalyzersStandInsCarryTheirManifest(t *testing.T) {
	dirs := []string{
		"../../tools/analyzers/entityaccess/testdata/src/github.com/getsphericon/sphericon/ent",
		"../../tools/analyzers/statemoment/testdata/src/github.com/getsphericon/sphericon/ent",
		"../../tools/analyzers/entityupdate/testdata/src/github.com/getsphericon/sphericon/ent",
	}

	none := make([][]string, len(dirs))

	found := standInProblems(t, dirs)

	assert.Equal(t, none, found)
}
