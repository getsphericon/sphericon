package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"entgo.io/ent/schema/mixin"

	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

// VersionedMixin makes an entity a Versioned definition (ADR 0065, GLOSSARY: Versioned definition):
// its definition lives in versions of its own type (Version, which embeds VersionMixin), and the
// owner row keeps whether it acts. Which version is live and which is the draft is each version's
// own publication_state (VersionMixin), not a pointer of the owner: the version carries its owner,
// so it cannot name another owner's version, and the database keeps one live and one draft per
// owner. Only internal/domain/orchestration/versioneddefinition moves either state, through the
// operations ent/template/scoped_versioned.tmpl generates for every entity of the Versioned kind
// (the scoped client's <Owner>VersionedStore).
type VersionedMixin struct {
	mixin.Schema

	// Version is the version entity's type (AutomationVersion.Type).
	Version any
}

// Annotations declare the kind the mixin gives: Versioned.
func (VersionedMixin) Annotations() []schema.Annotation {
	return []schema.Annotation{Versioned{}}
}

// Fields are the activity state and the moment it last became active.
func (VersionedMixin) Fields() []ent.Field {
	return []ent.Field{
		// active: acts (enrolls Contacts, fires); inactive: acts on nothing. Publish makes the
		// object active, Deactivate and Archive inactive (ADR 0065). Independent of which version
		// is live: Deactivate keeps the live version live.
		field.Enum(ActivityStateColumn).
			GoType(definitionstate.ActivityState("")).
			Annotations(Machine()),
		// When the object last moved from inactive to active by Publish; kept while it is
		// inactive. A Rule acts only on Events recorded at or after it, so publishing never
		// replays history.
		field.Time("activated_at").
			Annotations(Attribute("when the definition last became active, written with its activity state by its machine")).
			Optional().
			Nillable(),
	}
}

func (m VersionedMixin) Edges() []ent.Edge {
	return []ent.Edge{
		// Purging the object (only one with no history, ADR 0049) purges its versions with it.
		edge.To(VersionsEdge, m.Version).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

// VersionMixin is the version side of a Versioned definition: the owner it belongs to, its number,
// unique within the owner, and its publication state. The body (what the version defines) stays in
// the version's own schema.
type VersionMixin struct {
	mixin.Schema

	// Owner is the owner edge's name ("automation"); the column is <Owner>_id.
	Owner string
	// OwnerType is the owner entity's type (Automation.Type).
	OwnerType any
	// Table is the version table, which names the unique indexes.
	Table string
}

func (m VersionMixin) Fields() []ent.Field {
	return []ent.Field{
		field.Int64(m.Owner + "_id"),
		// 1 for the first, plus one per version after it, within one owner.
		field.Int("version").
			Positive().
			Immutable(),
		// Which of its owner's versions this one is (ADR 0065): draft, the one version above
		// live, rewritten in place until Publish makes it live or Revert deletes it; live, what
		// the owner does; superseded, a former live version a Publish replaced, kept because the
		// Enrollments and Firings that began on it finish there. Every version is written as the
		// draft, since an edit always writes the draft.
		field.Enum(PublicationStateColumn).
			GoType(definitionstate.PublicationState("")).
			Annotations(Machine()),
	}
}

func (m VersionMixin) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From(m.Owner, m.OwnerType).
			Ref(VersionsEdge).
			Field(m.Owner + "_id").
			Required().
			Unique(),
	}
}

func (m VersionMixin) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", m.Owner+"_id", "version").
			Unique().
			StorageKey(m.Table + "_workspace_id_" + m.Owner + "_id_version"),
		// At most one live and one draft per owner, under a race too: Publish demotes the old
		// live version before it promotes the draft, since each statement is checked.
		index.Fields("workspace_id", m.Owner+"_id").
			Unique().
			Annotations(entsql.IndexWhere(PublicationStateColumn + " = 'live'")).
			StorageKey(m.Table + "_one_live"),
		index.Fields("workspace_id", m.Owner+"_id").
			Unique().
			Annotations(entsql.IndexWhere(PublicationStateColumn + " = 'draft'")).
			StorageKey(m.Table + "_one_draft"),
	}
}
