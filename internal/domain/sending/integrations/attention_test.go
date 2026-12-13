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

// limitSpent is whether the Integration of Limits sent its Provider limit per day.
func limitSpent(t *testing.T, env *testhelper.TestEnv, id int64) bool {
	t.Helper()
	limits := env.DB.Scoped(fixtures.DomLimitsID)
	standings, err := testhelper.Module[*integrations.Module](env).ProviderStandings(t.Context(), limits)
	require.NoError(t, err)
	byID := lo.KeyBy(standings, func(st integrations.ProviderStanding) int64 { return st.Integration.ID })
	require.Contains(t, byID, id)
	return byID[id].LimitSpent
}

// Fixtures: each Integration of Limits sent a message over the last 24 hours; the Provider limit
// per day of the one is 1000 and of the other 1.
func TestAProviderLimitIsSpentOnceTheLast24HoursSentIt(t *testing.T) {
	env := testhelper.Setup(t)

	roomy := limitSpent(t, env, fixtures.IntegrationLimitsRoomyID)
	spent := limitSpent(t, env, fixtures.IntegrationLimitsSpentID)

	assert.False(t, roomy)
	assert.True(t, spent)
}
