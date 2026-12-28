package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// ConnectionProviderState is what the provider last said about one Connection's account (ADR 0327,
// ADR 0168): its quota, its standing and a refusal of its credentials. One read per Connection and
// the sends through it write it, so it lives beside the Connection and moves nothing of it; one row
// per Connection, made with it. Every Sending integration through the Connection reads it.
type ConnectionProviderState struct {
	ent.Schema
}

func (ConnectionProviderState) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "connection_provider_state"},
	}
}

func (ConnectionProviderState) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "connection_provider_states"}}
}

func (ConnectionProviderState) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("connection_id").
			Unique().
			Immutable(),
		// Provider-reported quota (ADR 0023): what SES GetSendQuota last said about the account,
		// folded into the Connection's ceiling by the minimum rule. Nil means the provider reported none.
		field.Int("provider_max_per_second").
			Optional().
			Nillable(),
		field.Int("provider_max_per_day").
			Optional().
			Nillable(),
		// The account's standing (ADR 0067) is, like provider_max_*, a reading of the provider
		// that each successful read overwrites whole, not a state the platform moves: nobody
		// asks when it changed, and provider_quota_checked_at says when it was read. A save of
		// new credentials clears it, as it may name another account. The Owners are told of a change
		// (ADR 0327): the writer of a reading locks the row and compares it with the one before.
		//
		// What the provider last said it is doing about the account (SES EnforcementStatus);
		// nil is nothing. `shutdown` holds every send through the Connection until a read
		// finds the account sending again; `probation` is a warning.
		field.Enum("provider_enforcement").
			GoType(providers.Enforcement("")).
			Optional().
			Nillable(),
		// Whether the provider last said the account is in its sandbox, delivering only to
		// verified addresses (SES without production access); a warning, not a hold.
		field.Bool("provider_sandbox").
			Annotations(Attribute(reasonLatest)),
		// When a send found the provider refusing the Connection's credentials (Telegram's 401):
		// every Integration through it is held (provider_refused) until its credentials are saved
		// again, which clears it. Nil is not refused. Unlike provider_enforcement it is found at
		// send time, not read from the provider.
		field.Time("provider_refused_at").
			Annotations(Machine()).
			Optional().
			Nillable(),
		// Why the app cannot use the Connection's stored settings (ADR 0349), and since when: it holds
		// every Integration through the Connection (settings_unusable) until a new authorization, or
		// until a later manifest reads them. Both are nil while they are usable.
		field.Enum("settings_fault").
			GoType(providers.SettingsFault("")).
			Optional().
			Nillable(),
		field.Time("settings_stopped_at").
			Annotations(Machine()).
			Optional().
			Nillable(),
		// Since when the provider has not answered the account (ADR 0327): the first pause of its
		// calls that a send met. Nil is an account that answers, or nothing known of it. Any answer
		// of the provider clears the five silent_ columns, and a save of new credentials too.
		field.Time("silent_since").
			Annotations(Attribute("stamped by the first pause a send meets and cleared by any answer")).
			Optional().
			Nillable(),
		// When a send last found the account silent. A silence not heard of for long, and not told of,
		// is over: the next pause starts it anew.
		field.Time("silent_heard_at").
			Annotations(Attribute(reasonLatest)).
			Optional().
			Nillable(),
		// Until when a send put off for the silence waits: whether anything waits for the account.
		field.Time("silent_waiting_until").
			Annotations(Attribute(reasonLatest)).
			Optional().
			Nillable(),
		// When the silence had lasted an hour with something waiting: its Notice was published, and
		// Needs attention shows it until the provider answers.
		field.Time("silence_reported_at").
			Annotations(Attribute("published once for one silence, cleared with it")).
			Optional().
			Nillable(),
		// When the Notice of the silence was issued to the Owners, so that its end is told to those
		// who were told of it, and only to them. Cleared as its end is published.
		field.Time("silence_told_at").
			Annotations(Attribute("stamped as the Notice of a silence is issued, cleared by its end")).
			Optional().
			Nillable(),
		// When the Notice of a stop of the whole Connection was issued to the Owners, so that its end
		// is told to those who were told of it, and only to them. Cleared as its end is published.
		field.Time("stop_told_at").
			Annotations(Attribute("stamped as the Notice of a stop is issued, cleared by its end")).
			Optional().
			Nillable(),
		// How the account's own callback address is set up at the Provider (ADR 0309), where the
		// Provider sends some callbacks of its senders only there. Nil is a Provider with no such
		// address, or one not asked yet.
		field.Enum("account_callback").
			GoType(providers.AccountCallback("")).
			Optional().
			Nillable(),
		// When the quota was last looked up, successfully or not.
		field.Time("provider_quota_checked_at").
			Annotations(Attribute(reasonLatest)).
			Optional().
			Nillable(),
		// When the lookup first failed (no ses:GetSendQuota permission, a timeout) in the failing run it is still in; the UI warns while it is set and a
		// later success clears it. A further failure keeps the first moment.
		field.Time("provider_quota_failed_at").
			Annotations(Attribute(reasonFoundRun)).
			Optional().
			Nillable(),
	}
}

func (ConnectionProviderState) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("connection", Connection.Type).
			Ref("provider_state").
			Field("connection_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (ConnectionProviderState) Indexes() []ent.Index {
	return []ent.Index{
		// Serves both foreign keys: the Workspace's and the Connection's composite one.
		index.Fields("workspace_id", "connection_id"),
		// The minute's look for a silence that has lasted an hour reads the few silent accounts.
		index.Fields("silent_since").Annotations(entsql.IndexWhere("silent_since IS NOT NULL")),
	}
}
