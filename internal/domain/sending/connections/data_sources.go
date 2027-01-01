package connections

import (
	"context"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/adaudience"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionimportstream"
	"github.com/getsphericon/sphericon/ent/connectiontopicsubscription"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/datasourcehealth"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/connectionstatus"
	"github.com/getsphericon/sphericon/internal/vocabulary/adaudiencestate"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

type ConnectionActivity struct {
	ConnectionID   int64
	ProviderID     providers.ID
	Enabled        bool
	NeedsAttention bool
	NeedsSetup     bool
	// Events is a reception that is set up, or a topic subscription. Imports is an import that was
	// started. AdAudiences is an Ad audience that is not turned off.
	Events, Imports, AdAudiences bool
	LastActivityAt               *time.Time
}

// storeOf is what row has saved, added to what the manifest says of its Data source.
func storeOf(manifest connectionstatus.Store, row *ent.Connection) connectionstatus.Store {
	manifest.Authorized = row.AuthorizationEncrypted != ""
	manifest.ReceptionVerified = row.ReceptionVerificationEncrypted != ""
	return manifest
}

// storesOf is what the manifest of each Data source, and of each database that takes a Warehouse feed, says
// of its authorization.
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

// ServiceActivity reads safe activity and health facts of the accounts of every service that does not
// send, whatever it does (ADR 0422). A Provider the catalog no longer lists says nothing of itself: its
// account is one of these when it has no sender, as connectionpage picks its page.
func (m *Module) ServiceActivity(ctx context.Context, s *scoped.Scoped, catalog []providercatalog.Entry) ([]ConnectionActivity, error) {
	providerID := func(e providercatalog.Entry, _ int) providers.ID { return e.ProviderID }
	listed := lo.Map(catalog, providerID)
	sending := lo.Map(lo.Filter(catalog, func(e providercatalog.Entry, _ int) bool { return e.Sends }), providerID)
	rows, err := s.Connection().Query().Where(
		connection.ProviderIDNotIn(sending...),
		connection.Or(connection.ProviderIDIn(listed...), connection.Not(connection.HasIntegrationsWith(integration.DiscardedAtIsNil()))),
	).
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

	lists, err := lastAdAudienceLists(ctx, s, connectionIDs)
	if err != nil {
		return nil, err
	}

	inUse, err := usedAmong(ctx, s, connectionIDs)
	if err != nil {
		return nil, err
	}

	stores := storesOf(catalog)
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
			NeedsSetup:     status == connectionstatus.NeedsSetup,
			Events:         row.ReceptionVerificationEncrypted != "" || lo.HasKey(inUse.topics, row.ID),
			Imports:        lo.HasKey(inUse.imports, row.ID),
			AdAudiences:    lo.HasKey(inUse.adAudiences, row.ID),
			LastActivityAt: datasourcehealth.LastActivity(datasourcehealth.LastActivity(lastStoreSync(row), deliveries[row.ID]), lists[row.ID]),
		})
	}
	return result, nil
}

// usedConnections are the Connections with a topic subscription, a started import and an Ad audience
// that is not turned off.
type usedConnections struct {
	topics, imports, adAudiences map[int64]struct{}
}

// usedAmong reads usedConnections among connectionIDs, one query each however many there are.
func usedAmong(ctx context.Context, s *scoped.Scoped, connectionIDs []int64) (usedConnections, error) {
	var topics, imports, adAudiences []int64
	err := s.ConnectionTopicSubscription().Query().Where(connectiontopicsubscription.ConnectionIDIn(connectionIDs...)).
		GroupBy(connectiontopicsubscription.FieldConnectionID).Scan(ctx, &topics)
	if err != nil {
		return usedConnections{}, err
	}
	err = s.ConnectionImportStream().Query().
		Where(connectionimportstream.ConnectionIDIn(connectionIDs...), connectionimportstream.ImportStartedAtNotNil()).
		GroupBy(connectionimportstream.FieldConnectionID).Scan(ctx, &imports)
	if err != nil {
		return usedConnections{}, err
	}
	err = s.AdAudience().Query().
		Where(adaudience.ConnectionIDIn(connectionIDs...), adaudience.WantedStateEQ(adaudiencestate.WantedOn)).
		GroupBy(adaudience.FieldConnectionID).Scan(ctx, &adAudiences)
	if err != nil {
		return usedConnections{}, err
	}
	return usedConnections{topics: lo.Keyify(topics), imports: lo.Keyify(imports), adAudiences: lo.Keyify(adAudiences)}, nil
}

// lastAdAudienceLists is when the platform of each Connection was last sent a list of an Ad audience
// that it processed.
func lastAdAudienceLists(ctx context.Context, s *scoped.Scoped, connectionIDs []int64) (map[int64]*time.Time, error) {
	var latest []struct {
		ConnectionID int64      `json:"connection_id"`
		LastListAt   *time.Time `json:"last_list_at"`
	}
	err := s.AdAudience().Query().Where(adaudience.ConnectionIDIn(connectionIDs...), adaudience.LastListAtNotNil()).
		GroupBy(adaudience.FieldConnectionID).
		Aggregate(ent.As(ent.Max(adaudience.FieldLastListAt), adaudience.FieldLastListAt)).
		Scan(ctx, &latest)
	if err != nil {
		return nil, err
	}
	lists := make(map[int64]*time.Time, len(latest))
	for _, list := range latest {
		lists[list.ConnectionID] = list.LastListAt
	}
	return lists, nil
}

// lastStoreSync is when a store of row was last synchronized, nil when never. row is read with its
// system state.
func lastStoreSync(row *ent.Connection) *time.Time {
	if state := row.Edges.SystemState; state != nil {
		return state.LastStoreSyncAt
	}
	return nil
}
