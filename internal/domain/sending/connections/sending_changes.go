package connections

import (
	"context"
	"slices"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/getsphericon/sphericon/ent"
	entconnection "github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Stop is a reason that newly holds the sends through the Connection ConnectionID, or, with
// IntegrationID, through that Integration alone (ADR 0403).
type Stop struct {
	ConnectionID    int64
	Reason          holdreason.Reason
	IntegrationID   int64
	IntegrationName string
}

// AnnounceStop publishes stop in the bus transaction s that stores it, and counts it once that
// commits.
func (m *Module) AnnounceStop(ctx context.Context, s *ent.Scoped, stop Stop) error {
	connection, err := changed(ctx, s, stop.ConnectionID)
	if err != nil {
		return err
	}
	err = m.bus.PublishIn(ctx, s, &sendingevents.ConnectionSendingStopped{
		Connection: connection, Reason: stop.Reason,
		IntegrationID: stop.IntegrationID, IntegrationName: stop.IntegrationName,
	})
	if err != nil {
		return err
	}
	db.AfterCommit(s, func() { countStop(ctx, connection.ProviderID, stop.Reason) })
	return nil
}

// changeStanding runs write, a write of the provider state of the Connection id, in the bus
// transaction s, and publishes what it changed of the Connection's sending. The state is locked first, so of two
// writers that find the same change, one sees it.
func (m *Module) changeStanding(ctx context.Context, s *ent.Scoped, id int64, write func() error) error {
	before, err := s.ConnectionProviderState().Query().Where(connectionproviderstate.ConnectionID(id)).ForUpdate().Only(ctx)
	if err != nil {
		return err
	}
	if err := write(); err != nil {
		return err
	}
	after, err := readState(ctx, s, id)
	if err != nil {
		return err
	}
	return m.announce(ctx, s, id, providerlimit.StandingOfState(before), providerlimit.StandingOfState(after))
}

// announce publishes the change of a Connection's sending from before to after: a stop for each
// reason added, the resumption once none is left, and the start of a probation of an account that
// sends. A save of new credentials is not announced: its Owner knows (ADR 0327).
func (m *Module) announce(ctx context.Context, s *ent.Scoped, id int64, before, after providerlimit.Standing) error {
	held, holds := before.Holds(), after.Holds()
	for _, reason := range holds {
		if slices.Contains(held, reason) {
			continue
		}
		if err := m.AnnounceStop(ctx, s, Stop{ConnectionID: id, Reason: reason}); err != nil {
			return err
		}
	}
	if len(holds) > 0 {
		return nil
	}
	resumed := len(held) > 0
	probation := after.Enforcement == providers.EnforcementProbation
	if !resumed && (!probation || before.Enforcement == providers.EnforcementProbation) {
		return nil
	}
	connection, err := changed(ctx, s, id)
	if err != nil {
		return err
	}
	if resumed {
		return m.bus.PublishIn(ctx, s, &sendingevents.ConnectionSendingResumed{Connection: connection, Probation: probation})
	}
	return m.bus.PublishIn(ctx, s, &sendingevents.ConnectionProbationStarted{Connection: connection})
}

// changed names the Connection id in the event of its change.
func changed(ctx context.Context, s *ent.Scoped, id int64) (sendingevents.Connection, error) {
	// A send in flight can be refused after its Connection was discarded.
	row, err := s.Connection().QueryWithDiscarded().Where(entconnection.ID(id)).Only(ctx)
	if err != nil {
		return sendingevents.Connection{}, err
	}
	return sendingevents.Connection{
		WorkspaceID: row.WorkspaceID, ConnectionID: row.ID, ConnectionName: row.Name, ProviderID: row.ProviderID,
	}, nil
}

// countStop counts a stop that began, so that the operator can alarm on a Provider that stops many
// Connections at once. The labels name no Workspace (ADR 0018).
func countStop(ctx context.Context, provider providers.ID, reason holdreason.Reason) {
	counter, err := otel.Meter("github.com/getsphericon/sphericon/internal/connections").Int64Counter(
		"connection.stops", metric.WithDescription("Stops of the sending through a Connection that began."))
	if err != nil {
		otel.Handle(err)
		return
	}
	counter.Add(ctx, 1, metric.WithAttributes(
		attribute.String("provider", string(provider)), attribute.String("reason", string(reason))))
}
