package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/whatsappobservation"
)

// WhatsAppUserKey is the second key of a WhatsApp Destination (ADR 0155): the business-scoped user
// id a webhook carries, and the number it stands for. A user id is valid within one business
// portfolio and names one person there, so it is unique across the portfolios of a Workspace and
// the row needs no portfolio. Like an Unsubscribe it is kept by the Destination, not on a Contact:
// an Erasure deletes it, unless an opt-out stands, and then keeps the number's hash (ADR 0021).
// While the number is unknown the row holds the Consent observations waiting for it. The row is
// what serializes a webhook that learns the number and one that brings only the id. Only
// internal/domain/contacts/whatsappkeys writes it.
type WhatsAppUserKey struct {
	ent.Schema
}

func (WhatsAppUserKey) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "whatsapp_user_keys"}, entsql.WithUpsert(true)}
}

func (WhatsAppUserKey) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "whatsapp_user_keys"}}
}

func (WhatsAppUserKey) Fields() []ent.Field {
	return []ent.Field{
		field.String("whatsapp_user_id").
			NotEmpty().
			Immutable().
			Annotations(NoKey{Reason: "Meta's id of a person, not a row of ours"}),
		// The number in E.164 or, once its Contact was erased, its hash (phone.Hash); nil until a
		// webhook carries both the id and the number.
		field.String("destination").
			Optional().
			Nillable(),
		// The observations that wait for the number, the latest of each kind; empty once it is known.
		field.JSON("waiting", []whatsappobservation.Waiting{}).
			Optional(),
		// The Contact whose announced change of identifiers made this key, nil for any other key and
		// once that Contact is gone. The key may name a number the Contact does not hold, so an
		// Erasure and a Privacy lookup find it by the Contact (ADR 0155).
		field.Int64("contact_id").
			Optional().
			Nillable(),
	}
}

func (WhatsAppUserKey) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("contact", Contact.Type).Field("contact_id").Unique().
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

func (WhatsAppUserKey) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "whatsapp_user_id").
			Unique().
			StorageKey("whatsapp_user_keys_ws_user"),
		// An Erasure and a Data export find the keys of a number.
		index.Fields("workspace_id", "destination"),
		// An Erasure and a Privacy lookup find the keys a Contact's change of identifiers made.
		index.Fields("workspace_id", "contact_id"),
	}
}
