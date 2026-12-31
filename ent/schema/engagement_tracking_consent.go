package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/trackingconsent"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
)

// EngagementTrackingConsent is the derived row of a Destination's Engagement tracking consent
// (ADR 0120): whether the opens and clicks of the messages to one (Workspace, Channel,
// Destination) may be tracked, `granted` or `denied`, and who recorded it. Its truth is the
// `<channel>.engagement_tracking_granted` / `_denied` Event published in the same
// transaction; the row is what the send path and the recorder read. Absence means nothing is
// recorded and the Workspace's default decides. It is keyed by Destination, never by Contact, so
// a `denied` survives the Contact's Erasure and a re-import (ADR 0021); Erasure deletes a
// `granted`. When the observation that set it occurred is its consent stamp's (ADR 0154). Only
// internal/domain/contacts/engagementtracking writes it.
type EngagementTrackingConsent struct {
	ent.Schema
}

func (EngagementTrackingConsent) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "engagement_tracking_consents"},
	}
}

func (EngagementTrackingConsent) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "engagement_tracking_consents"}}
}

func (EngagementTrackingConsent) Fields() []ent.Field {
	return []ent.Field{
		// Only Erasure uses this link. A merge can leave consent at a Destination
		// that no longer identifies the survivor. The link is never an alias (ADR 0128).
		field.Int64("erasure_contact_id").Optional().Nillable(),
		// The Channel the consent is on.
		field.Enum("channel").
			GoType(channels.Channel("")).
			Immutable(),
		// Normalized Channel-specific Destination: the lower-cased email address, the phone number
		// in E.164, or the Telegram user id a Binding names. On sms the Erasure of the Contact whose
		// phone it was rekeys a `denied` to the number's hash (phone.Hash), as it does an opt-out
		// (ADR 0021): the refusal outlives the person, the number does not.
		field.String("destination").
			NotEmpty(),
		// Whether the Destination agreed to be tracked. A `denied` is replaced only by the person's
		// own grant (ADR 0121); the observations of one Destination are serialized and ordered by
		// its consent stamp (ADR 0154).
		field.Enum("state").
			GoType(trackingconsent.State("")).
			Annotations(Attribute("the latest admitted observation of the Destination; consentstamps orders and serializes every write of it")),
		// Who recorded the consent: the person on a page reached from a message (page), a member
		// on the Contact card (manual), the customer through the API or an import (imported), an
		// On-site form's checkbox (onsite_form).
		field.Enum("provenance").
			GoType(provenance.Tracking("")),
		// A grant was given through the link of a Captured message (ADR 0058). It holds for a send that
		// is captured too; for every other one a `granted` row with it reads as nothing recorded, and a
		// `denied` row stays `denied`.
		field.Bool("captured_grant").
			Default(false).
			Annotations(Attribute("how far a grant counts; a later decision from a delivered message clears it")),
	}
}

func (EngagementTrackingConsent) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("erasure_contact", Contact.Type).Field("erasure_contact_id").Unique().Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

func (EngagementTrackingConsent) Indexes() []ent.Index {
	return []ent.Index{
		// Finds consent left at a dropped Destination when erasing the survivor.
		index.Fields("workspace_id", "erasure_contact_id").StorageKey("engagement_tracking_consents_ws_erasure_contact"),
		// Backs the Engagement tracking consent list, newest first by id (ADR 0342).
		index.Fields("workspace_id", "id"),
		// One consent per (Channel, Destination) per Workspace; the send path and the recorder read
		// it by that key.
		index.Fields("workspace_id", "channel", "destination").
			Unique().
			StorageKey("engagement_tracking_consents_ws_channel_dest"),
	}
}
