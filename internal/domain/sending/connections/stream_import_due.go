package connections

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionimportstream"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/connectionsyncrun"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
)

// DueStream names a stream with work due, and its Workspace.
type DueStream struct {
	WorkspaceID  int64
	ConnectionID int64
	StreamID     string
}

// syncRunLifetime is how long a finished run is kept, as a receipt is (ADR 0215).
const syncRunLifetime = 30 * 24 * time.Hour

// ImportsDue lists, across Workspaces, the running imports of the kept, unheld Connections of the
// live Workspaces: those the periodic sweep queues a job for, one whose job waits or works already
// getting none beside it.
func (m *Module) ImportsDue(ctx context.Context, u *scoped.Unscoped) ([]DueStream, error) {
	return dueStreams(ctx, u, connectionimportstream.ImportStateEQ(importstream.InProgress), connectionimportstream.HasConnectionWith(unheld()...))
}

// ReconciliationsDue lists, across Workspaces, the streams whose reconciliation is due, of the
// kept, unheld and authorized Connections of the live Workspaces. One that stays due until its
// window is read whole is listed again and gets no second job.
func (m *Module) ReconciliationsDue(ctx context.Context, u *scoped.Unscoped) ([]DueStream, error) {
	return dueStreams(ctx, u, connectionimportstream.ReconcileAtLTE(m.now()),
		connectionimportstream.HasConnectionWith(append(unheld(), connection.AuthorizationEncryptedNEQ(""))...))
}

// unheld are the Connections whose streams are read: kept, of a live Workspace, neither paused nor
// stopped by settings the app cannot use (streamsHeld).
func unheld() []predicate.Connection {
	return []predicate.Connection{
		connection.Paused(false), connection.DiscardedAtIsNil(), connection.HasWorkspaceWith(workspaces.Live()),
		connection.HasProviderStateWith(connectionproviderstate.SettingsStoppedAtIsNil()),
	}
}

func dueStreams(ctx context.Context, u *scoped.Unscoped, where ...predicate.ConnectionImportStream) ([]DueStream, error) {
	rows, err := u.ConnectionImportStream.Query().
		Where(where...).
		Order(ent.Asc(connectionimportstream.FieldID)).
		Select(connectionimportstream.FieldID, connectionimportstream.FieldWorkspaceID, connectionimportstream.FieldConnectionID,
			connectionimportstream.FieldStreamID).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(rows, func(row *ent.ConnectionImportStream, _ int) DueStream {
		return DueStream{WorkspaceID: row.WorkspaceID, ConnectionID: row.ConnectionID, StreamID: row.StreamID}
	}), nil
}

// PruneSyncRuns deletes, across Workspaces and in bounded batches, the runs that finished more than
// 30 days ago.
func (m *Module) PruneSyncRuns(ctx context.Context, u *scoped.Unscoped) (int, error) {
	finishedBefore := connectionsyncrun.FinishedAtLTE(m.now().Add(-syncRunLifetime))
	return drain.Batches(drain.Size, func() (int, error) {
		return u.ConnectionSyncRun.Delete().Where(db.BatchBy(drain.Size, connectionsyncrun.FieldFinishedAt, finishedBefore)).Exec(ctx)
	})
}
