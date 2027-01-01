package site_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const acmeTopic = "arn:aws:sns:eu-west-1:123456789012:acme-ses-events"

func inboundOf(adapter string, values, secrets map[string]string) siteapi.SiteInboundInput {
	return siteapi.SiteInboundInput{Adapter: adapter, Values: siteapi.InboundValues(values), Secrets: testhelper.SiteSecrets(secrets)}
}

func createWith(in siteapi.SiteInboundInput) siteapi.OptNilSiteInboundInput {
	return siteapi.NewOptNilSiteInboundInput(in)
}

// inboundSettings are the stored settings of an inbound adapter: its values and the current secrets.
type inboundSettings struct {
	Values  map[string]string
	Secrets map[string]string
}

// inboundSettingsOf reads the settings storedInbound answers, nil when none are stored.
func inboundSettingsOf(t *testing.T, stored string) *inboundSettings {
	t.Helper()
	if stored == "" {
		return nil
	}
	var read struct {
		Values  map[string]string `json:"values"`
		Secrets map[string]struct {
			Current string `json:"current"`
		} `json:"secrets"`
	}
	require.NoError(t, json.Unmarshal([]byte(stored), &read))
	settings := &inboundSettings{Values: read.Values, Secrets: map[string]string{}}
	for name, secret := range read.Secrets {
		settings.Secrets[name] = secret.Current
	}
	return settings
}

// storedInbound is the adapter an Integration names and its stored settings in the clear.
func storedInbound(t *testing.T, env *testhelper.TestEnv, id int64) (adapter, settings string) {
	t.Helper()
	row, err := env.Unscoped.Integration.Get(t.Context(), id)
	require.NoError(t, err)
	if row.InboundSettingsEncrypted != "" {
		plain, err := env.Cipher.Decrypt(row.InboundSettingsEncrypted)
		require.NoError(t, err)
		settings = string(plain)
	}
	return string(lo.FromPtr(row.InboundAdapter)), settings
}

func snsInbound(topic string) siteapi.OptNilSiteInboundInput {
	return createWith(inboundOf("sns", map[string]string{"topic": topic}, nil))
}

func eventPublishingInbound(user, secret string) siteapi.OptNilSiteInboundInput {
	return createWith(inboundOf("eventPublishing", map[string]string{"user": user}, map[string]string{"password": secret}))
}

func postmarkInbound(user, secret string) siteapi.OptNilSiteInboundInput {
	return createWith(inboundOf("postmark", map[string]string{"user": user}, map[string]string{"password": secret}))
}

func mailgunInbound(signingKey string) siteapi.OptNilSiteInboundInput {
	return createWith(inboundOf("mailgun", nil, map[string]string{"signingKey": signingKey}))
}

// A sender is read with the adapter it was given: its settings, and of a secret only that it is set.
func TestSiteIntegrationsCreateTakesTheAdapterOfItsProvider(t *testing.T) {
	for name, tc := range map[string]struct {
		provider     string
		connectionID int64
		inbound      siteapi.OptNilSiteInboundInput
		read         siteapi.InboundResource
		saved        string
	}{
		"SES through SNS": {
			"ses", fixtures.ConnectionCourierSesID, snsInbound(acmeTopic),
			siteapi.InboundResource{Adapter: "sns", Values: siteapi.InboundValues{"topic": acmeTopic}, SecretsSet: []string{}, SecretsRetiring: []string{}},
			acmeTopic,
		},
		"SES event publishing": {
			"ses", fixtures.ConnectionCourierSesID, eventPublishingInbound("hook", "s3cret-pw"),
			siteapi.InboundResource{Adapter: "eventPublishing", Values: siteapi.InboundValues{"user": "hook"}, SecretsSet: []string{"password"}, SecretsRetiring: []string{}},
			"s3cret-pw",
		},
		"Postmark": {
			"postmark", fixtures.ConnectionCourierPostmarkID, postmarkInbound("pm-user", "s3cret-pw"),
			siteapi.InboundResource{Adapter: "postmark", Values: siteapi.InboundValues{"user": "pm-user"}, SecretsSet: []string{"password"}, SecretsRetiring: []string{}},
			"s3cret-pw",
		},
		"Mailgun": {
			"mailgun", fixtures.ConnectionCourierMailgunID, mailgunInbound("s3cret-pw"),
			siteapi.InboundResource{Adapter: "mailgun", Values: siteapi.InboundValues{}, SecretsSet: []string{"signingKey"}, SecretsRetiring: []string{}},
			"s3cret-pw",
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
			form := fakeIntegrationForm(gofakeit.New(1), tc.provider, tc.connectionID)
			form.Inbound = tc.inbound

			created, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, tc.read, created.Inbound.Value)
			adapter, settings := storedInbound(t, env, testhelper.Key(created.ID))
			assert.Equal(t, tc.read.Adapter, adapter)
			assert.Contains(t, settings, tc.saved)
		})
	}
}

// An adapter is refused at the field that is wrong: a setting it lacks, or the adapter itself when the
// Provider does not take it.
func TestSiteIntegrationsCreateRefusesAnAdapterAtItsField(t *testing.T) {
	ses := fakeIntegrationForm(gofakeit.New(1), "ses", fixtures.ConnectionCourierSesID).Config
	smtp := fakeIntegrationForm(gofakeit.New(1), "smtp", fixtures.ConnectionCourierSmtpID).Config
	postmark := fakeIntegrationForm(gofakeit.New(1), "postmark", fixtures.ConnectionCourierPostmarkID).Config
	mailgun := fakeIntegrationForm(gofakeit.New(1), "mailgun", fixtures.ConnectionCourierMailgunID).Config
	for name, tc := range map[string]struct {
		config  siteapi.SiteCreateIntegrationConfigInput
		inbound siteapi.OptNilSiteInboundInput
		field   string
	}{
		"SNS without a topic":                 {ses, snsInbound(""), "inbound.values.topic"},
		"SNS with a topic that is no ARN":     {ses, snsInbound("not-an-arn"), "inbound.values.topic"},
		"event publishing without a user":     {ses, eventPublishingInbound("", "pw"), "inbound.values.user"},
		"event publishing without a password": {ses, eventPublishingInbound("hook", ""), "inbound.secrets.password"},
		"event publishing with its password among the values": {
			ses, createWith(inboundOf("eventPublishing", map[string]string{"user": "hook", "password": "pw"}, nil)), "inbound.values.password",
		},
		"event publishing with its user among the secrets": {
			ses, createWith(inboundOf("eventPublishing", nil, map[string]string{"user": "hook", "password": "pw"})), "inbound.secrets.user",
		},
		"Postmark without a password":   {postmark, postmarkInbound("pm-user", ""), "inbound.secrets.password"},
		"Mailgun without a signing key": {mailgun, mailgunInbound(""), "inbound.secrets.signingKey"},
		"SES with Postmark's":           {ses, postmarkInbound("pm-user", "pm-password"), "inbound.adapter"},
		"SES with Mailgun's":            {ses, mailgunInbound("key"), "inbound.adapter"},
		"a relay with Telegram's":       {smtp, createWith(inboundOf("telegram", nil, nil)), "inbound.adapter"},
		"the Test inbox with any":       {inboxInput(), snsInbound(acmeTopic), "inbound.adapter"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
			form := &siteapi.SiteCreateIntegrationInput{Name: siteapi.NewOptName("Refused sender"), Config: tc.config, Inbound: tc.inbound}

			_, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refusal.Fields, tc.field)
			saved, err := scoped.New(env.DB, fixtures.CourierID).Integration().Query().Where(integration.Name("Refused sender")).Exist(t.Context())
			require.NoError(t, err)
			assert.False(t, saved)
		})
	}
}

// An update that leaves the adapter out keeps it, naming one sets it, and null clears it. A blank
// secret keeps the saved one, a new one rotates it, and another adapter starts with its own settings,
// with no secret retiring.
func TestSiteIntegrationsUpdateKeepsSetsAndClearsTheAdapter(t *testing.T) {
	const courierTopic = "arn:aws:sns:eu-west-1:123456789012:courier-ses-events"
	sns := func(topic string) siteapi.NilInboundResource {
		return siteapi.NewNilInboundResource(siteapi.InboundResource{Adapter: "sns", Values: siteapi.InboundValues{"topic": topic}, SecretsSet: []string{}, SecretsRetiring: []string{}})
	}
	password := func(adapter, user string, retiring ...string) siteapi.NilInboundResource {
		return siteapi.NewNilInboundResource(siteapi.InboundResource{Adapter: adapter, Values: siteapi.InboundValues{"user": user}, SecretsSet: []string{"password"}, SecretsRetiring: append([]string{}, retiring...)})
	}
	topicSettings := func(topic string) *inboundSettings {
		return &inboundSettings{Values: map[string]string{"topic": topic}, Secrets: map[string]string{}}
	}
	passwordSettings := func(user, current string) *inboundSettings {
		return &inboundSettings{Values: map[string]string{"user": user}, Secrets: map[string]string{"password": current}}
	}
	for name, tc := range map[string]struct {
		id      int64
		inbound siteapi.OptNilSiteInboundInput
		read    siteapi.NilInboundResource
		saved   *inboundSettings
	}{
		"left out":                         {fixtures.IntegrationCourierSesID, siteapi.OptNilSiteInboundInput{}, sns(courierTopic), topicSettings(courierTopic)},
		"null":                             {fixtures.IntegrationCourierSesID, siteapi.OptNilSiteInboundInput{Set: true, Null: true}, siteapi.NilInboundResource{Null: true}, nil},
		"set on a sender with none":        {fixtures.IntegrationCourierSesUnverifiedID, snsInbound(acmeTopic), sns(acmeTopic), topicSettings(acmeTopic)},
		"a blank secret":                   {fixtures.IntegrationCourierSesEventsID, eventPublishingInbound("renamed", ""), password("eventPublishing", "renamed"), passwordSettings("renamed", "events-password")},
		"a new secret of event publishing": {fixtures.IntegrationCourierSesEventsID, eventPublishingInbound("hook", "new-pw"), password("eventPublishing", "hook", "password"), passwordSettings("hook", "new-pw")},
		"a new secret of Postmark":         {fixtures.IntegrationCourierPostmarkID, postmarkInbound("pm-user", "new-pw"), password("postmark", "pm-user", "password"), passwordSettings("pm-user", "new-pw")},
		"from event publishing to SNS":     {fixtures.IntegrationCourierSesEventsID, snsInbound(acmeTopic), sns(acmeTopic), topicSettings(acmeTopic)},
		"from SNS to event publishing":     {fixtures.IntegrationCourierSesID, eventPublishingInbound("hook", "new-pw"), password("eventPublishing", "hook"), passwordSettings("hook", "new-pw")},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(tc.id)}
			form := &siteapi.SiteUpdateIntegrationInput{Name: siteapi.NewOptName("Renamed"), Inbound: tc.inbound}

			updated, err := cora.SiteIntegrationsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, tc.read, updated.Inbound)
			adapter, settings := storedInbound(t, env, tc.id)
			assert.Equal(t, tc.read.Value.Adapter, adapter)
			saved := inboundSettingsOf(t, settings)
			assert.Equal(t, tc.saved, saved)
			stored, err := env.Unscoped.Integration.Get(t.Context(), tc.id)
			require.NoError(t, err)
			assert.Equal(t, "Renamed", stored.Name)
		})
	}
}

// Changing the adapter requires its settings in full: no secret carries over from another adapter.
func TestSiteChangingTheAdapterCarriesNoSecretOver(t *testing.T) {
	for name, tc := range map[string]struct {
		id      int64
		adapter string
	}{
		"from Postmark, which has a password too": {fixtures.IntegrationCourierRelayID, "postmark"},
		"from SNS, which has none":                {fixtures.IntegrationCourierSesID, "sns"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(tc.id)}
			form := &siteapi.SiteUpdateIntegrationInput{Inbound: eventPublishingInbound("pm-user", "")}

			_, err := cora.SiteIntegrationsUpdate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refusal.Fields, "inbound.secrets.password")
			stored, err := env.Unscoped.Integration.Get(t.Context(), tc.id)
			require.NoError(t, err)
			assert.Equal(t, tc.adapter, string(*stored.InboundAdapter))
		})
	}
}
