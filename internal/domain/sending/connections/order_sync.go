package connections

import (
	"context"

	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/vocabulary/ordersubscription"
)

// SyncsOrders tells whether the store Connection row takes its orders: a Shopify store whose order
// subscription is active, that is not paused and still holds its authorization. It is the one
// statement of the rule: the sweep lists the Connections it holds for (OrderSyncDue), and a
// reconciliation that finds the row changed meanwhile reads nothing.
func SyncsOrders(row *ent.Connection) bool {
	return row.ProviderID == shopify.ID && row.OrderSubscriptionState == ordersubscription.Active &&
		!row.Paused && row.AuthorizationEncrypted != ""
}

// StoreRef names a store Connection whose orders are due a reconciliation, and its Workspace.
type StoreRef struct {
	WorkspaceID  int64
	ConnectionID int64
}

// OrderSyncDue lists, across Workspaces, the kept store Connections of the live Workspaces that take
// their orders (SyncsOrders), in id order: those the periodic sweep queues a reconciliation of. The
// query only narrows to the kept Shopify stores; SyncsOrders decides.
func (m *Module) OrderSyncDue(ctx context.Context, u *ent.Unscoped) ([]StoreRef, error) {
	stores, err := u.Connection.Query().
		Where(connection.ProviderIDEQ(shopify.ID), connection.DiscardedAtIsNil(), connection.HasWorkspaceWith(workspaces.Live())).
		Order(ent.Asc(connection.FieldID)).
		Select(connection.FieldID, connection.FieldWorkspaceID, connection.FieldProviderID, connection.FieldOrderSubscriptionState,
			connection.FieldPaused, connection.FieldAuthorizationEncrypted).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.FilterMap(stores, func(row *ent.Connection, _ int) (StoreRef, bool) {
		return StoreRef{WorkspaceID: row.WorkspaceID, ConnectionID: row.ID}, SyncsOrders(row)
	}), nil
}
