package site_test

import (
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/capturedmessage"
	"github.com/getsphericon/sphericon/ent/workspacestanding"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/capturedheader"
)

func TestSiteSenderSetupTestSendsToTheUserThroughTheSelectedIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteIntegrationsTestSendParams{WorkspaceID: eid(fixtures.AcmeID), IntegrationID: eid(fixtures.IntegrationAcmeGenericAID)}

	res, err := john.SiteIntegrationsTestSend(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.TestSendSenderIntegration, res.Sender)
	assert.False(t, res.Captured)
	sent := env.CustomerMail.Messages()
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, testhelper.MailRecipients(sent))
	assert.Equal(t, "[Test] Sender setup", sent[0].Subject)
	system := env.SystemMail.Messages()
	assert.Empty(t, system)
	standing, err := env.Unscoped.WorkspaceStanding.Query().Where(workspacestanding.WorkspaceID(fixtures.AcmeID)).Only(t.Context())
	require.NoError(t, err)
	assert.Nil(t, standing.SetupCompletedAt, "a test completes no setup")
}

func TestSiteSenderSetupTestIdentifiesTheSystemSenderWithoutVerifiedDNS(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteIntegrationsTestSendParams{WorkspaceID: eid(fixtures.GlobexID), IntegrationID: eid(fixtures.IntegrationGlobexID)}

	res, err := jane.SiteIntegrationsTestSend(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.TestSendSenderSystem, res.Sender)
	assert.Equal(t, siteapi.EmailAddress(testhelper.SystemFrom), res.From)
	sent := env.CustomerMail.Messages()
	assert.Empty(t, sent)
	system := testhelper.MailRecipients(env.SystemMail.Messages())
	assert.Equal(t, []string{fixtures.OwnerJaneEmail}, system)
}

// capturedSetupTest is the mail the Test inbox of the Workspace captured for the User who asked.
func capturedSetupTest(t *testing.T, env *testhelper.TestEnv, email string, workspaceID int64) *ent.CapturedMessage {
	t.Helper()
	mail, err := env.Unscoped.CapturedMessage.Query().
		Where(capturedmessage.WorkspaceID(workspaceID), capturedmessage.Recipient(email)).Only(t.Context())
	require.NoError(t, err)
	return mail
}

const (
	setupSentence         = "This is a test from Sphericon&#39;s sender setup."
	unsubscribeSentence   = "If you no longer wish to receive these emails, "
	unsubscribeLinkText   = "unsubscribe or change your preferences"
	postalAddressLine     = "100 Market Street"
	defaultKitAccentColor = "#2563eb"
)

func TestSiteSenderSetupTestIsWrittenInTheSavedBrandKit(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqConsentOwnerEmail)
	params := siteapi.SiteIntegrationsTestSendParams{WorkspaceID: eid(fixtures.SqConsentDeniedID), IntegrationID: eid(fixtures.IntegrationSqConsentDeniedInboxID)}

	res, err := owner.SiteIntegrationsTestSend(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, res.Captured)
	mail := capturedSetupTest(t, env, fixtures.SqConsentOwnerEmail, fixtures.SqConsentDeniedID)
	assert.Contains(t, mail.HTML, setupSentence)
	assert.Contains(t, mail.HTML, "#102030", "the text color")
	assert.Contains(t, mail.HTML, "#f0f4f8", "the background color")
	assert.Contains(t, mail.HTML, "#ff5500", "the accent color, on the footer's link")
	assert.Contains(t, mail.HTML, "Verdana, sans-serif", "the body font")
	assert.Contains(t, mail.HTML, "https://cdn.sqconsent.test/logo.png", "the logo")
	assert.Contains(t, mail.HTML, "Leave the list", "the footer's own text")
	assert.NotContains(t, mail.HTML, unsubscribeLinkText, "the footer links the unsubscribe URL itself")
	addressLines := strings.Count(mail.HTML, postalAddressLine)
	assert.Equal(t, 1, addressLines, "the footer prints the Postal address itself")
}

// The mail carries the inert unsubscribe link of a test, which records nothing
// (TestSitePublicPreferencesOptOutOfAnInertLinkRecordsNothing).
func TestSiteSenderSetupTestCarriesAnInertUnsubscribeLink(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqConsentOwnerEmail)
	params := siteapi.SiteIntegrationsTestSendParams{WorkspaceID: eid(fixtures.SqConsentDeniedID), IntegrationID: eid(fixtures.IntegrationSqConsentDeniedInboxID)}

	_, err := owner.SiteIntegrationsTestSend(t.Context(), params)

	require.NoError(t, err)
	mail := capturedSetupTest(t, env, fixtures.SqConsentOwnerEmail, fixtures.SqConsentDeniedID)
	headers := lo.SliceToMap(mail.Headers, func(h capturedheader.Header) (string, string) { return h.Name, h.Value })
	inert, err := env.Tracker.InertUnsubscribeURL(fixtures.SqConsentDeniedID)
	require.NoError(t, err)
	assert.Contains(t, headers["List-Unsubscribe"], inert)
}

func TestSiteSenderSetupTestOfAWorkspaceWithoutABrandKitTakesTheDefaults(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InboxFirstOwnerEmail)
	params := siteapi.SiteIntegrationsTestSendParams{WorkspaceID: eid(fixtures.InboxFirstID), IntegrationID: eid(fixtures.IntegrationInboxFirstInboxID)}

	res, err := owner.SiteIntegrationsTestSend(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, res.Captured)
	mail := capturedSetupTest(t, env, fixtures.InboxFirstOwnerEmail, fixtures.InboxFirstID)
	assert.Contains(t, mail.HTML, setupSentence)
	assert.Contains(t, mail.HTML, "#111827", "the default text color")
	assert.Contains(t, mail.HTML, defaultKitAccentColor, "the default accent color, on the default footer's link")
	assert.Contains(t, mail.HTML, "Arial, Helvetica, sans-serif", "the default font")
	sentences := strings.Count(mail.HTML, unsubscribeSentence)
	assert.Equal(t, 1, sentences, "the default footer, and no second line")
	addressLines := strings.Count(mail.HTML, postalAddressLine)
	assert.Equal(t, 1, addressLines)
}

func TestSiteSenderSetupTestAppendsThePostalAddressAFooterLacks(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqConsentOwnerEmail)
	params := siteapi.SiteIntegrationsTestSendParams{WorkspaceID: eid(fixtures.SqConsentDontTrackID), IntegrationID: eid(fixtures.IntegrationSqConsentDontTrackInboxID)}

	_, err := owner.SiteIntegrationsTestSend(t.Context(), params)

	require.NoError(t, err)
	mail := capturedSetupTest(t, env, fixtures.SqConsentOwnerEmail, fixtures.SqConsentDontTrackID)
	assert.Contains(t, mail.HTML, "Leave the list")
	assert.NotContains(t, mail.HTML, unsubscribeLinkText)
	addressLines := strings.Count(mail.HTML, postalAddressLine)
	assert.Equal(t, 1, addressLines)
}

func TestSiteSenderSetupTestAppendsTheUnsubscribeLineAFooterLacks(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqConsentOwnerEmail)
	params := siteapi.SiteIntegrationsTestSendParams{WorkspaceID: eid(fixtures.SqConsentGrantedID), IntegrationID: eid(fixtures.IntegrationSqConsentGrantedInboxID)}

	_, err := owner.SiteIntegrationsTestSend(t.Context(), params)

	require.NoError(t, err)
	mail := capturedSetupTest(t, env, fixtures.SqConsentOwnerEmail, fixtures.SqConsentGrantedID)
	assert.Contains(t, mail.HTML, "Sent by SqConsent", "the footer's own text, not the default footer's")
	sentences := strings.Count(mail.HTML, unsubscribeSentence)
	assert.Equal(t, 1, sentences)
	addressLines := strings.Count(mail.HTML, postalAddressLine)
	assert.Equal(t, 1, addressLines)
}
