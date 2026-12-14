package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// IdempotencyKey is an `Idempotency-Key` an API token sent with a request that creates or acts, and
// the answer the first request got (ADR 0222). The key is the token's own: two tokens may use the
// same value. The row is written when the first request starts, which makes a repeat that arrives
// meanwhile a conflict, and completed with the answer, which a repeat gets again. It lives 24 hours
// (idempotencykeys.Lifetime) and ends with its token and its Workspace.
type IdempotencyKey struct{ ent.Schema }

func (IdempotencyKey) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "idempotency_keys"}, entsql.WithUpsert(true)}
}

func (IdempotencyKey) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "idempotency_keys"}}
}

func (IdempotencyKey) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.Int64("api_token_id").Immutable(),
		// The value the client chose; its length is the contract's bound (bounds.IdempotencyKey).
		field.String("key").
			NotEmpty().
			Immutable(),
		// The SHA-256 of the request: its operation, its path and query and its body. A repeat with another
		// hash is refused.
		field.String("request_hash").
			NotEmpty().
			Immutable(),
		// When the first request finished with an answer worth keeping; null while it runs. A request
		// that failed on the server's side is not kept: its row is deleted, so a retry runs again.
		field.Time("completed_at").
			Annotations(Latch()).
			Optional().
			Nillable(),
		// The answer of the first request: its status, the headers a client reads (Content-Type,
		// Location, ETag) and its body.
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

func (IdempotencyKey) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("api_token", ApiToken.Type).
			Ref("idempotency_keys").
			Field("api_token_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (IdempotencyKey) Indexes() []ent.Index {
	return []ent.Index{
		// One answer per token and key; the lookup of a request.
		index.Fields("workspace_id", "api_token_id", "key").Unique(),
		// Backs the prune by age (idempotencykeys.Prune).
		index.Fields("created_at"),
	}
}
