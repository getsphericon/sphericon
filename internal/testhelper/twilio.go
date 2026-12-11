package testhelper

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio/twiliotest"
)

// TwilioNumber is the number the Twilio helpers send from, as the fake account holds it.
const TwilioNumber = "+15017250604"

// TwilioAccount is a Twilio account connected as an SMS Integration of Acme through the Site API,
// sending from TwilioNumber with an API key, as the fake REST API (env.Twilio) knows it.
type TwilioAccount struct {
	// Integration is the Integration as the create answered it.
	Integration *siteapi.SiteIntegrationResource
	Account     twiliotest.Account
	Key         twiliotest.APIKey
	// NumberSID is the SID of the number messages go out from.
	NumberSID string
}

// SiteTwilio is the Twilio config of an Integration create on the site API: an API key and its
// secret when keySID is set, else the account's Auth Token as secret.
func SiteTwilio(accountSID, keySID, secret, from string) siteapi.SiteCreateIntegrationConfigInput {
	if keySID == "" {
		return SiteTwilioAuthToken(accountSID, secret, from)
	}
	return SiteTwilioAPIKey(accountSID, keySID, secret, from)
}

// SiteTwilioAPIKey is the config of a create that names an API key, whatever its SID is.
func SiteTwilioAPIKey(accountSID, keySID, secret, from string) siteapi.SiteCreateIntegrationConfigInput {
	c := siteapi.SiteCreateTwilioApiKeyConfigInput{Kind: siteapi.SiteCreateTwilioApiKeyConfigInputKindTwilioApiKey, AccountSid: accountSID, ApiKeySid: keySID, Secret: siteapi.NewSecret(secret), From: from}
	return siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteCreateTwilioApiKeyConfigInputSiteCreateIntegrationConfigInputSum(c)}
}

// SiteTwilioAuthToken is the config of a create that sends with the account's Auth Token.
func SiteTwilioAuthToken(accountSID, secret, from string) siteapi.SiteCreateIntegrationConfigInput {
	c := siteapi.SiteCreateTwilioAuthTokenConfigInput{Kind: siteapi.SiteCreateTwilioAuthTokenConfigInputKindTwilioAuthToken, AccountSid: accountSID, Secret: siteapi.NewSecret(secret), From: from}
	return siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteCreateTwilioAuthTokenConfigInputSiteCreateIntegrationConfigInputSum(c)}
}

// SiteSaveTwilio is the Twilio config of a save of an Integration's credentials on the site API,
// as SiteTwilio is of a create: its secret may be blank, keeping the stored one.
func SiteSaveTwilio(accountSID, keySID, secret, from string) siteapi.SiteIntegrationConfigInput {
	if keySID == "" {
		return SiteSaveTwilioAuthToken(accountSID, secret, from)
	}
	return SiteSaveTwilioAPIKey(accountSID, keySID, secret, from)
}

// SiteSaveTwilioAPIKey is the config of a save that names an API key, whatever its SID is.
func SiteSaveTwilioAPIKey(accountSID, keySID, secret, from string) siteapi.SiteIntegrationConfigInput {
	c := siteapi.SiteTwilioApiKeyConfigInput{Kind: siteapi.SiteTwilioApiKeyConfigInputKindTwilioApiKey, AccountSid: accountSID, ApiKeySid: keySID, Secret: siteapi.KeptSecret(secret), From: from}
	return siteapi.SiteIntegrationConfigInput{OneOf: siteapi.NewSiteTwilioApiKeyConfigInputSiteIntegrationConfigInputSum(c)}
}

// SiteSaveTwilioAuthToken is the config of a save that sends with the account's Auth Token.
func SiteSaveTwilioAuthToken(accountSID, secret, from string) siteapi.SiteIntegrationConfigInput {
	c := siteapi.SiteTwilioAuthTokenConfigInput{Kind: siteapi.SiteTwilioAuthTokenConfigInputKindTwilioAuthToken, AccountSid: accountSID, Secret: siteapi.KeptSecret(secret), From: from}
	return siteapi.SiteIntegrationConfigInput{OneOf: siteapi.NewSiteTwilioAuthTokenConfigInputSiteIntegrationConfigInputSum(c)}
}

// TwilioAuthToken is the params of a Twilio Integration write: the Auth Token its callbacks are
// signed with.
func TwilioAuthToken(token string) siteapi.JsonObject {
	return siteapi.JsonObject{"auth_token": []byte(`"` + token + `"`)}
}

// The account of the fixture Integration IntegrationAcmeSms, as fixtures/integrations.yml stores
// it: it calls Twilio with its Auth Token, and sends from TwilioNumber.
const (
	AcmeTwilioAccountSID = "AC00000000000000000000000000000001"
	AcmeTwilioAuthToken  = "fixtureacmetwilioauthtoken000001"
)

// AcmeTwilio adds the account of the fixture Integration IntegrationAcmeSms and its TwilioNumber
// to the fake REST API and returns it: the SMS Integration of Acme a test sends through or posts
// callbacks to. It has no API key. A test of connecting an account connects one of its own
// (ConnectTwilio).
func (env *TestEnv) AcmeTwilio(t *testing.T) TwilioAccount {
	t.Helper()
	return env.fixtureTwilio(t, fixtures.OwnerJohnEmail, fixtures.AcmeID, fixtures.IntegrationAcmeSmsID, AcmeTwilioAccountSID, AcmeTwilioAuthToken)
}

// The account of the fixture Integration IntegrationKrustySms, as fixtures/integrations.yml stores
// it, sending from TwilioNumber like Acme's.
const (
	KrustyTwilioAccountSID = "AC00000000000000000000000000007720"
	KrustyTwilioAuthToken  = "fixturekrustytwilioauthtoken7720"
)

// KrustyTwilio is AcmeTwilio for Krusty's fixture Integration IntegrationKrustySms: the SMS
// Integration of a Workspace whose audiences are no other test's.
func (env *TestEnv) KrustyTwilio(t *testing.T) TwilioAccount {
	t.Helper()
	return env.fixtureTwilio(t, fixtures.KrustyOwnerKentEmail, fixtures.KrustyID, fixtures.IntegrationKrustySmsID, KrustyTwilioAccountSID, KrustyTwilioAuthToken)
}

// The account of the fixture Integration IntegrationLacunaSms, as fixtures/integrations.yml stores
// it, sending from TwilioNumber like Acme's.
const (
	LacunaTwilioAccountSID = "AC00000000000000000000000000007740"
	LacunaTwilioAuthToken  = "fixturelacunatwilioauthtoken7740"
)

// LacunaTwilio is AcmeTwilio for Lacuna's fixture Integration IntegrationLacunaSms: the SMS
// Integration of the Workspace whose SMS Broadcasts go to every Contact it holds.
func (env *TestEnv) LacunaTwilio(t *testing.T) TwilioAccount {
	t.Helper()
	return env.fixtureTwilio(t, fixtures.LacunaOwnerLenaEmail, fixtures.LacunaID, fixtures.IntegrationLacunaSmsID, LacunaTwilioAccountSID, LacunaTwilioAuthToken)
}

// fixtureTwilio adds the account of a fixture SMS Integration of the Workspace and its TwilioNumber
// to the fake REST API and returns it with the Integration as the Site API reads it to owner.
func (env *TestEnv) fixtureTwilio(t *testing.T, owner string, workspace, integrationID int64, accountSID, authToken string) TwilioAccount {
	t.Helper()
	account := env.Twilio.AddAccountOf(accountSID, authToken)
	number := env.Twilio.AddNumber(account, TwilioNumber)
	return TwilioAccount{Integration: env.fixtureIntegration(t, owner, workspace, integrationID), Account: account, NumberSID: number}
}

// ConnectTwilio adds an account with an API key and TwilioNumber to the fake REST API and connects
// it as an SMS Integration of Acme, as its owner does in the app.
func (env *TestEnv) ConnectTwilio(t *testing.T) TwilioAccount {
	t.Helper()
	account := env.Twilio.AddAccount()
	key := env.Twilio.AddAPIKey(account)
	number := env.Twilio.AddNumber(account, TwilioNumber)
	row, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Name:   siteapi.NewOptName("Acme SMS"),
		Config: SiteTwilio(account.SID, key.SID, key.Secret, TwilioNumber),
		Params: siteapi.NewOptJsonObject(TwilioAuthToken(account.AuthToken)),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	return TwilioAccount{Integration: row, Account: account, Key: key, NumberSID: number}
}

// PostTwilioCallback posts form to the hook URL as Twilio does: form-encoded, signed with
// authToken over the URL and the parameters. It returns the response.
func (env *TestEnv) PostTwilioCallback(t *testing.T, hookURL, authToken string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, strings.TrimPrefix(hookURL, env.AppURL), strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-Twilio-Signature", twiliotest.Sign(authToken, hookURL, form))
	return env.Serve(req)
}

// ReportTwilioStatus posts the status callback Twilio sends about a message it accepted from the
// account: to the StatusCallback the message was sent with, signed with the account's Auth Token,
// with Twilio's status and, when it gives one, its error code. It returns the response.
func (env *TestEnv) ReportTwilioStatus(t *testing.T, account TwilioAccount, msg twiliotest.Message, status, errorCode string) *httptest.ResponseRecorder {
	t.Helper()
	require.NotEmpty(t, msg.StatusCallback, "the message was sent without a StatusCallback")
	form := url.Values{
		"MessageSid": {msg.SID}, "SmsSid": {msg.SID}, "MessageStatus": {status}, "SmsStatus": {status},
		"AccountSid": {account.Account.SID}, "From": {TwilioNumber}, "To": {msg.To}, "ApiVersion": {"2010-04-01"},
	}
	if errorCode != "" {
		form.Set("ErrorCode", errorCode)
	}
	return env.PostTwilioCallback(t, msg.StatusCallback, account.Account.AuthToken, form)
}
