package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// courierNumberForm is a new sender of number on Courier's SMS Connection.
func courierNumberForm(connectionID int64, number string) *siteapi.SiteCreateIntegrationInput {
	return fakeIntegrationChannelForm(gofakeit.New(1), testhelper.SMSProviderID, siteapi.IntegrationChannelSMS, connectionID,
		siteapi.SiteSenderValues{"from": number, "senderKind": "number"})
}

func TestSiteSMSSenderPointsItsNumberAtItsHook(t *testing.T) {
	env := testhelper.Setup(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := courierNumberForm(fixtures.ConnectionCourierTwilioFreeID, "+12025550158")

	created, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptCallbackSetup(siteapi.CallbackSetupRegistered), created.Config.OneOf.SiteGenericConfig.CallbackSetup)
	hooks := env.SMS.HookURLs()
	assert.Equal(t, []string{created.HookURL}, hooks)
	stored, err := env.Unscoped.Integration.Get(t.Context(), testhelper.Key(created.ID))
	require.NoError(t, err)
	assert.Equal(t, new(int64(fixtures.ConnectionCourierTwilioFreeID)), stored.ConnectionID)
	number := integrationConfig(t, env, stored.ID)
	assert.Equal(t, "+12025550158", number.Values["from"])
}

func TestSiteSMSSenderOfAnAccountIsConnectedOnce(t *testing.T) {
	env := testhelper.Setup(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := courierNumberForm(fixtures.ConnectionCourierTwilioID, "+12025550157")

	_, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	senders := integrationsOn(t, env, fixtures.ConnectionCourierTwilioID)
	assert.Equal(t, []int64{fixtures.IntegrationCourierTwilioID}, senders)
	hooks := env.SMS.HookURLs()
	assert.Empty(t, hooks, "the number still reaches the first sender")
}

func TestSiteSMSSenderLeavesTheAddressToCopyWhenTheProviderDoesNotRegisterIt(t *testing.T) {
	env := testhelper.Setup(t)
	env.SMS.AnswerHooks(&integrationv1.ConfigureHookResponse{})
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := courierNumberForm(fixtures.ConnectionCourierTwilioFreeID, "+12025550158")

	created, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptCallbackSetup(siteapi.CallbackSetupManual), created.Config.OneOf.SiteGenericConfig.CallbackSetup)
	stored, err := env.Unscoped.Integration.Get(t.Context(), testhelper.Key(created.ID))
	require.NoError(t, err)
	assert.Equal(t, paths.HookEndpoint.Link(stored.IngestKey).On(ingestOrigin(env)), created.HookURL)
}

func TestSiteSMSSenderTheAccountDoesNotOwnIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	env.SMS.AnswerHooks(&integrationv1.ConfigureHookResponse{Issue: &integrationv1.Issue{Kind: integrationv1.IssueKind_ISSUE_KIND_SETUP_REQUIRED}})
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := courierNumberForm(fixtures.ConnectionCourierTwilioFreeID, "+12025550158")

	_, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	fields := webhookRefusalFields(refusal.Fields)
	assert.Equal(t, []string{"config.values.from"}, fields)
	senders := integrationsOn(t, env, fixtures.ConnectionCourierTwilioFreeID)
	assert.Empty(t, senders)
}

// The Provider refuses the stored credentials, so the number cannot be pointed at a new hook: the old key stays.
func TestSiteSMSSenderKeepsItsKeyWhenItsCredentialsAreRefused(t *testing.T) {
	env := testhelper.Setup(t)
	env.SMS.AnswerHooks(&integrationv1.ConfigureHookResponse{Issue: &integrationv1.Issue{Kind: integrationv1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS}})
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateKeyRotationParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierTwilioID)}

	_, err := cora.SiteIntegrationsCreateKeyRotation(t.Context(), params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusal.Fields, "config.connectionId")
	stored, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierTwilioID)
	require.NoError(t, err)
	assert.Equal(t, fixtures.IntegrationCourierTwilioIngestKey, stored.IngestKey)
}

// A sender takes the callbacks signed with its account's secret and no other.
func TestSiteSMSSenderTakesCallbacksSignedWithItsAccountsSecret(t *testing.T) {
	for name, tc := range map[string]struct {
		secret string
		status int
	}{
		"the account's secret": {"courier-token-9", http.StatusOK},
		"another secret":       {"another-token", http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			callback := testhelper.InboundText("text-1", "+14155552671", "hello")
			callback.Secret = tc.secret

			answer := env.PostSMSCallback(t, paths.HookEndpoint.Link(fixtures.IntegrationCourierTwilioIngestKey).On(ingestOrigin(env)), callback)

			assert.Equal(t, tc.status, answer.Code, answer.Body.String())
		})
	}
}
