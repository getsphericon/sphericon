package integrations

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/qmuntal/stateless"

	"github.com/getsphericon/sphericon/ent"
	accountrow "github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/integrationproviderstate"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// quotaTimeout bounds one provider quota lookup, so a hung endpoint cannot stall a
// save or a job.
const quotaTimeout = 15 * time.Second

// DueForQuotaRefresh returns up to limit Integrations whose provider quota is due a read, each
// with only its id and its Workspace (the lookup job names both), least-recently-checked first
// with NULLS FIRST, so a never-checked Integration is reached before already-checked ones.
// Only providers that request periodic checks participate. A fixed quota is read on save.
// Deleted Integrations are skipped (ADR 0099). The read crosses Workspaces, so it takes
// the job's raw client.
func (m *Module) DueForQuotaRefresh(ctx context.Context, client *ent.Unscoped, limit int) ([]*ent.Integration, error) {
	periodic, err := m.providerCatalog.PeriodicQuotaProviders(ctx)
	if err != nil {
		return nil, err
	}
	if len(periodic) == 0 {
		return nil, nil
	}
	accounts := accountrow.ProviderIDIn(periodic...)
	// The moment of the last check is the Integration's provider state (ADR 0168): the read orders
	// the states and names each one's Integration.
	states, err := client.IntegrationProviderState.Query().
		Where(integrationproviderstate.HasIntegrationWith(integration.ProviderEQ(providers.Generic), integration.HasConnectionWith(accounts), integration.DiscardedAtIsNil())).
		Order(integrationproviderstate.ByProviderQuotaCheckedAt(sql.OrderAsc(), sql.OrderNullsFirst()), integrationproviderstate.ByID()).
		Limit(limit).
		Select(integrationproviderstate.FieldIntegrationID, integrationproviderstate.FieldWorkspaceID).
		All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*ent.Integration, len(states))
	for i, s := range states {
		out[i] = &ent.Integration{ID: s.IntegrationID, WorkspaceID: s.WorkspaceID}
	}
	return out, nil
}

// RefreshQuota asks the Integration's provider for its send quota and the account's
// standing and stores the answer beside the Integration, in its provider state (ADR 0067, ADR 0168): providerlimit.EffectiveOf
// folds the quota into the ceiling by the minimum rule, and a stopped account holds the
// Integration's sends. It runs after the Integration is saved and hourly from the periodic job,
// because provider limits and account standing can change independently of a save.
//
// A failed lookup (missing permission or a timeout) never blocks sending and is not returned: it is recorded as
// the moment it first failed (provider_quota_failed_at), which the UI shows as a warning, and the last known
// provider values and standing stay, so a transient blip neither lifts a ceiling nor
// sends into a stopped account. A later success clears the warning. Providers that
// cannot report a quota (SMTP) are left untouched.
// An error is returned only when the stored config cannot be read or the row cannot
// be written. An Integration that is gone or deleted (ADR 0099) since the job was queued is nothing to
// do.
func (m *Module) RefreshQuota(ctx context.Context, s *ent.Scoped, id int64) error {
	integ, err := s.Integration().Query().Where(integration.ID(id)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	reader, ok, err := m.quotaReader(ctx, s, integ)
	if err != nil || !ok {
		return err
	}

	lookupCtx, cancel := context.WithTimeout(ctx, quotaTimeout)
	defer cancel()
	quota, lookupErr := reader.SendQuota(lookupCtx)

	now := m.now()
	if lookupErr != nil {
		started, err := recordQuotaUnavailable(ctx, s, integ.ID, now)
		if err != nil {
			return err
		}
		// The operator is told once, when the lookups start failing: the hourly job retries an
		// Integration whose credentials stay wrong, and its recorded failure keeps the UI's
		// warning up until a lookup succeeds.
		if started {
			slog.WarnContext(ctx, "provider send quota unavailable",
				"integration_id", integ.ID, "workspace_id", integ.WorkspaceID, "err", lookupErr)
		}
		return nil
	}
	return recordQuota(ctx, s, integ.ID, quota, now)
}

// quotaReader is the sender of the Integration's provider when it can say what it allows (a
// messaging.QuotaReader); ok is false for a provider that cannot. A generic sender can when its
// account's Provider opts in to periodic checks (the manifest's periodic_send_quota); a nil s asks
// that alone and builds nothing. An error is a stored config that cannot be read or built from.
func (m *Module) quotaReader(ctx context.Context, s *ent.Scoped, integ *ent.Integration) (reader messaging.QuotaReader, ok bool, err error) {
	switch integ.Channel {
	case channels.Email:
	case channels.SMS, channels.Telegram:
		return nil, false, nil // These Channels have no email quota reader.
	}
	if integ.Provider != providers.Generic {
		return nil, false, nil // Every email sender is a generic one (ADR 0319).
	}
	if providers.BuiltIn(integ.Provider, integ.ConnectionID) {
		// A Built-in provider's sender reports its own ceiling, built from its stored config alone.
		return m.builtInQuotaReader(integ)
	}
	if m.providerCatalog == nil {
		return nil, false, nil
	}
	account, err := m.accountProvider(integ)
	if err != nil {
		return nil, false, fmt.Errorf("decrypt integration %d config: %w", integ.ID, err)
	}
	periodic, err := m.providerCatalog.PeriodicQuotaProviders(ctx)
	if err != nil {
		return nil, false, err
	}
	if !slices.Contains(periodic, account) {
		return nil, false, nil
	}
	if s == nil {
		return nil, true, nil
	}
	built, err := m.emailSender(ctx, s, integ)
	if errors.Is(err, messaging.ErrNoProvider) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	reader, ok = messaging.AsQuotaReader(built)
	return reader, ok, nil
}

// recordQuotaUnavailable stores that the lookup for the Integration id failed: the moment it was
// checked, and the moment the lookup first failed, which a second failure keeps. The last known
// provider values and standing stay. started is true when this failure is the first since the
// last success.
func recordQuotaUnavailable(ctx context.Context, s *ent.Scoped, id int64, at time.Time) (started bool, err error) {
	if err := wroteState(stateOf(s, id).SetProviderQuotaCheckedAt(at).Save(ctx)); err != nil {
		return false, err
	}
	return markQuotaFailed(ctx, s, id, at)
}

// recordQuota stores the quota and standing the provider reported for the Integration id, with
// the moment it was checked, and ends a recorded failure.
func recordQuota(ctx context.Context, s *ent.Scoped, id int64, quota messaging.Quota, at time.Time) error {
	upd := stateOf(s, id).SetProviderQuotaCheckedAt(at)
	upd.SetNillableProviderMaxPerSecond(quota.PerSecond).
		SetNillableProviderMaxPerDay(quota.PerDay)
	if quota.PerSecond == nil {
		upd.ClearProviderMaxPerSecond()
	}
	if quota.PerDay == nil {
		upd.ClearProviderMaxPerDay()
	}
	if quota.Enforcement == providers.EnforcementNone {
		upd.ClearProviderEnforcement()
	} else {
		upd.SetProviderEnforcement(quota.Enforcement)
	}
	upd.SetProviderSandbox(quota.Sandbox)
	if err := wroteState(upd.Save(ctx)); err != nil {
		return err
	}
	return clearQuotaFailed(ctx, s, id)
}

// markQuotaFailed records the moment the lookup first failed: it writes only while no failure is
// recorded, so a second failed lookup keeps the first moment. marked is whether it wrote.
func markQuotaFailed(ctx context.Context, s *ent.Scoped, id int64, at time.Time) (marked bool, err error) {
	n, err := stateOf(s, id).
		Where(integrationproviderstate.ProviderQuotaFailedAtIsNil()).
		SetProviderQuotaFailedAt(at).
		Save(ctx)
	return n > 0, err
}

// clearQuotaFailed ends a failure after a successful lookup; it writes only while one is recorded.
func clearQuotaFailed(ctx context.Context, s *ent.Scoped, id int64) error {
	_, err := stateOf(s, id).
		Where(integrationproviderstate.ProviderQuotaFailedAtNotNil()).
		ClearProviderQuotaFailedAt().
		Save(ctx)
	return err
}

// stateOf is the update of the provider state of the Integration id (ADR 0168).
func stateOf(s *ent.Scoped, id int64) *ent.IntegrationProviderStateScopedUpdate {
	return s.IntegrationProviderState().Update().Where(integrationproviderstate.IntegrationID(id))
}

// wroteState is the error of an unconditional write of one Integration's provider state: one that
// found no row is one, since every Integration has its row.
func wroteState(n int, err error) error {
	if err == nil && n != 1 {
		return fmt.Errorf("integrations: the write of a provider state found %d rows, not 1", n)
	}
	return err
}

// Standing records what a send learns of the provider's standing on an Integration, beside
// it in its provider state (ADR 0168): the role of Outbound send, which holds the clock and no
// Integrations module.
type Standing struct {
	now func() time.Time
}

// NewStanding builds the role; now is the clock a refusal is dated by.
func NewStanding(now func() time.Time) *Standing {
	return &Standing{now: now}
}

// RecordRefused stores, at the clock, that the provider refused the credentials integ was read
// with (provider_refused_at), which holds the Integration's Send route: Outbound send records it.
// The refusal is of those credentials only: one that lands after a save replaced them, or after
// another send recorded it, changes nothing.
func (p *Standing) RecordRefused(ctx context.Context, s *ent.Scoped, integ *ent.Integration) error {
	at := p.now()
	err := refusalMachine(lifecycle.Storage[refusal]{
		Read: func(context.Context) (refusal, error) { return refusalOf(integ), nil },
		Write: func(ctx context.Context, _, _ refusal) (bool, error) {
			n, err := stateOf(s, integ.ID).
				Where(append(judged(integ), integrationproviderstate.ProviderRefusedAtIsNil())...).
				SetProviderRefusedAt(at).
				Save(ctx)
			return n == 1, err
		},
	}).FireCtx(ctx, triggerRefuse)
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return nil
	}
	return err
}

// renewCredentials lifts the provider's refusal of the credentials saved replaced, or its Connection
// did, on the transaction s of the save: new credentials are tried at the next send. saved is the
// Integration as the save stored it.
func renewCredentials(ctx context.Context, s *ent.Scoped, saved *ent.Integration) error {
	return refusalMachine(lifecycle.Storage[refusal]{
		Read: func(context.Context) (refusal, error) { return refusalOf(saved), nil },
		Write: func(ctx context.Context, _, _ refusal) (bool, error) {
			n, err := stateOf(s, saved.ID).
				Where(heldWith(saved), integrationproviderstate.ProviderRefusedAtNotNil()).
				ClearProviderRefusedAt().
				Save(ctx)
			return n == 1, err
		},
	}).FireCtx(ctx, triggerRenew)
}

// judged matches the provider state of integ as the send that the provider refused read it: still
// in the moment it was read in, and of an Integration that still holds the credentials it was read
// with. A save of new credentials writes the state in its transaction (renewState, and renewSenders
// for the credentials of its Connection), so a refusal of
// the credentials it replaced misses, whether the save committed before it or waits for it on the
// state's row. So does a refusal that lands after any other write of the state: the next send
// refused records it.
func judged(integ *ent.Integration) []predicate.IntegrationProviderState {
	return []predicate.IntegrationProviderState{
		integrationproviderstate.UpdatedAtEQ(providerlimit.StateOf(integ).UpdatedAt),
		heldWith(integ),
	}
}

// heldWith matches the provider state of an Integration that still holds the credentials integ was
// read with.
func heldWith(integ *ent.Integration) predicate.IntegrationProviderState {
	return integrationproviderstate.HasIntegrationWith(integration.ConfigEncrypted(integ.ConfigEncrypted))
}

// refusal is the provider's standing of an Integration's credentials, kept as provider_refused_at:
// a machine (ADR 0109). A send the provider refused holds the Send route, and a save of new
// credentials lifts it, so a background send races the Owner's save: each move is conditioned on
// the credentials it judged.
type refusal string

const (
	refusalAccepted refusal = "accepted"
	refusalRefused  refusal = "refused"
)

type refusalTrigger string

const (
	// triggerRefuse is a send the provider refused for its credentials.
	triggerRefuse refusalTrigger = "refuse"
	// triggerRenew is a save of new credentials.
	triggerRenew refusalTrigger = "renew"
)

func refusalOf(integ *ent.Integration) refusal {
	if providerlimit.Refused(integ) != nil {
		return refusalRefused
	}
	return refusalAccepted
}

// refusalMachine is the table of the credentials' standing: a refusal already recorded and new
// credentials of an Integration nothing refused change nothing.
func refusalMachine(storage lifecycle.Storage[refusal]) *stateless.StateMachine {
	m := lifecycle.New(storage)
	m.Configure(refusalAccepted).
		Permit(triggerRefuse, refusalRefused).
		Ignore(triggerRenew)
	m.Configure(refusalRefused).
		Permit(triggerRenew, refusalAccepted).
		Ignore(triggerRefuse)
	return m
}

// builtInQuotaReader is the quota reader of a Built-in provider's sender (the Test inbox).
func (m *Module) builtInQuotaReader(integ *ent.Integration) (reader messaging.QuotaReader, ok bool, err error) {
	config, err := m.cipher.Decrypt(integ.ConfigEncrypted)
	if err != nil {
		return nil, false, fmt.Errorf("decrypt integration %d config: %w", integ.ID, err)
	}
	provider, err := messaging.CatalogProvider(integ, config)
	if err != nil {
		return nil, false, err
	}
	built, err := m.catalog.BuildEmail(provider, config, messaging.Deps{})
	if err != nil {
		return nil, false, err
	}
	reader, ok = messaging.AsQuotaReader(built)
	return reader, ok, nil
}
