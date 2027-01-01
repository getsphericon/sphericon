package integrations_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// limitSpent is whether the Connection of the Integration of Limits sent its Provider limit per day.
func limitSpent(t *testing.T, env *testhelper.TestEnv, id int64) bool {
	t.Helper()
	limits := scoped.New(env.DB, fixtures.DomLimitsID)
	spent, err := testhelper.Module[*integrations.Attention](env).OverProviderLimit(t.Context(), limits)
	require.NoError(t, err)
	connectionID := *env.Unscoped.Integration.GetX(t.Context(), id).ConnectionID
	return slices.ContainsFunc(spent, func(c *ent.Connection) bool { return c.ID == connectionID })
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
