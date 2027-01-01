package connections_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// What the provider says of an account is the Connection's, so Needs attention lists the Connection
// once, however many of its Integrations send through it (ADR 0327). Fixtures: the stopped Integration of
// Meridian shares its Connection, which the provider stopped, with others.
func TestAStoppedConnectionIsOneStandingHoweverManyIntegrationsUseIt(t *testing.T) {
	env := testhelper.Setup(t)

	standings, err := testhelper.Module[*connections.Module](env).Standings(t.Context(), scoped.New(env.DB, fixtures.MeridianID))

	require.NoError(t, err)
	shared := *env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationMeridianStoppedID).ConnectionID
	of := lo.Filter(standings, func(row *ent.Connection, _ int) bool { return row.ID == shared })
	holds := lo.Map(of, func(row *ent.Connection, _ int) holdreason.Reason { return providerlimit.StandingOf(row).Hold() })
	assert.Equal(t, []holdreason.Reason{holdreason.ProviderStopped}, holds, "one standing for the Connection")
}
