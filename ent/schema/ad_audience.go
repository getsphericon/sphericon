package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/adaudiencestate"
)

// AdAudience is a list at an Ad platform kept in step with one Segment version through a Connection
// (ADR 0402). It holds no record of who was sent. A turned-off one stands until the platform has
// deleted its list.
type AdAudience struct {
	ent.Schema
}

func (AdAudience) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "ad_audiences"},
	}
}

func (AdAudience) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "ad_audiences"}}
}

func (AdAudience) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("connection_id").Immutable(),
		field.Int64("segment_id").Immutable(),
		// The Segment version the list is of, which a Member moves by taking a newer one.
		field.Int64("segment_version_id"),
		// What the list is called at the platform, fixed for the life of the row: an audience whose making
		// was cut short is found by it.
		field.String("name").NotEmpty().Immutable(),
		// The platform's id of the list, empty while the app knows of none.
		field.String("external_id").Optional(),
		// What a platform that replaces a list in steps has under way, as the adapter wrote it. It goes back
		// with the next reading, and is empty when nothing is under way.
		field.Text("progress").Optional(),
		// What the Member last asked for.
		field.Enum("wanted_state").
			GoType(adaudiencestate.Wanted("")).
			Annotations(Machine()),
		// What the platform last said of the list.
		field.Enum("platform_state").
			GoType(adaudiencestate.State("")).
			Annotations(Machine()),
		field.Enum("issue").
			GoType(adaudiencestate.Issue("")).
			Optional().
			Nillable(),
		// How many people the last list the platform processed had.
		field.Int64("people_sent").NonNegative(),
		field.Time("last_list_at").Optional().Nillable().
			Annotations(Attribute("when the last list the platform processed was sent")),
		// The last list sent, processed or not: when the next one is due follows from it.
		field.Time("sent_at").Optional().Nillable().
			Annotations(Attribute("when the last list was sent")),
		field.Int64("sent_people").Optional().Nillable().NonNegative(),
		// When the next call is due, none for an audience that waits for a Member.
		field.Time("next_sync_at").Optional().Nillable().
			Annotations(Attribute("when the next call is due")),
		// Lease: until it ends no other job calls the platform for the row.
		field.Time("lease_ends_at").Optional().Nillable().
			Annotations(Attribute("how long the job in flight may still record its answer")),
		// Names the job in flight, so that only its own answer settles it.
		field.String("operation").Optional().Sensitive(),
		// Counts what a Member changed, so that the job in flight keeps the change.
		field.Int64("revision").NonNegative(),
		// Unanswered while a list was handed to the platform and no answer of it was recorded, so it may
		// hold one the app does not know the id of.
		field.Enum("call_state").
			GoType(adaudiencestate.Call("")).
			Annotations(Machine()),
		// Who stated that these people may be passed on for advertising, and when. The key sets the User
		// null with theirs, and the moment stays.
		field.Int64("stated_by").Optional().Nillable(),
		field.Time("stated_at").
			Annotations(Attribute("when the statement was made")),
	}
}

func (AdAudience) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("connection", Connection.Type).
			Ref("ad_audiences").
			Field("connection_id").
			Unique().
			Required().
			Immutable(),
		edge.To("segment", Segment.Type).
			Field("segment_id").
			Unique().
			Required().
			Immutable().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("segment_version", SegmentVersion.Type).
			Field("segment_version_id").
			Unique().
			Required().
			Annotations(entsql.OnDelete(entsql.Restrict), OwnerKey{Field: "segment_id"}),
		edge.To("stater", User.Type).
			Field("stated_by").
			Unique().
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

func (AdAudience) Indexes() []ent.Index {
	return []ent.Index{
		// Also serves both foreign keys: the Workspace's and the Connection's composite one.
		index.Fields("workspace_id", "connection_id", "segment_id").Unique(),
		// The audiences of a Segment, the key to it and the owner key of its version.
		index.Fields("workspace_id", "segment_id", "segment_version_id"),
		index.Fields("workspace_id", "segment_version_id"),
		// Backs the key to the User who stated the ground.
		index.Fields("stated_by"),
		// The sweep's, across Workspaces.
		index.Fields("next_sync_at").Annotations(entsql.IndexWhere("next_sync_at IS NOT NULL")),
	}
}
