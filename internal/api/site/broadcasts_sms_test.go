package site_test

import (
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	entsuppression "github.com/getsphericon/sphericon/ent/suppression"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio/twiliotest"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An SMS Broadcast on the site API (ADR 0080), created, read, saved and test sent through SMS's own
// endpoints (ADR 0210): its content is a plain text, it goes to the confirmed numbers of its Segment
// through the fake Twilio, its figures are SMS's, and its Test send goes to a number the author
// types. What every Channel shares (Send, Schedule, the list) stays on /broadcasts.

// createSMSBroadcast creates an SMS Broadcast of Acme through the account with text, to every
// Contact, and returns it.
func createSMSBroadcast(t *testing.T, c *siteapi.Client, account testhelper.TwilioAccount, text string) *siteapi.SiteSmsBroadcastResource {
	t.Helper()
	return createSMSBroadcastIn(t, c, acme(), account, text, testhelper.EID[siteapi.EntityId](fixtures.SegmentAllContactsAcmeID))
}

// createSMSBroadcastIn creates an SMS Broadcast of the Workspace through the account with text, to
// the Segment, and returns it.
func createSMSBroadcastIn(t *testing.T, c *siteapi.Client, workspace siteapi.EntityId, account testhelper.TwilioAccount, text string, segment siteapi.EntityId) *siteapi.SiteSmsBroadcastResource {
	t.Helper()
	in := &siteapi.SiteCreateSmsBroadcastInput{
		Name: "Flash sale", Content: testhelper.SiteSMSContent(text),
		IntegrationId: siteapi.NewOptNilEntityId(idStr(testhelper.Key(account.Integration.ID))),
		SegmentId:     siteapi.NewOptEntityId(segment),
	}
	// test writes: the SMS Broadcast creation is the operation under test: both callers assert its figures and what it sends
	res, err := c.SiteSmsBroadcastsCreate(t.Context(), in, siteapi.SiteSmsBroadcastsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)
	return res
}

// smsRead reads the SMS Broadcast id of Acme through SMS's endpoint.
func smsRead(t *testing.T, c *siteapi.Client, id int64) (*siteapi.SiteSmsBroadcastResource, error) {
	t.Helper()
	return c.SiteSmsBroadcastsGet(t.Context(), siteapi.SiteSmsBroadcastsGetParams{WorkspaceId: acme(), BroadcastId: idStr(id)})
}

// An SMS Broadcast's read holds SMS's fields only: no email editor's version or lint warnings, and
// figures with no opens, bounces, complaints or captured mail, none of them null for want of the
// Channel.
func TestSiteSMSBroadcastReadHoldsOnlySMSFields(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	read, err := smsRead(t, c, fixtures.BroadcastSmsDraftID)
	require.NoError(t, err)
	resource, stats, content := testhelper.JSONKeys(t, read), testhelper.JSONKeys(t, &read.Stats), testhelper.JSONKeys(t, &read.Content)

	// What only an email Broadcast's read holds; the whole list is not pinned, as its name and
	// createdAt would repeat the enum of the Automations sort (rule 6).
	assert.Empty(t, lo.Intersect(resource, []string{"channel", "recipients", "unsent", "warnings"}))
	assert.Empty(t, lo.Intersect(stats, []string{
		"openedCount", "machineOpenedCount", "bouncedCount", "complainedCount",
		"capturedCount", "openRate", "clickToOpenRate", "mailboxProviders",
	}))
	assert.Subset(t, stats, []string{
		"deliveredCount", "undeliveredCount", "deliveryRate", "singleZoneCount", "revenue", "revenuePerRecipient",
	})
	assert.Equal(t, []string{"channel", "linkTracking", "text"}, content)
	assert.Equal(t, "Hello", read.Content.Text)
}

// A Broadcast of another Channel is not found through SMS's endpoints: Acme's email draft and its
// Telegram draft are read, saved and test sent through them as one that does not exist.
func TestSiteSMSEndpointsDoNotFindABroadcastOfAnotherChannel(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	body := testhelper.SiteSMSEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastSmsDraftID, nil)
	save := func(id int64) error {
		_, err := c.SiteSmsBroadcastsUpdate(ctx, body, siteapi.SiteSmsBroadcastsUpdateParams{WorkspaceId: acme(), BroadcastId: idStr(id)})
		return err
	}
	testSend := func(id int64) error {
		return c.SiteSmsBroadcastsTestSend(ctx, &siteapi.SiteTestSendSmsBroadcastInput{Phone: "+14155550199"},
			siteapi.SiteSmsBroadcastsTestSendParams{WorkspaceId: acme(), BroadcastId: idStr(id)})
	}

	for _, tc := range []struct {
		name string
		call func() error
	}{
		{"read an email draft", func() error { _, err := smsRead(t, c, fixtures.BroadcastDraftID); return err }},
		{"read a Telegram draft", func() error { _, err := smsRead(t, c, fixtures.BroadcastTelegramDraftID); return err }},
		{"save an email draft", func() error { return save(fixtures.BroadcastDraftID) }},
		{"save a Telegram draft", func() error { return save(fixtures.BroadcastTelegramDraftID) }},
		{"test-send an email draft", func() error { return testSend(fixtures.BroadcastDraftID) }},
		{"test-send a Telegram draft", func() error { return testSend(fixtures.BroadcastTelegramDraftID) }},
	} {
		t.Run(tc.name, func(t *testing.T) { testhelper.SiteRefusal(t, tc.call(), http.StatusNotFound) })
	}
	email, err := c.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceId: acme(), BroadcastId: idStr(fixtures.BroadcastDraftID)})
	require.NoError(t, err)
	assert.Equal(t, siteapi.Name(fixtures.BroadcastDraftName), email.Name, "the email draft is left as it was")
	mails := env.CustomerMail.Messages()
	assert.Empty(t, mails)
	texts := env.Twilio.Messages()
	assert.Empty(t, texts)
}

// An archived SMS Broadcast keeps its report, so SMS's read finds it.
func TestSiteSMSReadFindsAnArchivedBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err := c.SiteBroadcastsArchive(t.Context(), siteapi.SiteBroadcastsArchiveParams{WorkspaceId: acme(), BroadcastId: idStr(fixtures.BroadcastSmsSentID)})
	require.NoError(t, err)

	read, err := smsRead(t, c, fixtures.BroadcastSmsSentID)

	require.NoError(t, err)
	assert.False(t, read.ArchivedAt.Null, "it is read as archived")
	assert.Equal(t, siteapi.BroadcastSendStateSent, read.SendState)
}

// Krusty's Segment "Bay Area numbers" holds two numbers, only Tess's confirmed.
func TestSiteSMSBroadcastToASegmentTextsTheConfirmedNumbersAndReportsItsFigures(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	account := env.KrustyTwilio(t)
	c := env.SiteActor(t, fixtures.KrustyOwnerKentEmail)
	made := createSMSBroadcastIn(t, c, testhelper.EID[siteapi.EntityId](fixtures.KrustyID), account, "Hi {{ first_name }}, 20% off today", idStr(fixtures.SegmentKrustyBayAreaID))

	_, err := c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(made.ID)))}, siteapi.SiteBroadcastsSendParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.KrustyID), BroadcastId: made.ID})
	require.NoError(t, err)

	env.DeliverQueuedBroadcasts(t)
	read, err := c.SiteSmsBroadcastsGet(ctx, siteapi.SiteSmsBroadcastsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.KrustyID), BroadcastId: made.ID})
	require.NoError(t, err)

	assert.Equal(t, "Hi {{ first_name }}, 20% off today", made.Content.Text)
	texts := env.Twilio.Messages()
	textedTo := lo.Map(texts, func(m twiliotest.Message, _ int) string { return m.To })
	require.Equal(t, []string{fixtures.ContactKrustyBayConfirmedPhone}, textedTo, "the Segment's other phone has no Confirmation")
	assert.Equal(t, "Hi Tess, 20% off today", texts[0].Body)
	assert.Equal(t, siteapi.BroadcastSendStateSent, read.SendState)
	st := read.Stats
	assert.Equal(t, int32(1), st.RecipientsTotal)
	assert.Equal(t, int32(1), st.SentCount)
	assert.Zero(t, st.SkippedCount)
	assert.Zero(t, st.FailedCount)
	assert.Zero(t, st.PendingCount)
	assert.Zero(t, st.DeliveredCount, "SMS reports deliveries, none yet")
	assert.Zero(t, st.UndeliveredCount)
}

// A Workspace with no SMS Integration has no SMS Broadcast to start: Globex has none.
func TestSiteSMSBroadcastIsRefusedWithoutAnSMSIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJaneEmail)

	_, err := c.SiteSmsBroadcastsCreate(t.Context(), &siteapi.SiteCreateSmsBroadcastInput{Name: "Flash sale", Content: testhelper.SiteSMSContent("Hi")},
		siteapi.SiteSmsBroadcastsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Value, "no integration of this channel")
}

// Lacuna's draft "Hi {{ first_name }}, stop: {{ unsubscribe_url }}".
func TestSiteSMSBroadcastTestSendGoesToTheTypedNumberAndLeavesNoMessage(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.LacunaTwilio(t)
	c := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	testSend := func(phone string) error {
		return c.SiteSmsBroadcastsTestSend(ctx, &siteapi.SiteTestSendSmsBroadcastInput{Phone: phone},
			siteapi.SiteSmsBroadcastsTestSendParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.LacunaID), BroadcastId: idStr(fixtures.BroadcastLacunaSmsStopID)})
	}
	err := testSend("+1 (415) 555-0199")
	require.NoError(t, err)
	invalid := testSend("415 555 0199")

	texts := env.Twilio.Messages()
	textedTo := lo.Map(texts, func(m twiliotest.Message, _ int) string { return m.To })
	require.Equal(t, []string{"+14155550199"}, textedTo, "the typed number in E.164")
	assert.Equal(t, testhelper.TwilioNumber, texts[0].From)
	assert.Equal(t, "Hi Alex, stop: ", texts[0].Body, "sample merge data, no unsubscribe link")
	assert.Empty(t, texts[0].StatusCallback, "no delivery report: there is no message for it to land on")
	messages := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.Or(
		outboundmessage.BroadcastID(fixtures.BroadcastLacunaSmsStopID), outboundmessage.Destination("+14155550199"),
	)).IDsX(ctx)
	assert.Empty(t, messages, "a Test send leaves no Outbound message")
	refused := testhelper.SiteRefusal(t, invalid, http.StatusBadRequest, "a number without its country code is refused")
	assert.Equal(t, []string{"/phone"}, slices.Collect(maps.Keys(testhelper.FieldDetails(refused.Errors))), "at the phone field")
}

// Twilio's refusal of a Test send is the author's to read: a typed number that reaches no handset
// is no Contact's and is not suppressed, and a refusal of the account holds nothing. The draft is
// Acme's "Hello" through its Twilio account.
func TestSiteSMSBroadcastTestSendRefusedByTwilioSuppressesAndHoldsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.AcmeTwilio(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	draft := idStr(fixtures.BroadcastSmsDraftID)
	testSend := func() error {
		return c.SiteSmsBroadcastsTestSend(ctx, &siteapi.SiteTestSendSmsBroadcastInput{Phone: "+14155550199"},
			siteapi.SiteSmsBroadcastsTestSendParams{WorkspaceId: acme(), BroadcastId: draft})
	}

	env.Twilio.RefuseNextSend(twiliotest.NotMobile)
	deadNumber := testSend()
	env.Twilio.RefuseNextSend(twiliotest.AccountNotActive)
	refusedAccount := testSend()
	_, scheduled := c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draft))), Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))},
		siteapi.SiteBroadcastsScheduleParams{WorkspaceId: acme(), BroadcastId: draft})

	refused := testhelper.SiteRefusal(t, deadNumber, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Value, "not a valid mobile number (error 21614)")
	suppressed := env.Unscoped.Suppression.Query().Where(entsuppression.Destination("+14155550199")).ExistX(ctx)
	assert.False(t, suppressed, "a typed number is not suppressed")
	testhelper.SiteRefusal(t, refusedAccount, http.StatusBadRequest)
	assert.NoError(t, scheduled, "the Integration is not held by a Test send")
}

// A save refuses a text longer than Twilio sends as written, as an SMS step's does: 1,600
// characters in GSM-7, 700 in UCS-2.
func TestSiteSMSBroadcastSaveRefusesATextOverTheLengthLimit(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	draft := siteapi.SiteSmsBroadcastsUpdateParams{WorkspaceId: acme(), BroadcastId: idStr(fixtures.BroadcastSmsDraftID)}

	_, created := c.SiteSmsBroadcastsCreate(ctx, &siteapi.SiteCreateSmsBroadcastInput{Name: "Long", Content: testhelper.SiteSMSContent(strings.Repeat("a", 1601))},
		siteapi.SiteSmsBroadcastsCreateParams{WorkspaceId: acme()})
	text := func(text string) *siteapi.SiteUpdateSmsBroadcastInput {
		return testhelper.SiteSMSEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(draft.BroadcastId), func(in *siteapi.SiteUpdateSmsBroadcastInput) { in.Content.Text = text })
	}
	_, fits := c.SiteSmsBroadcastsUpdate(ctx, text(strings.Repeat("я", 700)), draft)
	_, edited := c.SiteSmsBroadcastsUpdate(ctx, text(strings.Repeat("я", 701)), draft)

	refused := testhelper.SiteRefusal(t, created, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Value, "1601 characters in GSM-7")
	require.NoError(t, fits, "700 UCS-2 characters, eleven segments, go")
	testhelper.SiteRefusal(t, edited, http.StatusBadRequest, "701 UCS-2 characters are too long")
}

// The length limit counts each link of a tracked text as the Workspace's short link (ADR 0083), the
// length the Workspace resource reports for the editor's counter with the limit itself, and as
// written once tracking is off: a text whose long link takes it past 1,600 characters is saved while
// its links are tracked, and turning tracking off is refused.
func TestSiteSMSBroadcastSaveCountsTrackedLinksAsShortLinks(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	account := env.AcmeTwilio(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	spaces, err := c.SiteWorkspacesList(ctx)
	require.NoError(t, err)
	linkLength, err := testhelper.Module[*outboundmessages.Module](env).ShortLinkLength(ctx, env.DB.Scoped(fixtures.AcmeID))
	require.NoError(t, err)
	text := strings.Repeat("a", 1400) + " https://shop.example/" + strings.Repeat("p", 200)

	b := createSMSBroadcast(t, c, account, text)
	_, err = c.SiteSmsBroadcastsUpdate(ctx, testhelper.SiteSMSEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(b.ID), func(in *siteapi.SiteUpdateSmsBroadcastInput) {
		in.Content.LinkTracking = false
	}), siteapi.SiteSmsBroadcastsUpdateParams{WorkspaceId: acme(), BroadcastId: b.ID})

	acme, found := lo.Find(spaces, func(w siteapi.SiteWorkspaceResource) bool {
		return w.ID == acme()
	})
	require.True(t, found)
	assert.EqualValues(t, linkLength, acme.ShortLinkLength)
	assert.Equal(t, siteapi.SiteSmsLengthLimit{Gsm7: 1600, Ucs2: 700}, acme.SmsMaxLength, "Twilio's limit, for the counter")
	assert.Greater(t, linkLength, 22, "longer than https://x/c/ and a token of ten")
	assert.True(t, b.Content.LinkTracking, "tracking is on by default")
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Value, "1622 characters in GSM-7", "as written")
}

func TestSiteSMSBroadcastScheduleRefusesABlankText(t *testing.T) {
	env := testhelper.Setup(t)
	env.AcmeTwilio(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	schedule := func(id int64) error {
		_, err := c.SiteBroadcastsSchedule(t.Context(), &siteapi.SiteScheduleBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, testhelper.Key(idStr(id)))), Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))},
			siteapi.SiteBroadcastsScheduleParams{WorkspaceId: acme(), BroadcastId: idStr(id)})
		return err
	}

	blank := schedule(fixtures.BroadcastSmsBlankDraftID)
	testhelper.SiteRefusal(t, blank, http.StatusBadRequest)
	written := schedule(fixtures.BroadcastSmsDraftID)
	assert.NoError(t, written)
}

func TestSiteBroadcastListFiltersSMSBroadcasts(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	res, err := c.SiteBroadcastsList(t.Context(), siteapi.SiteBroadcastsListParams{
		WorkspaceId: acme(), Channel: []siteapi.BroadcastChannel{siteapi.BroadcastChannelSMS},
	})

	require.NoError(t, err)
	list := res
	ids := lo.Map(list.Items, func(b siteapi.SiteBroadcastSummary, _ int) siteapi.EntityId { return b.ID })
	assert.ElementsMatch(t, []siteapi.EntityId{idStr(fixtures.BroadcastSmsDraftID), idStr(fixtures.BroadcastSmsBlankDraftID), idStr(fixtures.BroadcastSmsSentID)}, ids)
}
