package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsetup"
)

// SendingSetupSubmission remembers the outcome of one caller's setup request (ADR 0306).
type SendingSetupSubmission struct{ ent.Schema }

func (SendingSetupSubmission) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.WithUpsert(true)}
}

func (SendingSetupSubmission) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "sending_setup_submissions"}}
}

func (SendingSetupSubmission) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.Int64("caller_id").Immutable().
			Annotations(NoKey{Reason: "the caller identity scopes recovery even if their Membership changes"}),
		field.Enum("operation").GoType(sendingsetup.Operation("")).Immutable(),
		field.UUID("submission_key", pgtype.UUID{}).Immutable(),
		field.String("sealed_fingerprint").Sensitive().Immutable(),
		field.Int("generation").Positive().
			Annotations(Attribute("fences attempts that lose a lease")),
		field.Time("leased_at").
			Annotations(Attribute(reasonExpiry)),
		field.Int64("connection_id").Optional().Nillable().
			Annotations(NoKey{Reason: "the outcome identifies the original Connection even after it is removed"}),
		field.Int64("sender_id").Optional().Nillable().
			Annotations(NoKey{Reason: "the outcome identifies the original sender even after it is removed"}),
		field.Int64("remote_target").Optional().Nillable().
			Annotations(Attribute("the Provider claim key guards unresolved writes across submissions")),
		field.String("remote_hook_digest").Optional().Nillable().Sensitive(),
		field.JSON("sender_errors", map[string][]string{}).Optional(),
		field.Enum("setup_state").GoType(sendingsetup.State("")).
			Annotations(Machine()),
	}
}

func (SendingSetupSubmission) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "caller_id", "operation", "submission_key").
			StorageKey("sending_setup_submission_identity").Unique(),
	}
}
