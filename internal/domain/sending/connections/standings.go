package connections

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	entconnection "github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
)

// Standing is a Connection a live sender goes through, as its provider last reported on its account:
// what of it Needs attention (ADR 0102, ADR 0327).
type Standing struct {
	Connection *ent.Connection
	Standing   providerlimit.Standing
}

// Standings reads the standing of every Connection of the Workspace that a live Integration sends
// through, as its provider last reported it: one entry per Connection however many Integrations go
// through it, so Needs attention raises one item for it and none per Integration. A paused or
// discarded Connection sends nothing and is left out.
func (m *Module) Standings(ctx context.Context, s *ent.Scoped) ([]Standing, error) {
	rows, err := s.Connection().Query().
		Where(entconnection.Paused(false), entconnection.DiscardedAtIsNil(),
			entconnection.Or(
				entconnection.HasIntegrationsWith(integration.Enabled(true)),
				// Unusable settings name their Connection whatever goes through it (ADR 0349).
				entconnection.HasProviderStateWith(connectionproviderstate.SettingsStoppedAtNotNil()),
			)).
		Order(ent.Asc(entconnection.FieldID)).
		WithProviderState().
		All(ctx)
	if err != nil {
		return nil, err
	}
	standings := make([]Standing, len(rows))
	for i, row := range rows {
		standings[i] = Standing{Connection: row, Standing: providerlimit.StandingOf(row)}
	}
	return standings, nil
}
