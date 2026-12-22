package connections

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionimportstream"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
)

// DueImport names a running import, and its Workspace.
type DueImport struct {
	WorkspaceID  int64
	ConnectionID int64
	StreamID     string
}

// ImportsDue lists, across Workspaces, the running imports of the kept, unheld Connections of the
// live Workspaces: those the periodic sweep queues a job for, one whose job waits or works already
// getting none beside it.
func (m *Module) ImportsDue(ctx context.Context, u *ent.Unscoped) ([]DueImport, error) {
	rows, err := u.ConnectionImportStream.Query().
		Where(running(), connectionimportstream.HasConnectionWith(
			connection.Paused(false), connection.DiscardedAtIsNil(), connection.HasWorkspaceWith(workspaces.Live()),
			connection.HasProviderStateWith(connectionproviderstate.SettingsStoppedAtIsNil()),
		)).
		Order(ent.Asc(connectionimportstream.FieldID)).
		Select(connectionimportstream.FieldID, connectionimportstream.FieldWorkspaceID, connectionimportstream.FieldConnectionID,
			connectionimportstream.FieldStreamID).
		All(ctx)
	if err != nil {
		return nil, err
	}
	due := make([]DueImport, len(rows))
	for i, row := range rows {
		due[i] = DueImport{WorkspaceID: row.WorkspaceID, ConnectionID: row.ConnectionID, StreamID: row.StreamID}
	}
	return due, nil
}

func running() predicate.ConnectionImportStream {
	return func(s *sql.Selector) {
		s.Where(sqljson.ValueEQ(connectionimportstream.FieldProgress, string(importstream.InProgress), sqljson.Path("Phase")))
	}
}
