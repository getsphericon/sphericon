package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An email Broadcast on the site API, created, read, saved and test sent through email's own
// endpoints (ADR 0210). What every Channel shares (Send, Schedule, the list) stays on /broadcasts.

// emailRead reads the email Broadcast id of Acme through email's endpoint.
func emailRead(t *testing.T, c *siteapi.Client, id int64) (*siteapi.SiteEmailBroadcastResource, error) {
	t.Helper()
	return c.SiteEmailBroadcastsGet(t.Context(), siteapi.SiteEmailBroadcastsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: idStr(id)})
}

// A draft made through email's create is read and saved through email's endpoints, its content
// email's: its subject, From, style and body, and the lint's warnings beside it. The
// resource names no Channel, which its path already fixes.
func TestSiteEmailBroadcastIsCreatedReadAndSavedThroughItsOwnEndpoints(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name:      "Spring",
		Content:   testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{Subject: siteapi.NewOptString("Hello"), Doc: hiddenEmailDocument(t)}),
		SegmentId: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.SegmentAllContactsAcmeID)),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	saved, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(created.ID), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Content.Subject = "Hello again"
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: created.ID})
	require.NoError(t, err)
	read, err := emailRead(t, c, testhelper.Key(created.ID))
	require.NoError(t, err)

	assert.Equal(t, "Hello", created.Content.Subject)
	assert.Equal(t, "Hello again", saved.Content.Subject)
	assert.Equal(t, "Hello again", read.Content.Subject)
	assert.Equal(t, siteapi.BroadcastStatusDraft, read.Status)
	assert.Contains(t, read.Content.Body, hiddenText)
	hidden := findings(read.Warnings)[siteapi.LintCodeHiddenCharacters]
	assert.Equal(t, hiddenWarning, hidden)
	keys := testhelper.JSONKeys(t, read)
	assert.NotContains(t, keys, "channel")
}

// An email Broadcast's read holds email's figures: its opens and machine opens, deliveries, bounces,
// complaints, captured mail and split by Mailbox provider beside the figures every Channel reports,
// and none of another Channel's (no undelivered texts, no sends a Sending window judged).
func TestSiteEmailBroadcastReadHoldsOnlyEmailFigures(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	read, err := emailRead(t, c, fixtures.BroadcastSentID)
	require.NoError(t, err)
	stats := testhelper.JSONKeys(t, &read.Stats)

	assert.Empty(t, lo.Intersect(stats, []string{"singleZoneCount", "undeliveredCount"}))
	assert.Subset(t, stats, []string{
		"openedCount", "machineOpenedCount", "deliveredCount", "bouncedCount",
		"complainedCount", "capturedCount", "deliveryRate", "openRate", "clickToOpenRate",
		"mailboxProviders", "revenue", "revenuePerRecipient",
	})
	assert.NotContains(t, stats, "eventsRetentionDays", "every Event is kept (ADR 0215)")
}

// An email create that names no content takes email's defaults: an empty subject and body, the Brand
// kit's style and the Integration's From.
func TestSiteEmailBroadcastCreateWithoutContentTakesEmailsDefaults(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := c.SiteEmailBroadcastsCreate(t.Context(), &siteapi.SiteCreateEmailBroadcastInput{Name: "Spring"},
		siteapi.SiteEmailBroadcastsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})

	require.NoError(t, err)
	kit := getBrandKit(t, c, testhelper.EID[siteapi.EntityId](fixtures.AcmeID))
	assert.Equal(t, siteapi.SiteEmailBroadcastContent{Channel: siteapi.SiteEmailBroadcastContentChannelEmail, Style: testhelper.SiteKitStyle(kit)}, created.Content)
	assert.True(t, created.SegmentId.Null, "the audience is chosen later (ADR 0202)")
}

// A Broadcast of another Channel is not found through email's endpoints: Acme's SMS draft and its
// Telegram draft are read, saved and test sent through them as one that does not exist.
func TestSiteEmailEndpointsDoNotFindABroadcastOfAnotherChannel(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.AcmeTwilio(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	body := testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, nil)
	save := func(id int64) error {
		_, err := c.SiteEmailBroadcastsUpdate(ctx, body, siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: idStr(id)})
		return err
	}
	testSend := func(id int64) error {
		_, err := c.SiteEmailBroadcastsTestSend(ctx, &siteapi.SiteTestSendEmailBroadcastInput{Email: fixtures.OwnerJohnEmail},
			siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: idStr(id)})
		return err
	}

	_, readSMS := emailRead(t, c, fixtures.BroadcastSmsDraftID)
	_, readTelegram := emailRead(t, c, fixtures.BroadcastTelegramDraftID)
	savedSMS := save(fixtures.BroadcastSmsDraftID)
	savedTelegram := save(fixtures.BroadcastTelegramDraftID)
	sentSMS := testSend(fixtures.BroadcastSmsDraftID)
	sentTelegram := testSend(fixtures.BroadcastTelegramDraftID)

	testhelper.SiteRefusal(t, readSMS, http.StatusNotFound)
	testhelper.SiteRefusal(t, readTelegram, http.StatusNotFound)
	testhelper.SiteRefusal(t, savedSMS, http.StatusNotFound)
	testhelper.SiteRefusal(t, savedTelegram, http.StatusNotFound)
	testhelper.SiteRefusal(t, sentSMS, http.StatusNotFound)
	testhelper.SiteRefusal(t, sentTelegram, http.StatusNotFound)
	sms, err := c.SiteSmsBroadcastsGet(ctx, siteapi.SiteSmsBroadcastsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: idStr(fixtures.BroadcastSmsDraftID)})
	require.NoError(t, err)
	assert.Equal(t, "Hello", sms.Content.Text, "the SMS draft is left as it was")
	mails := env.CustomerMail.Messages()
	assert.Empty(t, mails)
	texts := env.Twilio.Messages()
	assert.Empty(t, texts)
}
