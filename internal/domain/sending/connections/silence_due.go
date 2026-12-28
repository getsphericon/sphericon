package connections

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	entconnection "github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
)

// ReportSilences publishes, once each, the silences of every Workspace that are due to be told: they
// have lasted an hour and something waits for the account now. One that fails holds back no other. The
// read crosses Workspaces, so it takes the job's raw client.
func (m *Module) ReportSilences(ctx context.Context, client *ent.Unscoped) error {
	due, err := m.silentDue(ctx, client)
	if err != nil {
		return err
	}
	var errs []error
	for _, state := range due {
		errs = append(errs, m.reportSilence(ctx, client.Scoped(state.WorkspaceID), state))
	}
	return errors.Join(errs...)
}

func (m *Module) silentDue(ctx context.Context, client *ent.Unscoped) ([]*ent.ConnectionProviderState, error) {
	now := m.now()
	return client.ConnectionProviderState.Query().Where(
		connectionproviderstate.SilentSinceLTE(now.Add(-silentFor)),
		connectionproviderstate.SilenceReportedAtIsNil(),
		// Heard of lately: not one that an unreachable executor, or nothing to send, let lapse.
		connectionproviderstate.SilentHeardAtGTE(now.Add(-silenceGap)),
		connectionproviderstate.SilentWaitingUntilGTE(now.Add(-waitSlack)),
		connectionproviderstate.HasConnectionWith(entconnection.Paused(false), entconnection.DiscardedAtIsNil()),
	).All(ctx)
}
