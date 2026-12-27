package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/zonejudgment"

	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// OutboundMessage is the durable record of one Outbound send (ADR 0015): one row per
// email sent on a Workspace's behalf, whichever surface asked for it. It is claimed
// BEFORE the provider is called, under a per-logical-send idempotency key, so a
// retried job or request never sends twice; the outcome and the `email.sent` Event
// are written in one transaction afterwards. It carries provenance and outcome
// only — never the rendered content (PII + volume); the one exception is the subject line,
// kept for the feeds (see `subject`). It references the surface's
// own records by foreign keys (review rule 8): RESTRICT for a Broadcast, an
// Automation and an Integration, which are discarded and never deleted (ADR 0049), SET NULL
// for a Contact, a Template, an Automation run and a Broadcast recipient, which a physical delete or an
// Erasure removes while the message stays as a delivery record.
type OutboundMessage struct {
	ent.Schema
}

func (OutboundMessage) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "outbound_messages"}, entsql.WithUpsert(true)}
}

func (OutboundMessage) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "outbound_messages"}}
}

func (OutboundMessage) Fields() []ent.Field {
	return []ent.Field{
		// Which surface asked for the send.
		field.Enum("kind").
			GoType(messagekind.Kind("")).
			Immutable(),
		// Unique per (workspace, logical send): the surface builds it from its own
		// identity (broadcast recipient, automation run + Step id, client key). The
		// unique index below makes a duplicate send impossible.
		field.String("idempotency_key").
			NotEmpty().
			Immutable(),
		// Named by every creation: a message is on its source's Channel, never an assumed one.
		field.Enum("channel").
			GoType(channels.Channel("")),
		// Normalized (lower-cased) channel-specific destination. Cleared (NULL) when the
		// Contact it belonged to is erased (ADR 0021): the row stays as an anonymous
		// delivery record.
		field.String("destination").
			Optional(),
		// Every Destination a message rendered once for several went to, destination among them:
		// a Telegram message to a Contact's several chats (ADR 0120). NULL for a message of one
		// Destination, the most. A tracked message is checked against the consent of each, and a
		// refusal of any reaches the message. Cleared with destination when the Contact is erased.
		field.Strings("destinations").
			Optional(),
		// The Contact this destination resolved to, when one exists (a transactional
		// destination may have none). Display and Event attribution only. SET NULL: the
		// message stays as an anonymous delivery record when the Contact is erased. For the
		// message of a recipient or an Enrollment, a copy of their Contact, taken at the send, so
		// every kind of message names its Contact in this one column.
		field.Int64("contact_id").
			Optional().
			Nillable(),
		// The kind of the unsubscribe Sending source; nil for transactional and confirmation (they
		// carry none). An `automation` source's Automation is the message's own automation_id, and
		// a `topic` source's Topic is its topic_id, which its Automation or Broadcast, named beside
		// it, does not replace (sendingsource.Of).
		field.Enum("sending_source").
			GoType(sendingsource.Kind("")).
			Optional().
			Nillable(),
		// Domain of the effective From address, stamped on email.* Events so the
		// deliverability rates can be grained per Sending domain (ADR 0011).
		field.String("sending_domain").
			Optional().
			Nillable(),
		// The provider's id for the accepted message (SES MessageID, SMTP Message-ID).
		// Cleared on a text when its Contact is erased: it names the number and the text in the
		// provider's log (ADR 0021).
		field.String("provider_message_id").
			Optional().
			Nillable(),
		// pending: claimed, provider not yet answered (or a crashed attempt).
		// sent: accepted by the provider. skipped: final for this destination
		// (see skipped_reason). failed: permanent failure of this one message (see failure).
		// unconfirmed: handed to the provider, whose answer never came (ADR 0245): final, never
		// resent, counted by every cap as sent is.
		field.Enum("delivery_state").
			Annotations(Machine()).
			GoType(deliverystate.State("")),
		// Why a skipped message was skipped: set on every skipped message and on no other.
		// The reasons are skipreason's, the one closed list
		// (ADR 0178).
		field.Enum("skipped_reason").
			GoType(skipreason.Reason("")).
			Optional().
			Nillable(),
		// What a failed message failed with, by the provider's diagnostic or the renderer's words; set
		// on no message but a failed one. They never name the Destination or a merge value, so an
		// Erasure has nothing to clear here (ADR 0021).
		field.String("failure").
			Optional().
			Nillable(),
		// Since when and why the send waited before it was decided (ADR 0178), from its Request:
		// the moment its first Deferral at its place began and the cause of its latest. Null for a
		// send that never waited: both or neither. A Step record
		// of a send Step reads its wait here.
		field.Time("deferred_since").
			Annotations(Attribute("records since when the send waited, written with its claim")).
			Optional().
			Nillable(),
		field.Enum("deferral_cause").
			GoType(deferralcause.Cause("")).
			Optional().
			Nillable(),
		// How a Sending window judged the message (ADR 0134), by the zones the recipient may be in:
		// unjudged when no window held it (a Channel without one, or a send decided before the
		// window was read); no_zone when one held it but the recipient is in no zone (no local
		// time); one_zone when the recipient may be in a single zone; several_zones when the window
		// had to be open in more than one. Written with the claim, or with a Skipped for no local
		// time.
		field.Enum("window_zones").
			GoType(zonejudgment.Judgment("")).
			Default(string(zonejudgment.Unjudged)),
		// When the message was first claimed (ADR 0245): set once, never moved by a takeover or a
		// release. It is the Message's public createdAt.
		field.Time("claimed_at").
			Annotations(Attribute(reasonWithMachine)).
			Default(time.Now).
			Immutable(),
		// The attempt that holds the claim (ADR 0245): 1 for the first, raised by each takeover. It
		// fences every write of the claim, so a stale attempt changes nothing.
		field.Int("attempt").
			Positive().
			Default(1).
			Annotations(Attribute(reasonWithMachine)),
		// Lease: a pending claim may be taken over by a retry only when its lease has ended, so an
		// in-flight send is never raced. A claim or a takeover sets it; a release clears it, and a
		// claim with none is free to take over at once.
		field.Time("lease_ends_at").
			Annotations(Attribute(reasonWithMachine)).
			Optional().
			Nillable(),
		// When the attempt recorded that it hands the message to the provider (ADR 0245): written in
		// its own committed write right before the provider call, cleared by a definite refusal
		// with the release. A claim with it whose lease ran out ends Unconfirmed, never resent;
		// nothing deletes a claim that has it.
		field.Time("handed_over_at").
			Annotations(Attribute(reasonWithMachine)).
			Optional().
			Nillable(),
		field.Time("sent_at").
			Annotations(Attribute(reasonWithMachine)).
			Optional().
			Nillable(),
		// The delivery result (ADR 0053): each kind keeps the earliest Delivery notice that names
		// this message (ADR 0113), and a stamp is never cleared. An SMS final report sets
		// delivered_at once, through the latch of undelivered_at below.
		field.Time("delivered_at").Optional().Nillable().Annotations(Attribute(reasonEarliest)),
		field.Time("bounced_at").Optional().Nillable().Annotations(Attribute(reasonEarliest)),
		// The earliest hard bounce among them (ADR 0269): bounced_at counts every kind, a Sender
		// rejection and a Soft bounce included, and a Broadcast's check reads only this one.
		field.Time("hard_bounced_at").Optional().Nillable().Annotations(Attribute(reasonEarliest)),
		// Set when the provider refuses the SMS for its content, at send time or in its final report.
		field.Time("content_refused_at").Optional().Nillable().Annotations(Latch()),
		field.Time("complained_at").Optional().Nillable().Annotations(Attribute(reasonEarliest)),
		// A report that the message did not reach the person, on a Channel whose provider reports
		// it (SMS, ADR 0079), with the provider's error code, nil when it gave
		// none. delivered_at and undelivered_at are the final states of a sent message, one latch
		// over the pair: the first of them stamps and the other never follows.
		field.Time("undelivered_at").Optional().Nillable().Annotations(Latch()),
		field.String("undelivered_code").Optional().Nillable(),
		// When the person read the message, on a Channel whose provider reports it (WhatsApp, ADR
		// 0079). A read is no open of an email.
		field.Time("read_at").Optional().Nillable().Annotations(Attribute(reasonEarliest)),
		// The recipient's first human open and first human click of the message (ADR 0053),
		// stamped once like the delivery results above, whatever surface sent it. A machine hit
		// stamps nothing.
		field.Time("opened_at").Optional().Nillable().Annotations(Attribute(reasonEarliest)),
		field.Time("clicked_at").Optional().Nillable().Annotations(Attribute(reasonEarliest)),
		// The first opt-out answering a link in the message: stamped once like the results above,
		// whatever surface sent it, by the anonymous attribution fact an unsubscribe by a link
		// publishes (contactevents.MessageUnsubscribed). An opt-out by hand names no message and stamps
		// none. The row outlives the Contact's Erasure, so an Automation's unsubscribe figure keeps
		// counting (as a Broadcast's does on its recipient).
		field.Time("unsubscribed_at").Optional().Nillable().Annotations(Attribute(reasonEarliest)),
		// True when the sender the message went through said it delivers nowhere outside (a
		// Test inbox, ADR 0058): the message was captured, not delivered. Stamped with the
		// send from the sender's own capability, so it outlives the Integration's state and
		// every report can say so without joining to the provider.
		field.Bool("captured").Default(false).Annotations(Attribute(reasonFact)),
		// Whether the message went out tracked (ADR 0120): with the open pixel and its links
		// rewritten (email), its links made Short tracked links (SMS, Telegram). A fact of what went
		// out, decided at render in the send chokepoint from the surface and the Destination's
		// effective consent, and recorded once with tracking_decided_at, before the provider is
		// called; false while no render decided (a message skipped before its render, or not
		// rendered yet), and a retry reads the earlier decision. A message is tracked
		// while this holds and tracking_withdrawn_at is NULL (outboundmessages.IsTracked).
		field.Bool("tracked").Default(false).
			Annotations(Attribute("what the render decided, written only in the latch write of tracking_decided_at")),
		// When a render decided whether the message goes out tracked (tracked): recorded once, never
		// cleared. Rows sent before the decision existed keep tracked true with no moment.
		field.Time("tracking_decided_at").Optional().Nillable().Annotations(Latch()),
		// When the message's tracking was withdrawn (ADR 0120): by a refusal of its Destination or by
		// the Workspace's default turned to `dont_track`. Recorded once and never cleared: nothing
		// gives a message its tracking back.
		field.Time("tracking_withdrawn_at").Optional().Nillable().Annotations(Latch()),
		// Surface provenance, foreign keys declared in Edges.
		// The Broadcast, a copy of the recipient's Broadcast: the send job of a recipient whose
		// Contact was erased deletes the recipient (ON DELETE SET NULL below), and the message keeps its Broadcast, whose figures
		// read its messages by it. Written once at the send.
		field.Int64("broadcast_id").Optional().Nillable().Immutable(),
		field.Int64("broadcast_recipient_id").Optional().Nillable(),
		// The Automation, a copy of the version's Automation, so the reports and the Sending source
		// filter and group by it without a join through the version. Written once at the send, and
		// a version never changes its Automation, so the copy cannot drift.
		field.Int64("automation_id").Optional().Nillable().Immutable(),
		field.Int64("automation_run_id").Optional().Nillable(),
		// The Topic of a message whose Sending source is `topic` (ADR 0276), stamped at the send; nil
		// on every other. Not immutable: an attempt that takes over a pending claim restamps the
		// source it sends under (outboundmessages' restampSource).
		field.Int64("topic_id").Optional().Nillable(),
		// The Automation version and the Step of it that sent the message (ADR 0122): a Step keeps
		// its id in every version, so a Step inserted above it in a later version moves neither its
		// report nor its key. A copy of the Enrollment's version, written once at the send: an
		// Erasure deletes the Enrollment (ON DELETE SET NULL below) and the message keeps its version.
		field.Int64("automation_version_id").Optional().Nillable().Immutable(),
		// The number of that version, as the contract names a version: the message's Events record
		// it, and an Event is final once it is recorded (ADR 0002), so it is copied at the send.
		field.Int("automation_version_number").Optional().Nillable().Immutable(),
		field.UUID("automation_step_id", automationstep.ID{}).Optional().Nillable(),
		// The Integration the message went out through (ADR 0023), its sent count over 24 hours is the
		// Integration's usage. Nil when the sender had no Integration row.
		field.Int64("integration_id").Optional().Nillable(),
		// Account attribution at provider acceptance survives default changes and sender edits.
		field.Int64("accepted_connection_id").Optional().Nillable().
			Annotations(NoKey{Reason: "records which account accepted a message even after its deletion"}),
		field.Bool("accepted_connection_managed").Default(false).
			Annotations(Attribute("management mode of the account that accepted the message")),
		// The Template a transactional send referenced (ADR 0005).
		field.Int64("template_id").Optional().Nillable(),
		// The subject the recipient received, merge tags filled, written when an email is sent
		// so a feed can name the email an Event is about after its Broadcast or Automation step
		// changed or went. Personal data: cleared with the Contact (ADR 0021). Nil for a Channel
		// with no subject and a message that was not sent.
		field.String("subject").
			Optional().
			Nillable(),
		// The Instance's link origin (SPHERICON_LINK_URL) the message's links were built on, so
		// `sphericon doctor` can warn when the configured origin has since changed (ADR 0036).
		// Nil when the send carried no links of its own (a Transactional send has no Tracker).
		field.String("link_origin").
			Optional().
			Nillable().
			Immutable(),
		// The WhatsApp template the message was handed over with: a failed status that Meta reports
		// later names none, and holds the source for this one (ADR 0079). Nil on another Channel.
		field.String("whatsapp_template_name").Optional().Nillable(),
		field.String("whatsapp_template_language").Optional().Nillable(),
	}
}

func (OutboundMessage) Edges() []ent.Edge {
	return []ent.Edge{
		// The short links of its text and buttons (ADR 0083) die with it.
		edge.To("tracked_links", TrackedLink.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// Its places under the Frequency cap (ADR 0178) die with it: a dropped claim frees them.
		edge.To("frequency_counts", FrequencyCount.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("broadcast", Broadcast.Type).Field("broadcast_id").Unique().Immutable().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("automation", Automation.Type).Field("automation_id").Unique().Immutable().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("automation_version", AutomationVersion.Type).Field("automation_version_id").Unique().Immutable().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("topic", Topic.Type).Field("topic_id").Unique().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("integration", Integration.Type).Field("integration_id").Unique().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("broadcast_recipient", BroadcastRecipient.Type).Field("broadcast_recipient_id").Unique().
			Annotations(entsql.OnDelete(entsql.SetNull), OwnerKey{Field: "broadcast_id"}),
		edge.To("automation_run", AutomationRun.Type).Field("automation_run_id").Unique().
			Annotations(entsql.OnDelete(entsql.SetNull), OwnerKey{Field: "automation_id"}),
		edge.To("contact", Contact.Type).Field("contact_id").Unique().
			Annotations(entsql.OnDelete(entsql.SetNull)),
		edge.To("template", EmailTemplate.Type).Field("template_id").Unique().
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

// Indexes are the message's. No index holds a stamp of what happens after the send (delivered_at,
// opened_at and the like), and the table's fillfactor of 85 leaves room on a page, so that writing one
// mostly stays on the page and touches no index (a HOT update).
func (OutboundMessage) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "idempotency_key").
			Unique().
			StorageKey("outbound_messages_workspace_id_idempotency_key"),
		// The Messages list by period, of one kind or, skipping over the few kinds, of all.
		index.Fields("workspace_id", "kind", "claimed_at"),
		// Usage of an Integration over a trailing window (ADR 0023).
		index.Fields("workspace_id", "integration_id", "sent_at"),
		// A Workspace's sends in a window of time: the reports, the last 24 hours, the Usage and the
		// advice of a Sending domain.
		index.Fields("workspace_id", "sent_at"),
		// A Delivery notice reaches its message by the provider's message id (ADR 0053).
		index.Fields("workspace_id", "provider_message_id").
			StorageKey("outbound_messages_workspace_id_provider_message_id"),
		// A refusal of tracking reaches back to its Destination's messages, in id order, a batch at
		// a time (ADR 0120).
		index.Fields("workspace_id", "destination", "id"),
		// The same reach-back to a message of several Destinations (destinations), which are few.
		index.Fields("destinations").
			Annotations(entsql.IndexType("GIN"), entsql.IndexWhere("destinations IS NOT NULL")),
		// Erasure and contact lookups reach this table by contact; the contact foreign key's
		// index (whole: a key's index cannot be partial).
		index.Fields("workspace_id", "contact_id").
			StorageKey("outbound_messages_workspace_id_contact_id"),
		// A Broadcast's delivery figures: its messages grouped by delivery state (ADR 0015).
		index.Fields("workspace_id", "broadcast_id", "delivery_state"),
		// A Broadcast recipient's message: one per recipient (ADR 0015), whatever its idempotency
		// key, so "is this recipient still pending" is an indexed lookup. Only Broadcast sends
		// carry the column. A claim that meets it is a fault, not a replay. Whole (NULLs are
		// distinct): it is the index of both of the recipient's keys too.
		index.Fields("workspace_id", "broadcast_recipient_id").
			Unique().
			StorageKey("outbound_messages_workspace_id_broadcast_recipient_id_key"),
		// An Enrollment's Step has one message (ADR 0015), whatever its idempotency key. Whole
		// (NULLs are distinct): it is the Enrollment foreign key's index too.
		index.Fields("workspace_id", "automation_run_id", "automation_step_id").
			Unique().
			StorageKey("outbound_messages_workspace_id_automation_run_id_step_key"),
		// The keys that need a lookup by the referenced row: its delete or its restriction check.
		// The Broadcast's and the Integration's are served by the indexes above that lead with them,
		// and the Topic's has none: a Topic goes only with its Workspace, after the messages.
		// The Enrollment's owner key's index (ADR 0250), whole: the Automation's reads lead with it
		// too, so the Automation key needs no index of its own.
		index.Fields("workspace_id", "automation_id", "automation_run_id").
			StorageKey("outbound_messages_workspace_id_automation_id_run"),
		index.Fields("workspace_id", "automation_version_id").
			StorageKey("outbound_messages_workspace_id_automation_version_id"),
		index.Fields("workspace_id", "template_id").
			StorageKey("outbound_messages_workspace_id_template_id"),
	}
}
