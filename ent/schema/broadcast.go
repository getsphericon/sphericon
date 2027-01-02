package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/feeditem"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/winnermetric"
	"github.com/getsphericon/sphericon/internal/vocabulary/winnerverdict"
)

// Broadcast is a workspace-scoped one-off send on one Channel, fixed when it is created (ADR
// 0080). Its lifecycle is draft -> scheduled -> sending -> sent (or failed). Its content is its
// Variants (ADR 0152, BroadcastVariant), and on email its From address is its own. Its Topic (ADR
// 0276) is the one named by topic_id, or none. Its Segment is the one named by segment_id, or all
// contacts in the workspace when it is unset; leaving draft takes a copy of the Segment's Condition,
// which the plan resolves (ADR 0065).
// Its figures are read from its recipients and their Outbound messages (ADR 0015), at any age (ADR
// 0215). Its From address, name, Segment, Topic and
// Integration are Authored: who changes them is kept in BroadcastAuthor until a Schedule or Send
// approves it (ADR 0132); its lifecycle fields (send state, schedule, the pinned Segment version, archive) are
// not.
type Broadcast struct {
	ent.Schema
}

func (Broadcast) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "broadcasts"},
		Audited{Action: "broadcast", NameField: NameColumn},
	}
}

func (Broadcast) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "broadcasts"}, ArchiveMixin{}, RevisionMixin{}}
}

func (Broadcast) Fields() []ent.Field {
	return []ent.Field{
		field.String(NameColumn).
			Annotations(Authored{}).
			NotEmpty(),
		// The Channel the Broadcast sends on, set when it is created and never changed: a
		// Broadcast is never converted to another Channel (ADR 0080).
		field.Enum("channel").
			GoType(channels.Channel("")).
			Immutable(),
		// The sender's address belongs to the Sending domain and is the Broadcast's, whatever its
		// Variants say (ADR 0152).
		field.String("from_email").
			GoType(emailaddress.Address("")).
			Annotations(Authored{}).
			Optional().
			Nillable(),
		// The Segment the Broadcast goes to; nil while its audience is not chosen (ADR 0149), which
		// only a draft may be. All contacts is a Segment like any other, whose Condition is empty.
		field.Int64("segment_id").
			Annotations(Authored{}).
			Optional().
			Nillable(),
		// The Topic the Broadcast belongs to (ADR 0276), nil for none: an opt-out of it stops the
		// Broadcast's email with `broadcasts`. Chosen while the Broadcast is a draft and fixed with its
		// content once it leaves draft.
		field.Int64("topic_id").
			Annotations(Authored{}).
			Optional().
			Nillable(),
		// The Segment version the Broadcast pinned when it left draft (schedule, send) and dropped
		// when it returned to draft (ADR 0316, amending ADR 0065): the plan resolves Recipients from
		// that version's Condition, so a later edit of the Segment changes nothing for an armed
		// Broadcast. Nil on a draft, which follows the latest version.
		field.Int64("segment_version").
			Optional().
			Nillable().
			Annotations(NoKey{Reason: "The pin is read with segment_id as one pair; the version row is kept with its Segment."}),
		// The Integration of the Broadcast's Channel it sends through; nil means that Channel's
		// default.
		field.Int64("integration_id").
			Annotations(Authored{}).
			Optional().
			Nillable(),
		// The settings of a Split test (ADR 0152), read while the Broadcast has more than one
		// Variant: the percent of the audience that receives the test share, the Winner metric and
		// the test window in hours. They are fixed before the Broadcast is armed, as its content is.
		field.Int("test_share").
			Annotations(Authored{}).
			Optional().
			Nillable(),
		field.Enum("winner_metric").
			GoType(winnermetric.Metric("")).
			Annotations(Authored{}).
			Optional().
			Nillable(),
		field.Int("test_duration").
			Annotations(Authored{}).
			Optional().
			Nillable(),
		// When the test window of a Split test ends: the test duration after the last message of the
		// test share went out. Set once, when it did.
		field.Time("test_ends_at").
			Annotations(Latch()).
			Optional().
			Nillable(),
		// What is said of the Winner of a Split test: picked by hand, or the verdict of the one read at
		// the test's end (ADR 0152). Set with the pick, once; later clicks and Orders do not move it.
		field.Enum("winner_verdict").
			GoType(winnerverdict.Verdict("")).
			Annotations(Latch()).
			Optional().
			Nillable(),
		field.Enum("send_state").
			GoType(sendstate.State("")).
			Annotations(Machine()),
		field.Time("scheduled_at").
			Annotations(Attribute("the planned send time, written with its send state by its machine")).
			Optional().
			Nillable(),
		// The Local-time schedule's date and time of day (ADR 0157), written with scheduled_at (the
		// start of its span) and cleared with it: both set or both unset, which the Schedule type
		// writes (broadcasts.LocalTime). The time is `HH:MM`.
		field.Time("local_date").
			SchemaType(map[string]string{dialect.Postgres: "date"}).
			Annotations(Attribute("the Local-time schedule's date, written with the send state by its machine")).
			Optional().
			Nillable(),
		field.String("local_time").
			SchemaType(varchar(5)).
			MaxLen(5).
			Optional().
			Nillable(),
		// When the Broadcast began sending, set in the write that moves it to sending: one without it
		// has no machine open yet (ADR 0189).
		field.Time("sending_started_at").
			Annotations(Attribute(reasonWithMachine)).
			Optional().
			Nillable(),
		field.Time("sent_at").
			Annotations(Attribute(reasonWithMachine)).
			Optional().
			Nillable(),
		// When the Broadcast failed, set in the write that moves it to failed: Needs attention
		// reads a recent failure from it, so a later edit of the row does not move its age.
		field.Time("failed_at").
			Annotations(Attribute(reasonWithMachine)).
			Optional().
			Nillable(),
		// When the Broadcast was cancelled (ADR 0150), set in the write that moves it to cancelled:
		// a cancelled Broadcast is finished, as a sent or failed one is.
		field.Time("cancelled_at").
			Annotations(Attribute(reasonWithMachine)).
			Optional().
			Nillable(),
		// No delivery figures are stored: they are derived from the recipients and their
		// Outbound messages (ADR 0015), so they cannot drift from the rows.
		// Why the broadcast is currently held (ADR 0015): a reversible, per-source
		// hold — Workspace suspension, an unverified Sending domain, no Integration —
		// not a failure. Set while any recipient is held, cleared when one sends; the
		// send state stays "sending" and the pending recipients wait for the hold to lift. The
		// reasons are holdreason's, the one list Outbound send holds a send for; a Staff hold's own
		// reason code is never one of them.
		field.Enum("hold_reason").
			GoType(holdreason.Reason("")).
			Optional().
			Nillable(),
		// When the Broadcast was last held for its bounces (ADR 0269, hold reason high_bounces), kept
		// after Continue or Cancel so a later read can say when it happened. Written with the hold
		// by the check that holds it; the hold reason itself is the state.
		field.Time("bounce_held_at").
			Annotations(Attribute("a fact of the last hold for bounces, written once with the hold reason")).
			Optional().
			Nillable(),
		// When a person accepted the Broadcast's bounces by continuing it (ADR 0269), and who: the
		// User's id, which the Broadcast outlives (the key sets it null with the User). A Broadcast with
		// it set is not held for its bounces again: a latch, never cleared.
		field.Time("bounces_accepted_at").
			Annotations(Latch()).
			Optional().
			Nillable(),
		field.Int64("bounces_accepted_by").
			Optional().
			Nillable(),
		// The SMS content Hold time survives Continue and Cancel (ADR 0290).
		field.Time("content_held_at").
			Annotations(Latch()).
			Optional().
			Nillable(),
		// The audit entry for Continue records the Member. The latch prevents another content Hold.
		field.Time("content_accepted_at").Annotations(Latch()).Optional().Nillable(),
		// When the last send is expected to go (ADR 0023): the plan spreads the sends at one over
		// the Integration's effective rate, and the ETA is derived from this and the recipients
		// still pending. Nil when nothing limits the route.
		field.Time("last_scheduled_at").
			Annotations(Attribute("the planner's bookkeeping of the last occurrence it scheduled")).
			Optional().
			Nillable(),
		// What an issue of a Broadcast series carries from the feed (ADR 0135), rendered once when the issue
		// was made, so a Recipient deferred by its Sending window gets the same items. Unset on any other
		// Broadcast.
		field.JSON("digest", &feeditem.Digest{}).
			Optional().
			Immutable(),
		// The first and the last due moment of the Recipients of a Broadcast under a Local-time
		// schedule (ADR 0157), written once by the plan that freezes them; unset otherwise.
		field.Time("first_due_at").
			Annotations(Attribute("the planner's bookkeeping, written once with the Recipients it froze")).
			Optional().
			Nillable(),
		field.Time("last_due_at").
			Annotations(Attribute("the planner's bookkeeping, written once with the Recipients it froze")).
			Optional().
			Nillable(),
	}
}

func (Broadcast) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("recipients", BroadcastRecipient.Type),
		edge.To("template_holds", TemplateHold.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// The Broadcast's content (ADR 0152); a Variant goes with its Broadcast.
		edge.To("variants", BroadcastVariant.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// A Segment is archived and an Integration discarded, never deleted (ADR 0100), so a
		// Broadcast's reference to one always resolves, as history too. Only Workspace erasure purges them,
		// after the Broadcasts.
		edge.To("segment", Segment.Type).
			Field("segment_id").
			Unique().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("integration", Integration.Type).
			Field("integration_id").
			Unique().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		// A Topic is archived, never deleted (ADR 0276), so the reference outlives nothing.
		edge.To("topic", Topic.Type).
			Field("topic_id").
			Unique().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		// The Broadcast is a fact that outlives the User who continued it.
		edge.To("bounces_accepter", User.Type).
			Field("bounces_accepted_by").
			Unique().
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

func (Broadcast) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "segment_id"),
		index.Fields("workspace_id", "integration_id"),
		// The Topic foreign key's index, which the Broadcasts of a Topic are read by (the Topic's page,
		// its archive's check).
		index.Fields("workspace_id", "topic_id").
			StorageKey("broadcasts_workspace_id_topic_id"),
		// Backs the key to the User who accepted the bounces.
		index.Fields("bounces_accepted_by"),
	}
}
