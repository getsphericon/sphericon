package site_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func accountFeedEnv(t *testing.T, mode string) *testhelper.TestEnv {
	t.Helper()
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(integrationstest.AccountFeed{}.Provider()))
	require.NoError(t, registry.Register(integrationstest.AccountFeed{AccountFree: true}.Provider()))
	return testhelper.Setup(t, testhelper.WithProviderExecutor(connectionCheckExecutor(t, registry, mode)))
}

// The form of an account is the schema of its adapter, which marks a secret and shows none.
func TestSiteConnectionsCatalogShowsTheFormOfAnAccountAndNoSecret(t *testing.T) {
	for _, mode := range executionModes {
		t.Run(mode, func(t *testing.T) {
			env := accountFeedEnv(t, mode)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)

			catalog, err := john.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: eid(fixtures.AcmeID)})

			require.NoError(t, err)
			schemas := lo.SliceToMap(catalog, func(entry siteapi.SiteProviderCatalogEntry) (string, string) {
				return entry.ProviderID, entry.AccountSchema
			})
			assert.Empty(t, schemas["fixture-manual-feed"])
			schema := schemas["fixture-account-feed"]
			assert.Contains(t, schema, `"team"`)
			assert.Contains(t, schema, `"writeOnly":true`)
			assert.NotContains(t, schema, "fixture-key")
		})
	}
}

// The settings of a new account are judged as a whole before one is made.
func TestSiteConnectionsCreateRefusesTheSettingsOfAnAccount(t *testing.T) {
	for name, settings := range map[string]siteapi.ConnectionAuthorizationInput{
		"without its team":                  testhelper.SiteAccess(nil, map[string]string{"apiKey": "fixture-key"}),
		"of a team the key does not open":   testhelper.SiteAccess(map[string]string{"team": "denied"}, map[string]string{"apiKey": "fixture-key"}),
		"with a region the account has not": testhelper.SiteAccess(map[string]string{"team": "example-team", "region": "unauthorized"}, map[string]string{"apiKey": "fixture-key"}),
	} {
		for _, mode := range executionModes {
			t.Run(name+" "+mode, func(t *testing.T) {
				env := accountFeedEnv(t, mode)
				john := env.SiteActor(t, fixtures.OwnerJohnEmail)
				form := fakeNewSourceForm(gofakeit.New(1), "fixture-account-feed", settings)

				_, err := john.SiteConnectionsCreate(t.Context(), form, siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.AcmeID)})

				testhelper.SiteRefusal(t, err, http.StatusBadRequest)
				made := accountsNamed(t, env, fixtures.AcmeID, string(form.Name))
				assert.Empty(t, made)
			})
		}
	}
}

func TestSiteConnectionsCreateOfADataSourceIsRefusedToAMember(t *testing.T) {
	env := accountFeedEnv(t, "embedded")
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	form := fakeNewSourceForm(gofakeit.New(1), "fixture-account-feed", testhelper.SiteAccess(map[string]string{"team": "example-team"}, map[string]string{"apiKey": "fixture-key"}))

	_, err := mary.SiteConnectionsCreate(t.Context(), form, siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.AcmeID)})

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	made := accountsNamed(t, env, fixtures.AcmeID, string(form.Name))
	assert.Empty(t, made)
}

func TestSiteConnectionsCreateAnswersWithNoSecret(t *testing.T) {
	for _, mode := range executionModes {
		t.Run(mode, func(t *testing.T) {
			env := accountFeedEnv(t, mode)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			form := fakeNewSourceForm(gofakeit.New(1), "fixture-account-feed",
				testhelper.SiteAccess(map[string]string{"team": "example-team", "region": "north"}, map[string]string{"apiKey": "fixture-key"}))

			account, err := john.SiteConnectionsCreate(t.Context(), form, siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.AcmeID)})

			require.NoError(t, err)
			encoded, err := json.Marshal(account)
			require.NoError(t, err)
			assert.NotContains(t, string(encoded), "fixture-key")
			assert.Equal(t, form.Name, account.Name)
			made := accountsNamed(t, env, fixtures.AcmeID, string(form.Name))
			require.Equal(t, []siteapi.EntityID{account.ID}, lo.Map(made, func(id int64, _ int) siteapi.EntityID { return eid(id) }))
			stored := storedAccountOf(t, env, made[0])
			assert.Equal(t, storedAccount{string(form.Name), "fixture-account-feed",
				map[string]string{"team": "example-team", "region": "north", "apiKey": "fixture-key"}}, stored)
		})
	}
}

// The check says of each stream whether the account may read it.
func TestSiteConnectionsCheckTellsTheStreamsTheAccountMayNotRead(t *testing.T) {
	for _, mode := range executionModes {
		t.Run(mode, func(t *testing.T) {
			env := accountFeedEnv(t, mode)
			owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
			params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(fixtures.ConnectionHarborFeedID)}

			report, err := owner.SiteConnectionsCheck(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
			assert.Equal(t, []siteapi.ConnectionResourceAccess{{
				ID: "people", Availability: siteapi.ConnectionCheckStateUnavailable,
				Issue: siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssuePermissionDenied),
			}}, report.ImportStreams)
		})
	}
}
