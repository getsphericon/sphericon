package entgen_test

import (
	"fmt"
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
		{"enumgotype", []string{"Thing.kind enum-vocabulary", "Thing.level enum-vocabulary"}},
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
// references, once for a required edge and once for an optional one, and whether an update of the
// child cascades (only where the annotation asks).
func TestAnOwnerKeyNamesTheColumnsOfItsRowAndOfItsChild(t *testing.T) {
	s, problems := load(t, "./"+filepath.Join("testdata", "ownerkeys"))
	require.Empty(t, lo.Map(problems, func(p entgen.Problem, _ int) string { return p.String() }))

	assert.Equal(t, []schema.OwnerKeyColumns{
		{Table: "items", Field: "part_id", Owner: "group_id", Child: "parts", ChildOwner: "group_id"},
		{Table: "items", Field: "spare_part_id", Owner: "group_id", Child: "parts", ChildOwner: "group_id", OnUpdateCascade: true},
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

// A pair of references where one names a child of the other has an owner key, or is listed here
// with the reason it has none (ADR 0250). A new pair fails until it is one or the other.
func TestEveryOwnerPairIsDeclaredOrListedWithItsReason(t *testing.T) {
	const consentStater = "two different people: the row's User is its own, and the Workspace's User is who stated that its list consented (consent_stated_by, ADR 0268); they need not agree"
	const domainJoinOpener = "the Workspace names a Membership only as the opener of Domain join (domain_join_opener_id, ADR 0317), whom to tell of a joiner; it is no parent of the row, and the row's own Membership has no bearing on it"
	listed := map[string]string{
		"APIToken.membership+workspace":               domainJoinOpener,
		"ContactImport.membership+workspace":          domainJoinOpener,
		"Image.membership+workspace":                  domainJoinOpener,
		"OAuthCode.membership+workspace":              domainJoinOpener,
		"Workspace.consent_stater+domain_join_opener": "two different people: the Workspace's User is who stated that its list consented (consent_stated_by, ADR 0268), and its opener is the Membership that last switched Domain join on (ADR 0317); they need not agree",
		// The Event's and the Order's version references are history that a key would not make
		// truer, and the events table is the largest: their single writers and a fixture test keep them.
		"Event.event_source+event_source_input":           "the parent names the Visitor namespace and is absent on a named Track; anonymous intake copies it from the input, and TestFixtureCopiesAgreeWithTheRowsTheyRepeat checks the fixtures",
		"TrackingAttempt.event_source+event_source_input": "the receiver's resolved Key supplies both immutable IDs by construction; these short-lived rows need no extra owner index, and TestFixtureCopiesAgreeWithTheRowsTheyRepeat checks the fixtures",
		"Event.automation+automation_version":             "history on the largest table; the writer and TestFixtureCopiesAgreeWithTheRowsTheyRepeat agree (ADR 0250)",
		"Order.automation+credited_version":               "history, a copy set with the credit; the writer and TestFixtureCopiesAgreeWithTheRowsTheyRepeat agree (ADR 0250)",
		"OutboundMessage.automation+automation_version":   "an immutable copy of the Enrollment's version, written once with its Automation; a key adds a third whole-key index to the largest table for a value that never changes",
		// Each reason names the writer that keeps the two ids in agreement, and whether anything but
		// the writer's own code does.
		"OutboundMessage.contact+automation_run":                "by construction: the send step reads the run's Contact (run.ContactID) and outboundmessages.AutomationStep writes it; the fixture test covers the fixtures",
		"OutboundMessage.contact+broadcast_recipient":           "by construction: broadcasts.Delivery.deliver loads the recipient's Contact (rec.ContactID) and FailRecipient stamps rec.ContactID; the fixture test covers the fixtures",
		"OutboundMessage.automation_version+automation_run":     "AutomationStep writes run.VersionID itself, so the version is the run's by construction; the only writer, and the version number is given beside it",
		"OutboundMessage.integration+broadcast":                 "the Broadcast's Integration is edited only while it is a draft (editOfDraft) and BroadcastRecipient copies b.IntegrationID onto the Request at the send: by construction",
		"Notify.contact+firing":                                 "notifies.ForRule writes the Contact and the Firing of the Action that runs, both from the Firing the Runner hands over; no check compares the Firing's Contact with it",
		"AutomationSkippedEntry.contact+firing":                 "automations.recordSkip checks that the Firing its cause names belongs to the entry's Contact and refuses the write otherwise (TestASkippedEntryOfAFiringOfAnotherContactIsRefused); no key, the table being written once per skip and never moved",
		"BroadcastAuthor.user+broadcast":                        "two different people: an author is who changed the Broadcast, and the Broadcast's own User is who accepted its bounces (bounces_accepted_by, ADR 0269); they need not agree",
		"AdAudience.stater+segment_version":                     "two different people: who stated that the version's people may be passed on for advertising (ADR 0402), and the author of the version; they need not agree",
		"AdAudience.stater+workspace":                           consentStater,
		"AutomationAuthor.user+workspace":                       consentStater,
		"Broadcast.bounces_accepter+workspace":                  consentStater,
		"BusinessEventDelivery.conflict_acknowledger+workspace": consentStater,
		"BroadcastAuthor.user+workspace":                        consentStater,
		"Contact.user+workspace":                                consentStater,
		"EmailTemplateAuthor.user+workspace":                    consentStater,
		"JoinLink.creator+workspace":                            consentStater,
		"Membership.deactivator+workspace":                      "the Membership names the User who deactivated it (deactivated_by), who need not be its own User or a member of the Workspace by then; it is no parent of the row",
		"Invitation.inviter+workspace":                          consentStater,
		"KnownHost.user+workspace":                              consentStater,
		"Membership.user+workspace":                             consentStater,
		"OnsiteFormAuthor.user+workspace":                       consentStater,
		"RuleAuthor.user+workspace":                             consentStater,
		"SegmentAuthor.user+workspace":                          consentStater,
		"SegmentVersion.user+workspace":                         consentStater,
		"CapturedMessage.topic+outbound_message":                "capturedmessages.Capture copies both from the send's origin (messaging.Origin), written by the one send; a capped Test inbox, trimmed to its newest rows",
		"CapturedMessage.automation+outbound_message":           "capturedmessages.Capture copies both from the send's origin (messaging.Origin), written by the one send; a capped Test inbox, trimmed to its newest rows",
		"CapturedMessage.integration+outbound_message":          "Capture writes its own Integration (the capturer's) beside the message the origin names; a capped Test inbox, and nothing compares the Integration with the message's",
		"OutboundMessage.topic+automation":                      "outboundmessages.AutomationRef stamps the Topic the Automation had at the send (ADR 0276), immutable, beside the Automation, from the one send; the Automation's own Topic may differ later by an addition only",
		"OutboundMessage.topic+broadcast":                       "outboundmessages.BroadcastRef stamps the Topic the Broadcast has (ADR 0276), immutable, beside the Broadcast, from the one send (BroadcastRecipient and FailRecipient); a draft's Topic is fixed with its content once it leaves draft",
		"CapturedMessage.topic+automation":                      "capturedmessages.Capture copies both from the send's origin (messaging.Origin), written by the one send; a capped Test inbox, trimmed to its newest rows",
		"Unsubscribe.topic+automation":                          "an opt-out names the one Sending source it leaves, its Topic or its Automation, never both (the source kind and the check constraint of the row); unsubscribes.Add writes the one",
		"ConsentStamp.topic+automation":                         "a stamp names the one Sending source its opt-out is of, its Topic or its Automation, never both: consentstamps writes the one from the Key's source",
		"Binding.contact+visitor":                               "a Binding names a Contact or a Visitor, never both: StoreStartToken refuses both, createBinding and rebind write one, HandOver clears the Visitor when it sets the Contact; nothing in the database says exactly one, no CHECK being allowed",
		"StartToken.contact+visitor":                            "StoreStartToken refuses a token that names both a Contact and a Visitor and writes the one it is given; a short-lived single-use token",

		"BusinessEventDelivery.conflict_acknowledger+identified_person": "the User who acknowledged the Conflict (ADR 0324) need not be the User linked to the Contact identified by the delivery",
	}
	graph, err := entc.LoadGraph(filepath.Join("..", "..", "ent", "schema"), entgen.Config())
	require.NoError(t, err)

	pairs := entgen.OwnerPairs(graph)
	found := lo.Map(pairs, func(p entgen.OwnerPair, _ int) string { return p.String() })
	undeclared := lo.FilterMap(pairs, func(p entgen.OwnerPair, _ int) (string, bool) {
		_, isListed := listed[p.String()]
		return p.String(), !p.Declared && !isListed
	})
	wronglyListed := lo.FilterMap(pairs, func(p entgen.OwnerPair, _ int) (string, bool) {
		_, isListed := listed[p.String()]
		return p.String(), p.Declared && isListed
	})

	assert.Empty(t, undeclared, "these name a parent and its child with no schema.OwnerKey: annotate the child's edge, or list the pair with its reason")
	assert.Empty(t, wronglyListed, "these are listed and declared: drop them from the list")
	assert.Subset(t, found, lo.Keys(listed), "a listed pair is no pair of the schema: drop it")
}

// Removing an owner key from an edge makes its pair undeclared.
func TestAPairWithoutItsOwnerKeyIsUndeclared(t *testing.T) {
	graph, err := entc.LoadGraph("./"+filepath.Join("testdata", "ownerpairs"), entgen.Config())
	require.NoError(t, err)

	got := lo.Map(entgen.OwnerPairs(graph), func(p entgen.OwnerPair, _ int) string { return fmt.Sprintf("%s %t", p, p.Declared) })
	assert.ElementsMatch(t, []string{"Item.group+part true", "Item.group+spare_part false"}, got)
}
