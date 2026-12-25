package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
)

// Confirmation is the derived read-model row for a confirmed subscription on a (workspace,
// channel, destination) (ADR 0013, 0077). It is the positive mirror of Unsubscribe: presence means
// "confirmed", and it is keyed by destination — not by contact — so the eligibility gate is a
// single fast lookup symmetric with the negative layers. The source of truth is the immutable
// marketing.confirmed Event; this row is the projection, so there is no "confirmed" flag on the
// Contact (ADR 0001/0011 pattern).
//
// Marketing email requires it when the Workspace uses confirmed opt-in or the Contact came from
// a Data source (ADR 0339). On sms it is always required (ADR 0077). A deliberate "everything"
// unsubscribe deletes the row (stale consent never silently reactivates); the Event log is
// preserved. A Confirmation is replaced only by a stronger one (confirmations.Stronger).
type Confirmation struct {
	ent.Schema
}

func (Confirmation) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "confirmations"},
		entsql.WithUpsert(true),
	}
}

func (Confirmation) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "confirmations"}}
}

func (Confirmation) Fields() []ent.Field {
	return []ent.Field{
		// The channel this confirmation applies to.
		field.Enum("channel").
			GoType(channels.Channel("")),
		// Normalized channel-specific destination: the lower-cased email address, or the phone
		// number in E.164.
		field.String("destination").
			NotEmpty(),
		// How the confirmation was obtained. "double_opt_in" is the gold standard
		// (the recipient clicked the link); "grandfathered" is written by the
		// policy-enablement backfill (admin asserts a prior-consent basis);
		// "imported" is asserted by an API client or an import for consent it collected itself,
		// with its evidence; "keyword" is a START the person texted (ADR 0077); "carried" is an email
		// Confirmation that followed its Contact to a new address, the weakest of all (ADR 0274).
		field.Enum("provenance").
			GoType(provenance.Confirmation("")),
		// The evidence of an imported Confirmation, as its marketing.confirmed Event carries it
		// (ADR 0077): the consent wording the person was shown, where it was collected, and the
		// brand it was given to. Null on a Confirmation that carries none (a double opt-in, a
		// keyword).
		field.String("wording").
			Optional().
			Nillable(),
		field.String("source").
			Optional().
			Nillable(),
		field.String("brand").
			Optional().
			Nillable(),
		// The contact this destination belongs to, when known. Display only; the
		// confirmation is keyed by destination. It is consent proof for that person, so it
		// dies with the Contact (ON DELETE CASCADE; Erasure deletes it, ADR 0021). Nullable.
		field.Int64("contact_id").
			Optional().
			Nillable(),
		// Possession of the Destination was shown by the link of a Captured message (ADR 0058): the
		// Confirmation counts only for a send that is captured too, and a proof from a delivered message
		// replaces it.
		field.Bool("captured").
			Default(false).
			Annotations(Attribute("how the proof arrived; a later proof replaces the row whole")),
	}
}

func (Confirmation) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("contact", Contact.Type).Field("contact_id").Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (Confirmation) Indexes() []ent.Index {
	return []ent.Index{
		// Backs the external Confirmation list (ADR 0222): the keyset page newest first over (created_at, id) inside one Workspace, which costs the same on every page.
		index.Fields("workspace_id", "created_at", "id"),
		// One confirmation per (channel, destination) per workspace; the positive
		// eligibility gate reads it, and the confirm link upserts idempotently.
		index.Fields("workspace_id", "channel", "destination").
			Unique().
			StorageKey("confirmations_ws_channel_dest"),
		// Erasure and contact lookups reach this table by contact. Not partial: it is also the
		// contact foreign key's index.
		index.Fields("workspace_id", "contact_id").
			StorageKey("confirmations_workspace_id_contact_id"),
	}
}
