package integrations_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// limitSpent is whether Acme's default Integration sent its Provider limit per day of perDay.
func limitSpent(t *testing.T, env *testhelper.TestEnv, perDay int) bool {
	t.Helper()
	acme := env.DB.Scoped(fixtures.AcmeID)
	require.NoError(t, acme.Integration().UpdateOneID(fixtures.IntegrationAcmeDefaultID).SetMaxPerDay(perDay).Exec(t.Context()))
	standings, err := testhelper.Module[*integrations.Module](env).ProviderStandings(t.Context(), acme)
	require.NoError(t, err)
	byID := lo.KeyBy(standings, func(st integrations.ProviderStanding) int64 { return st.Integration.ID })
	require.Contains(t, byID, int64(fixtures.IntegrationAcmeDefaultID))
	return byID[fixtures.IntegrationAcmeDefaultID].LimitSpent
}

// Fixtures: Acme's default Integration sent messages over the last 24 hours.
func TestAProviderLimitIsSpentOnceTheLast24HoursSentIt(t *testing.T) {
	env := testhelper.Setup(t)

	roomy := limitSpent(t, env, 1000)
	spent := limitSpent(t, env, 1)

	assert.False(t, roomy)
	assert.True(t, spent)
}
