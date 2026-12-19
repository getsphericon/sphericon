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

// The Inbound adapter of an Integration (ADR 0254, ADR 0319) through the Site API: one generic
// `inbound` object, the adapter's name and the value of each of its fields, whichever the adapter
// is; its refusals name the setting's own field.

const acmeTopic = "arn:aws:sns:eu-west-1:123456789012:acme-ses-events"

func inboundOf(adapter string, values map[string]string) siteapi.SiteInboundInput {
	return siteapi.SiteInboundInput{Adapter: adapter, Values: siteapi.InboundValues(values)}
}

func createWith(in siteapi.SiteInboundInput) siteapi.OptNilSiteInboundInput {
	return siteapi.NewOptNilSiteInboundInput(in)
}

func snsInbound(topic string) siteapi.OptNilSiteInboundInput {
	return createWith(inboundOf("sns", map[string]string{"topic": topic}))
}

func eventPublishingInbound(user, secret string) siteapi.OptNilSiteInboundInput {
	return createWith(inboundOf("eventPublishing", map[string]string{"user": user, "password": secret}))
}

func postmarkInbound(user, secret string) siteapi.OptNilSiteInboundInput {
	return createWith(inboundOf("postmark", map[string]string{"user": user, "password": secret}))
}

func mailgunInbound(signingKey string) siteapi.OptNilSiteInboundInput {
	return createWith(inboundOf("mailgun", map[string]string{"signingKey": signingKey}))
}

func createSES(t *testing.T, c *siteapi.Client, in siteapi.OptNilSiteInboundInput) (*siteapi.SiteIntegrationResource, error) {
	t.Helper()
	// test writes: the SES Integration create with an inbound adapter is the operation under test
	return c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("SES"), Config: sesInput(t, c, ""), Inbound: in,
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
}

func createSMTPWith(t *testing.T, c *siteapi.Client, in siteapi.OptNilSiteInboundInput) (*siteapi.SiteIntegrationResource, error) {
	t.Helper()
	provider := "smtp"
	if in.Set && (in.Value.Adapter == "postmark" || in.Value.Adapter == "mailgun") {
		provider = in.Value.Adapter
	}
	return createRelayWith(t, c, provider, in)
}

// createRelayWith creates an Integration through the SMTP Connection of the provider.
func createRelayWith(t *testing.T, c *siteapi.Client, provider string, in siteapi.OptNilSiteInboundInput) (*siteapi.SiteIntegrationResource, error) {
	t.Helper()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	// test writes: the SMTP Integration create with an inbound adapter is the operation under test
	return c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("Relay"), Config: smtpInputAt(t, c, workspace, provider, "relay.example.com", "pw"), Inbound: in,
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspace})
}

func inboundRead(t *testing.T, row *siteapi.SiteIntegrationResource) siteapi.InboundResource {
	t.Helper()
	require.False(t, row.Inbound.Null, "the Integration names an inbound adapter")
	return row.Inbound.Value
}

func updateParams(id siteapi.EntityId) siteapi.SiteIntegrationsUpdateParams {
	return siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: id}
}

func TestSiteSESIntegrationTakesTheSnsAdapter(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := createSES(t, c, snsInbound(acmeTopic))
	require.NoError(t, err)

	read, err := c.SiteIntegrationsGet(t.Context(), siteapi.SiteIntegrationsGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: created.ID,
	})
	require.NoError(t, err)
	in := inboundRead(t, read)
	assert.Equal(t, "sns", in.Adapter)
	assert.Equal(t, acmeTopic, in.Values["topic"], "a read gives back what was saved")
}

func TestSiteSnsAdapterWithoutAValidTopicCannotBeSaved(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, missing := createSES(t, c, snsInbound(""))
	_, malformed := createSES(t, c, snsInbound("not-an-arn"))

	missingDetails := testhelper.FieldDetails(testhelper.SiteRefusal(t, missing, http.StatusBadRequest).Errors)
	malformedDetails := testhelper.FieldDetails(testhelper.SiteRefusal(t, malformed, http.StatusBadRequest).Errors)
	assert.Contains(t, missingDetails, "/inbound/values/topic", "the refusal names the field")
	assert.Contains(t, malformedDetails, "/inbound/values/topic")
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
		got, err := c.SiteIntegrationsUpdate(t.Context(), in, updateParams(created.ID))
		require.NoError(t, err)
		return got
	}

	kept := update(&siteapi.SiteUpdateIntegrationInput{Name: siteapi.NewOptName("Renamed")})
	keptSide := inboundRead(t, kept)
	assert.Equal(t, acmeTopic, keptSide.Values["topic"], "an update that leaves it out keeps the adapter")
	cleared := update(&siteapi.SiteUpdateIntegrationInput{Inbound: siteapi.OptNilSiteInboundInput{Set: true, Null: true}})
	assert.True(t, cleared.Inbound.Null)
	back := update(&siteapi.SiteUpdateIntegrationInput{Inbound: snsInbound(acmeTopic)})
	backSide := inboundRead(t, back)
	assert.Equal(t, acmeTopic, backSide.Values["topic"])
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

func TestSiteEventPublishingAdapterNeverShowsItsSecret(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := createSES(t, c, eventPublishingInbound("hook", "s3cret-pw"))
	require.NoError(t, err)

	in := inboundRead(t, created)
	assert.Equal(t, "hook", in.Values["user"])
	assert.Equal(t, []string{"password"}, in.SecretsSet)
	assert.Empty(t, in.SecretsRetiring)
	assert.NotContains(t, in.Values, "password")
	raw, err := in.MarshalJSON()
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "s3cret-pw", "a read never returns the secret")
}

func TestSiteEventPublishingWithoutAUserOrPasswordCannotBeSaved(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, noUser := createSES(t, c, eventPublishingInbound("", "pw"))
	_, noPassword := createSES(t, c, eventPublishingInbound("hook", ""))

	noUserFields := testhelper.FieldDetails(testhelper.SiteRefusal(t, noUser, http.StatusBadRequest).Errors)
	noPasswordFields := testhelper.FieldDetails(testhelper.SiteRefusal(t, noPassword, http.StatusBadRequest).Errors)
	assert.Contains(t, noUserFields, "/inbound/values/user")
	assert.Contains(t, noPasswordFields, "/inbound/values/password")
}

func TestSiteEventPublishingPasswordRotatesAndAnUpdateMayLeaveItBlank(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	created, err := createSES(t, c, eventPublishingInbound("hook", "old-pw"))
	require.NoError(t, err)
	params := updateParams(created.ID)

	// test writes: the updates are the operations under test
	kept, err := c.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{Inbound: eventPublishingInbound("renamed", "")}, params)
	require.NoError(t, err)
	keptSide := inboundRead(t, kept)
	assert.Equal(t, "renamed", keptSide.Values["user"])
	assert.Empty(t, keptSide.SecretsRetiring, "a blank secret keeps the saved one without rotating it")

	rotated, err := c.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{Inbound: eventPublishingInbound("renamed", "new-pw")}, params)
	require.NoError(t, err)
	rotatedSide := inboundRead(t, rotated)
	assert.Equal(t, []string{"password"}, rotatedSide.SecretsRetiring)
}

// Changing the adapter requires its settings in full: no secret carries over from another adapter.
func TestSiteChangingTheAdapterCarriesNoSecretOver(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	created, err := createRelayWith(t, c, "smtp", postmarkInbound("pm-user", "pm-password"))
	require.NoError(t, err)

	// test writes: the update is the operation under test
	_, err = c.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{
		Inbound: eventPublishingInbound("pm-user", ""),
	}, updateParams(created.ID))

	fields := testhelper.FieldDetails(testhelper.SiteRefusal(t, err, http.StatusBadRequest).Errors)
	assert.Contains(t, fields, "/inbound/values/password", "the Postmark password does not stand in for the event publishing one")
}

func TestSiteSMTPIntegrationTakesThePostmarkAdapterAndNeverShowsItsSecret(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := createSMTPWith(t, c, postmarkInbound("pm-user", "pm-password"))
	require.NoError(t, err)

	pm := inboundRead(t, created)
	assert.Equal(t, "postmark", pm.Adapter)
	assert.Equal(t, "pm-user", pm.Values["user"])
	assert.Equal(t, []string{"password"}, pm.SecretsSet)
	assert.Empty(t, pm.SecretsRetiring)

	// A new password rotates: the old one is retiring until it is retired.
	// test writes: the update is the operation under test
	rotated, err := c.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{
		Inbound: postmarkInbound("pm-user", "pm-password-2"),
	}, updateParams(created.ID))
	require.NoError(t, err)
	rotatedSide := inboundRead(t, rotated)
	assert.Equal(t, []string{"password"}, rotatedSide.SecretsRetiring)
}

func TestSitePostmarkAdapterRefusesAMissingPasswordOnItsField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := createSMTPWith(t, c, postmarkInbound("pm-user", ""))

	fields := testhelper.FieldDetails(testhelper.SiteRefusal(t, err, http.StatusBadRequest).Errors)
	assert.Contains(t, fields, "/inbound/values/password")
}

func TestSiteSMTPIntegrationTakesTheMailgunAdapter(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, missing := createSMTPWith(t, c, mailgunInbound(""))
	created, err := createSMTPWith(t, c, mailgunInbound("mailgun-signing-value"))
	require.NoError(t, err)

	missingFields := testhelper.FieldDetails(testhelper.SiteRefusal(t, missing, http.StatusBadRequest).Errors)
	assert.Contains(t, missingFields, "/inbound/values/signingKey")
	createdSide := inboundRead(t, created)
	assert.Equal(t, []string{"signingKey"}, createdSide.SecretsSet)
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

// Switching the adapter of an Integration needs the new adapter's settings in full, and the secret
// of the old one is not carried to the new one, nor back.
func TestSiteSwitchingTheSesAdapterNeedsTheNewSettingsInFullAndCarriesNoSecret(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	created, err := createSES(t, c, eventPublishingInbound("hook", "ep-password"))
	require.NoError(t, err)
	params := updateParams(created.ID)

	// test writes: the updates are the operations under test
	sns, err := c.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{Inbound: snsInbound(acmeTopic)}, params)
	require.NoError(t, err)
	snsSide := inboundRead(t, sns)
	assert.Equal(t, acmeTopic, snsSide.Values["topic"])

	_, back := c.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{Inbound: eventPublishingInbound("hook", "")}, params)
	backFields := testhelper.FieldDetails(testhelper.SiteRefusal(t, back, http.StatusBadRequest).Errors)
	assert.Contains(t, backFields, "/inbound/values/password", "the old password was not carried through the sns adapter")

	again, err := c.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{Inbound: eventPublishingInbound("hook", "new-password")}, params)
	require.NoError(t, err)
	ep := inboundRead(t, again)
	assert.Equal(t, []string{"password"}, ep.SecretsSet)
	assert.Empty(t, ep.SecretsRetiring, "a new adapter starts without a retiring secret")
}

// An Integration reads the adapters its provider lets a caller choose among, each with its secret
// schema, from the server.
func TestSiteAnIntegrationListsTheAdaptersItsProviderTakes(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	ses, err := createSES(t, c, snsInbound(acmeTopic))
	require.NoError(t, err)
	postmark, err := createSMTPWith(t, c, postmarkInbound("pm-user", "pm-password"))
	require.NoError(t, err)

	names := func(row *siteapi.SiteIntegrationResource) []string {
		var out []string
		for _, a := range row.InboundAdapters {
			assert.NotEmpty(t, a.SecretSchema)
			out = append(out, a.Name)
		}
		return out
	}
	assert.ElementsMatch(t, []string{"sns", "eventPublishing"}, names(ses))
	assert.Equal(t, []string{"postmark"}, names(postmark))
}
