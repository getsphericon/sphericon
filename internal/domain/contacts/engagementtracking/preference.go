package engagementtracking

import (
	"context"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
)

// RefuseFromPreference records the person's refusal from a live Preference link of any age.
func (m *Module) RefuseFromPreference(ctx context.Context, s *scoped.Scoped, target linktarget.Unsubscribe) error {
	return m.withPreferenceWorkspace(ctx, s, target, func(sc *scoped.Scoped) error {
		_, err := m.record(ctx, sc, RecordInput{
			Channel: target.Channel, Destination: target.Destination, State: Denied, Provenance: Page,
		}, nil)
		return err
	})
}

// GrantFromPreference grants tracking for a verified Preference page Destination.
func (m *Module) GrantFromPreference(ctx context.Context, s *scoped.Scoped, target linktarget.Unsubscribe, proof destinationproof.Proof) error {
	return m.withPreferenceWorkspace(ctx, s, target, func(sc *scoped.Scoped) error {
		_, err := m.record(ctx, sc, RecordInput{
			Channel: target.Channel, Destination: target.Destination, State: Granted, Provenance: Page,
		}, &proof)
		return err
	})
}

func (m *Module) withPreferenceWorkspace(ctx context.Context, s *scoped.Scoped, target linktarget.Unsubscribe, record func(*scoped.Scoped) error) error {
	if err := target.RequireWorkspace(s.WorkspaceID()); err != nil {
		return err
	}
	return m.bus.WithinScopedTx(ctx, events.Ingest(s), func(sc *scoped.Scoped) error {
		if err := workspaces.NewErasures().RequirePreferenceWorkspace(ctx, sc); err != nil {
			return err
		}
		return record(sc)
	})
}
