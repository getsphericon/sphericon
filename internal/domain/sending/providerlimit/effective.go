package providerlimit

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/sending/handedover"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Source says where an effective ceiling comes from.
type Source string

const (
	// SourceManual is the user-set value on the Connection.
	SourceManual Source = "manual"
	// SourceProvider is the value the provider reports (SES GetSendQuota).
	SourceProvider Source = "provider"
)

// Value is one effective ceiling: Limit is nil (and Source empty) when the window
// is not limited.
type Value struct {
	Limit  *int
	Source Source
}

// Effective is a Connection's ceilings as enforced, shared by every Integration through it: per
// second and per rolling 24 hours. Per ADR 0327 each is the minimum of the available values; when two
// sources give the same number the user's manual value is reported. What the provider says about
// the account (its enforcement, its sandbox, a failed read) is the Connection's (Standing), never
// the Integration's.
type Effective struct {
	PerSecond Value
	PerDay    Value
	// IntegrationPerSecond is the limit of the one Integration (ADR 0403), nil when its Provider
	// reports none. It is zero for a Connection's own ceilings.
	IntegrationPerSecond *int
}

// Standing is what the provider last said about a Connection's account (ADR 0327, ADR 0067): a
// stopped account and a refusal of its credentials hold every Integration through the Connection,
// the rest are warnings. The zero Standing is an account nothing has been said about.
type Standing struct {
	// SettingsFault is why the app cannot use the Connection's stored settings (ADR 0349), "" while
	// it can, and SettingsStoppedAt since when.
	SettingsFault     providers.SettingsFault
	SettingsStoppedAt *time.Time
	// Enforcement is what the provider last said it is doing about the account.
	Enforcement providers.Enforcement
	// Sandbox is whether the provider keeps the account in its sandbox.
	Sandbox bool
	// QuotaUnavailable is set while the provider quota lookup fails (the Connection's state has
	// provider_quota_failed_at), so its ceilings rest on the manual value alone (or on none).
	QuotaUnavailable bool
	// RefusedAt is when a send found the provider refusing the Connection's credentials, nil while
	// none has.
	RefusedAt *time.Time
	// QuotaCheckedAt is when the quota was last looked up, successfully or not.
	QuotaCheckedAt *time.Time
	// QuotaFailedAt is when the lookup first failed in the failing run it is still in.
	QuotaFailedAt *time.Time
	// PerSecond and PerDay are the quota the provider reports, nil where it reports none.
	PerSecond, PerDay *int
	// QuotaNotReported is a lookup that succeeded with neither: the provider does not tell its
	// quota, so the limit set by hand is the only one.
	QuotaNotReported bool
}

// noState is what an Integration with no Connection reads as.
var noState = &ent.ConnectionProviderState{}

// noSenderState is what an Integration with no state of its own reads as.
var noSenderState = &ent.IntegrationProviderState{}

// StateOf is what the provider last said about the Connection integ sends through (ADR 0327, ADR
// 0168), read through the Connection's provider_state edge, which every read that judges a send or
// shows a limit loads (WithConnection with WithProviderState). Every Connection has the row, made
// with it; an Integration with no Connection (a Built-in provider's) has none to say anything and
// reads as nothing reported. An edge not loaded, or loaded empty, is a reader's bug, and reading it
// as "nothing reported" would lift a ceiling or send into a stopped account, so it panics.
func StateOf(integ *ent.Integration) *ent.ConnectionProviderState {
	connection := connectionOf(integ)
	if connection == nil {
		return noState // A deleted Connection, as a deleted Integration's may be, holds nothing.
	}
	return connectionState(connection)
}

// connectionState is the provider state a Connection was read with; a Connection read without it
// panics, as StateOf says.
func connectionState(connection *ent.Connection) *ent.ConnectionProviderState {
	state, err := connection.Edges.ProviderStateOrErr()
	if err != nil {
		panic(fmt.Sprintf("providerlimit: Connection %d read without its provider state: %v", connection.ID, err))
	}
	return state
}

// StandingOf is the standing of a Connection read with its provider state.
func StandingOf(connection *ent.Connection) Standing {
	return standingOf(connectionState(connection))
}

// StandingOfSender is the standing of the account integ sends through (StateOf); the zero Standing
// for a sender with no Connection.
func StandingOfSender(integ *ent.Integration) Standing {
	return standingOf(StateOf(integ))
}

func standingOf(state *ent.ConnectionProviderState) Standing {
	return Standing{
		SettingsFault:     lo.FromPtr(state.SettingsFault),
		SettingsStoppedAt: state.SettingsStoppedAt,
		Enforcement:       enforcementOf(state),
		Sandbox:           state.ProviderSandbox,
		QuotaUnavailable:  state.ProviderQuotaFailedAt != nil,
		RefusedAt:         state.ProviderRefusedAt,
		QuotaCheckedAt:    state.ProviderQuotaCheckedAt,
		QuotaFailedAt:     state.ProviderQuotaFailedAt,
		PerSecond:         state.ProviderMaxPerSecond,
		PerDay:            state.ProviderMaxPerDay,
		QuotaNotReported: state.ProviderQuotaCheckedAt != nil && state.ProviderQuotaFailedAt == nil &&
			state.ProviderMaxPerSecond == nil && state.ProviderMaxPerDay == nil,
	}
}

// Hold is why the Connection holds every Integration through it: settings the app cannot use
// (holdreason.SettingsUnusable) before a stopped account
// (holdreason.ProviderStopped) before a refusal of its credentials (holdreason.ProviderRefused); ""
// when it holds none.
func (s Standing) Hold() holdreason.Reason {
	switch {
	case s.SettingsFault != "":
		return holdreason.SettingsUnusable
	case s.Enforcement == providers.EnforcementShutdown:
		return holdreason.ProviderStopped
	case s.RefusedAt != nil:
		return holdreason.ProviderRefused
	}
	return ""
}

// NeedsAttention says a Member should look at the account (ADR 0305): it holds its senders, or its
// provider has put it on probation or in its sandbox. A quota that could not be read is a warning
// only: sending goes on.
func (s Standing) NeedsAttention() bool {
	return s.Hold() != "" || s.Enforcement == providers.EnforcementProbation || s.Sandbox
}

// connectionOf is the Connection integ sends through, read with its provider state and its Provider
// limit (WithConnection with WithProviderState); nil for a sender with no Connection (a Built-in
// provider's) or whose Connection is deleted. An edge not loaded is a reader's bug and panics, as
// StateOf says.
func connectionOf(integ *ent.Integration) *ent.Connection {
	if integ.ConnectionID == nil {
		return nil
	}
	connection, err := integ.Edges.ConnectionOrErr()
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		panic(fmt.Sprintf("providerlimit: Integration %d read without its Connection: %v", integ.ID, err))
	}
	return connection
}

// EffectiveOfConnection computes the ceilings every Integration through the Connection is held to
// (ADR 0327): the one place the user's limit and the provider's reported quota are folded into a
// ceiling. connection is read with its provider state.
func EffectiveOfConnection(connection *ent.Connection) Effective {
	state := connectionState(connection)
	return Effective{
		PerSecond: lowest(connection.MaxPerSecond, state.ProviderMaxPerSecond),
		PerDay:    lowest(connection.MaxPerDay, state.ProviderMaxPerDay),
	}
}

// EffectiveOf computes the ceilings the Integration is held to: its Connection's (ADR 0327), and
// its own under it where its Provider reports one (ADR 0403). An Integration with no Connection has
// none of the Connection's: a Built-in provider's has no account to protect, and a sender of any
// other Provider with no Connection is held, not limited. integ is read with its Connection
// (connectionOf) and its provider state (integrationStateOf).
func EffectiveOf(integ *ent.Integration) Effective {
	var effective Effective
	if connection := connectionOf(integ); connection != nil {
		effective = EffectiveOfConnection(connection)
	}
	effective.IntegrationPerSecond = integrationStateOf(integ).ProviderMaxPerSecond
	return effective
}

// integrationStateOf is what the provider last said about integ alone (ADR 0403), read through its
// provider_state edge, which every read that judges a send loads; nothing reported for one that has
// no row. As StateOf, an edge not loaded is a reader's bug and panics.
func integrationStateOf(integ *ent.Integration) *ent.IntegrationProviderState {
	state, err := integ.Edges.ProviderStateOrErr()
	if ent.IsNotFound(err) {
		return noSenderState
	}
	if err != nil {
		panic(fmt.Sprintf("providerlimit: Integration %d read without its provider state: %v", integ.ID, err))
	}
	return state
}

// HoldOf is why a send through integ is held by what the provider said: its Connection's standing
// (Standing.Hold), else a refusal of this Integration alone (ADR 0403); "" when neither holds it.
// integ is read as EffectiveOf needs it.
func HoldOf(integ *ent.Integration) holdreason.Reason {
	if hold := StandingOfSender(integ).Hold(); hold != "" {
		return hold
	}
	if integrationStateOf(integ).ProviderRefusedAt != nil {
		return holdreason.ProviderRefused
	}
	return ""
}

// enforcementOf is the stored enforcement as the messaging value it was stored from.
func enforcementOf(state *ent.ConnectionProviderState) providers.Enforcement {
	if state.ProviderEnforcement == nil {
		return providers.EnforcementNone
	}
	return *state.ProviderEnforcement
}

// lowest is the minimum rule: the lower of the two ceilings, the manual one on a tie.
func lowest(manual, provider *int) Value {
	switch {
	case manual == nil && provider == nil:
		return Value{}
	case provider == nil || (manual != nil && *manual <= *provider):
		return Value{Limit: manual, Source: SourceManual}
	default:
		return Value{Limit: provider, Source: SourceProvider}
	}
}

// Limits is what the token buckets enforce.
func (e Effective) Limits() Limits {
	return Limits{PerSecond: e.PerSecond.Limit, PerDay: e.PerDay.Limit, IntegrationPerSecond: e.IntegrationPerSecond}
}

// Unlimited reports whether no ceiling applies at all.
func (e Effective) Unlimited() bool { return !e.Limits().Any() }

// Warning names something a user should look at on a Connection's limit. The
// values are the API's warning enum; each surface maps them member by member (goverter).
type Warning string

const (
	// WarningUnlimited: no ceiling applies on a Connection, so sends are not paced. A Built-in
	// provider has no Connection and so none to warn on.
	WarningUnlimited Warning = "unlimited"
)

// Warnings lists what is worth flagging about the ceilings, in a stable order; never nil.
func (e Effective) Warnings() []Warning {
	out := []Warning{}
	if e.Unlimited() {
		out = append(out, WarningUnlimited)
	}
	return out
}

// StandingWarning names something a user should look at on a Connection's account. The values are
// the API's warning enum; each surface maps them member by member (goverter).
type StandingWarning string

const (
	// WarningProviderQuotaUnavailable: the provider's quota could not be read.
	WarningProviderQuotaUnavailable StandingWarning = "providerQuotaUnavailable"
	// WarningProviderStopped: the provider has stopped the account, so sends are held.
	WarningProviderStopped StandingWarning = "providerStopped"
	// WarningProviderProbation: the provider has put the account under review.
	WarningProviderProbation StandingWarning = "providerProbation"
	// WarningProviderSandbox: the provider delivers only to the account's verified addresses.
	WarningProviderSandbox StandingWarning = "providerSandbox"
)

// Warnings lists what is worth flagging about the account, in a stable order; never nil.
func (s Standing) Warnings() []StandingWarning {
	out := []StandingWarning{}
	if s.QuotaUnavailable {
		out = append(out, WarningProviderQuotaUnavailable)
	}
	switch s.Enforcement {
	case providers.EnforcementShutdown:
		out = append(out, WarningProviderStopped)
	case providers.EnforcementProbation:
		out = append(out, WarningProviderProbation)
	case providers.EnforcementNone:
	}
	if s.Sandbox {
		out = append(out, WarningProviderSandbox)
	}
	return out
}

// window is the trailing period Usage counts over.
const window = 24 * time.Hour

// Module reads the limits as a user is shown them: the sends of the last 24 hours and the ceilings
// they count against, at the clock.
type Module struct {
	unscoped *ent.Unscoped
	now      func() time.Time
}

// New builds the reads; unscoped is the access across Workspaces of the read of several Workspaces' sends at once
// (SentLast24hOf), and now is the clock the last 24 hours end at.
func New(unscoped *ent.Unscoped, now func() time.Time) *Module {
	return &Module{unscoped: unscoped, now: now}
}

// handedOverInWindow matches the messages the provider accepted or may have accepted over the window
// before the clock.
func (m *Module) handedOverInWindow() predicate.OutboundMessage {
	return outboundmessage.And(
		outboundmessage.DeliveryStateIn(handedover.States()...),
		outboundmessage.SentAtGT(m.now().Add(-window)),
	)
}

// sentBy is the messages one Integration sent, as the 24-hour count reads them.
type sentBy struct {
	IntegrationID int64 `json:"integration_id"`
	Count         int   `json:"count"`
}

// Usage counts the messages sent through each of the Workspace's Connections over the 24 hours
// before the clock, keyed by Connection id (a Connection nothing went through is absent). It counts
// every Outbound message the provider accepted or may have accepted (Unconfirmed, ADR 0245),
// Transactional included, because that is what the provider's own quota sees. connectionIDs narrow the
// count to those Connections' senders, discarded ones included; none counts every Connection.
func (m *Module) Usage(ctx context.Context, s *ent.Scoped, connectionIDs ...int64) (map[int64]int, error) {
	counted := []predicate.OutboundMessage{
		m.handedOverInWindow(),
		outboundmessage.IntegrationIDNotNil(),
	}
	if len(connectionIDs) > 0 {
		counted = append(counted, outboundmessage.HasIntegrationWith(integration.ConnectionIDIn(connectionIDs...)))
	}
	var rows []sentBy
	err := s.OutboundMessage().Query().
		Where(counted...).
		GroupBy(outboundmessage.FieldIntegrationID).
		Aggregate(ent.Count()).
		Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return map[int64]int{}, nil
	}
	senders, err := s.Integration().QueryWithDiscarded().
		Where(integration.IDIn(lo.Map(rows, func(r sentBy, _ int) int64 { return r.IntegrationID })...)).
		Select(integration.FieldID, integration.FieldConnectionID).
		All(ctx)
	if err != nil {
		return nil, err
	}
	connectionOfSender := make(map[int64]int64, len(senders))
	for _, sender := range senders {
		if sender.ConnectionID != nil {
			connectionOfSender[sender.ID] = *sender.ConnectionID
		}
	}
	out := make(map[int64]int)
	for _, r := range rows {
		if id, ok := connectionOfSender[r.IntegrationID]; ok {
			out[id] += r.Count
		}
	}
	return out, nil
}

// DrainInput is what SendCapDrain is asked: the Workspace's Send cap in messages per 24 hours, the
// messages to let out and the moment the bucket is judged at.
type DrainInput struct {
	SendCap int
	N       int
	// At is the moment the drain starts: the bucket as it will have refilled by then.
	At time.Time
}

// SendCapDrain is how long the Workspace's Send cap of in.SendCap messages per 24 hours takes,
// from in.At, to let in.N more messages out (SendCapBucket.Drain), its bucket read now.
func (m *Module) SendCapDrain(ctx context.Context, s *ent.Scoped, in DrainInput) (time.Duration, error) {
	bucket, err := m.SendCapBucket(ctx, s)
	if err != nil {
		return 0, err
	}
	return bucket.Drain(in), nil
}

// SendCapBucket is the Workspace's Send cap bucket as it was last stored: its tokens as of the
// moment it was last refilled. The zero value is the bucket of a Workspace that has not sent
// under its Send cap yet, which is full.
type SendCapBucket struct {
	// tokens is nil while the bucket is full.
	tokens     *float64
	refilledAt time.Time
}

// SendCapBucket reads the Workspace's Send cap bucket, once for as many drains as a caller judges
// against it (SendCapBucket.Drain).
func (m *Module) SendCapBucket(ctx context.Context, s *ent.Scoped) (SendCapBucket, error) {
	row, err := s.SendCapLimiter().Query().Only(ctx)
	if ent.IsNotFound(err) {
		return SendCapBucket{}, nil
	}
	if err != nil {
		return SendCapBucket{}, err
	}
	return SendCapBucket{tokens: row.DayTokens, refilledAt: row.RefilledAt}, nil
}

// Drain is how long the bucket under a Send cap of in.SendCap messages per 24 hours takes, from
// in.At, to let in.N more messages out: zero when it then holds that many tokens, otherwise the
// messages beyond its tokens at in.SendCap per 24 hours (a bucket in debt from Transactional sends
// takes longer).
func (b SendCapBucket) Drain(in DrainInput) time.Duration {
	return time.Duration(math.Ceil(workspaceBucket(in.SendCap).secondsUntil(in.N, b.tokens, b.refilledAt, in.At))) * time.Second
}

// Status is a Connection's Provider limit as shown to a user: the ceilings as enforced, the messages
// sent through it over the last 24 hours (Usage) and what is worth flagging. Each surface maps it to
// its own DTO.
//
// A Value with a nil Limit has an empty Source (see Value), so no surface restates it.
type Status struct {
	PerSecond Value
	PerDay    Value
	Sent24h   int
	Warnings  []Warning
}

// StatusOf is the Provider limit of a Connection read with its provider state, with sent24h, the
// messages sent through it over the last 24 hours (Usage).
func StatusOf(connection *ent.Connection, sent24h int) Status {
	eff := EffectiveOfConnection(connection)
	return Status{PerSecond: eff.PerSecond, PerDay: eff.PerDay, Sent24h: sent24h, Warnings: eff.Warnings()}
}
