package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Integration is a workspace-scoped connection to an external sending provider.
// It is channel-agnostic on purpose: "email" (smtp/ses/inbox), "telegram" (a bot) and "sms" (Twilio);
// another Channel plugs in the same way by adding enum values + a catalog descriptor, with
// no schema reshape. Provider-specific credentials live encrypted in
// config_encrypted (the cleartext JSON shape is owned by the messaging catalog).
type Integration struct {
	ent.Schema
}

func (Integration) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "integrations"},
		Audited{Action: "integration", NameField: NameColumn},
	}
}

func (Integration) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "integrations"}, DiscardMixin{}, RevisionMixin{}}
}

func (Integration) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.String(NameColumn).
			NotEmpty(),
		// The provider's Channel (providers.Provider.Channel), stored for the per-Channel indexes
		// and written from the provider; no default, so a writer cannot pair a provider with a
		// Channel it does not send on by leaving it out. Both are set once, when the Integration is
		// created: what the app keeps for it (an envelope, a quota, an Inbound adapter) depends on its provider.
		field.Enum("channel").
			GoType(channels.Channel("")).
			Immutable(),
		field.Enum("provider").
			GoType(providers.Provider("")).
			Immutable(),
		// Encrypted JSON blob produced by internal/kernel/secrets.Cipher.
		field.String("config_encrypted").
			Sensitive().
			Annotations(Sensitive{}),
		// The Provider account authorized for this send route.
		field.Int64("connection_id").Optional().Nillable(),
		// The Inbound adapter this Integration's provider callbacks are read with (ADR 0254); nil
		// when it names none. The Integration's provider decides which adapters it takes.
		field.Enum("inbound_adapter").
			GoType(inboundadapter.Adapter("")).
			Optional().
			Nillable(),
		// The Form of the adapter's callbacks, set with the SES adapter alone (the only one that
		// reads more than one); nil with every other.
		field.Enum("inbound_form").
			GoType(inboundadapter.Form("")).
			Optional().
			Nillable(),
		// Encrypted JSON of the adapter's settings, the typed settings of its adapter (inbound.Settings:
		// secrets included; a secret that is rotating holds the current and the retiring value),
		// decoded strictly on every read. Never returned by a read.
		field.String("inbound_settings_encrypted").
			Optional().
			Sensitive().
			Annotations(Sensitive{}),
		// The secret key of this Integration's hook, POST /hooks/{ingest_key}: it names the
		// Integration and so its Workspace. It is an address, not the authentication (the
		// adapter's signature or secret is) and regenerating it revokes the old URL.
		field.String("ingest_key").
			NotEmpty().
			Unique().
			Annotations(Sensitive{}, UniqueOverAll{
				Reason: "a hook's address names one Integration for ever: a key a discarded Integration held is never served again",
			}),
		field.Bool("enabled").
			Annotations(Attribute(reasonSetting)),
		field.Bool("is_default").
			Annotations(Attribute(reasonSetting), GivenUpOnDiscard{}).
			Default(false),
		// Provider limit (ADR 0023): the most messages that may leave this Integration
		// per second and per rolling 24 hours. Nil means no limit of that kind.
		field.Int("max_per_second").
			Optional().
			Nillable().
			Positive(),
		field.Int("max_per_day").
			Optional().
			Nillable().
			Positive(),
	}
}

func (Integration) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("connection", Connection.Type).Ref("integrations").Unique().Field("connection_id"),
		edge.To("test_send_receipts", TestSendReceipt.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
		// Purging an Integration (Workspace erasure) deletes its Provider limit state with it.
		edge.To("provider_limiter", ProviderLimiter.Type).
			Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// What the provider last said about it (ADR 0168) dies with it.
		edge.To("provider_state", IntegrationProviderState.Type).
			Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// What a Test inbox kept (ADR 0058) dies with the Integration; only Workspace deletion
		// removes an Integration, since an Integration is archived, never deleted (ADR 0049).
		edge.To("captured_messages", CapturedMessage.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// The chats the bot reached and the Start tokens issued for it die with it likewise.
		edge.To("bindings", Binding.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("start_tokens", StartToken.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// The envelopes a Sending domain's check read through it (ADR 0184) die with it.
		edge.To("envelopes", SendingDomainEnvelope.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (Integration) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "connection_id"),
		// Backs the external Integration list (ADR 0222): the keyset page newest first over (created_at, id) inside one Workspace, which costs the same on every page.
		index.Fields("workspace_id", "created_at", "id"),
		// At most one default provider per (workspace, channel). Partial index so
		// only kept is_default rows are constrained (an archived Integration holds no default).
		index.Fields("workspace_id", "channel").
			Annotations(entsql.IndexWhere("is_default AND discarded_at IS NULL")).
			Unique(),
		// At most one Test inbox per Workspace (ADR 0058); an archived one frees the place,
		// so restoring it while another is kept trips this index.
		index.Fields("workspace_id", "provider").
			StorageKey("integrations_one_inbox_per_workspace").
			Annotations(entsql.IndexWhere("provider = 'inbox' AND discarded_at IS NULL")).
			Unique(),
	}
}
