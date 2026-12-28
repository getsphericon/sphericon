package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"entgo.io/ent/schema/mixin"
)

// Hold is a Staff hold (ADR 0009): one reversible freeze of a Workspace's outbound
// sending, set through the licensed Staff surface or Service endpoints under a key
// its setter chooses. Several coexist per Workspace; each lapses at its expiry, which the setter
// must renew, and the send path ignores an expired row at once (a read compares
// expires_at with the clock; nothing deletes it). A hold of a whole Organization is an
// OrganizationHold.
type Hold struct {
	ent.Schema
}

func (Hold) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "holds"},
		entsql.WithUpsert(true),
		Audited{Action: "hold", NameField: "key"},
	}
}

func (Hold) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "holds"}, holdTerms{}}
}

// holdTerms is what a Staff hold states, whether it is a Workspace's (Hold) or an Organization's
// (OrganizationHold).
type holdTerms struct{ mixin.Schema }

func (holdTerms) Fields() []ent.Field {
	return []ent.Field{
		// The setter's key, unique within the setter's namespace of the Workspace or Organization.
		field.String("key").
			NotEmpty().
			Immutable(),
		// A machine reason code.
		field.String("reason_code").
			NotEmpty(),
		// The message shown to the people held, as given.
		field.String("message").
			NotEmpty(),
		// Where the Workspace's Owners and Admins can resolve the hold, shown as a link
		// next to the message. Absent when the setter gave none.
		field.String("action_url").
			Optional().
			Nillable(),
		// An expired hold renewed under the same key begins a new continuous hold.
		field.Time("reactivated_at").Optional().Nillable().
			Annotations(Attribute("dates the start of the current Staff hold after a lapse")),
		field.Time("expires_at").
			Annotations(Attribute(reasonExpiry)),
		// The Staff member that owns the key. Service holds have no Staff owner and
		// retain their shared key space across credentials.
		field.Int64("staff_member_id").Optional().Nillable().Immutable().
			Annotations(Sensitive{}, NoKey{
				Reason: "snapshot of the authenticated Staff setter's id, kept without an edge so a hold cannot resolve a Staff identity",
			}),
		// The display label of the setter that last set it.
		field.String("set_by").
			NotEmpty(),
	}
}

const HoldSetterKeyIndex = "holds_workspace_key_setter"

func (Hold) Indexes() []ent.Index {
	return []ent.Index{
		// One Hold per key and Staff owner per Workspace: the NULL owner of Service holds is one
		// value (NULLS NOT DISTINCT), so they share one key space.
		index.Fields("workspace_id", "key", "staff_member_id").
			Unique().
			Annotations(entsql.IndexNullsNotDistinct()).
			StorageKey(HoldSetterKeyIndex),
	}
}
