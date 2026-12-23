package connections

import (
	"context"
	"maps"
	"slices"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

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
	type facts struct {
		authorizationAvailable, accountFree, manualReception bool
	}
	sources := make(map[providers.ID]facts)
	for i := range catalog {
		entry := &catalog[i]
		if entry.DataSource == nil {
			continue
		}
		reception := entry.DataSource.GetReceiveEvents()
		sources[entry.ProviderID] = facts{
			authorizationAvailable: entry.Setup == providercatalog.SetupOAuth || entry.Setup == providercatalog.SetupAccountSchema,
			accountFree:            entry.Setup == providercatalog.SetupAccountSchema && entry.AccountSchema == "",
			manualReception: reception.GetMode() == v1.EventReceptionMode_EVENT_RECEPTION_MODE_DIRECT &&
				(reception.GetSettingsSchemaJson() != "" || len(entry.DataSource.GetSubscriptionTopics()) == 0),
		}
	}
	if len(sources) == 0 {
		return nil, nil
	}
	rows, err := s.Connection().Query().Where(connection.ProviderIDIn(slices.Sorted(maps.Keys(sources))...)).
		Order(ent.Asc(connection.FieldID)).
		Select(connection.FieldID, connection.FieldProviderID, connection.FieldPaused, connection.FieldAuthorizationEncrypted,
			connection.FieldLastStoreSyncAt, connection.FieldReceptionKey).All(ctx)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	connectionIDs := lo.Map(rows, func(row *ent.Connection, _ int) int64 { return row.ID })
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
	unsettledIDs := lo.Keyify(unsettled)

	// A subscription whose change the Provider has not answered needs the Member.
	var unanswered []int64
	err = s.ConnectionTopicSubscription().Query().Where(
		connectiontopicsubscription.ConnectionIDIn(connectionIDs...), connectiontopicsubscription.OperationNotNil(),
	).GroupBy(connectiontopicsubscription.FieldConnectionID).Scan(ctx, &unanswered)
	if err != nil {
		return nil, err
	}
	unansweredIDs := lo.Keyify(unanswered)

	result := make([]ConnectionActivity, 0, len(rows))
	for _, row := range rows {
		source := sources[row.ProviderID]
		ready := source.authorizationAvailable && (source.accountFree || row.AuthorizationEncrypted != "")
		if source.manualReception {
			ready = source.authorizationAvailable && row.ReceptionKey != ""
		}
		result = append(result, ConnectionActivity{
			ConnectionID: row.ID,
			ProviderID:   row.ProviderID,
			Enabled:      !row.Paused && (!source.manualReception || ready),
			NeedsAttention: datasourcehealth.StoreNeedsAttention(ready,
				lo.HasKey(unsettledIDs, row.ID)) || lo.HasKey(unansweredIDs, row.ID),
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
