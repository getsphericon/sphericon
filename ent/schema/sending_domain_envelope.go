package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/domainname"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingenvelope"
)

// SendingDomainEnvelope is what the last check of a Sending domain read of its envelope at one
// email Integration whose Provider keeps it as a setting of its own (ADR 0184).
// One row per (Sending domain, Integration) stores the latest Provider and DNS results.
type SendingDomainEnvelope struct {
	ent.Schema
}

func (SendingDomainEnvelope) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "sending_domain_envelopes"}, entsql.WithUpsert(true)}
}

func (SendingDomainEnvelope) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "sending_domain_envelopes"}}
}

func (SendingDomainEnvelope) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.Int64("sending_domain_id").
			Immutable(),
		field.Int64("integration_id").
			Immutable(),
		// What the read found: the provider's own envelope, a custom MAIL FROM, or no answer (no
		// permission, no identity of the domain, a timeout).
		field.Enum("state").
			GoType(sendingenvelope.State("")).
			Annotations(Attribute(reasonLatest)),
		// The custom MAIL FROM domain set at the provider; only a custom envelope has one.
		field.String("mail_from_domain").
			Optional().
			Nillable(),
		// The provider's status of the custom MAIL FROM domain.
		field.Enum("mail_from_status").
			GoType(providers.MailFromStatus("")).
			Annotations(Attribute(reasonLatest)).
			Optional().
			Nillable(),
		// What the provider does with a send while the custom domain's MX record fails.
		field.Enum("mail_from_on_mx_failure").
			GoType(providers.MXFailureBehavior("")).
			Annotations(Attribute(reasonLatest)).
			Optional().
			Nillable(),
		// Owner and Provider-supplied values of the records checked independently in DNS.
		field.String("record_host").Optional().Nillable(),
		field.String("mx_exchanger").Optional().Nillable(),
		field.Uint32("mx_preference").Optional().Nillable(),
		field.String("spf_include").Optional().Nillable(),
		field.String("recommended_txt").Optional().Nillable(),
		field.Enum("mail_from_mx_status").GoType(domainname.RecordStatus("")).Default(string(domainname.RecordUnknown)).Annotations(Attribute(reasonLatest)),
		field.Enum("mail_from_spf_status").GoType(domainname.RecordStatus("")).Default(string(domainname.RecordUnknown)).Annotations(Attribute(reasonLatest)),
		// When the envelope was read.
		field.Time("checked_at").
			Annotations(Attribute(reasonLatest)),
	}
}

func (SendingDomainEnvelope) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("sending_domain", SendingDomain.Type).
			Ref("envelopes").
			Field("sending_domain_id").
			Unique().
			Required().
			Immutable(),
		edge.From("integration", Integration.Type).
			Ref("envelopes").
			Field("integration_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (SendingDomainEnvelope) Indexes() []ent.Index {
	return []ent.Index{
		// One read per (Sending domain, Integration); serves the Sending domain's foreign key.
		index.Fields("workspace_id", "sending_domain_id", "integration_id").
			Unique().
			StorageKey("sending_domain_envelopes_workspace_domain_integration"),
		// Serves the Integration's foreign key.
		index.Fields("workspace_id", "integration_id").
			StorageKey("sending_domain_envelopes_workspace_id_integration_id"),
	}
}
