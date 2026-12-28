package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// OrganizationIdempotencyKey is an IdempotencyKey an Organization token sent (ADR 0222, ADR 0412).
// It is a table of its own: an Organization token belongs to no Workspace, and an API token and an
// Organization token with the same id never share a key. Its shared columns mean what IdempotencyKey's do.
// made_invitations is what the key's request invited, written in the transaction that did, so that a
// takeover sends no second email: it holds no link.
type OrganizationIdempotencyKey struct{ ent.Schema }

func (OrganizationIdempotencyKey) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "organization_idempotency_keys"}, entsql.WithUpsert(true)}
}

func (OrganizationIdempotencyKey) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (OrganizationIdempotencyKey) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("organization_token_id").Immutable(),
		field.String("key").
			NotEmpty().
			Immutable(),
		field.String("request_hash").
			NotEmpty().
			Immutable(),
		field.Int64("made_workspace_id").
			Annotations(Attribute("the Workspace the key's request made, set in the transaction that made it, so a takeover makes no second one"),
				NoKey{Reason: "a snapshot: it outlives the Workspace, whose deletion must not let a retry make another"}).
			Optional().
			Nillable(),
		field.Bytes("made_invitations").
			Optional(),
		field.Int("generation").
			Annotations(Attribute("the fence of the key's settle: raised in place by a takeover, matched by complete and abandon")).
			Default(1).
			Positive(),
		field.Time("leased_at").
			Annotations(Attribute(reasonExpiry), entsql.Default("CURRENT_TIMESTAMP")).
			Default(time.Now),
		field.Time("completed_at").
			Annotations(Latch()).
			Optional().
			Nillable(),
		field.Int("response_status").
			Annotations(Attribute(reasonWithMachine)).
			Optional().
			Nillable(),
		field.JSON("response_headers", map[string][]string{}).
			Optional(),
		field.Bytes("response_body").
			Optional(),
	}
}

func (OrganizationIdempotencyKey) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("organization_token", OrganizationToken.Type).
			Ref("idempotency_keys").
			Field("organization_token_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (OrganizationIdempotencyKey) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("organization_token_id", "key").Unique(),
		// Backs the prune by age (idempotencykeys.Prune).
		index.Fields("created_at"),
	}
}
