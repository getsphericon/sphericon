package datasources_test

import (
	"context"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/segment"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/datasources"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// relisted lists the Providers of a Registry as change leaves their manifests, for a role that a
// Registry does not register without its adapter.
type relisted struct {
	*providerexec.Registry

	change func(*integrationv1.ProviderManifest)
}

func (r relisted) ListProviders(ctx context.Context) ([]*integrationv1.ProviderManifest, error) {
	manifests, err := r.Registry.ListProviders(ctx)
	for _, manifest := range manifests {
		r.change(manifest)
	}
	return manifests, err
}

// connectionsOf is the Connections of each service in use, by its Provider. A service listed twice
// fails the test.
func connectionsOf(t *testing.T, env *testhelper.TestEnv, s *ent.Scoped) map[providers.ID][]int64 {
	t.Helper()
	rows, err := testhelper.Module[*datasources.UseCase](env).List(t.Context(), s)
	require.NoError(t, err)
	ids := lo.Map(rows, func(row datasources.Summary, _ int) providers.ID { return row.ProviderID })
	require.Equal(t, lo.Uniq(ids), ids)
	return lo.SliceToMap(rows, func(row datasources.Summary) (providers.ID, []int64) {
		return row.ProviderID, lo.Map(row.ConnectionActivity, func(c connections.ConnectionActivity, _ int) int64 { return c.ConnectionID })
	})
}

// A service is in use here by one rule, that it does not send (ADR 0422), whatever else it does.
func TestAServiceInUseIsListedUnlessItSends(t *testing.T) {
	listed := map[providers.ID][]int64{integrationstest.AdPlatformID: {fixtures.ConnectionDoomedAdsID}}
	stream := &integrationv1.DataSourceDefinition{ImportStreams: []*integrationv1.ImportStream{{Id: "leads", DisplayName: "Leads"}}}
	for name, tt := range map[string]struct {
		change func(*integrationv1.ProviderManifest)
		want   map[providers.ID][]int64
	}{
		"an Ad platform": {func(*integrationv1.ProviderManifest) {}, listed},
		"one that supplies leads and takes audiences": {func(m *integrationv1.ProviderManifest) { m.DataSource = stream }, listed},
		"neither a Data source nor an Ad platform":    {func(m *integrationv1.ProviderManifest) { m.AdAudiences = nil }, listed},
		"one that sends too": {func(m *integrationv1.ProviderManifest) {
			m.Capabilities = []integrationv1.Capability{integrationv1.Capability_CAPABILITY_EMAIL_SEND}
		}, map[providers.ID][]int64{}},
		"one that sends on a Channel the app does not have": {func(m *integrationv1.ProviderManifest) {
			m.AdAudiences, m.Capabilities = nil, []integrationv1.Capability{integrationv1.Capability_CAPABILITY_MOBILE_PUSH_SEND}
		}, map[providers.ID][]int64{}},
	} {
		t.Run(name, func(t *testing.T) {
			registry := providerexec.NewRegistry()
			require.NoError(t, registry.Register((&integrationstest.AdPlatform{}).Provider()))
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(relisted{registry, tt.change}))

			got := connectionsOf(t, env, env.DB.Scoped(fixtures.DoomedID))

			assert.Equal(t, tt.want, got)
		})
	}
}

// The inputs of a customer data platform follow the same rule.
func TestTheInputsOfAServiceThatSendsAreNotListed(t *testing.T) {
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(segment.New()))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(relisted{registry, func(m *integrationv1.ProviderManifest) {
		m.Capabilities = []integrationv1.Capability{integrationv1.Capability_CAPABILITY_EMAIL_SEND}
	}}))

	got := connectionsOf(t, env, env.DB.Scoped(fixtures.GlobexID))

	assert.NotContains(t, got, providers.ID(segment.ID))
}

// The catalog says nothing of a Provider it no longer lists, so its Connection is here by having no
// sender: one that has some is among the Sending providers.
func TestAConnectionWhoseProviderIsNotListedIsHereUnlessItHasASender(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(providerexec.NewRegistry()))
	s := env.DB.Scoped(fixtures.AcmeID)
	sender, err := s.Integration().Get(t.Context(), fixtures.IntegrationAcmeSesNoAdapterID)
	require.NoError(t, err)

	rows, err := testhelper.Module[*datasources.UseCase](env).List(t.Context(), s)

	require.NoError(t, err)
	activity := lo.KeyBy(lo.FlatMap(rows, func(row datasources.Summary, _ int) []connections.ConnectionActivity { return row.ConnectionActivity }),
		func(c connections.ConnectionActivity) int64 { return c.ConnectionID })

	assert.Contains(t, activity, int64(fixtures.ConnectionAcmeShopifyID))
	assert.NotContains(t, activity, *sender.ConnectionID)
	// The last activity of an account that takes Ad audiences is the last list it was sent.
	require.Contains(t, activity, int64(fixtures.ConnectionAcmeTwilioSetupID))
	synced := activity[fixtures.ConnectionAcmeTwilioSetupID].LastActivityAt
	require.NotNil(t, synced)
	assert.WithinDuration(t, env.FixturesNow().AddDate(0, 0, -1), *synced, time.Second)
}
