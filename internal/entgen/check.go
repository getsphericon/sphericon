package entgen

import (
	"fmt"
	"strings"

	"entgo.io/ent/entc/gen"
	"entgo.io/ent/schema/field"

	"github.com/getsphericon/sphericon/ent/schema"
)

// Rule names a rule of the generation a Problem breaks.
type Rule string

// The rules of the generation.
const (
	// RuleAnnotation: an annotation cannot be decoded into its ent/schema type.
	RuleAnnotation Rule = "annotation"
	// RuleMarkerWithoutMixin: a kind's marker comes with its mixin, which brings the column the
	// generated code reads.
	RuleMarkerWithoutMixin Rule = "marker-without-mixin"
	// RuleFeedReadWithoutStamp: a table a Warehouse feed reads (schema.FeedRead) has the write
	// stamp the feed finds its changes by (ADR 0417).
	RuleFeedReadWithoutStamp Rule = "feed-read-without-stamp"
	// RuleArchivedAndDiscarded: an entity is archived or discarded, never both (ADR 0100).
	RuleArchivedAndDiscarded Rule = "archived-and-discarded"
	// RuleVersionedKind: a Versioned definition is Workspace-owned and archivable or discardable.
	RuleVersionedKind Rule = "versioned-kind"
	// RuleVersionedEdge: a Versioned definition has VersionedMixin's versions edge.
	RuleVersionedEdge Rule = "versioned-edge"
	// RuleVersionedPublication: its version has VersionMixin's publication state, a machine, and the
	// partial unique indexes that keep one live and one draft per owner (ADR 0065).
	RuleVersionedPublication Rule = "versioned-publication"
	// RuleVersionedOwner: its versions edge reaches a version that names its owner (VersionMixin).
	RuleVersionedOwner Rule = "versioned-owner"
	// RuleVersionedFields: a Versioned definition has a name and a revision, which its
	// VersionState carries.
	RuleVersionedFields Rule = "versioned-fields"
	// RuleGivenUpNotBool: a field a Discard gives up (schema.GivenUpOnDiscard) is a bool.
	RuleGivenUpNotBool Rule = "given-up-not-bool"
	// RuleGivenUpWithoutDiscard: schema.GivenUpOnDiscard is on a Workspace-owned discardable entity,
	// whose generated Discard gives it up.
	RuleGivenUpWithoutDiscard Rule = "given-up-without-discard"
	// RuleNoKeyReason: a schema.NoKey says why the column has no key (rule 8).
	RuleNoKeyReason Rule = "no-key-reason"
	// RuleRefWithoutKey: an int64 id column is an edge field or carries a schema.NoKey (rule 8).
	RuleRefWithoutKey Rule = "ref-without-key"
	// RuleAuditAction: schema.Audited has an Action (ADR 0022).
	RuleAuditAction Rule = "audit-action"
	// RuleAuditNameField: schema.Audited.NameField names a field of the entity.
	RuleAuditNameField Rule = "audit-name-field"
	// RuleAuditAlways: schema.Audited.Always names fields of the entity.
	RuleAuditAlways Rule = "audit-always"
	// RuleAuthoredWithoutAuthors: an entity with schema.Authored fields has an author table
	// (schema.AuthorMixin) that names it, which the scoped client records its authors in (ADR 0132).
	RuleAuthoredWithoutAuthors Rule = "authored-without-authors"
	// RuleAuthorsWithoutAuthored: an author table names a Workspace-owned entity of the schema that
	// has schema.Authored fields or an entity authored through it, and no other author table names it.
	RuleAuthorsWithoutAuthored Rule = "authors-without-authored"
	// RuleAuthoredThrough: schema.AuthoredThrough names a required unique edge with a field of its
	// entity, so every row reaches the object it records its authors on.
	RuleAuthoredThrough Rule = "authored-through"
	// RuleStateWithoutForm: every state-shaped field declares its form (ADR 0109, rule 7).
	RuleStateWithoutForm Rule = "state-without-form"
	// RuleStateUnknownForm: a declared form is a machine, a latch or an attribute.
	RuleStateUnknownForm Rule = "state-unknown-form"
	// RuleAttributeReason: an attribute says why no move depends on it.
	RuleAttributeReason Rule = "attribute-reason"
	// RuleMachineName: a machine is held in an enum named <x>_state or in a moment named <x>_at, never
	// in a bool (ADR 0243).
	RuleMachineName Rule = "machine-name"
	// RuleUniqueNotPartial: a unique index or field of an archivable or discardable entity is
	// partial, or says with schema.UniqueOverAll why it holds over the rows put aside too.
	RuleUniqueNotPartial Rule = "unique-not-partial"
	// RuleWorkspaceOutsideMixin: the Workspace column comes from WorkspaceMixin, or says with
	// schema.NotWorkspaceOwned why it does not make its entity Workspace-owned.
	RuleWorkspaceOutsideMixin Rule = "workspace-outside-mixin"
	// RuleM2MThroughOwned: a many-to-many edge between two Workspace-owned entities goes through an
	// edge table that is Workspace-owned too, whose rows carry workspace_id and composite keys.
	RuleM2MThroughOwned Rule = "m2m-through-owned"
	// RuleOwnerKeyField: schema.OwnerKey (ADR 0250) is on a unique edge with a field between
	// Workspace-owned entities, names another edge field of the same entity as the owner, and the
	// child has exactly one edge field to the owner's entity.
	RuleOwnerKeyField Rule = "ownerkey-field"
	// RuleEnumVocabulary: a field.Enum takes its Go type from internal/vocabulary, so the closed set
	// is stated once and ent generates no enum type for it (ADR 0311).
	RuleEnumVocabulary Rule = "enum-vocabulary"
)

// Problem is one rule the schema breaks: where, which rule and what to do.
type Problem struct {
	// Entity is the schema name of the entity, and Field or Index what of it the problem is about.
	Entity, Field, Index string
	Rule                 Rule
	// Message says what is wrong and how to fix it.
	Message string
}

// Where names what the problem is about: Entity, Entity.field or Entity index <name>.
func (p Problem) Where() string {
	switch {
	case p.Field != "":
		return p.Entity + "." + p.Field
	case p.Index != "":
		return p.Entity + " index " + p.Index
	default:
		return p.Entity
	}
}

func (p Problem) String() string { return fmt.Sprintf("%s: %s (%s)", p.Where(), p.Message, p.Rule) }

// check checks n against the rules of its kind and of its fields and indexes.
func (c *checker) check(n *gen.Type) {
	e := c.s.entities[n]
	k := e.kind
	c.checkMarkers(n, k)
	if marked(n, schema.FeedRead{}) && !k.Streamed {
		c.add(Problem{Entity: n.Name, Rule: RuleFeedReadWithoutStamp,
			Message: "a table a Warehouse feed reads carries the write stamp the feed finds its changes by (ADR 0417): " +
				"add WrittenXIDMixin"})
	}
	if k.Archivable && k.Discardable {
		c.add(Problem{Entity: n.Name, Rule: RuleArchivedAndDiscarded,
			Message: "an entity is archived or discarded, never both (ADR 0100): drop ArchiveMixin or DiscardMixin"})
	}
	if k.Versioned {
		c.checkVersioned(n, e)
	}
	for _, f := range n.Fields {
		c.checkField(n, e, f)
	}
	if len(c.s.fieldsOf(n, func(a *fieldAnnotations) bool { return a.authored })) > 0 && e.path == nil {
		c.add(Problem{Entity: n.Name, Rule: RuleAuthoredWithoutAuthors, Message: fmt.Sprintf(
			"an entity with schema.Authored fields records its authors in a table of its own: add an entity with "+
				"schema.AuthorMixin{Of: %s.Type}, TimeMixin and WorkspaceMixin, name the entity it is part of with "+
				"schema.AuthoredThrough, or drop the annotations", n.Name)})
	}
	for _, edge := range n.Edges {
		if k.WorkspaceOwned && edge.M2M() && !edge.IsInverse() && c.s.kind(edge.Type).WorkspaceOwned &&
			(edge.Through == nil || !c.s.kind(edge.Through).WorkspaceOwned) {
			c.add(Problem{Entity: n.Name, Field: edge.Name, Rule: RuleM2MThroughOwned, Message: "a many-to-many edge " +
				"between Workspace-owned entities goes through an edge table with WorkspaceMixin (edge.Through, contact_tag.go): " +
				"an implicit join table has no workspace_id, so its keys cannot be composite (ADR 0017)"})
		}
	}
	if k.PutAside() {
		for _, idx := range n.Indexes {
			if idx.Unique && !c.partial(n, idx) {
				mark, _ := decode[schema.UniqueOverAll](c, n.Name, idx.Annotations)
				if strings.TrimSpace(mark.Reason) == "" {
					c.add(Problem{Entity: n.Name, Index: idx.Name, Rule: RuleUniqueNotPartial, Message: uniqueNotPartial})
				}
			}
		}
	}
}

const uniqueNotPartial = "a unique index of an archivable or discardable entity holds the value of a row put aside for ever: " +
	"make it partial (entsql.IndexWhere(\"archived_at IS NULL\") or \"discarded_at IS NULL\"), or say why it holds over every row " +
	"with schema.UniqueOverAll{Reason: ...}"

// checkMarkers checks that each marker of n came with the column its mixin brings: a marker declared
// by hand, without its mixin, gives n a kind whose column the generated code reads.
func (c *checker) checkMarkers(n *gen.Type, k schema.Kind) {
	for _, m := range []struct {
		marked                bool
		marker, mixin, column string
	}{
		{k.WorkspaceOwned, schema.WorkspaceOwned{}.Name(), "WorkspaceMixin", schema.WorkspaceColumn},
		{k.Archivable, schema.Archivable{}.Name(), "ArchiveMixin", schema.ArchivedColumn},
		{k.Discardable, schema.Discardable{}.Name(), "DiscardMixin", schema.DiscardedColumn},
		{k.Revised, schema.Revised{}.Name(), "RevisionMixin", schema.RevisionColumn},
		{k.Streamed, schema.Streamed{}.Name(), "WrittenXIDMixin", schema.WrittenXIDColumn},
	} {
		if m.marked && mixedInField(n, m.column) == nil {
			c.add(Problem{Entity: n.Name, Rule: RuleMarkerWithoutMixin, Message: fmt.Sprintf(
				"the marker schema.%s comes with %s, which brings its %s column: take the mixin rather than its marker",
				m.marker, m.mixin, m.column)})
		}
	}
}

func (c *checker) checkVersioned(n *gen.Type, e *entity) {
	k := e.kind
	if !k.WorkspaceOwned || !k.PutAside() {
		c.add(Problem{Entity: n.Name, Rule: RuleVersionedKind,
			Message: "a Versioned definition needs WorkspaceMixin and either ArchiveMixin or DiscardMixin (ADR 0100)"})
	}
	name := fieldNamed(n, schema.NameColumn)
	if name == nil || name.Type.Type != field.TypeString || !k.Revised {
		c.add(Problem{Entity: n.Name, Rule: RuleVersionedFields,
			Message: "a Versioned definition needs a string field name and RevisionMixin: its VersionState carries both"})
	}
}

func (c *checker) checkField(n *gen.Type, e *entity, f *gen.Field) {
	a := c.s.fields[f]
	problem := func(rule Rule, message string) {
		c.add(Problem{Entity: n.Name, Field: f.Name, Rule: rule, Message: message})
	}
	c.checkForm(f, a, problem)
	if a.givenUp && !f.IsBool() {
		problem(RuleGivenUpNotBool, "a field a Discard gives up (schema.GivenUpOnDiscard) is a bool, which the Discard sets to false")
	}
	if a.givenUp && (!e.kind.WorkspaceOwned || !e.kind.Discardable) {
		problem(RuleGivenUpWithoutDiscard, "schema.GivenUpOnDiscard is read by the generated Discard of a Workspace-owned entity "+
			"with DiscardMixin: take the mixin or drop the annotation")
	}
	c.checkRef(f, a, problem)
	if f.IsEnum() && !inVocabulary(f) {
		problem(RuleEnumVocabulary, "an enum column takes a GoType declared under internal/vocabulary (ADR 0311): "+
			"use the vocabulary type that owns the set, or add one")
	}
	if e.kind.PutAside() && f.Unique && (a.unique == nil || strings.TrimSpace(a.unique.Reason) == "") {
		problem(RuleUniqueNotPartial, "a unique field of an archivable or discardable entity holds the value of a row put aside for ever: "+
			"make it a partial unique index, or say why it holds over every row with schema.UniqueOverAll{Reason: ...}")
	}
	if f.Name == schema.WorkspaceColumn && f != e.workspace && (a.notOwned == nil || strings.TrimSpace(a.notOwned.Reason) == "") {
		problem(RuleWorkspaceOutsideMixin, "a Workspace-owned entity takes WorkspaceMixin; a Workspace column outside it says why "+
			"it does not make its entity Workspace-owned with schema.NotWorkspaceOwned{Reason: ...}")
	}
}

// checkForm checks the form a state field declares (ADR 0109, review rule 7).
func (c *checker) checkForm(f *gen.Field, a *fieldAnnotations, problem func(Rule, string)) {
	if a.state == nil {
		if stateShaped(f) {
			problem(RuleStateWithoutForm, fmt.Sprintf("a %s field declares its form: annotate it with schema.Machine(), "+
				"schema.Latch() or schema.Attribute(reason)", f.Type))
		}
		return
	}
	switch a.state.Form {
	case schema.FormMachine:
		if msg := machineNameProblem(f); msg != "" {
			problem(RuleMachineName, msg)
		}
	case schema.FormLatch:
	case schema.FormAttribute:
		if strings.TrimSpace(a.state.Reason) == "" {
			problem(RuleAttributeReason, "an attribute says why no move depends on it: schema.Attribute(reason)")
		}
	default:
		problem(RuleStateUnknownForm, fmt.Sprintf("the form %q is none of machine, latch and attribute", a.state.Form))
	}
}

// machineNameProblem says what is wrong with the name or the type of a machine field (ADR 0243), or
// nothing: an enum is named <x>_state, a moment <x>_at, and a bool or any other type holds none.
func machineNameProblem(f *gen.Field) string {
	switch f.Type.Type {
	case field.TypeEnum:
		if !strings.HasSuffix(f.Name, "_state") {
			return "a machine held in an enum is named <x>_state, <x> naming what changes (publication_state, delivery_state)"
		}
	case field.TypeTime:
		if !strings.HasSuffix(f.Name, "_at") {
			return "a machine held in a moment is named <x>_at (verified_at, suspended_at)"
		}
	case field.TypeBool:
		return "a bool is never a machine: two states with moves between them are an enum <x>_state, a one-way move a moment <x>_at"
	default:
		return fmt.Sprintf("a machine is held in an enum <x>_state or a moment <x>_at, not in a %s", f.Type)
	}
	return ""
}

// stateShaped reports whether a field must declare its form (ADR 0109): a moment, an enum named
// status or state or ending in one of them, or a bool.
func stateShaped(f *gen.Field) bool {
	switch {
	case f.Type.Type == field.TypeTime && strings.HasSuffix(f.Name, "_at"):
		return true
	case f.Type.Type == field.TypeEnum && stateNamed(f.Name):
		return true
	default:
		return f.Type.Type == field.TypeBool
	}
}

// stateNamed reports whether an enum's name says it is a state: status, state, <x>_status or
// <x>_state.
func stateNamed(name string) bool {
	return name == "status" || name == "state" || strings.HasSuffix(name, "_status") || strings.HasSuffix(name, "_state")
}

// checkRef checks that a reference column has a foreign key or a written reason (rule 8, ADR 0033):
// every int64 id column is an edge field (a key) or carries schema.NoKey with a Reason
// (a tombstone or a snapshot that outlives its target): the database alone checks a reference (ADR 0242).
func (c *checker) checkRef(f *gen.Field, a *fieldAnnotations, problem func(Rule, string)) {
	if a.noKey != nil {
		if strings.TrimSpace(a.noKey.Reason) == "" {
			problem(RuleNoKeyReason, "a reference with no foreign key needs a Reason in schema.NoKey "+
				"(a tombstone or a snapshot)")
		}
		return
	}
	if f.IsEdgeField() || f.Type.Type != field.TypeInt64 || !strings.HasSuffix(f.Name, "_id") {
		return
	}
	problem(RuleRefWithoutKey, "a reference with no foreign key: add an edge, or annotate it with "+
		"schema.NoKey{Reason: ...} (tombstone or snapshot)")
}

// vocabularyPath is the import path of the packages that declare the closed sets a table stores.
const vocabularyPath = "github.com/getsphericon/sphericon/internal/vocabulary/"

// inVocabulary reports whether a field's Go type is declared under internal/vocabulary.
func inVocabulary(f *gen.Field) bool {
	return f.HasGoType() && strings.HasPrefix(f.Type.RType.PkgPath, vocabularyPath)
}
