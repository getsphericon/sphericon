package connections

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionimportstream"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
)

// SyncsOrders tells whether the store Connection row takes its orders: a store whose order
// subscription is active, that is not paused and still holds its authorization. It is the one
// statement of the rule: the sweep lists the Connections it holds for (OrderSyncDue), and a
// reconciliation that finds the row changed meanwhile reads nothing.
func SyncsOrders(row *ent.Connection, active bool) bool {
	return (row.ExternalAccount != nil || row.ProviderAccountID != "") && active &&
		!row.Paused && row.AuthorizationEncrypted != ""
}

// StoreRef names a store Connection whose orders are due a reconciliation, and its Workspace.
type StoreRef struct {
	WorkspaceID  int64
	ConnectionID int64
}

// OrderSyncDue lists, across Workspaces, the kept store Connections of the live Workspaces that take
// their orders (SyncsOrders), in id order: those the periodic sweep queues a reconciliation of. The
// query only narrows to the kept stores; SyncsOrders decides.
func (m *Module) OrderSyncDue(ctx context.Context, u *ent.Unscoped) ([]StoreRef, error) {
	stores, err := u.Connection.Query().
		Where(connection.HasImportStreamsWith(connectionimportstream.ReconciliationNotNil()), connection.DiscardedAtIsNil(), connection.HasWorkspaceWith(workspaces.Live())).
		Order(ent.Asc(connection.FieldID)).
		Select(connection.FieldID, connection.FieldWorkspaceID, connection.FieldExternalAccount, connection.FieldProviderAccountID,
			connection.FieldPaused, connection.FieldAuthorizationEncrypted).
		All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]StoreRef, 0, len(stores))
	for _, row := range stores {
		if SyncsOrders(row, true) {
			result = append(result, StoreRef{WorkspaceID: row.WorkspaceID, ConnectionID: row.ID})
		}
	}
	return result, nil
}
