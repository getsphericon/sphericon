package connections

import (
	"context"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/getsphericon/sphericon/ent"
	entconnection "github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/standingchange"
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
	// Since is when the stop began, zero for one that is not dated.
	Since time.Time
}

// AnnounceStop publishes stop in the bus transaction s that stores it, and counts it once that
// commits.
func (m *Module) AnnounceStop(ctx context.Context, s *scoped.Scoped, stop Stop) error {
	connection, err := changed(ctx, s, stop.ConnectionID)
	if err != nil {
		return err
	}
	err = m.bus.PublishIn(ctx, s, &sendingevents.ConnectionSendingStopped{
		Connection: connection, Reason: stop.Reason,
		IntegrationID: stop.IntegrationID, IntegrationName: stop.IntegrationName, Since: stop.Since,
	})
	if err != nil {
		return err
	}
	db.AfterCommit(s, func() { countStop(ctx, connection.ProviderID, stop.Reason) })
	return nil
}

// Within runs fn in the transaction of s, or in one of its own: what a refusal or a reading writes
// and publishes joins the transaction of a caller that has one, such as the hook's, whose rows a
// second transaction would wait for while the caller waits for it.
func (m *Module) Within(ctx context.Context, s *scoped.Scoped, fn func(ts *scoped.Scoped) error) error {
	if _, inTx := s.Underlying(); inTx {
		return fn(s)
	}
	return m.bus.WithinScopedTx(ctx, s, fn)
}

// changeStanding runs write, a write of the provider state of the Connection id, in the bus
// transaction s, and publishes what it changed of the Connection's sending. The state is locked
// first and handed to write, so of two writers that find the same change, one sees it; a write that
// reports it wrote nothing changed nothing.
func (m *Module) changeStanding(ctx context.Context, s *scoped.Scoped, id int64, write func(before *ent.ConnectionProviderState) (bool, error)) error {
	before, err := s.ConnectionProviderState().Query().Where(connectionproviderstate.ConnectionID(id)).ForUpdate().Only(ctx)
	if err != nil {
		return err
	}
	wrote, err := write(before)
	if err != nil || !wrote {
		return err
	}
	after, err := readState(ctx, s, id)
	if err != nil {
		return err
	}
	return m.announce(ctx, s, id, providerlimit.StandingOfState(before), providerlimit.StandingOfState(after), before)
}

// announce publishes the change of a Connection's sending from before to after
// (standingchange.Between), was being the state it changed from. A save of new credentials is not
// announced: its Owner knows (ADR 0327).
func (m *Module) announce(ctx context.Context, s *scoped.Scoped, id int64, before, after providerlimit.Standing, was *ent.ConnectionProviderState) error {
	from := changeableOf(before)
	from.Told = was.StopToldAt != nil
	change := standingchange.Between(from, changeableOf(after))
	for _, reason := range change.Stopped {
		if err := m.AnnounceStop(ctx, s, Stop{ConnectionID: id, Reason: reason, Since: after.Since(reason)}); err != nil {
			return err
		}
	}
	if !change.Resumed && !change.ProbationStarted {
		return nil
	}
	connection, err := changed(ctx, s, id)
	if err != nil {
		return err
	}
	if change.Resumed {
		if err := endStopTold(ctx, s, was); err != nil {
			return err
		}
		probation := after.Enforcement == providers.EnforcementProbation
		return m.bus.PublishIn(ctx, s, &sendingevents.ConnectionSendingResumed{Connection: connection, Probation: probation})
	}
	return m.bus.PublishIn(ctx, s, &sendingevents.ConnectionProbationStarted{Connection: connection})
}

func changeableOf(s providerlimit.Standing) standingchange.Standing {
	return standingchange.Standing{Holds: s.Holds(), Probation: s.Enforcement == providers.EnforcementProbation}
}

// changed names the Connection id in the event of its change.
func changed(ctx context.Context, s *scoped.Scoped, id int64) (sendingevents.Connection, error) {
	// A send in flight can be refused after its Connection was discarded.
	row, err := s.Connection().QueryWithDiscarded().Where(entconnection.ID(id)).Only(ctx)
	if err != nil {
		return sendingevents.Connection{}, err
	}
	return sendingevents.Connection{
		WorkspaceID: row.WorkspaceID, ConnectionID: row.ID, ConnectionName: row.Name, ProviderID: row.ProviderID,
		AuthorizationLocked: !row.CanChangeAuthorization,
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
