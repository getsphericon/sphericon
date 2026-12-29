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
	"github.com/getsphericon/sphericon/internal/domain/sending/datasourcehealth"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/connectionstatus"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

type ConnectionActivity struct {
	ConnectionID   int64
	ProviderID     providers.ID
	Enabled        bool
	NeedsAttention bool
	LastActivityAt *time.Time
}

// storeOf is what row has saved, added to what the manifest says of its Data source.
func storeOf(manifest connectionstatus.Store, row *ent.Connection) connectionstatus.Store {
	manifest.Authorized = row.AuthorizationEncrypted != ""
	manifest.ReceptionVerified = row.ReceptionVerificationEncrypted != ""
	return manifest
}

// storesOf is what the manifest of each Provider looked after among the Data sources says of its
// authorization: a database of a Warehouse feed is one of them.
func storesOf(catalog []providercatalog.Entry) map[providers.ID]connectionstatus.Store {
	stores := make(map[providers.ID]connectionstatus.Store)
	for i := range catalog {
		entry := &catalog[i]
		if entry.DataSource == nil && !entry.TakesWarehouseFeed() {
			continue
		}
		reception := entry.DataSource.GetReceiveEvents()
		stores[entry.ProviderID] = connectionstatus.Store{
			AuthorizationAvailable: entry.Setup == providercatalog.SetupOAuth || entry.Setup == providercatalog.SetupAccountSchema,
			AccountFree:            entry.Setup == providercatalog.SetupAccountSchema && entry.AccountSchema == "",
			// A Provider with topics that asks the person for no setting needs no saved form.
			ManualReception: reception.GetMode() == v1.EventReceptionMode_EVENT_RECEPTION_MODE_DIRECT &&
				(providercatalog.ValidateReceptionSettings(reception, nil) != nil || len(entry.DataSource.GetSubscriptionTopics()) == 0),
		}
	}
	return stores
}

// DataSourceActivity reads safe activity and health facts for the current store accounts.
func (m *Module) DataSourceActivity(ctx context.Context, s *ent.Scoped, catalog []providercatalog.Entry) ([]ConnectionActivity, error) {
	stores := storesOf(catalog)
	if len(stores) == 0 {
		return nil, nil
	}
	rows, err := s.Connection().Query().Where(connection.ProviderIDIn(slices.Sorted(maps.Keys(stores))...)).
		Order(ent.Asc(connection.FieldID)).
		Select(connection.FieldID, connection.FieldProviderID, connection.FieldPaused, connection.FieldAuthorizationEncrypted,
			connection.FieldReceptionVerificationEncrypted).WithSystemState().WithProviderState().All(ctx)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	facts, err := m.statusFacts(ctx, s, catalog, rows)
	if err != nil {
		return nil, err
	}
	connectionIDs := lo.Map(rows, func(row *ent.Connection, _ int) int64 { return row.ID })
	deliveries, err := m.deliveries.LastReceived(ctx, s, connectionIDs)
	if err != nil {
		return nil, err
	}

	result := make([]ConnectionActivity, 0, len(rows))
	for _, row := range rows {
		store := stores[row.ProviderID]
		rowFacts := facts[row.ID]
		status := connectionstatus.Of(rowFacts)
		result = append(result, ConnectionActivity{
			ConnectionID:   row.ID,
			ProviderID:     row.ProviderID,
			Enabled:        !row.Paused && (!store.ManualReception || storeOf(store, row).Ready()),
			NeedsAttention: status.AsksForAMember(),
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
