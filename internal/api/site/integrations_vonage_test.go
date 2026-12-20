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
	env := testhelper.Setup(t, testhelper.Committed())
	ctx := t.Context()
	actor := env.SiteActor(t, fixtures.OwnerJaneEmail)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.GlobexID)
	// test writes: authorize one account with its first sender, then add two more during concurrent setup.
	first := testhelper.FirstSenderOf(smsSender("vonage", "", siteapi.SiteSenderValues{"from": "Globex"}))
	first.Value.MaxPerSecond = siteapi.NewOptNilMaxPerSecond(3)
	account, err := actor.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		ProviderId:    "vonage",
		Name:          "Globex SMS",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
		Sender:        first,
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)

	sender := func(from string) siteapi.SiteCreateIntegrationConfigInput {
		return siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
			smsSender("vonage", account.ID, siteapi.SiteSenderValues{"from": from}),
		)}
	}
	create := func(from string, enabled bool, limit siteapi.MaxPerSecond) testhelper.Writer {
		return testhelper.Writer{Name: from, Run: func() error {
			_, err := actor.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
				Config: sender(from), Enabled: siteapi.NewOptBool(enabled), MaxPerSecond: siteapi.NewOptNilMaxPerSecond(limit),
			}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspace})
			return err
		}}
	}
	for name, err := range env.QueueBehindWorkspaceLock(t, env.DB.Scoped(fixtures.GlobexID),
		create("GlobexTeam", true, 4), create("GlobexOps", false, 5)) {
		require.NoError(t, err, name)
	}

	rows, err := actor.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceId: workspace})
	require.NoError(t, err)
	vonage := lo.Filter(rows, func(row siteapi.SiteIntegrationResource, _ int) bool { return row.Provider == "vonage" })
	senders := lo.KeyBy(vonage, func(row siteapi.SiteIntegrationResource) string {
		assert.Equal(t, account.ID, row.Config.OneOf.SiteGenericConfig.ConnectionId.Or(""))
		return row.Config.OneOf.SiteGenericConfig.Values["from"]
	})
	require.Contains(t, senders, "Globex")
	require.Contains(t, senders, "GlobexTeam")
	require.Contains(t, senders, "GlobexOps")
	assert.True(t, senders["Globex"].IsDefault, "the account's first sender is the default of its Channel")
	assert.False(t, senders["GlobexTeam"].IsDefault)
	assert.EqualValues(t, 4, senders["GlobexTeam"].MaxPerSecond.Value)
	assert.True(t, senders["Globex"].Enabled)
	assert.EqualValues(t, 3, senders["Globex"].MaxPerSecond.Value)
	assert.False(t, senders["GlobexOps"].IsDefault)
	assert.False(t, senders["GlobexOps"].Enabled)
	assert.EqualValues(t, 5, senders["GlobexOps"].MaxPerSecond.Value)

	other := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err = other.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Config: sender("Foreign"),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
