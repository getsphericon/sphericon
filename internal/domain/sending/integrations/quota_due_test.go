package integrations_test

import (
	"testing"

	providerexec "github.com/getsphericon/integrations"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// dueFor is the ids of the Connections due a quota read, of the fixture Integrations ids.
func dueFor(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	periodic, err := testhelper.Module[*providercatalog.Module](env).PeriodicQuotaProviders(t.Context())
	require.NoError(t, err)
	due, err := testhelper.Module[*connections.Module](env).DueForQuotaRefresh(t.Context(), env.Unscoped, periodic, 1000)
	require.NoError(t, err)
	return lo.Map(due, func(c *ent.Connection, _ int) int64 { return c.ID })
}

// connectionOf is the id of the Connection Integration id sends through.
func connectionOf(t *testing.T, env *testhelper.TestEnv, id int64) int64 {
	t.Helper()
	return *env.Unscoped.Integration.GetX(t.Context(), id).ConnectionID
}

func TestConnectionsDueForQuotaRefreshAreTheSESOnes(t *testing.T) {
	env := testhelper.Setup(t)
	ses, smtp := connectionOf(t, env, fixtures.IntegrationAcmeSesID), connectionOf(t, env, fixtures.IntegrationAcmeDefaultID)

	ids := dueFor(t, env)

	assert.Contains(t, ids, ses)
	assert.NotContains(t, ids, smtp)
}

// A deleted Integration is not kept working (ADR 0099): its credential sends nothing, so the
// provider is not asked for its quota.
func TestConnectionsDueForQuotaRefreshLeaveADeletedIntegrationsOut(t *testing.T) {
	env := testhelper.Setup(t)
	bygone, kept := connectionOf(t, env, fixtures.IntegrationBygoneSesID), connectionOf(t, env, fixtures.IntegrationAcmeSesNoAdapterID)

	ids := dueFor(t, env)

	assert.NotContains(t, ids, bygone)
	assert.Contains(t, ids, kept)
}

// One account is read once however many Integrations send through it (ADR 0327): a Connection is
// listed once.
func TestAConnectionIsDueOnceHoweverManyIntegrationsUseIt(t *testing.T) {
	env := testhelper.Setup(t)

	ids := dueFor(t, env)

	assert.ElementsMatch(t, lo.Uniq(ids), ids)
}

func TestQuotaRefreshSkipsConnectionsWithoutAnInstalledProvider(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(providerexec.NewRegistry()))

	due := dueFor(t, env)

	assert.Empty(t, due)
}
