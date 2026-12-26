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
	return c.SiteEmailBroadcastsGet(t.Context(), siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: acme(), BroadcastID: idStr(id)})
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
		Variants:  testhelper.SiteEmailVariants(siteapi.EmailBroadcastVariantInput{Subject: siteapi.NewOptString("Hello"), Doc: hiddenEmailDocument(t)}),
		SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentAllContactsAcmeID)),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: acme()})
	require.NoError(t, err)
	saved, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(created.ID), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Variants[0].Subject = "Hello again"
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: acme(), BroadcastID: created.ID})
	require.NoError(t, err)
	read, err := emailRead(t, c, testhelper.Key(created.ID))
	require.NoError(t, err)

	assert.Equal(t, "Hello", created.Variants[0].Subject)
	assert.Equal(t, "Hello again", saved.Variants[0].Subject)
	assert.Equal(t, "Hello again", read.Variants[0].Subject)
	assert.Equal(t, siteapi.BroadcastSendStateDraft, read.SendState)
	assert.Contains(t, read.Variants[0].Body, hiddenText)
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
		siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: acme()})

	require.NoError(t, err)
	kit := getBrandKit(t, c, acme())
	assert.Equal(t, siteapi.SiteEmailBroadcastVariant{ID: created.Variants[0].ID, Channel: siteapi.SiteEmailBroadcastVariantChannelEmail, Style: testhelper.SiteKitStyle(kit)}, created.Variants[0])
	assert.True(t, created.SegmentID.Null, "the audience is chosen later (ADR 0202)")
}

// A Broadcast of another Channel is not found through email's endpoints: Acme's SMS draft and its
// Telegram draft are read, saved and test sent through them as one that does not exist.
func TestSiteEmailEndpointsDoNotFindABroadcastOfAnotherChannel(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	body := testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, nil)
	save := func(id int64) error {
		_, err := c.SiteEmailBroadcastsUpdate(ctx, body, siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: acme(), BroadcastID: idStr(id)})
		return err
	}
	testSend := func(id int64) error {
		_, err := c.SiteEmailBroadcastsTestSend(ctx, &siteapi.SiteTestSendEmailBroadcastInput{Email: fixtures.OwnerJohnEmail},
			siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: acme(), BroadcastID: idStr(id)})
		return err
	}

	for _, tc := range []struct {
		name string
		call func() error
	}{
		{"read an SMS draft", func() error { _, err := emailRead(t, c, fixtures.BroadcastSmsDraftID); return err }},
		{"read a Telegram draft", func() error { _, err := emailRead(t, c, fixtures.BroadcastTelegramDraftID); return err }},
		{"save an SMS draft", func() error { return save(fixtures.BroadcastSmsDraftID) }},
		{"save a Telegram draft", func() error { return save(fixtures.BroadcastTelegramDraftID) }},
		{"test-send an SMS draft", func() error { return testSend(fixtures.BroadcastSmsDraftID) }},
		{"test-send a Telegram draft", func() error { return testSend(fixtures.BroadcastTelegramDraftID) }},
	} {
		t.Run(tc.name, func(t *testing.T) { testhelper.SiteRefusal(t, tc.call(), http.StatusNotFound) })
	}
	sms, err := c.SiteSMSBroadcastsGet(ctx, siteapi.SiteSMSBroadcastsGetParams{WorkspaceID: acme(), BroadcastID: idStr(fixtures.BroadcastSmsDraftID)})
	require.NoError(t, err)
	assert.Equal(t, "Hello", sms.Variants[0].Text, "the SMS draft is left as it was")
	mails := env.CustomerMail.Messages()
	assert.Empty(t, mails)
	texts := env.SMS.Texts()
	assert.Empty(t, texts)
}
