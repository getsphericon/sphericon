package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteVonageSendersShareAConnectionAndKeepTheFirstDefault(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	actor := env.SiteActor(t, fixtures.OwnerJaneEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.GlobexID)
	// test writes: authorize one account and add two senders to it.
	account, err := actor.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		ProviderID:    "vonage",
		Name:          "Globex SMS",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
		Sender:        smsFirstSenderFrom("vonage", "Globex"),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)

	sender := func(from string) siteapi.SiteCreateIntegrationConfigInput {
		return siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
			smsSender("vonage", account.ID, siteapi.SiteSenderValues{"from": from}),
		)}
	}
	for _, from := range []string{"GlobexOps", "GlobexLate"} {
		_, err := actor.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
			Config: sender(from), Enabled: siteapi.NewOptBool(false),
		}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: workspace})
		require.NoError(t, err, from)
	}

	rows, err := actor.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceID: workspace})
	require.NoError(t, err)
	vonage := lo.Filter(rows, func(row siteapi.SiteIntegrationResource, _ int) bool { return row.Provider == "vonage" })
	senders := lo.KeyBy(vonage, func(row siteapi.SiteIntegrationResource) string {
		assert.Equal(t, account.ID, row.Config.OneOf.SiteGenericConfig.ConnectionID.Or(""))
		return row.Config.OneOf.SiteGenericConfig.Values["from"]
	})
	require.Contains(t, senders, "Globex")
	require.Contains(t, senders, "GlobexOps")
	require.Contains(t, senders, "GlobexLate")
	assert.True(t, senders["Globex"].IsDefault)
	assert.True(t, senders["Globex"].Enabled)
	assert.False(t, senders["GlobexOps"].IsDefault)
	assert.False(t, senders["GlobexOps"].Enabled)
	assert.False(t, senders["GlobexLate"].IsDefault)

	other := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err = other.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Config: sender("Foreign"),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
