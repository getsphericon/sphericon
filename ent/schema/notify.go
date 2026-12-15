package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Notify is the Notify row (ADR 0125, ADR 0168): one run of a Notify, the Action of a Rule or a
// Step of an Automation, that mails chosen Members a Notice about a Contact. It records the
// Contact, the source that ran it, the outcome (queued, or skipped with its reason) and the moment
// (created_at). It is unique on its source, so a second run finds the row and does nothing, and the
// hourly cap counts the queued rows of the last hour. It is never deleted for its age (ADR 0215),
// and it goes with its Contact on Erasure.
type Notify struct {
	ent.Schema
}

func (Notify) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "notifies"}, entsql.WithUpsert(true)}
}

func (Notify) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "notifies"}}
}

func (Notify) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// The notify row dies with its Contact (ON DELETE CASCADE; Erasure deletes it).
		field.Int64("contact_id").
			Immutable(),
		// The Rule Firing whose Action ran and the Action's position in the version the Firing ran:
		// the row's source, unique together. Null for a Step's Notify.
		field.Int64("firing_id").
			Optional().
			Nillable().
			Immutable(),
		field.Int("action_index").
			Optional().
			Nillable().
			Immutable(),
		// How the Notify ended: `queued` (a Notice's event was published), or `skipped` with its reason.
		field.Enum("outcome").
			Values("queued", "skipped").
			Immutable(),
		// Why a skipped Notify did nothing, in the order of the checks: `no_members` (every chosen
		// Member has left the Workspace), `no_system_sender` (the Instance has no outbound mail) or
		// `notify_cap` (the Workspace's hourly cap of queued Notifies was reached). Null when queued.
		field.Enum("skip_reason").
			Values("no_members", "no_system_sender", "notify_cap").
			Optional().
			Nillable().
			Immutable(),
	}
}

func (Notify) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("contact", Contact.Type).Field("contact_id").Unique().Required().Immutable().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("firing", RuleFiring.Type).Field("firing_id").Unique().Immutable().
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (Notify) Indexes() []ent.Index {
	return []ent.Index{
		// One row per Firing and Action position: a second run of the Action finds it.
		index.Fields("workspace_id", "firing_id", "action_index").
			Unique().
			StorageKey("notifies_workspace_firing_action"),
		// The hourly cap and Needs attention read the Workspace's rows of an outcome in the last hour.
		index.Fields("workspace_id", "outcome", "created_at"),
		// The contact foreign key's index: deleting a Contact finds its rows by it.
		index.Fields("workspace_id", "contact_id"),
		// The firing foreign key's index.
		index.Fields("workspace_id", "firing_id"),
	}
}
