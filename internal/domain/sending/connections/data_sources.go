package connections

import (
	"context"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectiontopicsubscription"
	"github.com/getsphericon/sphericon/ent/storeorderevent"
	"github.com/getsphericon/sphericon/internal/domain/sending/datasourcehealth"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
	"github.com/getsphericon/sphericon/internal/vocabulary/storeorderprocessing"
)

type ConnectionActivity struct {
	ConnectionID   int64
	ProviderID     providers.ID
	Enabled        bool
	NeedsAttention bool
	LastActivityAt *time.Time
}

// DataSourceActivity reads safe activity and health facts for the current store accounts.
func (m *Module) DataSourceActivity(ctx context.Context, s *ent.Scoped, catalog []providercatalog.Entry) ([]ConnectionActivity, error) {
	authorizationAvailable := make(map[providers.ID]bool)
	accountFree := make(map[providers.ID]bool)
	manualReception := make(map[providers.ID]bool)
	ids := make([]providers.ID, 0)
	for i := range catalog {
		entry := &catalog[i]
		if entry.DataSource != nil {
			authorizationAvailable[entry.ProviderID] = entry.Setup == providercatalog.SetupOAuth ||
				entry.Setup == providercatalog.SetupAccountSchema
			accountFree[entry.ProviderID] = entry.Setup == providercatalog.SetupAccountSchema && entry.AccountSchema == ""
			reception := entry.DataSource.GetReceiveEvents()
			manualReception[entry.ProviderID] = reception.GetMode() == v1.EventReceptionMode_EVENT_RECEPTION_MODE_DIRECT &&
				(reception.GetSettingsSchemaJson() != "" || len(entry.DataSource.GetSubscriptionTopics()) == 0)
			ids = append(ids, entry.ProviderID)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := s.Connection().Query().Where(connection.ProviderIDIn(ids...)).
		Order(ent.Asc(connection.FieldID)).
		Select(connection.FieldID, connection.FieldProviderID, connection.FieldPaused, connection.FieldAuthorizationEncrypted,
			connection.FieldLastStoreSyncAt, connection.FieldReceptionKey).All(ctx)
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

	// A subscription whose change the Provider has not answered needs the Member.
	var unanswered []int64
	err = s.ConnectionTopicSubscription().Query().Where(
		connectiontopicsubscription.ConnectionIDIn(connectionIDs...), connectiontopicsubscription.OperationNotNil(),
	).GroupBy(connectiontopicsubscription.FieldConnectionID).Scan(ctx, &unanswered)
	if err != nil {
		return nil, err
	}
	unansweredIDs := make(map[int64]bool, len(unanswered))
	for _, id := range unanswered {
		unansweredIDs[id] = true
	}

	result := make([]ConnectionActivity, 0, len(rows))
	for _, row := range rows {
		ready := authorizationAvailable[row.ProviderID] && (accountFree[row.ProviderID] || row.AuthorizationEncrypted != "")
		if manualReception[row.ProviderID] {
			ready = authorizationAvailable[row.ProviderID] && row.ReceptionKey != ""
		}
		result = append(result, ConnectionActivity{
			ConnectionID: row.ID,
			ProviderID:   row.ProviderID,
			Enabled:      !row.Paused && (!manualReception[row.ProviderID] || ready),
			NeedsAttention: datasourcehealth.StoreNeedsAttention(ready,
				unsettledIDs[row.ID]) || unansweredIDs[row.ID],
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
