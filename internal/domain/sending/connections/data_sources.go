package connections

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/storeorderevent"
	"github.com/getsphericon/sphericon/internal/domain/sending/datasourcehealth"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
	"github.com/getsphericon/sphericon/internal/vocabulary/storeorderprocessing"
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
	oauthAvailable := make(map[providers.ID]bool)
	ids := make([]providers.ID, 0)
	for i := range catalog {
		entry := &catalog[i]
		if entry.StoreProvider {
			oauthAvailable[entry.ProviderID] = entry.Setup == providercatalog.SetupOAuth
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

	var unsettled []int64
	err = s.StoreOrderEvent().Query().Where(
		storeorderevent.ConnectionIDIn(connectionIDs...),
		storeorderevent.Or(
			storeorderevent.ProcessingStateEQ(storeorderprocessing.Failed),
			storeorderevent.And(storeorderevent.ProcessingStateEQ(storeorderprocessing.Conflict), storeorderevent.ConflictAcknowledgedAtIsNil()),
		),
	).GroupBy(storeorderevent.FieldConnectionID).Scan(ctx, &unsettled)
	if err != nil {
		return nil, err
	}
	unsettledIDs := make(map[int64]bool, len(unsettled))
	for _, id := range unsettled {
		unsettledIDs[id] = true
	}

	result := make([]StoreActivity, 0, len(rows))
	for _, row := range rows {
		result = append(result, StoreActivity{
			ConnectionID: row.ID,
			ProviderID:   row.ProviderID,
			Enabled:      !row.Paused,
			NeedsAttention: datasourcehealth.StoreNeedsAttention(oauthAvailable[row.ProviderID] && row.AuthorizationEncrypted != "",
				row.OrderSubscriptionState, unsettledIDs[row.ID]),
			LastActivityAt: datasourcehealth.LastActivity(row.LastStoreSyncAt, deliveries[row.ID]),
		})
	}
	return result, nil
}

// lastStoreDeliveries reads each store's newest delivery by the index over its keys, never aggregating the
// store's history (ADR 0324): a store has few Connections, and each costs one row.
func lastStoreDeliveries(ctx context.Context, s *ent.Scoped, ids []int64) (map[int64]*time.Time, error) {
	latest := make(map[int64]*time.Time, len(ids))
	for _, id := range ids {
		row, err := s.StoreOrderEvent().Query().Where(storeorderevent.ConnectionID(id)).
			Order(ent.Desc(storeorderevent.FieldID)).Select(storeorderevent.FieldCreatedAt).First(ctx)
		if ent.IsNotFound(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		latest[id] = &row.CreatedAt
	}
	return latest, nil
}

// NoteCustomerSync records that a page of a store's customers was synchronized.
func (m *Module) NoteCustomerSync(ctx context.Context, s *ent.Scoped, id int64) error {
	now := m.now()
	return s.Connection().Update().
		Where(connection.ID(id), connection.Or(connection.LastStoreSyncAtIsNil(), connection.LastStoreSyncAtLT(now))).
		SetLastStoreSyncAt(now).Exec(ctx)
}
