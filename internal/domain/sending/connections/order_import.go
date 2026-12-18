package connections

import (
	"context"
	"time"

	"github.com/getsphericon/integrations/providers/shopify"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
)

// SyncsOrders tells whether the store Connection row takes its orders: a Shopify store whose order
// subscription is active, that is not paused and still holds its authorization. The sweep lists
// the Connections it holds for (OrderSyncDue), and a reconciliation that finds the row changed
// meanwhile reads nothing.
func SyncsOrders(row *ent.Connection) bool {
	return row.ProviderID == shopify.ID && row.OrderSubscriptionState == connection.OrderSubscriptionStateActive &&
		!row.Paused && row.AuthorizationEncrypted != ""
}

// StoreRef names a store Connection whose orders are due a reconciliation, and its Workspace.
type StoreRef struct {
	WorkspaceID  int64
	ConnectionID int64
}

// OrderSyncDue lists, across Workspaces, the kept store Connections of the live Workspaces that take
// their orders (SyncsOrders), in id order: those the periodic sweep queues a reconciliation of.
func (m *Module) OrderSyncDue(ctx context.Context, u *ent.Unscoped) ([]StoreRef, error) {
	var rows []*ent.Connection
	err := u.Connection.Query().Where(
		connection.ProviderIDEQ(shopify.ID),
		connection.OrderSubscriptionStateEQ(connection.OrderSubscriptionStateActive),
		connection.PausedEQ(false), connection.AuthorizationEncryptedNEQ(""), connection.DiscardedAtIsNil(),
		connection.HasWorkspaceWith(workspaces.Live()),
	).Order(ent.Asc(connection.FieldID)).Select(connection.FieldID, connection.FieldWorkspaceID).Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	refs := make([]StoreRef, len(rows))
	for i, row := range rows {
		refs[i] = StoreRef{WorkspaceID: row.WorkspaceID, ConnectionID: row.ID}
	}
	return refs, nil
}

// OrderImportCheckpoint identifies the last committed page of a historical import.
type OrderImportCheckpoint struct {
	Before    time.Time
	Cursor    string
	Processed int64
}

func (c OrderImportCheckpoint) Started() bool  { return !c.Before.IsZero() }
func (c OrderImportCheckpoint) Complete() bool { return c.Started() && c.Cursor == "" }

type OrderImportConnection struct {
	Row             *ent.Connection
	SettingsVersion uint32
	Checkpoint      OrderImportCheckpoint
}

func (m *Module) OrderImport(ctx context.Context, s *ent.Scoped, id int64) (OrderImportConnection, error) {
	row, err := readOAuthAccount(ctx, s, id)
	if err != nil {
		return OrderImportConnection{}, err
	}
	if row.ProviderID != shopify.ID {
		return OrderImportConnection{}, ErrNotFound
	}
	version := row.SettingsVersion
	if version <= 0 {
		return OrderImportConnection{}, errSettingsChanged
	}
	checkpoint := OrderImportCheckpoint{Cursor: row.OrderImportCursor, Processed: row.OrderImportProcessed}
	if row.OrderImportBefore != nil {
		checkpoint.Before = *row.OrderImportBefore
	}
	return OrderImportConnection{Row: row, SettingsVersion: narrow.Uint32(int64(version)), Checkpoint: checkpoint}, nil
}

// SaveOrderImportIn commits the checkpoint with the accepted order facts while the caller holds the Workspace lock.
func (m *Module) SaveOrderImportIn(ctx context.Context, l *ent.WorkspaceLocked, id int64, checkpoint OrderImportCheckpoint) error {
	return l.Scope().Connection().UpdateOneID(id).
		SetOrderImportBefore(checkpoint.Before).
		SetOrderImportCursor(checkpoint.Cursor).
		SetOrderImportProcessed(checkpoint.Processed).
		Exec(ctx)
}

type OrderReconciliationCheckpoint struct {
	From   time.Time
	Until  *time.Time
	Cursor string
}

// SaveOrderReconciliationIn advances the store's reconciliation checkpoint with its accepted facts.
func (m *Module) SaveOrderReconciliationIn(ctx context.Context, l *ent.WorkspaceLocked, id int64, checkpoint OrderReconciliationCheckpoint) error {
	update := l.Scope().Connection().UpdateOneID(id).SetOrderReconcileFrom(checkpoint.From)
	if checkpoint.Until == nil {
		return update.ClearOrderReconcileUntil().ClearOrderReconcileCursor().Exec(ctx)
	}
	return update.SetOrderReconcileUntil(*checkpoint.Until).SetOrderReconcileCursor(checkpoint.Cursor).Exec(ctx)
}

// NoteOrderConflictIn records the last financial conflict without copying any of the conflicting data.
func (m *Module) NoteOrderConflictIn(ctx context.Context, s *ent.Scoped, id int64, at time.Time) error {
	return s.Connection().UpdateOneID(id).SetLastOrderConflictAt(at).Exec(ctx)
}
