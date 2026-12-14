package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// Erasure is one row of a Workspace's Erasures Export stream (ADR 0045, GLOSSARY: Export
// stream): the keys an Erasure matched on, so a warehouse consumer deletes the same rows.
// It is an Enterprise table: only the ee/export bus subscriber writes it (one row per
// `contact.erased` message, deduplicated by the envelope id). It is never deleted for its age (ADR
// 0215): only the erase of its Workspace removes it. The addresses are never stored, only
// their SHA-256, and the contact id is a plain number with no edge: the Contact is gone.
type Erasure struct {
	ent.Schema
}

func (Erasure) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "erasures"},
		entsql.WithUpsert(true),
	}
}

func (Erasure) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WrittenXIDMixin{}, WorkspaceMixin{Ref: "erasures"}}
}

func (Erasure) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// The bus envelope id: the dedupe key that makes at-least-once redelivery write
		// the row once.
		field.String("erasure_key").
			NotEmpty().
			Immutable(),
		// The erased Contact, which outlives nothing: its row is gone, so the id is not
		// verified. Absent for an address or an anonymous Visitor with no Contact.
		field.Int64("contact_id").
			Optional().
			Nillable().
			Immutable().
			Annotations(NoKey{
				Reason: "tombstone of an erased Contact: its row is gone, so there is nothing for a key to point at",
			}),
		// The customer's own id for the person; empty when there was none to give.
		field.String("subject_id").
			Default("").
			Immutable(),
		// The anonymous devices erased with the Contact, each with the namespace its id is in (ADR 0236).
		field.JSON("visitors", []visitornamespace.Visitor{}).
			Immutable(),
		// SHA-256 (hex) of the lowercased address and of the phone, never the value itself, sealed with
		// the Instance's cipher (ADR 0045): a phone's hash is reversed by trying every number, so the
		// database holds only ciphertext, and the stream opens it for the Workspace's consumer. The
		// keyset's re-encryption sweep is the one writer after the insert.
		field.String("email_hash_encrypted").
			Optional().
			Nillable(),
		field.String("phone_hash_encrypted").
			Optional().
			Nillable(),
		// When the Erasure happened.
		field.Time("erased_at").
			Annotations(Attribute(reasonHistory)).
			Immutable(),
	}
}

func (Erasure) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "erasure_key").Unique().StorageKey("erasures_workspace_id_erasure_key"),
		// Backs the Erasures stream (ADR 0251): the keyset page over (written_xid, id).
		index.Fields("workspace_id", "written_xid", "id"),
	}
}
