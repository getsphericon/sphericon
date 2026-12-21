package engagementtracking

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
)

// RefuseFromPreference records the person's refusal from a live Preference link of any age.
func (m *Module) RefuseFromPreference(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe) error {
	return m.withPreferenceWorkspace(ctx, s, target, func(sc *ent.Scoped) error {
		_, err := m.RecordIn(ctx, sc, RecordInput{
			Channel: target.Channel, Destination: target.Destination, State: Denied, Provenance: Page,
		})
		return err
	})
}

// GrantFromPreference grants tracking for a verified Preference page Destination.
func (m *Module) GrantFromPreference(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe, proof destinationproof.Proof) error {
	return m.withPreferenceWorkspace(ctx, s, target, func(sc *ent.Scoped) error {
		return m.grantFromPageIn(ctx, sc, pageGrantInput{Channel: target.Channel, Destination: target.Destination}, proof)
	})
}

func (m *Module) withPreferenceWorkspace(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe, record func(*ent.Scoped) error) error {
	if target.WorkspaceID != s.WorkspaceID() {
		return destinationproof.ErrPreferenceLinkInvalid
	}
	return m.bus.WithinScopedTx(ctx, events.Ingest(s), func(sc *ent.Scoped, _ events.Publisher) error {
		erased, err := workspaces.NewErasures().Erased(ctx, sc)
		if ent.IsNotFound(err) || erased {
			return destinationproof.ErrPreferenceLinkInvalid
		}
		if err != nil {
			return fmt.Errorf("read the preference link's workspace: %w", err)
		}
		return record(sc)
	})
}
