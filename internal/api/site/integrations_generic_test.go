package site_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/suppression"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func genericSender(connection siteapi.EntityID, channel siteapi.IntegrationChannel, values siteapi.SiteSenderValues) siteapi.SiteGenericConfigInput {
	return siteapi.SiteGenericConfigInput{
		ProviderID: testhelper.FixtureSendingProviderID, ConnectionID: siteapi.NewOptEntityID(connection),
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
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: workspace}
	accounts := 0
	// The Provider takes one sender per account, so each sender is saved with an account of its own.
	create := func(channel siteapi.IntegrationChannel, values siteapi.SiteSenderValues) (*siteapi.SiteIntegrationResource, error) {
		accounts++
		// test writes: an account of the made-up Provider with its first sender is the operation under test.
		account, err := c.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
			Name: siteapi.Name(fmt.Sprintf("Fixture account %d", accounts)), ProviderID: testhelper.FixtureSendingProviderID,
			Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key"},
			Sender:        firstSenderOf(testhelper.FixtureSendingProviderID, channel, values),
		}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
		if err != nil {
			return nil, err
		}
		row := senderOfAccount(ctx, t, c, workspace, account.ID)
		return &row, nil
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
	connection := config.ConnectionID.Or("")
	require.NotEmpty(t, connection)

	read, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceID: workspace, IntegrationID: created.ID})
	require.NoError(t, err)
	assert.Equal(t, created.Config, read.Config)
	editable, ok := read.EditableSettings.Get()
	require.True(t, ok)
	_, ok = editable.Config.OneOf.GetEditableGenericSenderSettings()
	assert.True(t, ok, "the frontend reads what it writes back")

	updated, err := c.SiteIntegrationsSaveCredentials(ctx, &siteapi.SiteSaveIntegrationCredentialsInput{
		Config: siteapi.SiteIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteIntegrationConfigInputSum(
			genericSender(connection, siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{"from": "news@mail.acme.com"}),
		)},
	}, siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: workspace, IntegrationID: created.ID})
	require.NoError(t, err)
	updatedConfig, ok := updated.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	assert.Equal(t, "news@mail.acme.com", updatedConfig.Address)

	t.Run("the identity of another Channel's schema is its own field", func(t *testing.T) {
		telegram, err := create(siteapi.IntegrationChannelTelegram, siteapi.SiteSenderValues{"chat": "@acme"})
		require.NoError(t, err)
		assert.Equal(t, siteapi.IntegrationChannelTelegram, telegram.Channel)
		assert.Equal(t, "shop_bulletin", telegram.Config.OneOf.SiteGenericConfig.Address, "the account supplies its read-only chat identity")
	})

	t.Run("a refused value comes back at its field path", func(t *testing.T) {
		_, err := create(siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{"from": "", "extra": "x"})
		problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		assert.ElementsMatch(t, []string{"sender.config.values.from", "sender.config.values.extra"}, webhookRefusalFields(problem.Fields))
	})

	t.Run("a sender cannot move to another Channel", func(t *testing.T) {
		_, err := c.SiteIntegrationsSaveCredentials(ctx, &siteapi.SiteSaveIntegrationCredentialsInput{
			Config: siteapi.SiteIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteIntegrationConfigInputSum(
				genericSender(connection, siteapi.IntegrationChannelSMS, siteapi.SiteSenderValues{"from": "+15555550100"}),
			)},
		}, siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: workspace, IntegrationID: created.ID})
		testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	})

	t.Run("a Provider without a use schema for the Channel is refused", func(t *testing.T) {
		_, err := c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
			Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
				siteapi.SiteGenericConfigInput{ProviderID: "unknown-provider", ConnectionID: siteapi.NewOptEntityID(connection), Channel: siteapi.IntegrationChannelEmail, Values: siteapi.SiteSenderValues{"from": "a@example.com"}},
			)},
		}, params)
		testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	})
}

// The Inbound adapter of a made-up Provider is set and read from its manifest alone, and a callback
// reaches it through the one generic path (ADR 0254, ADR 0319): the app knows no `fixture-hook`.
func TestSiteGenericSenderReadsCallbacksWithAnAdapterOfAMadeUpProvider(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	connection := siteEmailAccount(t, c, workspace, testhelper.FixtureSendingProviderID, siteapi.ConnectionSettings{"apiKey": "fixture-key"})
	first := senderOfAccount(t.Context(), t, c, workspace, connection)
	const secret = "fixture-hook-secret"

	// test writes: the Inbound adapter is set on the account's own sender.
	created, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{
		Inbound: siteapi.NewOptNilSiteInboundInput(inboundOf("fixture-hook", map[string]string{"secret": secret})),
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceID: workspace, IntegrationID: first.ID})

	require.NoError(t, err)
	require.False(t, created.Inbound.Null)
	assert.Equal(t, "fixture-hook", created.Inbound.Value.Adapter)
	assert.Equal(t, []string{"secret"}, created.Inbound.Value.SecretsSet)
	assert.NotContains(t, created.Inbound.Value.Values, "secret")
	offered := lo.Map(created.InboundAdapters, func(a siteapi.SiteProviderInboundAdapter, _ int) string { return a.Name })
	assert.Equal(t, []string{"fixture-hook"}, offered)
	secretSchemas := lo.Map(created.InboundAdapters, func(a siteapi.SiteProviderInboundAdapter, _ int) string { return a.SecretSchema })
	assert.Contains(t, secretSchemas, `{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","required":["secret"],"properties":{"secret":{"type":"string","title":"Secret","writeOnly":true}}}`)

	hookPath := strings.TrimPrefix(created.HookURL, "https://"+strings.SplitN(strings.TrimPrefix(created.HookURL, "https://"), "/", 2)[0])
	post := func(signature string) int {
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, hookPath, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(testhelper.FixtureHookSignatureHeader, signature)
		return env.Serve(req).Code
	}
	assert.Equal(t, http.StatusForbidden, post("not-the-secret"))
	assert.Equal(t, http.StatusOK, post(secret))
	suppressed, err := env.Unscoped.Suppression.Query().
		Where(suppression.WorkspaceID(fixtures.AcmeID), suppression.Destination(testhelper.FixtureHookDestination), suppression.LiftedAtIsNil()).
		Exist(ctx)
	require.NoError(t, err)
	assert.True(t, suppressed, "the adapter's hard bounce suppresses the address")
}
