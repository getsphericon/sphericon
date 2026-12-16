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

// TwilioCreateInbound is the inbound adapter of a Twilio Integration create: the twilio adapter with
// the Auth Token its callbacks are signed with.
func TwilioCreateInbound(token string) siteapi.OptNilSiteCreateInboundInput {
	return siteapi.NewOptNilSiteCreateInboundInput(siteapi.SiteCreateInboundInput{OneOf: siteapi.NewSiteCreateTwilioInboundInputSiteCreateInboundInputSum(siteapi.SiteCreateTwilioInboundInput{
		Adapter: siteapi.SiteCreateTwilioInboundInputAdapterTwilio, AuthToken: siteapi.KeptSecret(token),
	})})
}

// TwilioInbound is the inbound adapter of a Twilio Integration update: the twilio adapter with the
// Auth Token its callbacks are signed with; blank keeps the saved one.
func TwilioInbound(token string) siteapi.OptNilSiteInboundInput {
	return siteapi.NewOptNilSiteInboundInput(siteapi.SiteInboundInput{OneOf: siteapi.NewSiteTwilioInboundInputSiteInboundInputSum(siteapi.SiteTwilioInboundInput{
		Adapter: siteapi.SiteTwilioInboundInputAdapterTwilio, AuthToken: siteapi.KeptSecret(token),
	})})
}

// The account of the fixture Integration IntegrationAcmeSms, as fixtures/integrations.yml stores
// it: it calls Twilio with its Auth Token, and sends from TwilioNumber.
const (
	AcmeTwilioAccountSID = "AC00000000000000000000000000000001"
	AcmeTwilioAuthToken  = "fixtureacmetwilioauthtoken000001"
)

// AcmeTwilio adds the account of the fixture Integration IntegrationAcmeSms and its TwilioNumber
// to the fake REST API and returns it: the SMS Integration of Acme a test sends through or posts
// callbacks to. It has no API key (SqTwilio has one). A test of connecting an account connects one
// of its own.
func (env *TestEnv) AcmeTwilio(t *testing.T) TwilioAccount {
	t.Helper()
	return env.fixtureTwilio(t, fixtures.OwnerJohnEmail, fixtures.AcmeID, fixtures.IntegrationAcmeSmsID, AcmeTwilioAccountSID, AcmeTwilioAuthToken)
}

// FixtureTwilio is AcmeTwilio for any fixture SMS Integration: it adds the account the Integration
// stores (accountSID and authToken, as its row holds them) and TwilioNumber to the fake REST API,
// and returns it with the Integration as its owner reads it.
func (env *TestEnv) FixtureTwilio(t *testing.T, owner string, workspace, integrationID int64, accountSID, authToken string) TwilioAccount {
	t.Helper()
	return env.fixtureTwilio(t, owner, workspace, integrationID, accountSID, authToken)
}

// The account of the fixture Integration IntegrationOrScenariosSms, as fixtures/integrations.yml
// stores it, sending from TwilioNumber like Acme's.
const (
	OrScenariosTwilioAccountSID = "AC00000000000000000000000000938202"
	OrScenariosTwilioAuthToken  = "fixtureorscenariostwilioauthtoken938202"
)

// OrScenariosTwilio adds the account of IntegrationOrScenariosSms and its TwilioNumber to the fake
// REST API and returns it: the SMS Integration of OrScenarios, which has no member to read it through
// (FixtureTwilio reads it as its owner), so it returns the account and the number alone.
func (env *TestEnv) OrScenariosTwilio(t *testing.T) TwilioAccount {
	t.Helper()
	account := env.Twilio.AddAccountOf(OrScenariosTwilioAccountSID, OrScenariosTwilioAuthToken)
	return TwilioAccount{Account: account, NumberSID: env.Twilio.AddNumber(account, TwilioNumber)}
}

// The account of the fixture Integration IntegrationDomCap1Sms, as fixtures/integrations.yml stores
// it, sending from TwilioNumber like Acme's.
const (
	DomCap1TwilioAccountSID = "AC00000000000000000000000000950080"
	DomCap1TwilioAuthToken  = "fixturedomcap1twilioauthtoken950080"
)

// DomCap1Twilio is AcmeTwilio for IntegrationDomCap1Sms: the SMS Integration of a Workspace under
// a Send cap of 1 that also sends email.
func (env *TestEnv) DomCap1Twilio(t *testing.T) TwilioAccount {
	t.Helper()
	return env.fixtureTwilio(t, fixtures.DomCap1OwnerEmail, fixtures.DomCap1ID, fixtures.IntegrationDomCap1SmsID, DomCap1TwilioAccountSID, DomCap1TwilioAuthToken)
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

// SmsContentHoldTwilio registers the threshold scenario's account with the fake REST API.
func (env *TestEnv) SmsContentHoldTwilio(t *testing.T) TwilioAccount {
	t.Helper()
	return env.fixtureTwilio(t, fixtures.SmsContentHoldOwnerLenaEmail, fixtures.SmsContentHoldID,
		fixtures.IntegrationSmsContentHoldID, "AC00000000000000000000000001310000", "fixturesmscontentholdtwilioauthtoken")
}

// The account of the fixture Integration IntegrationOrSmsTwilio, as fixtures/integrations.yml stores
// it, sending from TwilioNumber like Acme's.
const (
	OrSmsTwilioAccountSID = "AC00000000000000000000000000938081"
	OrSmsTwilioAuthToken  = "fixtureorsmstwilioauthtoken938081"
)

// OrSmsTwilio adds the account of IntegrationOrSmsTwilio and its TwilioNumber to the fake REST API
// and returns it: the SMS Integration of OrSms, a Workspace with no member to read the Integration
// through (FixtureTwilio reads it as its owner), so it returns the account and the number alone.
func (env *TestEnv) OrSmsTwilio(t *testing.T) TwilioAccount {
	t.Helper()
	account := env.Twilio.AddAccountOf(OrSmsTwilioAccountSID, OrSmsTwilioAuthToken)
	return TwilioAccount{Account: account, NumberSID: env.Twilio.AddNumber(account, TwilioNumber)}
}

// The account of the fixture Integration IntegrationPacerSms, as fixtures/integrations.yml stores it,
// sending from TwilioNumber like Acme's.
const (
	PacerTwilioAccountSID = "AC00000000000000000000000000910300"
	PacerTwilioAuthToken  = "fixturepacertwilioauthtoken910300"
)

// PacerTwilio is AcmeTwilio for Pacer's fixture Integration IntegrationPacerSms: the SMS Integration
// of the Workspace whose four confirmed phones the sending window tests text.
func (env *TestEnv) PacerTwilio(t *testing.T) TwilioAccount {
	t.Helper()
	return env.fixtureTwilio(t, fixtures.PacerOwnerEmail, fixtures.PacerID, fixtures.IntegrationPacerSmsID, PacerTwilioAccountSID, PacerTwilioAuthToken)
}

// The account of the fixture Integration IntegrationPostlessSmsTwilio, as fixtures/integrations.yml
// stores it, sending from TwilioNumber like Acme's.
const (
	PostlessSmsTwilioAccountSID = "AC00000000000000000000000000900300"
	PostlessSmsTwilioAuthToken  = "fixturepostlesssmstwilioauthtoken900300"
)

// PostlessSmsTwilio is AcmeTwilio for IntegrationPostlessSmsTwilio: the SMS Integration of a
// Workspace with no postal address.
func (env *TestEnv) PostlessSmsTwilio(t *testing.T) TwilioAccount {
	t.Helper()
	return env.fixtureTwilio(t, fixtures.PostlessSmsOwnerEmail, fixtures.PostlessSmsID, fixtures.IntegrationPostlessSmsTwilioID, PostlessSmsTwilioAccountSID, PostlessSmsTwilioAuthToken)
}

// The account of the fixture Integrations of JcSms, as fixtures/integrations.yml stores them: one
// account reached by a number (IntegrationJcSmsNumber), by a Messaging Service whose SID is fixed
// (IntegrationJcSmsService) and by an API key whose SID and secret are fixed (IntegrationJcSmsKey).
const (
	JcSmsTwilioAccountSID    = "AC00000000000000000000000000928020"
	JcSmsTwilioAuthToken     = "fixturejcsmstwilioauthtoken928020"
	JcSmsMessagingServiceSID = "MG00000000000000000000000000928021"
	JcSmsAPIKeySID           = "SK00000000000000000000000000928022"
	JcSmsAPIKeySecret        = "fixturejcsmskeysecret928022"
	JcCapTwilioAccountSID    = "AC00000000000000000000000000928230"
	JcCapTwilioAuthToken     = "fixturejccaptwilioauthtoken928230"
	JcSmsAlphaAPIKeySID      = "SK00000000000000000000000000928024"
	JcSmsAlphaAPIKeySecret   = "fixturejcsmskeysecret928024"
)

// JcSmsTwilio is AcmeTwilio for IntegrationJcSmsNumber: the SMS Integration of JcSms that sends
// from TwilioNumber with the account's Auth Token.
func (env *TestEnv) JcSmsTwilio(t *testing.T) TwilioAccount {
	t.Helper()
	return env.fixtureTwilio(t, fixtures.JcSmsOwnerEmail, fixtures.JcSmsID, fixtures.IntegrationJcSmsNumberID, JcSmsTwilioAccountSID, JcSmsTwilioAuthToken)
}

// JcSmsServiceTwilio is JcSmsTwilio for IntegrationJcSmsService, which sends from the Messaging
// Service JcSmsMessagingServiceSID: it adds the service to the fake REST API with that SID.
func (env *TestEnv) JcSmsServiceTwilio(t *testing.T) TwilioAccount {
	t.Helper()
	account := env.fixtureTwilio(t, fixtures.JcSmsOwnerEmail, fixtures.JcSmsID, fixtures.IntegrationJcSmsServiceID, JcSmsTwilioAccountSID, JcSmsTwilioAuthToken)
	env.Twilio.AddMessagingServiceOf(account.Account, JcSmsMessagingServiceSID)
	return account
}

// JcCapTwilio is JcSmsTwilio for IntegrationJcCapNumber, the SMS Integration of JcCap.
func (env *TestEnv) JcCapTwilio(t *testing.T) TwilioAccount {
	t.Helper()
	return env.fixtureTwilio(t, fixtures.JcCapOwnerEmail, fixtures.JcCapID, fixtures.IntegrationJcCapNumberID, JcCapTwilioAccountSID, JcCapTwilioAuthToken)
}

// JcSmsAlphaTwilio is JcSmsTwilio for IntegrationJcSmsAlpha, which texts from the alphanumeric sender ID of its config through an
// API key: it adds the key (JcSmsAlphaAPIKeySID, JcSmsAlphaAPIKeySecret) to the fake REST API and returns it as Key.
func (env *TestEnv) JcSmsAlphaTwilio(t *testing.T) TwilioAccount {
	t.Helper()
	account := env.fixtureTwilio(t, fixtures.JcSmsOwnerEmail, fixtures.JcSmsID, fixtures.IntegrationJcSmsAlphaID, JcSmsTwilioAccountSID, JcSmsTwilioAuthToken)
	account.Key = env.Twilio.AddAPIKeyOf(account.Account, JcSmsAlphaAPIKeySID, JcSmsAlphaAPIKeySecret)
	return account
}

// JcSmsKeyTwilio is JcSmsTwilio for IntegrationJcSmsKey, which calls Twilio with an API key: it
// adds the key (JcSmsAPIKeySID, JcSmsAPIKeySecret) to the fake REST API and returns it as Key.
func (env *TestEnv) JcSmsKeyTwilio(t *testing.T) TwilioAccount {
	t.Helper()
	account := env.fixtureTwilio(t, fixtures.JcSmsOwnerEmail, fixtures.JcSmsID, fixtures.IntegrationJcSmsKeyID, JcSmsTwilioAccountSID, JcSmsTwilioAuthToken)
	account.Key = env.Twilio.AddAPIKeyOf(account.Account, JcSmsAPIKeySID, JcSmsAPIKeySecret)
	return account
}

// The account of the fixture Integration IntegrationJcWindowSms, as fixtures/integrations.yml
// stores it, sending from TwilioNumber like Acme's.
const (
	JcWindowTwilioAccountSID = "AC00000000000000000000000000928030"
	JcWindowTwilioAuthToken  = "fixturejcwindowtwilioauthtoken928030"
)

// JcWindowTwilio is AcmeTwilio for IntegrationJcWindowSms: the SMS Integration of the Workspace
// that texts from 9:00 to 17:00.
func (env *TestEnv) JcWindowTwilio(t *testing.T) TwilioAccount {
	t.Helper()
	return env.fixtureTwilio(t, fixtures.JcWindowOwnerEmail, fixtures.JcWindowID, fixtures.IntegrationJcWindowSmsID, JcWindowTwilioAccountSID, JcWindowTwilioAuthToken)
}

// The account of the fixture Integration IntegrationJcWindowAutoSms, as fixtures/integrations.yml
// stores it, sending from TwilioNumber like Acme's.
const (
	JcWindowAutoTwilioAccountSID = "AC00000000000000000000000000928040"
	JcWindowAutoTwilioAuthToken  = "fixturejcwindowautotwilioauthtoken928040"
)

// JcWindowAutoTwilio is AcmeTwilio for IntegrationJcWindowAutoSms: the SMS Integration of the
// Workspace that texts from 8:00 to 20:00.
func (env *TestEnv) JcWindowAutoTwilio(t *testing.T) TwilioAccount {
	t.Helper()
	return env.fixtureTwilio(t, fixtures.JcWindowAutoOwnerEmail, fixtures.JcWindowAutoID, fixtures.IntegrationJcWindowAutoSmsID, JcWindowAutoTwilioAccountSID, JcWindowAutoTwilioAuthToken)
}

// fixtureTwilio adds the account of a fixture SMS Integration of the Workspace and its TwilioNumber
// to the fake REST API and returns it with the Integration as the Site API reads it to owner.
func (env *TestEnv) fixtureTwilio(t *testing.T, owner string, workspace, integrationID int64, accountSID, authToken string) TwilioAccount {
	t.Helper()
	account := env.Twilio.AddAccountOf(accountSID, authToken)
	number := env.Twilio.AddNumber(account, TwilioNumber)
	return TwilioAccount{Integration: env.fixtureIntegration(t, owner, workspace, integrationID), Account: account, NumberSID: number}
}

// The account of the fixture Integration IntegrationTrackChannelsSms, as fixtures/integrations.yml
// stores it, sending from TwilioNumber like Acme's.
const (
	TrackChannelsTwilioAccountSID = "AC00000000000000000000000001020001"
	TrackChannelsTwilioAuthToken  = "fixturetrackchannelstwilioauthtoken"
)

// TrackChannelsTwilio adds the account of IntegrationTrackChannelsSms and its TwilioNumber to the
// fake REST API and returns it: the SMS Integration of TrackChannels, a Workspace with no member to
// read the Integration through, so it returns the account and the number alone.
func (env *TestEnv) TrackChannelsTwilio(t *testing.T) TwilioAccount {
	t.Helper()
	account := env.Twilio.AddAccountOf(TrackChannelsTwilioAccountSID, TrackChannelsTwilioAuthToken)
	return TwilioAccount{Account: account, NumberSID: env.Twilio.AddNumber(account, TwilioNumber)}
}

// The account of the fixture Integration IntegrationSqTwilio, as fixtures/integrations.yml stores
// it: an account reached by an API key whose SID and secret are fixed, sending from TwilioNumber.
const (
	SqTwilioAccountSID   = "AC00000000000000000000000000974010"
	SqTwilioAuthToken    = "fixturesqtwilioauthtoken974010"
	SqTwilioAPIKeySID    = "SK00000000000000000000000000974011"
	SqTwilioAPIKeySecret = "fixturesqtwilioapikeysecret974011"
)

// SqTwilio is AcmeTwilio for IntegrationSqTwilio, the API-key SMS Integration of SqTwilio: it adds
// the account, its API key (SqTwilioAPIKeySID, SqTwilioAPIKeySecret as Key) and TwilioNumber to the
// fake REST API. The Integration stores its callbacks as set, so the number already reaches the
// Integration's hook.
func (env *TestEnv) SqTwilio(t *testing.T) TwilioAccount {
	t.Helper()
	account := env.Twilio.AddAccountOf(SqTwilioAccountSID, SqTwilioAuthToken)
	row := env.fixtureIntegration(t, fixtures.SqOwnerEmail, fixtures.SqTwilioID, fixtures.IntegrationSqTwilioID)
	number := env.Twilio.AddNumberWired(account, TwilioNumber, row.HookUrl)
	key := env.Twilio.AddAPIKeyOf(account, SqTwilioAPIKeySID, SqTwilioAPIKeySecret)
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
