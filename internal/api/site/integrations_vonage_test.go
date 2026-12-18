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
	// test writes: authorize one account and add two senders during concurrent setup.
	account, err := actor.SiteConnectionsCreate(ctx, &siteapi.CreateConnectionInput{
		ProviderId:    "vonage",
		Name:          "Globex SMS",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)

	sender := func(from siteapi.SmsSender) siteapi.SiteCreateIntegrationConfigInput {
		return siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewConnectedSmsConfigInputSiteCreateIntegrationConfigInputSum(
			siteapi.ConnectedSmsConfigInput{ConnectionId: account.ID, From: from},
		)}
	}
	create := func(from siteapi.SmsSender, enabled bool, limit siteapi.MaxPerSecond) testhelper.Writer {
		return testhelper.Writer{Name: string(from), Run: func() error {
			_, err := actor.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
				Config: sender(from), Enabled: siteapi.NewOptBool(enabled), MaxPerSecond: siteapi.NewOptNilMaxPerSecond(limit),
			}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspace})
			return err
		}}
	}
	for name, err := range env.QueueBehindWorkspaceLock(t, env.DB.Scoped(fixtures.GlobexID),
		create("Globex", true, 3), create("GlobexOps", false, 5)) {
		require.NoError(t, err, name)
	}

	rows, err := actor.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceId: workspace})
	require.NoError(t, err)
	vonage := lo.Filter(rows, func(row siteapi.SiteIntegrationResource, _ int) bool { return row.Config.OneOf.IsConnectedSmsConfig() })
	senders := lo.KeyBy(vonage, func(row siteapi.SiteIntegrationResource) siteapi.SmsSender {
		assert.Equal(t, account.ID, row.Config.OneOf.ConnectedSmsConfig.ConnectionId)
		return row.Config.OneOf.ConnectedSmsConfig.From
	})
	require.Contains(t, senders, siteapi.SmsSender("Globex"))
	require.Contains(t, senders, siteapi.SmsSender("GlobexOps"))
	assert.True(t, senders["Globex"].IsDefault)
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
