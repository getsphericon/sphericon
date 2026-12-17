package site_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio/twiliotest"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// readInto decodes the Integration as read into a write's input: what the console sends back. The
// inbound adapter is left out: the console rebuilds it from its settings, since a read says which
// secrets are set and a write takes their values (or a blank, which keeps the stored one).
func readInto(t *testing.T, row *siteapi.SiteIntegrationResource, in json.Unmarshaler) {
	t.Helper()
	data, err := row.MarshalJSON()
	require.NoError(t, err)
	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(data, &fields))
	delete(fields, "inbound")
	data, err = json.Marshal(fields)
	require.NoError(t, err)
	require.NoError(t, in.UnmarshalJSON(data))
}

func getIntegration(t *testing.T, c *siteapi.Client, workspace, id siteapi.EntityId) *siteapi.SiteIntegrationResource {
	t.Helper()
	row, err := c.SiteIntegrationsGet(t.Context(), siteapi.SiteIntegrationsGetParams{WorkspaceId: workspace, ID: id})
	require.NoError(t, err)
	return row
}

// The console's Provider limit and inbound forms send the Integration as read with their
// changes: the update takes it, leaves the credentials and every secret as stored, and applies
// the rest.
func TestSiteIntegrationsUpdateTakesTheIntegrationAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	read := getIntegration(t, c, testhelper.EID[siteapi.EntityId](fixtures.AcmeID), testhelper.EID[siteapi.EntityId](fixtures.IntegrationAcmeSmtpLoginID))

	var in siteapi.SiteUpdateIntegrationInput
	readInto(t, read, &in)
	in.Name = siteapi.NewOptName("Renamed relay")
	in.MaxPerSecond = siteapi.NewOptNilMaxPerSecond(5)
	updated, err := c.SiteIntegrationsUpdate(t.Context(), &in,
		siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: read.ID})
	require.NoError(t, err)

	assert.Equal(t, "Renamed relay", updated.Name)
	assert.Equal(t, int32(5), updated.MaxPerSecond.Or(0))
	assert.Equal(t, read.Config, updated.Config, "the credentials stay as stored")

	t.Run("a Twilio account keeps its webhook secret", func(t *testing.T) {
		sms := env.SqTwilio(t)
		var in siteapi.SiteUpdateIntegrationInput
		readInto(t, sms.Integration, &in)
		in.Enabled = siteapi.NewOptBool(false)

		updated, err := env.SiteActor(t, fixtures.SqOwnerEmail).SiteIntegrationsUpdate(t.Context(), &in,
			siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.SqTwilioID), ID: sms.Integration.ID})
		require.NoError(t, err)

		assert.False(t, updated.Enabled)
		inbound := twilioInboundOf(t, updated)
		assert.Equal(t, []siteapi.TwilioSecret{siteapi.TwilioSecretAuthToken}, inbound.SecretsSet)
		assert.Empty(t, inbound.SecretsRetiring, "nothing rotated")
	})
}

func TestSiteIntegrationsKeepsHistoricalReadsRedacted(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)

	relay := getIntegration(t, c, workspace, testhelper.EID[siteapi.EntityId](fixtures.IntegrationAcmeSmtpLoginID))
	smtp, ok := relay.Config.OneOf.GetSiteSmtpConfig()
	require.True(t, ok)
	assert.Empty(t, smtp.Password)

	account := getIntegration(t, c, workspace, testhelper.EID[siteapi.EntityId](fixtures.IntegrationAcmeSesID))
	ses, ok := account.Config.OneOf.GetSiteSesConfig()
	require.True(t, ok)
	assert.Empty(t, ses.AccessKeyId)
	assert.Empty(t, ses.SecretAccessKey)
	assert.NotEmpty(t, ses.AccessKeyIdLast4)
}

// A new Integration without a name takes one from its provider, and the first of its channel
// becomes the channel's default.
func TestSiteIntegrationsCreateFillsInTheNameAndTheDefault(t *testing.T) {
	env := testhelper.Setup(t)

	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	relay, err := c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Config: smtpInput(t, c, "smtp.example.com", "pw"),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	assert.Equal(t, "smtp.example.com", relay.Name)
	assert.False(t, relay.IsDefault, "Acme's email already has its default")

	// Globex has no SMS Integration yet.
	account := env.Twilio.AddAccount()
	env.Twilio.AddNumber(account, connectedTwilioNumber)
	owner := env.SiteActor(t, fixtures.OwnerJaneEmail)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.GlobexID)
	connection := siteTwilioAccount(t, owner, workspace, account, twiliotest.APIKey{})
	sms, err := createTwilio(t, owner, workspace, connection, "number", connectedTwilioNumber)
	require.NoError(t, err)
	assert.Equal(t, "SMS ("+connectedTwilioNumber+")", sms.Name)
	assert.True(t, sms.IsDefault, "the first SMS Integration is the default")

	t.Run("an account sending with its Auth Token signs its callbacks with it", func(t *testing.T) {
		status := url.Values{
			"MessageSid": {"SM0123"}, "MessageStatus": {"delivered"}, "To": {"+14155552671"},
			"From": {connectedTwilioNumber}, "AccountSid": {account.SID},
		}
		signed := env.PostTwilioCallback(t, sms.HookUrl, account.AuthToken, status)
		assert.Equal(t, http.StatusOK, signed.Code, signed.Body.String())
	})
}
