package integrations_test

import (
	"testing"

	providerexec "github.com/getsphericon/integrations"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestIntegrationsDueForQuotaRefreshAreTheSESOnes(t *testing.T) {
	env := testhelper.Setup(t)
	due, err := testhelper.Module[*integrations.Module](env).DueForQuotaRefresh(t.Context(), env.Unscoped, 100)
	require.NoError(t, err)
	ids := lo.Map(due, func(i *ent.Integration, _ int) int64 { return i.ID })
	assert.Contains(t, ids, int64(fixtures.IntegrationAcmeSesID))
	assert.NotContains(t, ids, int64(fixtures.IntegrationAcmeDefaultID))
	// The Test inbox reports a quota too, but a fixed one: it is read when the Integration is saved.
	assert.NotContains(t, ids, int64(fixtures.IntegrationGlobexInboxID))
}

// A deleted Integration is not kept working (ADR 0099): its credential sends nothing, so the
// provider is not asked for its quota.
func TestIntegrationsDueForQuotaRefreshLeaveADeletedIntegrationOut(t *testing.T) {
	env := testhelper.Setup(t)

	due, err := testhelper.Module[*integrations.Module](env).DueForQuotaRefresh(t.Context(), env.Unscoped, 100)

	require.NoError(t, err)
	ids := lo.Map(due, func(i *ent.Integration, _ int) int64 { return i.ID })
	assert.NotContains(t, ids, int64(fixtures.IntegrationBygoneSesID))
	assert.Contains(t, ids, int64(fixtures.IntegrationAcmeSesNoAdapterID))
}

func TestQuotaRefreshSkipsIntegrationsWithoutAnInstalledProvider(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(providerexec.NewRegistry()))
	due, err := testhelper.Module[*integrations.Module](env).DueForQuotaRefresh(t.Context(), env.Unscoped, 100)
	require.NoError(t, err)
	assert.Empty(t, due)
}
