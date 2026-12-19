package connections

import (
	"context"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/storeorderevent"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/vocabulary/ordersubscription"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

type StoreActivity struct {
	ConnectionID   int64
	ProviderID     providers.ID
	Enabled        bool
	NeedsAttention bool
	LastActivityAt *time.Time
}

// DataSourceActivity reads safe activity and health facts for the current store accounts.
func (m *Module) DataSourceActivity(ctx context.Context, s *ent.Scoped, catalog []providercatalog.Entry) ([]StoreActivity, error) {
	storeProviders := make(map[providers.ID]providercatalog.Entry)
	ids := make([]providers.ID, 0)
	for _, entry := range catalog {
		if slices.Contains(entry.Capabilities, providercatalog.CapabilityCommerceSync) ||
			slices.Contains(entry.Capabilities, providercatalog.CapabilityBusinessEvents) {
			storeProviders[entry.ProviderID] = entry
			ids = append(ids, entry.ProviderID)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := s.Connection().Query().Where(connection.ProviderIDIn(ids...)).
		Order(ent.Asc(connection.FieldID)).
		Select(connection.FieldID, connection.FieldProviderID, connection.FieldPaused, connection.FieldAuthorizationEncrypted,
			connection.FieldOrderSubscriptionState, connection.FieldLastStoreSyncAt).All(ctx)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	connectionIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		connectionIDs = append(connectionIDs, row.ID)
	}
	deliveries, err := lastStoreDeliveries(ctx, s, connectionIDs)
	if err != nil {
		return nil, err
	}

	result := make([]StoreActivity, 0, len(rows))
	for _, row := range rows {
		entry := storeProviders[row.ProviderID]
		result = append(result, StoreActivity{
			ConnectionID: row.ID,
			ProviderID:   row.ProviderID,
			Enabled:      !row.Paused,
			NeedsAttention: entry.Setup != providercatalog.SetupOAuth || row.AuthorizationEncrypted == "" ||
				row.OrderSubscriptionState == ordersubscription.Registering ||
				row.OrderSubscriptionState == ordersubscription.Releasing,
			LastActivityAt: latestStoreActivity(row.LastStoreSyncAt, deliveries[row.ID]),
		})
	}
	return result, nil
}

func lastStoreDeliveries(ctx context.Context, s *ent.Scoped, ids []int64) (map[int64]*time.Time, error) {
	var rows []struct {
		ConnectionID int64     `json:"connection_id"`
		Latest       time.Time `json:"latest"`
	}
	err := s.StoreOrderEvent().Query().Where(storeorderevent.ConnectionIDIn(ids...)).
		GroupBy(storeorderevent.FieldConnectionID).
		Aggregate(ent.As(ent.Max(storeorderevent.FieldCreatedAt), "latest")).Scan(ctx, &rows)
	latest := make(map[int64]*time.Time, len(rows))
	for _, row := range rows {
		latest[row.ConnectionID] = &row.Latest
	}
	return latest, err
}

func latestStoreActivity(sync, delivery *time.Time) *time.Time {
	if delivery == nil || (sync != nil && sync.After(*delivery)) {
		return sync
	}
	return delivery
}

// NoteCustomerSync records that a page of a store's customers was synchronized.
func (m *Module) NoteCustomerSync(ctx context.Context, s *ent.Scoped, id int64) error {
	now := m.now()
	return s.Connection().Update().
		Where(connection.ID(id), connection.Or(connection.LastStoreSyncAtIsNil(), connection.LastStoreSyncAtLT(now))).
		SetLastStoreSyncAt(now).Exec(ctx)
}
