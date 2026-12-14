package entgen_test

import (
	"path/filepath"
	"testing"

	"entgo.io/ent/entc"
	"entgo.io/ent/entc/gen"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/schema"
	"github.com/getsphericon/sphericon/internal/entgen"
)

// load classifies the schema of the testdata package dir as the generation does.
func load(t *testing.T, dir string) (*entgen.Schema, []entgen.Problem) {
	t.Helper()
	graph, err := entc.LoadGraph(dir, entgen.Config())
	require.NoError(t, err)
	return entgen.Classify(graph)
}

// where names a problem by what it is about and the rule it breaks.
func where(p entgen.Problem) string {
	return p.Where() + " " + string(p.Rule)
}

// Each rule of the generation has a schema that breaks it, and the check names every problem in it,
// not only the first.
func TestCheckFindsEveryProblem(t *testing.T) {
	for _, tc := range []struct {
		dir  string
		want []string
	}{
		{"archivedanddiscarded", []string{"Thing archived-and-discarded"}},
		{"markerwithoutmixin", []string{
			"Owned marker-without-mixin", "Owned marker-without-mixin", "Aside marker-without-mixin", "Gone marker-without-mixin",
		}},
		{"versionedkind", []string{"Definition versioned-kind"}},
		{"versionededges", []string{"Thing versioned-edge", "Thing versioned-owner"}},
		{"versionedpublication", []string{"DefinitionVersion versioned-publication"}},
		{"versionedowner", []string{"Definition versioned-owner"}},
		{"versionedfields", []string{"Definition versioned-fields"}},
		{"givenupnotbool", []string{"Thing.label given-up-not-bool"}},
		{"givenupwithoutdiscard", []string{"Thing.is_default given-up-without-discard"}},
		{"nokeyreason", []string{"Thing.gone_id no-key-reason"}},
		{"refwithoutkey", []string{"Thing.other_id ref-without-key"}},
		{"auditaction", []string{"Thing audit-action"}},
		{"auditnamefield", []string{"Thing audit-name-field"}},
		{"auditalways", []string{"Thing audit-always"}},
		{"authoredwithoutauthors", []string{"Thing authored-without-authors"}},
		{"authorswithoutauthored", []string{"ThingAuthor authors-without-authored"}},
		{"authoredthroughedge", []string{
			"Part authored-through", "Part authored-without-authors", "Piece authored-through", "Piece authored-without-authors",
		}},
		{"statewithoutform", []string{
			"Thing.enabled state-without-form", "Thing.seen_at state-without-form", "Thing.status state-without-form",
			"Thing.send_state state-without-form", "Thing.delivery_status state-without-form",
		}},
		{"stateunknownform", []string{"Thing.enabled state-unknown-form"}},
		{"machinename", []string{
			"Thing.enabled machine-name", "Thing.status machine-name", "Thing.role machine-name", "Thing.state machine-name",
			"Thing.span_start machine-name", "Thing.position machine-name",
		}},
		{"attributereason", []string{"Thing.seen_at attribute-reason"}},
		{"uniquenotpartial", []string{
			"Thing.code unique-not-partial", "Thing.token unique-not-partial", "Thing index things_name unique-not-partial",
		}},
		{"m2mthroughowned", []string{"Contact.tags m2m-through-owned"}},
		{"ownerkeyfield", []string{"Item.part ownerkey-field", "Item.spare_part ownerkey-field"}},
		{"workspaceoutsidemixin", []string{
			"Journal.workspace_id workspace-outside-mixin", "Trace.workspace_id workspace-outside-mixin",
			"Claim.workspace_id workspace-outside-mixin", "Claim marker-without-mixin",
		}},
	} {
		t.Run(tc.dir, func(t *testing.T) {
			_, problems := load(t, "./"+filepath.Join("testdata", tc.dir))

			found := lo.Map(problems, func(p entgen.Problem, _ int) string { return where(p) })
			assert.ElementsMatch(t, tc.want, found)
		})
	}
}

// Every entity is classified by the markers of its mixins, and a singleton by a whole unique index
// on its Workspace column alone.
func TestClassifyGivesEachEntityItsKind(t *testing.T) {
	s, problems := load(t, "./"+filepath.Join("testdata", "kinds"))
	require.Empty(t, problems)

	kinds := lo.SliceToMap(s.Entities(), func(e entgen.Entity) (string, schema.Kind) { return e.Name, e.Kind })
	assert.Equal(t, map[string]schema.Kind{
		"Workspace":         {},
		"Plain":             {},
		"Owned":             {WorkspaceOwned: true},
		"Archived":          {WorkspaceOwned: true, Archivable: true},
		"Discarded":         {WorkspaceOwned: true, Discardable: true, Revised: true},
		"Single":            {WorkspaceOwned: true, Singleton: true},
		"PartialSingle":     {WorkspaceOwned: true},
		"Definition":        {WorkspaceOwned: true, Archivable: true, Versioned: true, Revised: true},
		"DefinitionVersion": {WorkspaceOwned: true},
	}, kinds)
}

// An edge's owner key names the owner column of its row and the owner column of the child it
// references, once for a required edge and once for an optional one.
func TestAnOwnerKeyNamesTheColumnsOfItsRowAndOfItsChild(t *testing.T) {
	s, problems := load(t, "./"+filepath.Join("testdata", "ownerkeys"))
	require.Empty(t, lo.Map(problems, func(p entgen.Problem, _ int) string { return p.String() }))

	assert.Equal(t, []entgen.OwnerKey{
		{Table: "items", Field: "part_id", Owner: "group_id", ChildOwner: "group_id"},
		{Table: "items", Field: "spare_part_id", Owner: "group_id", ChildOwner: "group_id"},
	}, s.OwnerKeys())
}

// An entity authored through another records its authors on the object at the end of its edges: a
// part on its Thing, a piece of the part through the part on the same Thing. The Thing's author
// table needs no Authored field of the Thing's own.
func TestAnEntityAuthoredThroughAnotherRecordsOnItsObject(t *testing.T) {
	graph, err := entc.LoadGraph("./"+filepath.Join("testdata", "authoredthrough"), entgen.Config())
	require.NoError(t, err)
	s, problems := entgen.Classify(graph)
	require.Empty(t, lo.Map(problems, func(p entgen.Problem, _ int) string { return p.String() }))

	path, ok := s.Funcs()["authorPath"].(func(*gen.Type) *entgen.AuthorPath)
	require.True(t, ok, "the templates reach an authored object through authorPath")
	nodes := lo.SliceToMap(graph.Nodes, func(n *gen.Type) (string, *gen.Type) { return n.Name, n })
	hops := func(p *entgen.AuthorPath) []string {
		return lo.Map(p.Hops, func(h entgen.AuthorHop, _ int) string { return h.From.Name + "." + h.Field.Name + "->" + h.To.Name })
	}
	piece := path(nodes["Piece"])
	part := path(nodes["Part"])
	thing := path(nodes["Thing"])
	assert.Equal(t, "Thing", piece.Object.Name)
	assert.Equal(t, "ThingAuthor", piece.Table.Name)
	assert.Equal(t, []string{"Piece.part_id->Part", "Part.thing_id->Thing"}, hops(piece))
	assert.Equal(t, []string{"Part.thing_id->Thing"}, hops(part))
	assert.Nil(t, thing, "the Thing has no Authored field: its own writes record no author")
}

// The real schema breaks no rule of the generation, and its entities have the kinds the product
// gives them.
func TestTheSchemaBreaksNoRule(t *testing.T) {
	s, problems := load(t, filepath.Join("..", "..", "ent", "schema"))

	require.Empty(t, lo.Map(problems, func(p entgen.Problem, _ int) string { return p.String() }))
	entities := lo.SliceToMap(s.Entities(), func(e entgen.Entity) (string, entgen.Entity) { return e.Name, e })
	assert.Equal(t, "automations", entities["Automation"].Table)
	assert.Equal(t, schema.Kind{WorkspaceOwned: true, Archivable: true, Versioned: true, Revised: true}, entities["Automation"].Kind)
	assert.Equal(t, schema.Kind{WorkspaceOwned: true, Discardable: true, Versioned: true, Revised: true}, entities["Rule"].Kind)
	assert.Equal(t, schema.Kind{WorkspaceOwned: true, Revised: true, Singleton: true}, entities["BrandKit"].Kind)
	assert.Equal(t, schema.Kind{WorkspaceOwned: true, Singleton: true}, entities["SendCapLimiter"].Kind)
	assert.Equal(t, schema.Kind{WorkspaceOwned: true}, entities["OAuthCode"].Kind)
	assert.Equal(t, schema.Kind{Discardable: true, Revised: true}, entities["Workspace"].Kind)
	assert.Equal(t, schema.Kind{}, entities["EventJournalEntry"].Kind)
}

// An entity's writes are named by the verbs of its kind, declared once: every Workspace-owned entity
// creates, updates and deletes, a discardable one also discards, an archivable one archives and
// unarchives (ADR 0100), and a Versioned definition publishes, reverts and deactivates. A template that names a verb the entity does not have fails the generation.
func TestEachKindHasTheVerbsOfItsWrites(t *testing.T) {
	graph, err := entc.LoadGraph("./"+filepath.Join("testdata", "kinds"), entgen.Config())
	require.NoError(t, err)
	s, problems := entgen.Classify(graph)
	require.Empty(t, problems)

	verbs := lo.SliceToMap(s.Entities(), func(e entgen.Entity) (string, []string) { return e.Name, entgen.Verbs(e.Kind) })
	assert.Equal(t, []string{"create", "update", "delete"}, verbs["Owned"])
	assert.Equal(t, []string{"create", "update", "delete", "archive", "unarchive"}, verbs["Archived"])
	assert.Equal(t, []string{"create", "update", "delete", "discard"}, verbs["Discarded"])
	assert.Equal(t, []string{"create", "update", "delete", "archive", "unarchive", "publish", "revert", "deactivate"}, verbs["Definition"])

	verb, ok := s.Funcs()["verb"].(func(*gen.Type, string) (string, error))
	require.True(t, ok, "the templates name a verb through verb")
	nodes := lo.SliceToMap(graph.Nodes, func(n *gen.Type) (string, *gen.Type) { return n.Name, n })
	got, err := verb(nodes["Archived"], "archive")
	require.NoError(t, err)
	assert.Equal(t, "archive", got)
	_, err = verb(nodes["Owned"], "archive")
	assert.ErrorContains(t, err, `Owned has no verb "archive"`)
}

// Every entity of the real schema but an edge table keeps when it was made and last changed with
// TimeMixin (ADR 0017): a moment declared by hand is not one the generation treats as TimeMixin's
// (replanted, audited, compared on an update).
func TestEveryEntityTakesTimeMixin(t *testing.T) {
	graph, err := entc.LoadGraph(filepath.Join("..", "..", "ent", "schema"), entgen.Config())
	require.NoError(t, err)

	edgeTables := lo.FilterMap(graph.Nodes, func(n *gen.Type, _ int) (string, bool) { return n.Name, n.IsEdgeSchema() })
	require.Equal(t, []string{"ContactTag"}, edgeTables, "contact_tags is the one edge table")
	entities := lo.Reject(graph.Nodes, func(n *gen.Type, _ int) bool { return n.IsEdgeSchema() })
	for _, n := range entities {
		mixedIn := lo.FilterMap(n.Fields, func(f *gen.Field, _ int) (string, bool) {
			return f.Name, f.Position != nil && f.Position.MixedIn
		})
		assert.Subset(t, mixedIn, []string{schema.CreatedColumn, schema.UpdatedColumn}, "%s takes TimeMixin", n.Name)
	}
}
