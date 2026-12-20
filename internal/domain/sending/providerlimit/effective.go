package providerlimit

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/integrationproviderstate"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/handedover"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Source says where an effective ceiling comes from.
type Source string

const (
	// SourceManual is the user-set value on the Integration.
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

// Effective is an Integration's ceilings as enforced: per second and per rolling
// 24 hours. Per ADR 0023 each is the minimum of the available values; when two
// sources give the same number the user's manual value is reported.
type Effective struct {
	PerSecond Value
	PerDay    Value

	// ProviderQuotaUnavailable is set while the provider quota lookup fails (the
	// Integration's provider state has provider_quota_failed_at), so
	// the ceilings above rest on the manual value alone (or on none).
	ProviderQuotaUnavailable bool

	// Enforcement and Sandbox are the account's standing as the provider last reported it
	// (ADR 0067): a stopped account holds every send, the rest are warnings.
	Enforcement providers.Enforcement
	Sandbox     bool

	// BuiltIn is set on a Built-in provider's sender, which hands its mail to no outside provider:
	// nothing throttles it, so having no ceiling is nothing to warn about.
	BuiltIn bool
}

// StateOf is what the provider last said about integ (ADR 0168), read through its provider_state
// edge, which every read that judges a send or shows a limit loads (WithProviderState). Every
// Integration has the row, made with it: an edge not loaded, or loaded empty, is a reader's bug, and
// reading it as "nothing reported" would lift a ceiling or send into a stopped account, so it panics.
func StateOf(integ *ent.Integration) *ent.IntegrationProviderState {
	state, err := integ.Edges.ProviderStateOrErr()
	if err != nil {
		panic(fmt.Sprintf("providerlimit: Integration %d read without its provider state: %v", integ.ID, err))
	}
	return state
}

// EffectiveOf computes the ceilings an Integration is held to. It is the one place
// manual, provider (and later warmup) values are folded into a ceiling. integ is read with its
// provider state (StateOf).
func EffectiveOf(integ *ent.Integration) Effective {
	state := StateOf(integ)
	return Effective{
		PerSecond:                lowest(integ.MaxPerSecond, state.ProviderMaxPerSecond),
		PerDay:                   lowest(integ.MaxPerDay, state.ProviderMaxPerDay),
		ProviderQuotaUnavailable: state.ProviderQuotaFailedAt != nil,
		Enforcement:              enforcementOf(state),
		Sandbox:                  state.ProviderSandbox,
		BuiltIn:                  providers.BuiltIn(integ.Provider, integ.ConnectionID),
	}
}

// Stopped reports whether the provider last said it has stopped the Integration's account,
// which holds every send through it (ADR 0067).
func Stopped(integ *ent.Integration) bool {
	return enforcementOf(StateOf(integ)) == providers.EnforcementShutdown
}

// Refused reports whether a send found the provider refusing the Integration's credentials, which
// holds every send through it until a save of new ones; the moment is when.
func Refused(integ *ent.Integration) *time.Time {
	return StateOf(integ).ProviderRefusedAt
}

// enforcementOf is the stored enforcement as the messaging value it was stored from.
func enforcementOf(state *ent.IntegrationProviderState) providers.Enforcement {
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
	return Limits{PerSecond: e.PerSecond.Limit, PerDay: e.PerDay.Limit}
}

// Unlimited reports whether no ceiling applies at all.
func (e Effective) Unlimited() bool { return !e.Limits().Any() }

// Warning names something a user should look at on an Integration's limit. The
// values are the API's warning enum; each surface maps them member by member (goverter).
type Warning string

const (
	// WarningUnlimited: no ceiling applies, so sends are not paced (never on a Built-in provider).
	WarningUnlimited Warning = "unlimited"
	// WarningProviderQuotaUnavailable: the provider's quota could not be read.
	WarningProviderQuotaUnavailable Warning = "providerQuotaUnavailable"
	// WarningProviderStopped: the provider has stopped the account, so sends are held.
	WarningProviderStopped Warning = "providerStopped"
	// WarningProviderProbation: the provider has put the account under review.
	WarningProviderProbation Warning = "providerProbation"
	// WarningProviderSandbox: the provider delivers only to the account's verified addresses.
	WarningProviderSandbox Warning = "providerSandbox"
)

// Warnings lists what is worth flagging about the ceilings, in a stable order; never nil.
func (e Effective) Warnings() []Warning {
	out := []Warning{}
	if e.Unlimited() && !e.BuiltIn {
		out = append(out, WarningUnlimited)
	}
	if e.ProviderQuotaUnavailable {
		out = append(out, WarningProviderQuotaUnavailable)
	}
	switch e.Enforcement {
	case providers.EnforcementShutdown:
		out = append(out, WarningProviderStopped)
	case providers.EnforcementProbation:
		out = append(out, WarningProviderProbation)
	case providers.EnforcementNone:
	}
	if e.Sandbox {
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

// AccountLimits returns the reported quota shared by a Connection's uses.
func (m *Module) AccountLimits(ctx context.Context, s *ent.Scoped, connectionID int64) (Limits, error) {
	// Quota refreshes are independent. Keep the smallest known ceiling while reports differ
	// or a newly added use has yet to complete its first check.
	rows, err := s.IntegrationProviderState().Query().
		Where(integrationproviderstate.HasIntegrationWith(integration.ConnectionID(connectionID), integration.DiscardedAtIsNil())).
		Select(integrationproviderstate.FieldProviderMaxPerSecond, integrationproviderstate.FieldProviderMaxPerDay).
		All(ctx)
	if err != nil {
		return Limits{}, err
	}
	var limits Limits
	for _, row := range rows {
		limits.PerSecond = lowest(limits.PerSecond, row.ProviderMaxPerSecond).Limit
		limits.PerDay = lowest(limits.PerDay, row.ProviderMaxPerDay).Limit
	}
	return limits, nil
}

// Usage counts the messages each of the Workspace's Integrations sent over the 24
// hours before the clock, keyed by Integration id (an Integration that sent nothing is
// absent). It counts every Outbound message the provider accepted or may have accepted
// (Unconfirmed, ADR 0245), Transactional included, because that is what the provider's own quota sees.
func (m *Module) Usage(ctx context.Context, s *ent.Scoped) (map[int64]int, error) {
	now := m.now()
	var rows []struct {
		IntegrationID int64 `json:"integration_id"`
		Count         int   `json:"count"`
	}
	err := s.OutboundMessage().Query().
		Where(
			outboundmessage.DeliveryStateIn(handedover.States()...),
			outboundmessage.SentAtGT(now.Add(-window)),
			outboundmessage.IntegrationIDNotNil(),
		).
		GroupBy(outboundmessage.FieldIntegrationID).
		Aggregate(ent.Count()).
		Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]int, len(rows))
	for _, r := range rows {
		out[r.IntegrationID] = r.Count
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

// Status is an Integration's Provider limit as shown to a user: the ceilings as
// enforced, the messages sent over the last 24 hours and what is worth flagging. Each
// surface maps it to its own DTO.
//
// A Value with a nil Limit has an empty Source (see Value), so no surface restates it.
type Status struct {
	PerSecond Value
	PerDay    Value
	Sent24h   int
	Warnings  []Warning
}

// Statuses pairs the 24-hour usage with the effective ceilings of each Integration,
// keyed by Integration id. Usage is read once for all rows.
func (m *Module) Statuses(ctx context.Context, s *ent.Scoped, rows []*ent.Integration) (map[int64]Status, error) {
	usage, err := m.Usage(ctx, s)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]Status, len(rows))
	for _, row := range rows {
		eff := EffectiveOf(row)
		out[row.ID] = Status{
			PerSecond: eff.PerSecond,
			PerDay:    eff.PerDay,
			Sent24h:   usage[row.ID],
			Warnings:  eff.Warnings(),
		}
	}
	return out, nil
}
