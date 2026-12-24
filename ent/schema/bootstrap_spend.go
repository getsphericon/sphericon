package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
)

// BootstrapSpend is the one row that says the Instance's bootstrap token has minted its API token
// (ADR 0372), written in the transaction that mints and never removed: it outlives the token and
// the Workspace it was minted in. It belongs to the Instance, not a Workspace (no Workspace edge,
// no scoped wrapper), and its owner is internal/domain/identity/apitokens. Row id 1 is made by the
// bootstrap; its created_at is when.
type BootstrapSpend struct {
	ent.Schema
}

func (BootstrapSpend) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "bootstrap_spend"},
		entsql.WithUpsert(true),
	}
}

func (BootstrapSpend) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}
