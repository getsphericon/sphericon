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
	"github.com/getsphericon/sphericon/internal/domain/sending/datasourcehealth"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
	"github.com/getsphericon/sphericon/internal/vocabulary/topicstate"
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
			// A Provider with topics that asks the person for no setting needs no saved form.
			manualReception: reception.GetMode() == v1.EventReceptionMode_EVENT_RECEPTION_MODE_DIRECT &&
				(providercatalog.ValidateReceptionSettings(reception, nil) != nil || len(entry.DataSource.GetSubscriptionTopics()) == 0),
		}
	}
	if len(sources) == 0 {
		return nil, nil
	}
	rows, err := s.Connection().Query().Where(connection.ProviderIDIn(slices.Sorted(maps.Keys(sources))...)).
		Order(ent.Asc(connection.FieldID)).
		Select(connection.FieldID, connection.FieldProviderID, connection.FieldPaused, connection.FieldAuthorizationEncrypted,
			connection.FieldReceptionVerificationEncrypted).WithSystemState().All(ctx)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	connectionIDs := lo.Map(rows, func(row *ent.Connection, _ int) int64 { return row.ID })
	deliveries, err := m.deliveries.LastReceived(ctx, s, connectionIDs)
	if err != nil {
		return nil, err
	}
	unsettled, err := m.deliveries.Unsettled(ctx, s, connectionIDs)
	if err != nil {
		return nil, err
	}
	unsettledIDs := lo.Keyify(unsettled)

	// A subscription the Provider has not confirmed, or has refused since, needs the Member. A re-apply
	// leaves the state as it is while it asks.
	var unconfirmed []int64
	err = s.ConnectionTopicSubscription().Query().Where(
		connectiontopicsubscription.ConnectionIDIn(connectionIDs...), connectiontopicsubscription.SubscriptionStateNEQ(topicstate.Active),
	).GroupBy(connectiontopicsubscription.FieldConnectionID).Scan(ctx, &unconfirmed)
	if err != nil {
		return nil, err
	}
	unconfirmedIDs := lo.Keyify(unconfirmed)

	result := make([]ConnectionActivity, 0, len(rows))
	for _, row := range rows {
		source := sources[row.ProviderID]
		ready := source.authorizationAvailable && (source.accountFree || row.AuthorizationEncrypted != "")
		if source.manualReception {
			ready = source.authorizationAvailable && row.ReceptionVerificationEncrypted != ""
		}
		result = append(result, ConnectionActivity{
			ConnectionID: row.ID,
			ProviderID:   row.ProviderID,
			Enabled:      !row.Paused && (!source.manualReception || ready),
			NeedsAttention: datasourcehealth.StoreNeedsAttention(ready,
				lo.HasKey(unsettledIDs, row.ID)) || lo.HasKey(unconfirmedIDs, row.ID),
			LastActivityAt: datasourcehealth.LastActivity(lastStoreSync(row), deliveries[row.ID]),
		})
	}
	return result, nil
}

// lastStoreSync is when a store of row was last synchronized, nil when never. row is read with its
// system state.
func lastStoreSync(row *ent.Connection) *time.Time {
	if state := row.Edges.SystemState; state != nil {
		return state.LastStoreSyncAt
	}
	return nil
}
