package site_test

import (
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/capturedmessage"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/capturedheader"
)

func TestSiteSenderSetupTestSendsToTheUserThroughTheSelectedIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	res, err := c.SiteIntegrationsTestSend(t.Context(), siteapi.SiteIntegrationsTestSendParams{
		WorkspaceID:   acme(),
		IntegrationID: idStr(fixtures.IntegrationAcmeGenericAID),
	})

	require.NoError(t, err)
	assert.Equal(t, siteapi.TestSendSenderIntegration, res.Sender)
	assert.False(t, res.Captured)
	sent := env.CustomerMail.Messages()
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, testhelper.MailRecipients(sent))
	assert.Equal(t, "[Test] Sender setup", sent[0].Subject)
	assert.Empty(t, env.SystemMail.Messages())
	checklist := readSetupChecklist(t, c, acme())
	assert.True(t, checklist.CompletedAt.Null)
}

func TestSiteSenderSetupTestIdentifiesTheSystemSenderWithoutVerifiedDNS(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJaneEmail)

	res, err := c.SiteIntegrationsTestSend(t.Context(), siteapi.SiteIntegrationsTestSendParams{
		WorkspaceID:   testhelper.EID[siteapi.EntityID](fixtures.GlobexID),
		IntegrationID: idStr(fixtures.IntegrationGlobexID),
	})

	require.NoError(t, err)
	assert.Equal(t, siteapi.TestSendSenderSystem, res.Sender)
	assert.Equal(t, siteapi.EmailAddress(testhelper.SystemFrom), res.From)
	assert.Empty(t, env.CustomerMail.Messages())
}

// sendSetupTest sends the sender setup test of a Workspace through its Test inbox to the User who
// asks and returns the mail the inbox captured.
func sendSetupTest(t *testing.T, env *testhelper.TestEnv, email string, workspaceID, integrationID int64) *ent.CapturedMessage {
	t.Helper()
	c := env.SiteActor(t, email)
	// test writes: the setup test is the operation every caller reads the mail of.
	res, err := c.SiteIntegrationsTestSend(t.Context(), siteapi.SiteIntegrationsTestSendParams{
		WorkspaceID:   testhelper.EID[siteapi.EntityID](workspaceID),
		IntegrationID: idStr(integrationID),
	})
	require.NoError(t, err)
	require.True(t, res.Captured)
	return env.Unscoped.CapturedMessage.Query().
		Where(capturedmessage.WorkspaceID(workspaceID), capturedmessage.Recipient(email)).
		OnlyX(t.Context())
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
	mail := sendSetupTest(t, env, fixtures.SqConsentOwnerEmail, fixtures.SqConsentDeniedID, fixtures.IntegrationSqConsentDeniedInboxID)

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

	headers := lo.SliceToMap(mail.Headers, func(h capturedheader.Header) (string, string) { return h.Name, h.Value })
	token := tokenAfter(t, testSendUnsubPath(t, headers["List-Unsubscribe"]), "/e/u/")
	res, err := env.SiteAnonymous(t).SitePublicPreferencesCreateOptOut(t.Context(), &siteapi.SitePreferenceOptOutInput{},
		siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})
	require.NoError(t, err)
	assert.True(t, res.Test, "the unsubscribe link is inert")
}

func TestSiteSenderSetupTestOfAWorkspaceWithoutABrandKitTakesTheDefaults(t *testing.T) {
	env := testhelper.Setup(t)
	mail := sendSetupTest(t, env, fixtures.InboxFirstOwnerEmail, fixtures.InboxFirstID, fixtures.IntegrationInboxFirstInboxID)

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
	mail := sendSetupTest(t, env, fixtures.SqConsentOwnerEmail, fixtures.SqConsentDontTrackID, fixtures.IntegrationSqConsentDontTrackInboxID)

	assert.Contains(t, mail.HTML, "Leave the list")
	assert.NotContains(t, mail.HTML, unsubscribeLinkText)
	addressLines := strings.Count(mail.HTML, postalAddressLine)
	assert.Equal(t, 1, addressLines)
}

func TestSiteSenderSetupTestAppendsTheUnsubscribeLineAFooterLacks(t *testing.T) {
	env := testhelper.Setup(t)
	mail := sendSetupTest(t, env, fixtures.SqConsentOwnerEmail, fixtures.SqConsentGrantedID, fixtures.IntegrationSqConsentGrantedInboxID)

	assert.Contains(t, mail.HTML, "Sent by SqConsent", "the footer's own text, not the default footer's")
	sentences := strings.Count(mail.HTML, unsubscribeSentence)
	assert.Equal(t, 1, sentences)
	addressLines := strings.Count(mail.HTML, postalAddressLine)
	assert.Equal(t, 1, addressLines)
}
