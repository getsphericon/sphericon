package connections

import (
	"context"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	entconnection "github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/silence"
)

// SilencesToSettle lists, oldest first, up to batch silences of every Workspace that SettleSilence
// has something to do with: lapsed, or due to be told, with the boundaries of silence.Silence. The
// read crosses Workspaces, so it takes the job's raw client.
func (m *Module) SilencesToSettle(ctx context.Context, client *scoped.Unscoped, batch int) ([]*ent.ConnectionProviderState, error) {
	now := m.now()
	lapsed := now.Add(-silence.Lapse)
	heardFor := func(s *sql.Selector) {
		// raw sql: ent has no predicate over the difference of two columns; both are the selector's own and the duration is an argument
		s.Where(sql.P(func(b *sql.Builder) {
			b.Ident(s.C(connectionproviderstate.FieldSilenceHeardAt)).WriteString(" - ").
				Ident(s.C(connectionproviderstate.FieldSilenceStartedAt)).WriteString(" >= ").
				Arg(silence.For.String()).WriteString("::interval")
		}))
	}
	return client.ConnectionProviderState.Query().Where(
		connectionproviderstate.SilenceStartedAtNotNil(),
		connectionproviderstate.Or(
			connectionproviderstate.SilenceWaitingUntilLT(lapsed),
			connectionproviderstate.And(connectionproviderstate.SilenceWaitingUntilIsNil(), connectionproviderstate.SilenceStartedAtLT(lapsed)),
			connectionproviderstate.And(
				connectionproviderstate.SilenceReportedAtIsNil(),
				connectionproviderstate.SilenceStartedAtLTE(now.Add(-silence.For)),
				heardFor,
				connectionproviderstate.SilenceWaitingUntilGTE(now.Add(-silence.WaitSlack)),
				connectionproviderstate.HasConnectionWith(
					entconnection.Paused(false), entconnection.DiscardedAtIsNil(),
					entconnection.HasIntegrationsWith(integration.Enabled(true)),
				),
			),
		),
	).Order(connectionproviderstate.BySilenceStartedAt()).Limit(batch).All(ctx)
}
