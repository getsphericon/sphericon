package schema

import (
	"encoding/json"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/telegram"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
)

// Broadcast is a workspace-scoped one-off send on one Channel, fixed when it is created (ADR
// 0080). Its lifecycle is draft -> scheduled -> sending -> sent (or failed). Its content is the
// Channel's (ADR 0078), exactly that Channel's columns set: on email
// a subject, a preview text, a style and a document of Email blocks with the body rendered from
// them (ADR 0218), whose plain-text part is derived from the final HTML of
// each send and never stored (ADR 0056). Its Topic (ADR 0276) is the one named by topic_id, or none. Its Segment is the one named by
// segment_id, or all contacts in the workspace when it is unset; leaving draft takes a copy of the
// Segment's Condition, which the plan resolves (ADR 0065).
// Its figures are read from its recipients and their Outbound messages (ADR 0015), at any age (ADR
// 0215). Its content, name, Segment, Topic and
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
		// Email's content: set on an email Broadcast, unset on any other.
		field.String("subject").
			Annotations(Authored{}).
			Optional().
			Nillable(),
		// The line an inbox shows after the subject, rendered into body as its preheader (ADR 0218).
		field.String("preview_text").
			Annotations(Authored{}).
			Optional().
			Nillable(),
		// The message's style (ADR 0218), copied from the Brand kit when the Broadcast is made.
		field.JSON("style", &emailblocks.Style{}).
			Annotations(Authored{}).
			Optional(),
		field.String("from_name").
			Annotations(Authored{}).
			Optional().
			Nillable(),
		field.String("from_email").
			GoType(emailaddress.Address("")).
			Annotations(Authored{}).
			Optional().
			Nillable(),
		// Telegram's content, the same Message content as a Telegram step (ADR 0078), set on a
		// Telegram Broadcast and unset on any other: the text in Telegram's HTML
		// subset with Liquid merge tags, an optional image (the text is then its caption), the link
		// buttons, whether a link unfolds a preview and the label of an optional unsubscribe button.
		// An SMS Broadcast's content is the text alone: plain, with Liquid merge tags.
		field.String("text").
			Annotations(Authored{}).
			Optional().
			Nillable(),
		field.String("image_url").
			Annotations(Authored{}).
			Optional().
			Nillable(),
		field.JSON("buttons", []telegram.Button{}).
			Annotations(Authored{}).
			Optional(),
		// Only a Telegram Broadcast reads it; any other stores it on.
		field.Bool("link_preview").
			Annotations(Authored{}).
			Annotations(Attribute(reasonSetting)),
		field.String("unsubscribe_button").
			Annotations(Authored{}).
			Optional().
			Nillable(),
		// Whether the links of an SMS Broadcast's text go out as short tracked links (ADR 0083). Only
		// an SMS Broadcast reads it; any other stores it on.
		field.Bool("link_tracking").
			Annotations(Authored{}).
			Annotations(Attribute(reasonSetting)),
		// Email-ready HTML with Liquid merge tags: the render of doc, style and preview_text, made in
		// the save that writes them (ADR 0218); empty while doc is unset.
		field.String("body").
			Annotations(Authored{}).
			Optional().
			Nillable(),
		// The message's document of Email blocks, BlockNote's Block[] (ADR 0218); unset while nothing
		// is written.
		field.JSON("doc", json.RawMessage{}).
			Annotations(Authored{}).
			Optional(),
		// The Segment the Broadcast goes to; nil while its audience is not chosen (ADR 0202), which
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
		// still pending. Nil when nothing limits the route. The jobs are paced as they are queued
		// (ADR 0397).
		field.Time("last_scheduled_at").
			Annotations(Attribute("the planner's bookkeeping of the last occurrence it scheduled")).
			Optional().
			Nillable(),
		// The last send queued for the Broadcast through a route with a Provider limit (ADR 0397): when
		// it goes and how many calls it makes, from which the next send of the account is timed, after
		// the job has ended and after a restart.
		field.Time("paced_at").
			Annotations(Attribute("the pace's bookkeeping, written as a send is queued")).
			Optional().
			Nillable(),
		field.Int("paced_calls").
			Optional().
			Nillable(),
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
		// Backs the external Broadcast list (ADR 0222): the keyset page newest first over (created_at, id) inside one Workspace, which costs the same on every page.
		index.Fields("workspace_id", "created_at", "id"),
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
