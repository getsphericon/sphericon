package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// UnsubscribeSourceIndex is the Unsubscribe's key: one opt-out per (Channel, Destination, Sending
// source).
const UnsubscribeSourceIndex = "unsubscribes_ws_channel_dest_source"

// Unsubscribe is a per-(workspace, channel, destination, sending source) opt-out
// from marketing. It is keyed by destination — not by contact — so it survives
// contact deletion and re-import (the GDPR-erasure case: the opt-out is the
// minimum data retained to honor the refusal). Absence means subscribed: there
// is no positive subscription row and no "subscribed" flag on the Contact;
// resubscribing deletes the row.
//
// The sending source (sendingsource.Source) is automatic, never hand-authored — it IS the sender:
// `broadcasts` (shared by every broadcast), `automation` with the Automation's id (one per
// automation), `topic` with the Topic's id (the subject several senders share, ADR 0276), and the
// reserved `everything` scope (the deliberate "leave entirely" opt-out). A per-source unsubscribe never silently loses the whole
// contact. Distinct from Suppression: an unsubscribe is per-source and
// toggleable, where Suppression is global and a compliance ratchet.
type Unsubscribe struct {
	ent.Schema
}

func (Unsubscribe) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "unsubscribes"},
		entsql.WithUpsert(true),
	}
}

func (Unsubscribe) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "unsubscribes"}}
}

func (Unsubscribe) Fields() []ent.Field {
	return []ent.Field{
		// The channel this opt-out applies to.
		field.Enum("channel").
			GoType(channels.Channel("")),
		// Normalized channel-specific destination: the lower-cased email address, the Telegram
		// user id, or the phone number in E.164, which becomes its hash (phone.Hash) when the
		// Contact whose phone it was is erased (ADR 0021).
		field.String("destination").
			NotEmpty(),
		// The kind of the sending source the destination opted out of: `broadcasts`, `automation`,
		// `topic`, or the reserved `everything`; an `automation` source names its Automation in
		// automation_id and a `topic` source its Topic in topic_id, and no other kind names either
		// (sendingsource.Of, the one way a row is read back).
		field.Enum("sending_source").
			GoType(sendingsource.Kind("")),
		// The Automation of an `automation` sending source; nil on every other kind. Automations
		// are archived, never deleted (ADR 0100), so the reference outlives nothing.
		field.Int64("automation_id").
			Optional().
			Nillable(),
		// The Topic of a `topic` sending source; nil on every other kind. Topics are archived, never
		// deleted (ADR 0276), so the reference outlives nothing.
		field.Int64("topic_id").
			Optional().
			Nillable(),
		// How the person stopped, on every Channel: a STOP keyword (or `/stop`), a message's
		// unsubscribe button or link (on email the page a message's link leads to), a mailbox
		// provider's one-click request (`List-Unsubscribe-Post`, email only), a blocked bot, a send
		// the provider refused because the number had opted out at the provider, by hand through
		// the app or the API (an off-channel opt-out), by an import from another platform (ADR 0138),
		// by following a Contact's changed email or phone (ADR 0265), or by a Rule's Action or an Automation's
		// Step (ADR 0277). Every write sets it
		// (unsubscribes.Add); it is not personal data, so it outlives an Erasure with the row (ADR
		// 0213). The opt-out means the same whatever way it was made, but for who may lift it: only an `api` one
		// is lifted by the customer's server, and a later opt-out by any other way takes it over (ADR 0270, ADR 0277).
		field.Enum("via").
			GoType(unsubscribevia.Via("")).
			Optional().
			Nillable(),
		// The contact this destination belongs to, when known. Display only;
		// the opt-out is keyed by destination and outlives the contact (ON DELETE SET NULL;
		// Erasure clears it and the refusal stays). Nullable.
		field.Int64("contact_id").
			Optional().
			Nillable(),
		// The person returned by the link of a Captured message (ADR 0058): the opt-out is lifted for a
		// send that is captured too, and stands for every other send and every read.
		field.Bool("returned_by_capture").
			Default(false).
			Annotations(Attribute("how far a return counts; a return from a delivered message deletes the row and a new opt-out replaces it")),
	}
}

func (Unsubscribe) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("contact", Contact.Type).Field("contact_id").Unique().
			Annotations(entsql.OnDelete(entsql.SetNull)),
		edge.To("automation", Automation.Type).Field("automation_id").Unique().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("topic", Topic.Type).Field("topic_id").Unique().
			Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}

func (Unsubscribe) Indexes() []ent.Index {
	return []ent.Index{
		// Backs the Unsubscribe list, newest first by id (ADR 0342).
		index.Fields("workspace_id", "id"),
		// One opt-out per (channel, destination, sending source) per workspace;
		// lets the unsubscribe link upsert idempotently. Its leading columns also
		// serve the layered eligibility check and display by (channel, destination).
		// Its NULLs count as one value (NULLS NOT DISTINCT): every source but an Automation's
		// has no automation_id, and every one but a Topic's no topic_id.
		index.Fields("workspace_id", "channel", "destination", "sending_source", "automation_id", "topic_id").
			Unique().
			Annotations(entsql.IndexNullsNotDistinct()).
			StorageKey(UnsubscribeSourceIndex),
		// Erasure and contact lookups reach this table by contact; the contact foreign key's
		// index (whole: a key's index cannot be partial).
		index.Fields("workspace_id", "contact_id").
			StorageKey("unsubscribes_workspace_id_contact_id"),
		// The opt-outs of one Automation or Topic, read for a set of Contacts: the Contact list's filter
		// by a Topic left, and the audience of a Broadcast or of an Automation. The foreign keys'
		// indexes too.
		index.Fields("workspace_id", "automation_id").
			StorageKey("unsubscribes_workspace_id_automation_id"),
		index.Fields("workspace_id", "topic_id").
			StorageKey("unsubscribes_workspace_id_topic_id"),
	}
}
