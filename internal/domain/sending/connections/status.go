package connections

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectiontopicsubscription"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/connectionstatus"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
	"github.com/getsphericon/sphericon/internal/vocabulary/topicstate"
)

// statusFacts is what the status of each Connection of rows is decided from, and its troubles, by its
// id. rows are read with their provider state; catalog says which are Data sources. The facts that
// cost a query are read once for all of them, so a list of 20 costs what a list of 1 does.
func (m *Module) statusFacts(ctx context.Context, s *scoped.Scoped, catalog []providercatalog.Entry, rows []*ent.Connection) (map[int64]connectionstatus.Facts, error) {
	ids := lo.Map(rows, func(row *ent.Connection, _ int) int64 { return row.ID })
	// The sealed values are read apart: a read of an account selects its metadata only.
	sealed, err := s.Connection().Query().Where(connection.IDIn(ids...)).
		Select(connection.FieldID, connection.FieldAuthorizationEncrypted, connection.FieldReceptionVerificationEncrypted).All(ctx)
	if err != nil {
		return nil, err
	}
	sealedByID := lo.KeyBy(sealed, func(row *ent.Connection) int64 { return row.ID })
	unsettled, err := m.deliveries.Unsettled(ctx, s, ids)
	if err != nil {
		return nil, err
	}
	unsettledIDs := lo.Keyify(unsettled)
	// A subscription the Provider has not confirmed, or has refused since, needs the Member. A re-apply
	// leaves the state as it is while it asks.
	var unconfirmed []int64
	err = s.ConnectionTopicSubscription().Query().Where(
		connectiontopicsubscription.ConnectionIDIn(ids...), connectiontopicsubscription.SubscriptionStateNEQ(topicstate.Active),
	).GroupBy(connectiontopicsubscription.FieldConnectionID).Scan(ctx, &unconfirmed)
	if err != nil {
		return nil, err
	}
	unconfirmedIDs := lo.Keyify(unconfirmed)
	// A paused Connection lists its troubles too, so it is judged here, unlike in Needs attention.
	notOffered, err := m.notOfferedAmong(ctx, s, connection.IDIn(ids...))
	if err != nil {
		return nil, err
	}
	notOfferedIDs := lo.SliceToMap(notOffered, func(n NotOffered) (int64, struct{}) { return n.Connection.ID, struct{}{} })

	stores := storesOf(catalog)
	factsByID := make(map[int64]connectionstatus.Facts, len(rows))
	for _, row := range rows {
		standing := providerlimit.StandingOf(row)
		facts := connectionstatus.Facts{
			Paused:            row.Paused,
			Hold:              standing.Hold(),
			Probation:         standing.Enforcement == providers.EnforcementProbation,
			Sandbox:           standing.Sandbox,
			Silent:            standing.SilentSince != nil,
			UnsettledDelivery: lo.HasKey(unsettledIDs, row.ID),
			UnconfirmedTopic:  lo.HasKey(unconfirmedIDs, row.ID),
			NotOffered:        lo.HasKey(notOfferedIDs, row.ID),
		}
		if store, ok := stores[row.ProviderID]; ok {
			if values, found := sealedByID[row.ID]; found {
				saved := storeOf(store, values)
				facts.Unauthorized, facts.AwaitsSetup = saved.Unauthorized(), saved.AwaitsSetup()
			}
		}
		factsByID[row.ID] = facts
	}
	return factsByID, nil
}
