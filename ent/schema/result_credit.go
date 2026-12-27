package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// ResultCredit links one Workspace Result and one Event to the message whose click earned it (ADR
// 0404): an Event has at most one per Result, and an Event no click earns has no row. It is derived
// from a person's click, so it goes with the click: a refusal of tracking and a Contact's Erasure
// delete it, and it goes with its Result, or when the Result's matcher changes.
type ResultCredit struct {
	ent.Schema
}

func (ResultCredit) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "result_credits"},
		entsql.WithUpsert(true),
	}
}

func (ResultCredit) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "result_credits"}}
}

func (ResultCredit) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("result_id").
			Immutable(),
		// The Event's row, which is the credited occurrence.
		field.Int64("event_id").
			Immutable().
			Annotations(NoKey{
				Reason: "a key would put a second unique index on the events table, the largest one; " +
					"the Erasure that deletes or anonymizes an Event deletes its credits itself",
			}),
		// The Event's Contact, so the credit goes when the Contact does.
		field.Int64("contact_id").
			Immutable(),
		// When the Event happened: a count over a period is by it.
		field.Time("occurred_at").
			Annotations(Attribute(reasonHistory)).
			Immutable(),
		// The clicked message, its Channel (ADR 0211) and the link of the click, as the click Event
		// names them.
		field.Int64("message_id").
			Immutable().
			Annotations(NoKey{
				Reason: "a snapshot of the clicked message, as the click Event names it in its properties, " +
					"which hold no key (ADR 0064)",
			}),
		field.Enum("channel").
			GoType(channels.Channel("")).
			Immutable(),
		field.String("url").
			Optional().
			Nillable().
			Immutable(),
		// What sent the clicked message: a Broadcast, or an Automation with the version and the Step.
		field.Int64("broadcast_id").
			Optional().
			Nillable().
			Immutable(),
		field.Int64("automation_id").
			Optional().
			Nillable().
			Immutable(),
		field.Int64("version_id").
			Optional().
			Nillable().
			Immutable(),
		field.UUID("step_id", automationstep.ID{}).
			Optional().
			Nillable().
			Immutable(),
		// The Enrollment that sent the clicked message, a copy of the message's: whether the Event
		// came after its end is read from it, since it may end after the credit is made.
		field.Int64("automation_run_id").
			Optional().
			Nillable().
			Immutable().
			Annotations(NoKey{
				Reason: "a copy of the clicked message's Enrollment, which only an Erasure or the erase of " +
					"the Workspace removes, and both remove the credit",
			}),
		// When the Workspace's default turned to `dont_track` withdrew the tracking of the clicked
		// message (ADR 0120): the credit stays in the count and leaves the rate.
		field.Time("tracking_withdrawn_at").
			Optional().
			Nillable().
			Annotations(Latch()),
	}
}

func (ResultCredit) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("result", WorkspaceResult.Type).
			Ref("credits").
			Field("result_id").
			Required().
			Immutable().
			Unique(),
		edge.To("contact", Contact.Type).
			Field("contact_id").
			Required().
			Immutable().
			Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// A Broadcast and an Automation are discarded, never deleted (ADR 0049), and a version that
		// sent a message is never deleted: RESTRICT, like an Order's credit.
		edge.To("broadcast", Broadcast.Type).
			Field("broadcast_id").
			Immutable().
			Unique().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("automation", Automation.Type).
			Field("automation_id").
			Immutable().
			Unique().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		// No OwnerKey ties the version to the Automation: the pair is history, a copy of the click
		// Event's, written once with the credit (ADR 0250).
		edge.To("version", AutomationVersion.Type).
			Field("version_id").
			Immutable().
			Unique().
			Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}

func (ResultCredit) Indexes() []ent.Index {
	return []ent.Index{
		// One credit per Event and Result, and what an Erasure finds an Event's credits by.
		index.Fields("workspace_id", "event_id", "result_id").
			Unique().
			StorageKey("result_credits_workspace_id_event_id_result_id"),
		// A Result's credits over a period, and the Result's foreign key.
		index.Fields("workspace_id", "result_id", "occurred_at"),
		// The credits a message's click earned, which a refusal of tracking deletes (ADR 0120).
		index.Fields("workspace_id", "message_id"),
		// The figures of one Broadcast or Automation, and the foreign keys.
		index.Fields("workspace_id", "broadcast_id", "result_id"),
		index.Fields("workspace_id", "automation_id", "result_id"),
		index.Fields("workspace_id", "version_id", "step_id"),
		// The contact foreign key's index: deleting a Contact finds its credits by it.
		index.Fields("workspace_id", "contact_id"),
	}
}
