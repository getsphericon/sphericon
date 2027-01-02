package site_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/suppression"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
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
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := &siteapi.SiteCreateIntegrationInput{Config: emailSenderInput(testhelper.FixtureSendingProviderID, eid(fixtures.ConnectionCourierFixtureID), " hello@example.com ")}

	created, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.IntegrationChannelEmail, created.Channel)
	assert.Equal(t, testhelper.FixtureSendingProviderID, created.Provider)
	assert.Equal(t, "hello@example.com", created.Name, "an unnamed sender is named after its address")
	config := created.Config.OneOf.SiteGenericConfig
	assert.Equal(t, siteapi.NewOptEntityID(eid(fixtures.ConnectionCourierFixtureID)), config.ConnectionID)
	assert.Equal(t, "hello@example.com", config.Address, "the address is the x-identity field")
	assert.Equal(t, siteapi.SiteSenderValues{"from": "hello@example.com"}, config.Values)
	stored := integrationConfig(t, env, testhelper.Key(created.ID))
	assert.Equal(t, map[string]string{"from": "hello@example.com"}, stored.Values)
}

// The identity of another Channel's schema is its own field, which the account supplies when it is read-only.
func TestSiteGenericSenderOfAnotherChannelIsShownByItsOwnField(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := fakeIntegrationChannelForm(gofakeit.New(1), testhelper.FixtureSendingProviderID, siteapi.IntegrationChannelTelegram, fixtures.ConnectionCourierFixtureID, siteapi.SiteSenderValues{"chat": "@courier"})

	created, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.IntegrationChannelTelegram, created.Channel)
	assert.Equal(t, "shop_bulletin", created.Config.OneOf.SiteGenericConfig.Address)
	stored := integrationConfig(t, env, testhelper.Key(created.ID))
	assert.Equal(t, map[string]string{"chat": "shop_bulletin"}, stored.Values, "the Provider names the chat")
}

// The frontend reads what it writes back.
func TestSiteGenericSenderIsReadWithItsSettingsToEdit(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsGetParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierFixtureID)}

	sender, err := cora.SiteIntegrationsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteSenderValues{"from": "news@mail.courier.test"}, sender.Config.OneOf.SiteGenericConfig.Values)
	editable, ok := sender.EditableSettings.Value.Config.OneOf.GetEditableGenericSenderSettings()
	require.True(t, ok)
	assert.Equal(t, siteapi.SiteSenderValues{"from": "news@mail.courier.test"}, editable.Values)
}

func TestSiteGenericSenderIsMovedToAnotherAddress(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierFixtureID)}
	form := fakeIntegrationConfigForm(gofakeit.New(1), testhelper.FixtureSendingProviderID, fixtures.ConnectionCourierFixtureInUseID)

	saved, err := cora.SiteIntegrationsSaveCredentials(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, form.Config.OneOf.SiteGenericConfigInput.Values["from"], saved.Config.OneOf.SiteGenericConfig.Address)
	stored := integrationConfig(t, env, fixtures.IntegrationCourierFixtureID)
	assert.Equal(t, map[string]string(form.Config.OneOf.SiteGenericConfigInput.Values), stored.Values)
}

func TestSiteGenericSenderCannotMoveToAnotherChannel(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierFixtureID)}
	form := &siteapi.SiteSaveIntegrationCredentialsInput{Config: siteapi.SiteIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteIntegrationConfigInputSum(
		genericSender(eid(fixtures.ConnectionCourierFixtureInUseID), siteapi.IntegrationChannelSMS, siteapi.SiteSenderValues{"from": "+15555550100"}),
	)}}

	_, err := cora.SiteIntegrationsSaveCredentials(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	config := integrationConfig(t, env, fixtures.IntegrationCourierFixtureID)
	assert.Equal(t, channels.Email, config.Channel)
	assert.Equal(t, map[string]string{"from": "news@mail.courier.test"}, config.Values)
}

func TestSiteGenericSenderIsRefusedAtTheFieldsItsSchemaDoesNotTake(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := &siteapi.SiteCreateIntegrationInput{Config: emailSenderInput(testhelper.FixtureSendingProviderID, eid(fixtures.ConnectionCourierFixtureID), "", "extra", "x")}

	_, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	fields := webhookRefusalFields(refusal.Fields)
	assert.ElementsMatch(t, []string{"config.values.from", "config.values.extra"}, fields)
	senders := integrationsOn(t, env, fixtures.ConnectionCourierFixtureID)
	assert.Empty(t, senders)
}

func TestSiteGenericSenderOfAProviderTheInstanceDoesNotKnowIsRefused(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := fakeIntegrationForm(gofakeit.New(1), "unknown-provider", fixtures.ConnectionCourierFixtureID)

	_, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	senders := integrationsOn(t, env, fixtures.ConnectionCourierFixtureID)
	assert.Empty(t, senders)
}

// The Inbound adapter of a made-up Provider is set and read from its manifest alone (ADR 0254, ADR
// 0319): the app knows no `fixture-hook`.
func TestSiteGenericSenderTakesTheAdapterOfItsProvider(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierFixtureBareID)}
	form := &siteapi.SiteUpdateIntegrationInput{Inbound: createWith(inboundOf("fixture-hook", nil, map[string]string{"secret": "new-hook-secret"}))}

	updated, err := cora.SiteIntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.InboundResource{Adapter: "fixture-hook", Values: siteapi.InboundValues{}, SecretsSet: []string{"secret"}, SecretsRetiring: []string{}}, updated.Inbound.Value)
	assert.Equal(t, []siteapi.SiteProviderInboundAdapter{{
		Name: "fixture-hook", SigningScheme: "hmac-sha256",
		SecretSchema: `{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","required":["secret"],"properties":{"secret":{"type":"string","title":"Secret","writeOnly":true}}}`,
	}}, updated.InboundAdapters)
	adapter, settings := storedInbound(t, env, fixtures.IntegrationCourierFixtureBareID)
	assert.Equal(t, "fixture-hook", adapter)
	assert.Contains(t, settings, "new-hook-secret")
}

// A callback reaches the adapter through the one generic path, which verifies it with the sender's
// own secret: the hard bounce it reports suppresses the address.
func TestSiteGenericSenderReadsTheCallbacksItsAdapterVerifies(t *testing.T) {
	for name, tc := range map[string]struct {
		signature  string
		status     int
		suppressed bool
	}{
		"signed with the sender's secret": {"fixture-hook-secret", http.StatusOK, true},
		"signed with another":             {"not-the-secret", http.StatusForbidden, false},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
			request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, paths.HookEndpoint.Link(fixtures.IntegrationCourierFixtureIngestKey).String(), strings.NewReader(`{}`))
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set(testhelper.FixtureHookSignatureHeader, tc.signature)

			answer := env.Serve(request)

			assert.Equal(t, tc.status, answer.Code, answer.Body.String())
			suppressed, err := env.Unscoped.Suppression.Query().
				Where(suppression.WorkspaceID(fixtures.CourierID), suppression.Destination(testhelper.FixtureHookDestination), suppression.LiftedAtIsNil()).
				Exist(t.Context())
			require.NoError(t, err)
			assert.Equal(t, tc.suppressed, suppressed)
		})
	}
}
