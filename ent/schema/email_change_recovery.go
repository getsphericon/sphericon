package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// EmailChangeRecovery marks one confirmed change that its previous mailbox can undo.
// Its id orders changes of the same User under the User row lock.
type EmailChangeRecovery struct {
	ent.Schema
}

func (EmailChangeRecovery) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "email_change_recoveries"},
	}
}

func (EmailChangeRecovery) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (EmailChangeRecovery) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// The Notice may wait in the queue. Its lifetime begins when the link is issued.
		field.Time("expires_at").Optional().Nillable().Annotations(Attribute("mail delivery sets the signed link deadline")),
		field.Int64("user_id").
			Immutable(),
	}
}

func (EmailChangeRecovery) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("email_change_recoveries").
			Field("user_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (EmailChangeRecovery) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "id"),
	}
}
