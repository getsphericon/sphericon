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

// The Inbound adapter of an Integration (ADR 0254) through the Site API: the typed `inbound` object
// with one variant per adapter, and its refusals on the setting's own field.

const acmeTopic = "arn:aws:sns:eu-west-1:123456789012:acme-ses-events"

// createWith is the inbound arm of a create, updateWith that of an update: the two unions differ in
// the secrets, which a create requires and an update may leave blank to keep the saved one.
func createWith(sum siteapi.SiteCreateInboundInputSum) siteapi.OptNilSiteCreateInboundInput {
	return siteapi.NewOptNilSiteCreateInboundInput(siteapi.SiteCreateInboundInput{OneOf: sum})
}

func updateWith(sum siteapi.SiteInboundInputSum) siteapi.OptNilSiteInboundInput {
	return siteapi.NewOptNilSiteInboundInput(siteapi.SiteInboundInput{OneOf: sum})
}

func snsForm(topic string) siteapi.SiteSesSnsFormInput {
	return siteapi.SiteSesSnsFormInput{Form: siteapi.SiteSesSnsFormInputFormSns, Topic: siteapi.SnsTopicArn(topic)}
}

func snsInbound(topic string) siteapi.OptNilSiteCreateInboundInput {
	return createWith(siteapi.NewSiteCreateSesInboundInputSiteCreateInboundInputSum(siteapi.SiteCreateSesInboundInput{
		Adapter: siteapi.SiteCreateSesInboundInputAdapterSes,
		Form:    siteapi.SiteCreateSesFormInput{OneOf: siteapi.NewSiteSesSnsFormInputSiteCreateSesFormInputSum(snsForm(topic))},
	}))
}

func snsInboundUpdate(topic string) siteapi.OptNilSiteInboundInput {
	return updateWith(siteapi.NewSiteSesInboundInputSiteInboundInputSum(siteapi.SiteSesInboundInput{
		Adapter: siteapi.SiteSesInboundInputAdapterSes,
		Form:    siteapi.SiteSesFormInput{OneOf: siteapi.NewSiteSesSnsFormInputSiteSesFormInputSum(snsForm(topic))},
	}))
}

func createSES(t *testing.T, c *siteapi.Client, in siteapi.OptNilSiteCreateInboundInput) (*siteapi.SiteIntegrationResource, error) {
	t.Helper()
	// test writes: the SES Integration create with an inbound adapter is the operation under test
	return c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("SES"), Config: sesInput(t, c, ""), Inbound: in,
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
}

func sesOf(t *testing.T, row *siteapi.SiteIntegrationResource) siteapi.SiteSesInbound {
	t.Helper()
	require.False(t, row.Inbound.Null, "the Integration names an inbound adapter")
	ses, ok := row.Inbound.Value.OneOf.GetSiteSesInbound()
	require.True(t, ok, "the inbound object is the ses variant")
	return ses
}

func snsOf(t *testing.T, row *siteapi.SiteIntegrationResource) siteapi.SiteSesSnsForm {
	t.Helper()
	sns, ok := sesOf(t, row).Form.OneOf.GetSiteSesSnsForm()
	require.True(t, ok, "the ses form is sns")
	return sns
}

func eventPublishingOf(t *testing.T, row *siteapi.SiteIntegrationResource) siteapi.SiteSesEventPublishingForm {
	t.Helper()
	ep, ok := sesOf(t, row).Form.OneOf.GetSiteSesEventPublishingForm()
	require.True(t, ok, "the ses form is eventPublishing")
	return ep
}

// secretSet is the one secret an event-publishing form names.
var secretSet = []siteapi.SesEventPublishingSecret{siteapi.SesEventPublishingSecretSecret}

func TestSiteSESIntegrationTakesTheSesAdapterInItsSnsForm(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := createSES(t, c, snsInbound(acmeTopic))
	require.NoError(t, err)

	sns := snsOf(t, created)
	assert.Equal(t, acmeTopic, sns.Topic)
	read, err := c.SiteIntegrationsGet(t.Context(), siteapi.SiteIntegrationsGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: created.ID,
	})
	require.NoError(t, err)
	readTopic := snsOf(t, read).Topic
	assert.Equal(t, acmeTopic, readTopic, "a read gives back what was saved")
}

func TestSiteSesSnsFormWithoutAValidTopicCannotBeSaved(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, missing := createSES(t, c, snsInbound(""))
	_, malformed := createSES(t, c, snsInbound("not-an-arn"))

	missingDetails := testhelper.FieldDetails(testhelper.SiteRefusal(t, missing, http.StatusBadRequest).Errors)
	malformedDetails := testhelper.FieldDetails(testhelper.SiteRefusal(t, malformed, http.StatusBadRequest).Errors)
	assert.Contains(t, missingDetails, "/inbound/form/topic", "the refusal names the field")
	assert.Contains(t, malformedDetails, "/inbound/form/topic")
}

// An update that leaves the adapter out keeps it, naming one sets it, and null clears it.
func TestSiteAnUpdateKeepsSetsAndClearsTheAdapter(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	created, err := createSES(t, c, snsInbound(acmeTopic))
	require.NoError(t, err)
	update := func(in *siteapi.SiteUpdateIntegrationInput) *siteapi.SiteIntegrationResource {
		t.Helper()
		// test writes: the update is the operation under test
		got, err := c.SiteIntegrationsUpdate(t.Context(), in, siteapi.SiteIntegrationsUpdateParams{
			WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: created.ID,
		})
		require.NoError(t, err)
		return got
	}

	kept := update(&siteapi.SiteUpdateIntegrationInput{Name: siteapi.NewOptName("Renamed")})
	keptTopic := snsOf(t, kept).Topic
	assert.Equal(t, acmeTopic, keptTopic, "an update that leaves it out keeps the adapter")
	cleared := update(&siteapi.SiteUpdateIntegrationInput{Inbound: siteapi.OptNilSiteInboundInput{Set: true, Null: true}})
	assert.True(t, cleared.Inbound.Null)
	back := update(&siteapi.SiteUpdateIntegrationInput{Inbound: snsInboundUpdate(acmeTopic)})
	backTopic := snsOf(t, back).Topic
	assert.Equal(t, acmeTopic, backTopic)
}

func TestSiteTestInboxTakesNoAdapter(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// test writes: the create is the operation under test
	_, err := c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("Inbox"),
		Config: siteapi.SiteCreateIntegrationConfigInput{
			OneOf: siteapi.NewInboxConfigInputSiteCreateIntegrationConfigInputSum(siteapi.InboxConfigInput{Kind: siteapi.InboxConfigInputKindInbox}),
		},
		Inbound: snsInbound(acmeTopic),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})

	errFields := testhelper.FieldDetails(testhelper.SiteRefusal(t, err, http.StatusBadRequest).Errors)
	assert.Contains(t, errFields, "/inbound/adapter")
}

func eventPublishingInbound(user, secret string) siteapi.OptNilSiteCreateInboundInput {
	return createWith(siteapi.NewSiteCreateSesInboundInputSiteCreateInboundInputSum(siteapi.SiteCreateSesInboundInput{
		Adapter: siteapi.SiteCreateSesInboundInputAdapterSes,
		Form: siteapi.SiteCreateSesFormInput{OneOf: siteapi.NewSiteCreateSesEventPublishingFormInputSiteCreateSesFormInputSum(siteapi.SiteCreateSesEventPublishingFormInput{
			Form: siteapi.SiteCreateSesEventPublishingFormInputFormEventPublishing, User: siteapi.BasicAuthUser(user), Secret: siteapi.NewSecret(secret),
		})},
	}))
}

func eventPublishingInboundUpdate(user, secret string) siteapi.OptNilSiteInboundInput {
	return updateWith(siteapi.NewSiteSesInboundInputSiteInboundInputSum(siteapi.SiteSesInboundInput{
		Adapter: siteapi.SiteSesInboundInputAdapterSes,
		Form: siteapi.SiteSesFormInput{OneOf: siteapi.NewSiteSesEventPublishingFormInputSiteSesFormInputSum(siteapi.SiteSesEventPublishingFormInput{
			Form: siteapi.SiteSesEventPublishingFormInputFormEventPublishing, User: siteapi.BasicAuthUser(user), Secret: siteapi.KeptSecret(secret),
		})},
	}))
}

func TestSiteSESIntegrationTakesTheSesAdapterInItsEventPublishingForm(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := createSES(t, c, eventPublishingInbound("hook", "s3cret-pw"))
	require.NoError(t, err)

	ep := eventPublishingOf(t, created)
	assert.Equal(t, "hook", ep.User)
	assert.Equal(t, secretSet, ep.SecretsSet)
	assert.Empty(t, ep.SecretsRetiring)
	raw, err := ep.MarshalJSON()
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "s3cret-pw", "a read never returns the secret")
}

func TestSiteSesEventPublishingFormWithoutAUserOrPasswordCannotBeSaved(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, noUser := createSES(t, c, eventPublishingInbound("", "pw"))
	_, noPassword := createSES(t, c, eventPublishingInbound("hook", ""))

	noUserFields := testhelper.FieldDetails(testhelper.SiteRefusal(t, noUser, http.StatusBadRequest).Errors)
	noPasswordFields := testhelper.FieldDetails(testhelper.SiteRefusal(t, noPassword, http.StatusBadRequest).Errors)
	assert.Contains(t, noUserFields, "/inbound/form/user")
	assert.Contains(t, noPasswordFields, "/inbound/form/secret")
}

func TestSiteSesEventPublishingPasswordRotatesAndAnUpdateMayLeaveItBlank(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	created, err := createSES(t, c, eventPublishingInbound("hook", "old-pw"))
	require.NoError(t, err)
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: created.ID}

	// test writes: the updates are the operations under test
	kept, err := c.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{Inbound: eventPublishingInboundUpdate("renamed", "")}, params)
	require.NoError(t, err)
	keptSide := eventPublishingOf(t, kept)
	assert.Equal(t, "renamed", keptSide.User)
	assert.Empty(t, keptSide.SecretsRetiring, "a blank secret keeps the saved one without rotating it")

	rotated, err := c.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{Inbound: eventPublishingInboundUpdate("renamed", "new-pw")}, params)
	require.NoError(t, err)
	rotatedSide := eventPublishingOf(t, rotated)
	assert.Equal(t, secretSet, rotatedSide.SecretsRetiring)
}

// Changing the adapter requires its settings in full: no secret carries over from another adapter.
func TestSiteChangingTheAdapterCarriesNoSecretOver(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	created, err := createSMTPWith(t, c, postmarkInbound("pm-user", "pm-password"))
	require.NoError(t, err)

	// test writes: the update is the operation under test
	_, err = c.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{
		Inbound: eventPublishingInboundUpdate("pm-user", ""),
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: created.ID})

	fields := testhelper.FieldDetails(testhelper.SiteRefusal(t, err, http.StatusBadRequest).Errors)
	assert.Contains(t, fields, "/inbound/form/secret", "the Postmark password does not stand in for the event publishing one")
}

func createSMTPWith(t *testing.T, c *siteapi.Client, in siteapi.OptNilSiteCreateInboundInput) (*siteapi.SiteIntegrationResource, error) {
	t.Helper()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	provider := "smtp"
	switch in.Value.OneOf.Type {
	case siteapi.SiteCreatePostmarkInboundInputSiteCreateInboundInputSum:
		provider = "postmark"
	case siteapi.SiteCreateMailgunInboundInputSiteCreateInboundInputSum:
		provider = "mailgun"
	case siteapi.SiteCreateSesInboundInputSiteCreateInboundInputSum,
		siteapi.SiteCreateTwilioInboundInputSiteCreateInboundInputSum,
		siteapi.SiteTelegramInboundInputSiteCreateInboundInputSum:
		// The plain SMTP Connection is used to exercise unsupported adapters.
	}
	// test writes: the SMTP Integration create with an inbound adapter is the operation under test
	return c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("Relay"), Config: smtpInputAt(t, c, workspace, provider, "relay.example.com", "pw"), Inbound: in,
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspace})
}

func postmarkInbound(user, secret string) siteapi.OptNilSiteCreateInboundInput {
	return createWith(siteapi.NewSiteCreatePostmarkInboundInputSiteCreateInboundInputSum(siteapi.SiteCreatePostmarkInboundInput{
		Adapter: siteapi.SiteCreatePostmarkInboundInputAdapterPostmark, User: siteapi.BasicAuthUser(user), Secret: siteapi.NewSecret(secret),
	}))
}

func postmarkInboundUpdate(user, secret string) siteapi.OptNilSiteInboundInput {
	return updateWith(siteapi.NewSitePostmarkInboundInputSiteInboundInputSum(siteapi.SitePostmarkInboundInput{
		Adapter: siteapi.SitePostmarkInboundInputAdapterPostmark, User: siteapi.BasicAuthUser(user), Secret: siteapi.KeptSecret(secret),
	}))
}

func mailgunInbound(signingKey string) siteapi.OptNilSiteCreateInboundInput {
	return createWith(siteapi.NewSiteCreateMailgunInboundInputSiteCreateInboundInputSum(siteapi.SiteCreateMailgunInboundInput{
		Adapter: siteapi.SiteCreateMailgunInboundInputAdapterMailgun, SigningKey: siteapi.NewSecret(signingKey),
	}))
}

func TestSiteSMTPIntegrationTakesThePostmarkAdapterAndNeverShowsItsSecret(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := createSMTPWith(t, c, postmarkInbound("pm-user", "pm-password"))
	require.NoError(t, err)

	require.False(t, created.Inbound.Null)
	pm, ok := created.Inbound.Value.OneOf.GetSitePostmarkInbound()
	require.True(t, ok, "the inbound object is the postmark variant")
	assert.Equal(t, "pm-user", pm.User)
	assert.Equal(t, []siteapi.PostmarkSecret{siteapi.PostmarkSecretSecret}, pm.SecretsSet)
	assert.Empty(t, pm.SecretsRetiring)

	// A new password rotates: the old one is retiring until it is retired.
	// test writes: the update is the operation under test
	rotated, err := c.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{
		Inbound: postmarkInboundUpdate("pm-user", "pm-password-2"),
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: created.ID})
	require.NoError(t, err)
	rotatedPM, _ := rotated.Inbound.Value.OneOf.GetSitePostmarkInbound()
	assert.Equal(t, []siteapi.PostmarkSecret{siteapi.PostmarkSecretSecret}, rotatedPM.SecretsRetiring)
}

func TestSitePostmarkAdapterRefusesAMissingPasswordOnItsField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := createSMTPWith(t, c, postmarkInbound("pm-user", ""))

	fields := testhelper.FieldDetails(testhelper.SiteRefusal(t, err, http.StatusBadRequest).Errors)
	assert.Contains(t, fields, "/inbound/secret")
}

func TestSiteSMTPIntegrationTakesTheMailgunAdapter(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, missing := createSMTPWith(t, c, mailgunInbound(""))
	created, err := createSMTPWith(t, c, mailgunInbound("key-0123456789"))
	require.NoError(t, err)

	missingFields := testhelper.FieldDetails(testhelper.SiteRefusal(t, missing, http.StatusBadRequest).Errors)
	assert.Contains(t, missingFields, "/inbound/signingKey")
	mg, ok := created.Inbound.Value.OneOf.GetSiteMailgunInbound()
	require.True(t, ok, "the inbound object is the mailgun variant")
	assert.Equal(t, []siteapi.MailgunSecret{siteapi.MailgunSecretSigningKey}, mg.SecretsSet)
}

func TestSiteAnSESIntegrationTakesNoPostmarkOrMailgunAdapter(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, postmark := createSES(t, c, postmarkInbound("pm-user", "pm-password"))
	_, mailgun := createSES(t, c, mailgunInbound("key"))

	postmarkFields := testhelper.FieldDetails(testhelper.SiteRefusal(t, postmark, http.StatusBadRequest).Errors)
	mailgunFields := testhelper.FieldDetails(testhelper.SiteRefusal(t, mailgun, http.StatusBadRequest).Errors)
	assert.Contains(t, postmarkFields, "/inbound/adapter")
	assert.Contains(t, mailgunFields, "/inbound/adapter")
}

// The form of SES's callbacks is part of the settings: switching it needs the new form's in full, and
// the secret of the old form is not carried to the new one, nor back.
func TestSiteSwitchingTheSesFormNeedsTheNewFormsSettingsInFullAndCarriesNoSecret(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	created, err := createSES(t, c, eventPublishingInbound("hook", "ep-password"))
	require.NoError(t, err)
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: created.ID}

	// test writes: the updates are the operations under test
	sns, err := c.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{Inbound: snsInboundUpdate(acmeTopic)}, params)
	require.NoError(t, err)
	switchedTopic := snsOf(t, sns).Topic
	assert.Equal(t, acmeTopic, switchedTopic)

	_, back := c.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{Inbound: eventPublishingInboundUpdate("hook", "")}, params)
	backFields := testhelper.FieldDetails(testhelper.SiteRefusal(t, back, http.StatusBadRequest).Errors)
	assert.Contains(t, backFields, "/inbound/form/secret", "the old password was not carried through the sns form")

	again, err := c.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{Inbound: eventPublishingInboundUpdate("hook", "new-password")}, params)
	require.NoError(t, err)
	ep := eventPublishingOf(t, again)
	assert.Equal(t, secretSet, ep.SecretsSet)
	assert.Empty(t, ep.SecretsRetiring, "a new form starts without a retiring secret")
}

// An Integration reads the adapters its provider lets a caller choose among from the server.
func TestSiteAnIntegrationListsTheAdaptersItsProviderTakes(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	ses, err := createSES(t, c, snsInbound(acmeTopic))
	require.NoError(t, err)
	postmark, err := createSMTPWith(t, c, postmarkInbound("pm-user", "pm-password"))
	require.NoError(t, err)

	assert.Equal(t, []siteapi.InboundAdapterName{siteapi.InboundAdapterNameSes}, ses.InboundAdapters)
	assert.Equal(t, []siteapi.InboundAdapterName{siteapi.InboundAdapterNamePostmark}, postmark.InboundAdapters)
}
