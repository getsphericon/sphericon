package adaudiences

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/adaudience"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/vocabulary/adaudiencestate"
)

// Due is an Ad audience a call is due for.
type Due struct{ WorkspaceID, AdAudienceID int64 }

// Due lists, across Workspaces, the audiences whose call is due and no job holds: those of a live
// Workspace whose Connection takes calls. A suspended Workspace sends no list, and still has a
// turned-off one deleted.
func (m *Module) Due(ctx context.Context, u *scoped.Unscoped) ([]Due, error) {
	now := m.now()
	rows, err := u.AdAudience.Query().
		Where(
			adaudience.NextSyncAtLTE(now),
			adaudience.Or(adaudience.LeaseEndsAtIsNil(), adaudience.LeaseEndsAtLTE(now)),
			adaudience.HasConnectionWith(
				connection.Paused(false), connection.DiscardedAtIsNil(), connection.HasWorkspaceWith(workspaces.Live()),
				connection.HasProviderStateWith(connectionproviderstate.SettingsStoppedAtIsNil(), connectionproviderstate.ProviderRefusedAtIsNil()),
			),
			adaudience.Or(adaudience.WantedStateEQ(adaudiencestate.WantedRemoved), inWorkspaceNotSuspended()),
		).
		Order(ent.Asc(adaudience.FieldNextSyncAt), ent.Asc(adaudience.FieldID)).
		Select(adaudience.FieldID, adaudience.FieldWorkspaceID).
		All(ctx)
	if err != nil {
		return nil, err
	}
	due := make([]Due, len(rows))
	for i, row := range rows {
		due[i] = Due{WorkspaceID: row.WorkspaceID, AdAudienceID: row.ID}
	}
	return due, nil
}

func inWorkspaceNotSuspended() predicate.AdAudience {
	return adaudience.HasConnectionWith(connection.HasWorkspaceWith(suspension.NotSuspended()))
}

func connectionID(id int64) predicate.Connection { return connection.ID(id) }
