package site_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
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

// The credentials form shows every secret blank and sends the Integration as read: a blank
// secret, and a blank SES access key id, keep the stored ones.
func TestSiteIntegrationsCredentialsSavedAsReadKeepTheStoredSecrets(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	relay := getIntegration(t, c, testhelper.EID[siteapi.EntityId](fixtures.AcmeID), testhelper.EID[siteapi.EntityId](fixtures.IntegrationAcmeSmtpLoginID))
	smtp, ok := relay.Config.OneOf.GetSiteSmtpConfig()
	require.True(t, ok)
	assert.Empty(t, smtp.Password, "a secret is never read back")
	var in siteapi.SiteSaveIntegrationCredentialsInput
	readInto(t, relay, &in)
	_, err := c.SiteIntegrationsSaveCredentials(t.Context(), &in,
		siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: relay.ID})
	require.NoError(t, err)

	created, err := c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Config: sesInput("eu-west-1", "AKIAKEEPME42", "secret"),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	ses, ok := created.Config.OneOf.GetSiteSesConfig()
	require.True(t, ok)
	assert.Empty(t, ses.AccessKeyId)
	assert.Empty(t, ses.SecretAccessKey)
	assert.Equal(t, "ME42", ses.AccessKeyIdLast4)

	var again siteapi.SiteSaveIntegrationCredentialsInput
	readInto(t, created, &again)
	saved, err := c.SiteIntegrationsSaveCredentials(t.Context(), &again,
		siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: created.ID})
	require.NoError(t, err)
	kept, ok := saved.Config.OneOf.GetSiteSesConfig()
	require.True(t, ok)
	assert.Equal(t, "ME42", kept.AccessKeyIdLast4, "the stored access key id stays")
}

// A new Integration without a name takes one from its provider, and the first of its channel
// becomes the channel's default.
func TestSiteIntegrationsCreateFillsInTheNameAndTheDefault(t *testing.T) {
	env := testhelper.Setup(t)

	relay, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Config: smtpInput("smtp.example.com", "pw"),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	assert.Equal(t, "smtp.example.com", relay.Name)
	assert.False(t, relay.IsDefault, "Acme's email already has its default")

	// Globex has no SMS Integration yet.
	account := env.Twilio.AddAccount()
	env.Twilio.AddNumber(account, testhelper.TwilioNumber)
	sms, err := env.SiteActor(t, fixtures.OwnerJaneEmail).SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Config: testhelper.SiteTwilio(account.SID, "", account.AuthToken, testhelper.TwilioNumber),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID)})
	require.NoError(t, err)
	assert.Equal(t, "Twilio ("+testhelper.TwilioNumber+")", sms.Name)
	assert.True(t, sms.IsDefault, "the first SMS Integration is the default")

	t.Run("an account sending with its Auth Token signs its callbacks with it", func(t *testing.T) {
		inbound := twilioInboundOf(t, sms)
		assert.Equal(t, []siteapi.TwilioSecret{siteapi.TwilioSecretAuthToken}, inbound.SecretsSet)
		status := url.Values{
			"MessageSid": {"SM0123"}, "MessageStatus": {"delivered"}, "To": {"+14155552671"},
			"From": {testhelper.TwilioNumber}, "AccountSid": {account.SID},
		}
		signed := env.PostTwilioCallback(t, sms.HookUrl, account.AuthToken, status)
		assert.Equal(t, http.StatusOK, signed.Code, signed.Body.String())
	})
}

// A blank required field is refused at its own path, and the server trims what it stores.
func TestSiteIntegrationsRefuseABlankFieldAndTrimTheRest(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	create := func(cfg siteapi.SiteCreateIntegrationConfigInput) (*siteapi.SiteIntegrationResource, error) {
		in := &siteapi.SiteCreateIntegrationInput{Config: cfg}
		return c.SiteIntegrationsCreate(t.Context(), in, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	}
	account := env.Twilio.AddAccount()

	for field, cfg := range map[string]siteapi.SiteCreateIntegrationConfigInput{
		"/config/host":            smtpInput("  ", "pw"),
		"/config/region":          sesInput(" ", "AKIA1234", "secret"),
		"/config/accessKeyId":     sesInput("eu-west-1", "", "secret"),
		"/config/secretAccessKey": sesInput("eu-west-1", "AKIA1234", ""),
		"/config/secret":          testhelper.SiteTwilio(account.SID, "", "", testhelper.TwilioNumber),
	} {
		t.Run(field, func(t *testing.T) {
			_, err := create(cfg)
			problem := problemOf(t, err)
			assert.ElementsMatch(t, []string{field}, lo.Keys(problem))
		})
	}

	trimmed, err := create(smtpInput(" smtp.example.com ", "pw"))
	require.NoError(t, err)
	smtp, ok := trimmed.Config.OneOf.GetSiteSmtpConfig()
	require.True(t, ok)
	assert.Equal(t, "smtp.example.com", smtp.Host)
	assert.Equal(t, "smtp.example.com", trimmed.Name)
}

// A create with every required field blank is refused with each of them at once, by its path
// (ADR 0234): the secrets a create has no stored one of, and the fields whose blank means nothing.
func TestSiteIntegrationsCreateListsEveryBlankRequiredField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	blankTwilio := testhelper.SiteTwilio("", "", "", "")
	blankKey := testhelper.SiteTwilioAPIKey("", "", "", "")

	for name, tc := range map[string]struct {
		cfg    siteapi.SiteCreateIntegrationConfigInput
		fields []string
	}{
		"an SMTP server":            {smtpInput("", ""), []string{"/config/host"}},
		"Amazon SES":                {sesInput("", "", ""), []string{"/config/region", "/config/accessKeyId", "/config/secretAccessKey"}},
		"an SES-compatible service": {compatibleInput(""), []string{"/config/endpoint"}},
		"a Telegram bot":            {telegramInput(""), []string{"/config/token"}},
		"twilio key":                {blankKey, []string{"/config/accountSid", "/config/apiKeySid", "/config/secret", "/config/from"}},
		"twilio the auth":           {blankTwilio, []string{"/config/accountSid", "/config/secret", "/config/from"}},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{Config: tc.cfg},
				siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
			problem := problemOf(t, err)
			assert.ElementsMatch(t, tc.fields, lo.Keys(problem))
		})
	}
}

// A save of the credentials takes a blank secret as keeping the stored one, and refuses a blank
// region or host on its field.
func TestSiteIntegrationsSaveTakesABlankSecretButNotABlankRegionOrHost(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	created, err := c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Config: sesInput("eu-west-1", "AKIAKEEPME42", "secret"),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)

	kept, err := saveCredentials(t, c, created.ID, new(saveSesInput("eu-west-1", "", "")))
	require.NoError(t, err)
	ses, ok := kept.Config.OneOf.GetSiteSesConfig()
	require.True(t, ok)
	assert.Equal(t, "ME42", ses.AccessKeyIdLast4, "the stored access key id stays")

	_, err = saveCredentials(t, c, created.ID, new(saveSesInput("", "", "")))
	regionRefusal := problemOf(t, err)
	assert.Contains(t, regionRefusal, "/config/region")

	relay := getIntegration(t, c, testhelper.EID[siteapi.EntityId](fixtures.AcmeID), testhelper.EID[siteapi.EntityId](fixtures.IntegrationAcmeSmtpLoginID))
	_, err = saveCredentials(t, c, relay.ID, new(saveSMTPInput("", "")))
	hostRefusal := problemOf(t, err)
	assert.Contains(t, hostRefusal, "/config/host")
}
