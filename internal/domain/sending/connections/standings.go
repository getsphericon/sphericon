package connections

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	entconnection "github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/integration"
)

// Standings reads every Connection of the Workspace that a live Integration sends through, with its
// standing as its provider last reported it (providerlimit.StandingOf): what of it Needs attention
// (ADR 0102, ADR 0327). There is one row per Connection however many Integrations go through it, so
// Needs attention raises one item for it and none per Integration. A paused or discarded Connection
// sends nothing and is left out.
func (m *Module) Standings(ctx context.Context, s *ent.Scoped) ([]*ent.Connection, error) {
	return standings(s).All(ctx)
}

// StandingsOf is what Standings lists of the Connection id: its row, or none when it is left out.
func (m *Module) StandingsOf(ctx context.Context, s *ent.Scoped, id int64) ([]*ent.Connection, error) {
	return standings(s).Where(entconnection.ID(id)).All(ctx)
}

// SendsThrough reports whether an enabled Integration sends through the Connection id.
func (m *Module) SendsThrough(ctx context.Context, s *ent.Scoped, id int64) (bool, error) {
	return s.Integration().Query().Where(integration.ConnectionID(id), integration.Enabled(true)).Exist(ctx)
}

// standings is the query of Standings: the one rule of which Connections Needs attention shows.
func standings(s *ent.Scoped) *ent.ConnectionQuery {
	return s.Connection().Query().
		Where(entconnection.Paused(false), entconnection.DiscardedAtIsNil(),
			entconnection.Or(
				entconnection.HasIntegrationsWith(integration.Enabled(true)),
				// Unusable settings name their Connection whatever goes through it (ADR 0349).
				entconnection.HasProviderStateWith(connectionproviderstate.SettingsStoppedAtNotNil()),
			)).
		Order(ent.Asc(entconnection.FieldID)).
		WithProviderState()
}
