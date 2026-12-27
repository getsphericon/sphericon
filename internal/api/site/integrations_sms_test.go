package site_test

import (
	"net/http"
	"testing"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const connectedNumber = "+12025550191"

// connectSMSAccount saves an SMS account with its first sender, connectedNumber, as the Site API
// takes it, and returns the account's ID.
func connectSMSAccount(t *testing.T, c *siteapi.Client, workspace siteapi.EntityID) (siteapi.EntityID, error) {
	t.Helper()
	// test writes: authorize the account against which this test verifies sender setup.
	row, err := c.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		Name: "Acme SMS", ProviderID: testhelper.SMSProviderID, Authorization: testhelper.SMSAccount(),
		Sender: firstSenderOf(testhelper.SMSProviderID, siteapi.IntegrationChannelSMS, siteapi.SiteSenderValues{"from": connectedNumber, "senderKind": "number"}),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	if err != nil {
		return "", err
	}
	return row.ID, nil
}

func TestSiteSMSSenderOfAnAccountIsConnectedOnce(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	id, err := connectSMSAccount(t, c, workspace)
	require.NoError(t, err)
	row := senderOfAccount(t.Context(), t, c, workspace, id)

	// test writes: the second sender on the same number is the operation under test: it is refused.
	_, err = c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
			smsSender(testhelper.SMSProviderID, id, siteapi.SiteSenderValues{"from": connectedNumber, "senderKind": "number"}),
		)},
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: workspace})

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	hooks := env.SMS.HookURLs()
	assert.Equal(t, []string{row.HookURL}, hooks, "the number still reaches the first sender")
}

func TestSiteSMSSenderLeavesTheAddressToCopyWhenTheProviderDoesNotRegisterIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	env.SMS.AnswerHooks(&integrationv1.ConfigureHookResponse{})

	id, err := connectSMSAccount(t, c, workspace)

	require.NoError(t, err)
	row := senderOfAccount(t.Context(), t, c, workspace, id)
	state := callbackSetupOf(t, &row)
	assert.Equal(t, siteapi.CallbackSetupManual, state)
	assert.NotEmpty(t, row.HookURL)
}

func TestSiteSMSSenderTheAccountDoesNotOwnIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	env.SMS.AnswerHooks(&integrationv1.ConfigureHookResponse{Issue: &integrationv1.Issue{Kind: integrationv1.IssueKind_ISSUE_KIND_SETUP_REQUIRED}})

	_, err := connectSMSAccount(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"sender.config.values.from"}, webhookRefusalFields(refusal.Fields))
}

// The Provider refuses the stored credentials, so the number cannot be pointed at a new hook: the old key stays.
func TestSiteSMSSenderKeepsItsKeyWhenItsCredentialsAreRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SqOwnerEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.SqTwilioID)
	sender := env.SMSSender(fixtures.IntegrationSqTwilioID, fixtures.IntegrationSqTwilioIngestKey)
	env.SMS.AnswerHooks(&integrationv1.ConfigureHookResponse{Issue: &integrationv1.Issue{Kind: integrationv1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS}})

	// test writes: the refused regeneration is the operation under test
	_, err := rotateIntegrationKey(t.Context(), t, c, siteapi.SiteIntegrationsCreateKeyRotationParams{WorkspaceID: workspace, IntegrationID: sender.ID})

	refused := problemOf(t, err)
	assert.Contains(t, refused, "config.connectionId")
	after := getIntegration(t, c, workspace, sender.ID)
	assert.Equal(t, sender.HookURL, after.HookURL)
}
