package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func genericSender(connection siteapi.EntityId, channel siteapi.IntegrationChannel, values siteapi.SiteSenderValues) siteapi.SiteGenericConfigInput {
	return siteapi.SiteGenericConfigInput{
		ProviderId: testhelper.FixtureSendingProviderID, ConnectionId: siteapi.NewOptEntityId(connection),
		Channel: channel, Values: values,
	}
}

// A sender of a Provider the app has never heard of is stored and served from its manifest alone
// (ADR 0319): its values are checked by the use schema of its Channel, and it is shown by the field
// the schema annotates `x-identity`.
func TestSiteGenericSenderOfAMadeUpProvider(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	connection := siteEmailAccount(t, c, workspace, testhelper.FixtureSendingProviderID, siteapi.ConnectionSettings{"apiKey": "fixture-key"})
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspace}
	create := func(channel siteapi.IntegrationChannel, values siteapi.SiteSenderValues) (*siteapi.SiteIntegrationResource, error) {
		return c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
			Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
				genericSender(connection, channel, values),
			)},
		}, params)
	}

	created, err := create(siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{"from": " hello@example.com "})
	require.NoError(t, err)
	assert.Equal(t, siteapi.IntegrationChannelEmail, created.Channel)
	assert.Equal(t, testhelper.FixtureSendingProviderID, created.Provider)
	assert.Equal(t, "hello@example.com", created.Name, "an unnamed sender is named after its address")
	config, ok := created.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	assert.Equal(t, "hello@example.com", config.Address, "the address is the x-identity field")
	assert.Equal(t, siteapi.SiteSenderValues{"from": "hello@example.com"}, config.Values)
	assert.Equal(t, connection, config.ConnectionId.Or(""))

	read, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceId: workspace, ID: created.ID})
	require.NoError(t, err)
	assert.Equal(t, created.Config, read.Config)
	editable, ok := read.EditableSettings.Get()
	require.True(t, ok)
	_, ok = editable.Config.OneOf.GetEditableGenericSenderSettings()
	assert.True(t, ok, "the console reads what it writes back")

	updated, err := c.SiteIntegrationsSaveCredentials(ctx, &siteapi.SiteSaveIntegrationCredentialsInput{
		Config: siteapi.SiteIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteIntegrationConfigInputSum(
			genericSender(connection, siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{"from": "news@example.com"}),
		)},
	}, siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceId: workspace, ID: created.ID})
	require.NoError(t, err)
	updatedConfig, ok := updated.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	assert.Equal(t, "news@example.com", updatedConfig.Address)

	t.Run("the identity of another Channel's schema is its own field", func(t *testing.T) {
		telegram, err := create(siteapi.IntegrationChannelTelegram, siteapi.SiteSenderValues{"chat": "@acme"})
		require.NoError(t, err)
		assert.Equal(t, siteapi.IntegrationChannelTelegram, telegram.Channel)
		assert.Equal(t, "@acme", telegram.Config.OneOf.SiteGenericConfig.Address)
	})

	t.Run("a refused value comes back at its field path", func(t *testing.T) {
		_, err := create(siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{"from": "", "extra": "x"})
		problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		assert.ElementsMatch(t, []string{"/config/values/from", "/config/values/extra"}, webhookRefusalFields(problem.Errors))
	})

	t.Run("a sender cannot move to another Channel", func(t *testing.T) {
		_, err := c.SiteIntegrationsSaveCredentials(ctx, &siteapi.SiteSaveIntegrationCredentialsInput{
			Config: siteapi.SiteIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteIntegrationConfigInputSum(
				genericSender(connection, siteapi.IntegrationChannelSMS, siteapi.SiteSenderValues{"from": "+15555550100"}),
			)},
		}, siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceId: workspace, ID: created.ID})
		testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	})

	t.Run("a Provider without a use schema for the Channel is refused", func(t *testing.T) {
		_, err := c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
			Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
				siteapi.SiteGenericConfigInput{ProviderId: "unknown-provider", ConnectionId: siteapi.NewOptEntityId(connection), Channel: siteapi.IntegrationChannelEmail, Values: siteapi.SiteSenderValues{"from": "a@example.com"}},
			)},
		}, params)
		testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	})
}
