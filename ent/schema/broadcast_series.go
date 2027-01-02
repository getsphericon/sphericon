package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/seriesdef"
)

// broadcastSeriesEdge is the name of a Broadcast series among its rows: its table, its audit action and the
// edge to it.
const broadcastSeriesEdge = "broadcast_series"

// BroadcastSeries is a Versioned definition that makes an ordinary Broadcast, an issue, at each
// occurrence of its schedule, from the new items of one feed (ADR 0135, GLOSSARY: Broadcast series).
type BroadcastSeries struct{ ent.Schema }

func (BroadcastSeries) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: broadcastSeriesEdge},
		Audited{Action: broadcastSeriesEdge, NameField: NameColumn},
	}
}

func (BroadcastSeries) Mixin() []ent.Mixin {
	return []ent.Mixin{
		TimeMixin{}, WorkspaceMixin{Ref: broadcastSeriesEdge}, ArchiveMixin{},
		RevisionMixin{}, VersionedMixin{Version: BroadcastSeriesVersion.Type},
	}
}

func (BroadcastSeries) Fields() []ent.Field {
	return []ent.Field{
		field.String(NameColumn).NotEmpty(),
		// The Channel every issue goes out on, fixed as a Broadcast's is (ADR 0080).
		field.Enum("channel").GoType(channels.Channel("")).Immutable(),
	}
}

func (BroadcastSeries) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("cursor", BroadcastSeriesCursor.Type).
			Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("occurrences", BroadcastSeriesOccurrence.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("seen_items", BroadcastSeriesSeenItem.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

// BroadcastSeriesVersion is what a series sends, to whom and when. A draft may lack a Segment and a
// feed, which Publish asks for.
type BroadcastSeriesVersion struct{ ent.Schema }

func (BroadcastSeriesVersion) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "broadcast_series_versions"},
		AuthoredThrough{Edge: broadcastSeriesEdge},
	}
}

func (BroadcastSeriesVersion) Mixin() []ent.Mixin {
	return []ent.Mixin{
		TimeMixin{}, WorkspaceMixin{Ref: "broadcast_series_versions"},
		VersionMixin{Owner: broadcastSeriesEdge, OwnerType: BroadcastSeries.Type, Table: "broadcast_series_versions"},
	}
}

func (BroadcastSeriesVersion) Fields() []ent.Field {
	return []ent.Field{
		field.JSON("content", seriesdef.Content{}).Annotations(Authored{}),
		// An email series' own From; nil sends from the Integration's.
		field.String("from_email").
			GoType(emailaddress.Address("")).
			Annotations(Authored{}).
			Optional().
			Nillable(),
		field.JSON("schedule", seriesdef.Schedule{}).Annotations(Authored{}),
		field.String("feed_url").Optional().Nillable().Annotations(Authored{}),
		// The most items one issue carries.
		field.Int("max_items").Positive().Annotations(Authored{}),
		field.Int64("segment_id").Optional().Nillable().Annotations(Authored{}),
		// The Segment version pinned when the version was first published (ADR 0316), which each issue
		// inherits. Nil in a draft. It is the system's pin, never authored.
		field.Int64("segment_version").
			Optional().
			Nillable().
			Positive().
			Annotations(NoKey{Reason: "The pin is read with segment_id as one pair; the version row is kept with its Segment."}),
		// The Topic its issues belong to (ADR 0276), nil for none: then an opt-out of `broadcasts` stops them.
		field.Int64("topic_id").Optional().Nillable().Annotations(Authored{}),
		// The Integration its issues go through; nil is the Channel's default.
		field.Int64("integration_id").Optional().Nillable().Annotations(Authored{}),
	}
}

func (BroadcastSeriesVersion) Edges() []ent.Edge {
	return []ent.Edge{
		// The three are archived or discarded, never deleted (ADR 0100), so each reference resolves, as
		// history too. Only Workspace erasure purges them, after the versions.
		edge.To("segment", Segment.Type).
			Field("segment_id").
			Unique().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("topic", Topic.Type).
			Field("topic_id").
			Unique().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("integration", Integration.Type).
			Field("integration_id").
			Unique().
			Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}

func (BroadcastSeriesVersion) Indexes() []ent.Index {
	return []ent.Index{
		// Each backs its key: the series that name the row.
		index.Fields("workspace_id", "segment_id"),
		index.Fields("workspace_id", "topic_id"),
		index.Fields("workspace_id", "integration_id"),
	}
}
