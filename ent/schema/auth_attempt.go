package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AuthAttempt is the failed-attempt counter of one normalized email for one action
// kind (ADR 0025). It follows the account, not the source IP, so a distributed
// guessing attack on one account hits one counter, and it lives in Postgres so the
// count is exact across replicas. It has no Workspace (a User is not Workspace-owned)
// and no edge to User: rows are written for unknown emails too, so the table cannot
// be used to enumerate accounts. Only internal/accounts and ee/staff (through
// accounts.Attempts) read and write it. A Staff member's failures count under their own
// kind, so they never share a counter with a User of the same address.
type AuthAttempt struct {
	ent.Schema
}

func (AuthAttempt) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "auth_attempts"},
		entsql.WithUpsert(true),
	}
}

func (AuthAttempt) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (AuthAttempt) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// The counter key: an address in its Email case, whether or not an account exists, or the
		// key of a counter that is no address ("user:7", "confirmation:<workspace>:<hash>"). It is
		// deliberately a plain string, not an emailaddress.Address (a deviation from ADR 0244's
		// field list), because the column holds both.
		field.String("email").
			NotEmpty().
			Immutable(),
		field.Enum("kind").
			Values("login", "staff_login", "password_reset", "sign_up", "email_change", "test_send_user", "test_send_workspace", "confirmation").
			Immutable(),
		// Failures since the window opened.
		field.Int("failures").
			Default(0),
		// The most recent failure: the window and the delay are measured from it.
		field.Time("last_attempt_at").
			Annotations(Attribute(reasonLatest)),
	}
}

func (AuthAttempt) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("email", "kind").Unique(),
		// The purge job scans by age.
		index.Fields("last_attempt_at"),
	}
}
