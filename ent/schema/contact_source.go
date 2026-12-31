package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/sourcekind"
	"github.com/getsphericon/sphericon/internal/vocabulary/sourceposition"
)

// ContactSource is the first or the last Source of a Contact (GLOSSARY: Source, ADR 0425), found from
// its Events and written again whenever they may have changed. A Contact with no row has the Source
// unknown. The rows die with the Contact, so an Erasure leaves none.
type ContactSource struct {
	ent.Schema
}

func (ContactSource) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "contact_sources"}}
}

func (ContactSource) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "contact_sources"}}
}

func (ContactSource) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("contact_id").
			Immutable(),
		field.Enum("position").
			GoType(sourceposition.Position("")).
			Immutable(),
		field.Enum("kind").
			GoType(sourcekind.Kind("")),
		// When the visit started or the lead was left.
		field.Time("occurred_at").
			Annotations(Attribute(reasonHistory)),
		// The campaign as the address (`utm_id`, `utm_campaign`) or the lead names it, and the other
		// UTM parameters: what somebody else wrote, kept as it came. Empty is not given.
		field.String("campaign_id").Default(""),
		field.String("campaign_name").Default(""),
		field.String("utm_source").Default(""),
		field.String("utm_medium").Default(""),
		field.String("utm_term").Default(""),
		field.String("utm_content").Default(""),
		// The page before the entry, without its query. Empty is not known.
		field.String("referrer").Default(""),
		// Whose message brought the person, for the kind `message`: one of the two.
		field.Int64("broadcast_id").
			Optional().
			Nillable(),
		field.Int64("automation_id").
			Optional().
			Nillable(),
	}
}

func (ContactSource) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("contact", Contact.Type).
			Ref("sources").
			Field("contact_id").
			Unique().
			Required().
			Immutable(),
		// Neither is ever deleted but with its Workspace. Its erase deletes these rows first, and the
		// release before this table, whose erase does not know them, takes them with these keys.
		edge.To("broadcast", Broadcast.Type).
			Field("broadcast_id").
			Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("automation", Automation.Type).
			Field("automation_id").
			Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (ContactSource) Indexes() []ent.Index {
	return []ent.Index{
		// One row per Contact and position; it leads with the Contact's composite foreign key.
		index.Fields("workspace_id", "contact_id", "position").
			Unique().
			StorageKey("contact_sources_contact_position"),
		// Backs the report of campaigns (ADR 0427): the Contacts who first came in a window of time.
		index.Fields("workspace_id", "occurred_at").
			Annotations(entsql.IndexWhere("position = 'first'")).
			StorageKey("contact_sources_first_occurred_at"),
		// The composite foreign keys of the Broadcast and the Automation.
		index.Fields("workspace_id", "broadcast_id"),
		index.Fields("workspace_id", "automation_id"),
	}
}
