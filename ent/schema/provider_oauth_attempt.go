package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// ProviderOAuthAttempt binds a short-lived OAuth callback to the initiating Workspace and actor.
type ProviderOAuthAttempt struct {
	ent.Schema
}

func (ProviderOAuthAttempt) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "provider_oauth_attempts"}}
}

func (ProviderOAuthAttempt) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "provider_oauth_attempts"}}
}

func (ProviderOAuthAttempt) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.String("state_hash").NotEmpty().Unique().Immutable().Sensitive(),
		field.String("actor_id").NotEmpty().Immutable(),
		field.String("payload_encrypted").NotEmpty().Immutable().Sensitive().Annotations(Sensitive{}),
		field.Time("expires_at").Immutable().Annotations(Attribute(reasonExpiry)),
	}
}

func (ProviderOAuthAttempt) Indexes() []ent.Index {
	return []ent.Index{index.Fields("workspace_id", "expires_at")}
}
