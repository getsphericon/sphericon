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

func getIntegration(t *testing.T, c *siteapi.Client, workspace, id siteapi.EntityID) *siteapi.SiteIntegrationResource {
	t.Helper()
	row, err := c.SiteIntegrationsGet(t.Context(), siteapi.SiteIntegrationsGetParams{WorkspaceID: workspace, IntegrationID: id})
	require.NoError(t, err)
	return row
}

func TestSiteIntegrationsKeepsHistoricalReadsRedacted(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	relay := getIntegration(t, c, workspace, testhelper.EID[siteapi.EntityID](fixtures.IntegrationAcmeSmtpLoginID))
	smtp, ok := relay.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	assert.NotContains(t, smtp.Values, "password", "the credentials stay with the Connection")

	account := getIntegration(t, c, workspace, testhelper.EID[siteapi.EntityID](fixtures.IntegrationAcmeSesID))
	ses, ok := account.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	assert.Equal(t, siteapi.SiteSenderValues{"from": "hello@codebasics.dev"}, ses.Values)
	assert.NotContains(t, ses.Values, "secretAccessKey")
}

// A new Integration without a name takes one from its provider, and the first of its channel
// becomes the channel's default.
func TestSiteIntegrationsCreateFillsInTheNameAndTheDefault(t *testing.T) {
	env := testhelper.Setup(t)

	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	relay, err := c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Config: smtpInput(t, c, "smtp.example.com", "pw"),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	assert.Equal(t, "noreply@acme.test", relay.Name, "a sender without a name is named by the address it is shown by")
	assert.False(t, relay.IsDefault, "Acme's email already has its default")

	// Globex has no SMS Integration yet.
	owner := env.SiteActor(t, fixtures.OwnerJaneEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.GlobexID)
	connection, err := connectSMSAccount(t, owner, workspace)
	require.NoError(t, err)
	sms := senderOfAccount(t.Context(), t, owner, workspace, connection)
	assert.Equal(t, connectedNumber, sms.Name, "an unnamed sender is named after its address")
	assert.True(t, sms.IsDefault, "the first SMS Integration is the default")

	t.Run("it takes callbacks signed with the account's secret", func(t *testing.T) {
		callback := testhelper.InboundText("text-1", "+14155552671", "hello")
		callback.Secret = testhelper.SMSAccount()["authToken"]
		signed := env.PostSMSCallback(t, sms.HookURL, callback)
		assert.Equal(t, http.StatusOK, signed.Code, signed.Body.String())
	})
}
