package connections

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/optional"

	"github.com/qmuntal/stateless"

	"github.com/getsphericon/sphericon/ent"
	entconnection "github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// What the provider says about a Connection's account (ADR 0327) lives in the Connection's provider
// state (ADR 0168), a row beside it that this package makes with the Connection and that its quota
// read and the sends through it write. A write of it moves nothing of the Connection.

var _ = db.Declare(
	db.Fault("connection_provider_state_connection_id_key", "a provider state is made once, with its Connection (createState)"),
)

// createState makes the provider state of the Connection id, on the transaction s that creates it.
func createState(ctx context.Context, s *scoped.Scoped, id int64) error {
	return s.ConnectionProviderState().Create().SetConnectionID(id).SetProviderSandbox(false).Exec(ctx)
}

// withStanding loads the provider state onto the Connection rows, which a read or a write that returned
// them did not, as the contract shows it.
func (m *Module) withStanding(ctx context.Context, s *scoped.Scoped, rows ...*ent.Connection) error {
	if len(rows) == 0 {
		return nil
	}
	ids := make([]int64, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	states, err := s.ConnectionProviderState().Query().Where(connectionproviderstate.ConnectionIDIn(ids...)).All(ctx)
	if err != nil {
		return err
	}
	byID := make(map[int64]*ent.ConnectionProviderState, len(states))
	for _, state := range states {
		byID[state.ConnectionID] = state
	}
	for _, row := range rows {
		state, ok := byID[row.ID]
		if !ok {
			return fmt.Errorf("connections: Connection %d has no provider state", row.ID)
		}
		row.Edges.ProviderState = state
	}
	return nil
}

// RecordAccountCallback stores how the account's own callback address of the Connection id is set up
// at its Provider (ADR 0309).
func (m *Module) RecordAccountCallback(ctx context.Context, s *scoped.Scoped, id int64, setup providers.AccountCallback) error {
	return wroteState(stateOf(s, id).SetAccountCallback(setup).Save(ctx))
}

// SenderCallbacksAccount opens the account of the Connection id of the Provider, when the Provider
// sends some callbacks of its senders to the account's own address (ADR 0309); zero for any other.
func (m *Module) SenderCallbacksAccount(ctx context.Context, s *scoped.Scoped, id int64, provider providers.ID) (OpenedAccount, error) {
	setup, err := m.catalog.AccountSetup(ctx, provider)
	if errors.Is(err, providercatalog.ErrSetupUnsupported) || (err == nil && !setup.SenderCallbacksByAccount) {
		return OpenedAccount{}, nil
	}
	if err != nil {
		return OpenedAccount{}, err
	}
	return m.Authorize(ctx, s, id)
}

// RecordQuotaInput is what the provider reported for a Connection (Quota), the moment it was read
// (At) and the Connection's sealed authorization as it was before the read began (Authorization),
// which says whose account the answer is of.
type RecordQuotaInput struct {
	Quota         messaging.Quota
	At            time.Time
	Authorization string
}

// RecordQuota stores the quota and standing the provider reported for the Connection id, with the
// moment it was read, and ends a recorded failure. A change of the account's enforcement is
// published (announce). An answer that lands after a save of new credentials, which may name another
// account, is dropped: the read that save queues says what stands. Every such save replaces the
// sealed authorization, which is read here under the lock of the state (changeStanding), that
// RenewCredentials writes too. No other write of the state, an OAuth token refresh among them, drops
// an answer.
func (m *Module) RecordQuota(ctx context.Context, s *scoped.Scoped, id int64, in RecordQuotaInput) error {
	return m.Within(ctx, s, func(ts *scoped.Scoped) error {
		return m.changeStanding(ctx, ts, id, func(*ent.ConnectionProviderState) (bool, error) {
			stands, err := authorizationStands(ctx, ts, id, in.Authorization)
			if err != nil || !stands {
				return false, err
			}
			return true, writeQuota(ctx, ts, id, in)
		})
	})
}

// authorizationStands reports whether the Connection id still has the sealed authorization a read of
// its account began with. The state is locked (changeStanding), so a save of new credentials is
// either seen or waits.
func authorizationStands(ctx context.Context, s *scoped.Scoped, id int64, authorization string) (bool, error) {
	row, err := s.Connection().QueryWithDiscarded().Where(entconnection.ID(id)).Only(ctx)
	if err != nil {
		return false, err
	}
	return row.AuthorizationEncrypted == authorization, nil
}

func writeQuota(ctx context.Context, s *scoped.Scoped, id int64, in RecordQuotaInput) error {
	quota := in.Quota
	upd := stateOf(s, id).SetProviderQuotaCheckedAt(in.At).
		SetProviderSandbox(quota.Sandbox).
		ClearProviderQuotaFailedAt()
	optional.Set(quota.PerSecond, upd.SetProviderMaxPerSecond)
	optional.Set(quota.PerDay, upd.SetProviderMaxPerDay)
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
	return wroteState(upd.Save(ctx))
}

// QuotaFailureInput is a read of a Connection's quota that failed: the moment it was read (At) and
// the Connection's sealed authorization as it was before the read began (Authorization).
type QuotaFailureInput struct {
	At            time.Time
	Authorization string
}

// RecordQuotaUnavailable stores that the read for the Connection id failed: the moment it was
// read, and the moment it first failed, which a second failure keeps. The last known quota and
// standing stay, so a blip neither lifts a ceiling nor a stop. A failure that lands after a save of
// new credentials is dropped, as an answer is (RecordQuota). It reports whether this failure is the
// first since the last success.
func (m *Module) RecordQuotaUnavailable(ctx context.Context, s *scoped.Scoped, id int64, in QuotaFailureInput) (bool, error) {
	started := false
	err := m.Within(ctx, s, func(ts *scoped.Scoped) error {
		return m.changeStanding(ctx, ts, id, func(before *ent.ConnectionProviderState) (bool, error) {
			stands, err := authorizationStands(ctx, ts, id, in.Authorization)
			if err != nil || !stands {
				return false, err
			}
			started = before.ProviderQuotaFailedAt == nil
			upd := stateOf(ts, id).SetProviderQuotaCheckedAt(in.At)
			if started {
				upd.SetProviderQuotaFailedAt(in.At)
			}
			return true, wroteState(upd.Save(ctx))
		})
	})
	return started, err
}

// SetReportedRate stores the send rate the Connection's Provider reports for its accounts, as the
// per-second side of what the provider reports (ADR 0023), for a Provider that names one without a
// read.
func (m *Module) SetReportedRate(ctx context.Context, s *scoped.Scoped, id int64, perSecond int) error {
	return wroteState(stateOf(s, id).SetProviderMaxPerSecond(perSecond).Save(ctx))
}

// RenewCredentials clears everything the provider said about the Connection's account on the
// transaction s of a save of new credentials, which may name another account (ADR 0327): the quota
// it reported, its enforcement and sandbox, when they were read and when a read failed, and its
// refusal of the old credentials. The Integrations through it are tried at the next send, and the
// read the save schedules says what the new account allows. What was told of the old account, a
// silence or a stop, is forgotten with it: its Owner knows. Its topic subscriptions are due to be
// applied again (makeSubscriptionsDue). The write moves the state's updated_at even where nothing was
// set, so a late refusal of the credentials it replaced misses (RecordRefused). What waits for the new
// authorization goes on after it (AuthorizedArgs).
func (m *Module) RenewCredentials(ctx context.Context, s *scoped.Scoped, id int64) error {
	before, err := lockState(ctx, s, id)
	if err != nil {
		return err
	}
	if err := m.announceAuthorized(ctx, s, id); err != nil {
		return err
	}
	if err := endSilence(ctx, s, before); err != nil {
		return err
	}
	if err := endStopTold(ctx, s, before); err != nil {
		return err
	}
	if err := wroteState(stateOf(s, id).
		ClearProviderMaxPerSecond().ClearProviderMaxPerDay().ClearProviderEnforcement().SetProviderSandbox(false).
		ClearProviderQuotaCheckedAt().ClearProviderQuotaFailedAt().
		Save(ctx)); err != nil {
		return err
	}
	if err := restoreSettings(ctx, s, id); err != nil {
		return err
	}
	if err := makeSubscriptionsDue(ctx, s, id); err != nil {
		return err
	}
	read, err := readState(ctx, s, id)
	if err != nil {
		return err
	}
	return refusalMachine(lifecycle.Storage[refusal]{
		Read: func(context.Context) (refusal, error) { return refusalOf(read.ProviderRefusedAt), nil },
		Write: func(ctx context.Context, _, _ refusal) (bool, error) {
			n, err := stateOf(s, id).Where(connectionproviderstate.ProviderRefusedAtNotNil()).ClearProviderRefusedAt().Save(ctx)
			return n == 1, err
		},
	}).FireCtx(ctx, triggerRenew)
}

// stateOf is the update of the provider state of the Connection id (ADR 0168).
func stateOf(s *scoped.Scoped, id int64) *scoped.ConnectionProviderStateScopedUpdate {
	return s.ConnectionProviderState().Update().Where(connectionproviderstate.ConnectionID(id))
}

// wroteState is the error of an unconditional write of one Connection's provider state: one that
// found no row is one, since every Connection has its row.
func wroteState(n int, err error) error {
	if err == nil && n != 1 {
		return fmt.Errorf("connections: the write of a provider state found %d rows, not 1", n)
	}
	return err
}

// RecordRefused stores, at the clock, that the provider refused the credentials the Connection id
// was read with (provider_refused_at), which holds every Integration through it until new
// credentials are saved. read is the state as the send that the provider refused read it: the
// refusal is of those credentials only, so one that lands after any other write of the state, a
// save of new credentials among them (RenewCredentials), changes nothing, and the next send the
// provider refuses records it. A refusal already recorded changes nothing either. A refusal stored
// is published (announce).
func (m *Module) RecordRefused(ctx context.Context, s *scoped.Scoped, read *ent.ConnectionProviderState, at time.Time) error {
	return m.Within(ctx, s, func(ts *scoped.Scoped) error {
		return m.changeStanding(ctx, ts, read.ConnectionID, func(before *ent.ConnectionProviderState) (bool, error) {
			// Every send in flight is refused alike: the ones after the first write and read nothing.
			if before.ProviderRefusedAt != nil {
				return false, nil
			}
			return true, writeRefusal(ctx, ts, read, at)
		})
	})
}

func writeRefusal(ctx context.Context, s *scoped.Scoped, read *ent.ConnectionProviderState, at time.Time) error {
	err := refusalMachine(lifecycle.Storage[refusal]{
		Read: func(context.Context) (refusal, error) { return refusalOf(read.ProviderRefusedAt), nil },
		Write: func(ctx context.Context, _, _ refusal) (bool, error) {
			n, err := stateOf(s, read.ConnectionID).
				Where(connectionproviderstate.UpdatedAtEQ(read.UpdatedAt), connectionproviderstate.ProviderRefusedAtIsNil()).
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

// stopSettings records, at the clock, that the app cannot use the stored settings of the Connection
// id (ADR 0349), which holds every Integration through it. A Connection already stopped takes the
// latest fault and keeps the moment it stopped at.
func stopSettings(ctx context.Context, s *scoped.Scoped, id int64, fault providers.SettingsFault, at time.Time) error {
	state, err := readState(ctx, s, id)
	if err != nil {
		return err
	}
	m := settingsMachine(lifecycle.Storage[settingsStanding]{
		Read: func(context.Context) (settingsStanding, error) { return settingsStandingOf(state), nil },
		Write: func(ctx context.Context, _, _ settingsStanding) (bool, error) {
			n, err := stateOf(s, id).Where(connectionproviderstate.SettingsStoppedAtIsNil()).
				SetSettingsStoppedAt(at).SetSettingsFault(fault).Save(ctx)
			return n == 1, err
		},
	})
	m.Configure(settingsStopped).InternalTransition(triggerStop, func(ctx context.Context, _ ...any) error {
		return wroteState(stateOf(s, id).SetSettingsFault(fault).Save(ctx))
	})
	return m.FireCtx(ctx, triggerStop)
}

// restoreSettings ends the standing of stopSettings: a new authorization, or a manifest that reads
// the stored settings.
func restoreSettings(ctx context.Context, s *scoped.Scoped, id int64) error {
	state, err := readState(ctx, s, id)
	if err != nil {
		return err
	}
	return settingsMachine(lifecycle.Storage[settingsStanding]{
		Read: func(context.Context) (settingsStanding, error) { return settingsStandingOf(state), nil },
		Write: func(ctx context.Context, _, _ settingsStanding) (bool, error) {
			n, err := stateOf(s, id).Where(connectionproviderstate.SettingsStoppedAtNotNil()).
				ClearSettingsStoppedAt().ClearSettingsFault().Save(ctx)
			return n == 1, err
		},
	}).FireCtx(ctx, triggerRestore)
}

func readState(ctx context.Context, s *scoped.Scoped, id int64) (*ent.ConnectionProviderState, error) {
	return s.ConnectionProviderState().Query().Where(connectionproviderstate.ConnectionID(id)).Only(ctx)
}

// settingsStanding is whether the app can use a Connection's stored settings, kept as
// settings_stopped_at: a machine (ADR 0109).
type settingsStanding string

const (
	settingsUsable  settingsStanding = "usable"
	settingsStopped settingsStanding = "stopped"
)

type settingsTrigger string

const (
	// triggerStop is a judgment that found the settings unusable.
	triggerStop settingsTrigger = "stop"
	// triggerRestore is a new authorization, or a judgment that found them usable.
	triggerRestore settingsTrigger = "restore"
)

func settingsStandingOf(state *ent.ConnectionProviderState) settingsStanding {
	if state.SettingsStoppedAt != nil {
		return settingsStopped
	}
	return settingsUsable
}

// settingsMachine is the table of the settings' standing: usable settings judged usable again change
// nothing. The stop of an already stopped Connection is stopSettings's own.
func settingsMachine(storage lifecycle.Storage[settingsStanding]) *stateless.StateMachine {
	m := lifecycle.New(storage)
	m.Configure(settingsUsable).
		Permit(triggerStop, settingsStopped).
		Ignore(triggerRestore)
	m.Configure(settingsStopped).
		Permit(triggerRestore, settingsUsable)
	return m
}

// refusal is the provider's standing of a Connection's credentials, kept as provider_refused_at: a
// machine (ADR 0109). A send the provider refused holds every Integration through the Connection,
// and a save of new credentials lifts it, so a background send races the Member's save: each move
// is conditioned on the state it judged.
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

func refusalOf(refusedAt *time.Time) refusal {
	if refusedAt != nil {
		return refusalRefused
	}
	return refusalAccepted
}

// refusalMachine is the table of the credentials' standing: a refusal already recorded and new
// credentials of a Connection nothing refused change nothing.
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
