package site_test

import (
	"net/http"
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

// An SMS Broadcast on the site API (ADR 0080): its content is a plain text, it goes to the
// confirmed numbers of its Segment through the fake Twilio, its figures leave opened, delivered,
// bounced and complained null, and its Test send goes to a number the author types.

// createSMSBroadcast creates an SMS Broadcast of Acme through the account with text, to every
// Contact, and returns it.
func createSMSBroadcast(t *testing.T, c *siteapi.Client, account testhelper.TwilioAccount, text string) *siteapi.SiteBroadcastResource {
	t.Helper()
	return createSMSBroadcastIn(t, c, fixtures.AcmeID, account, text, nil)
}

// createSMSBroadcastIn creates an SMS Broadcast of the Workspace through the account with text, to
// the Segment when one is given, and returns it.
func createSMSBroadcastIn(t *testing.T, c *siteapi.Client, workspace siteapi.EntityId, account testhelper.TwilioAccount, text string, segment *siteapi.EntityId) *siteapi.SiteBroadcastResource {
	t.Helper()
	in := &siteapi.CreateBroadcastInput{
		Name: "Flash sale", Content: testhelper.SiteSMS(text),
		IntegrationId: siteapi.NewOptNilEntityId(idStr(int64(account.Integration.ID))),
		SegmentId:     siteapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
	}
	if segment != nil {
		in.SegmentId = siteapi.NewOptEntityId(*segment)
	}
	res, err := c.SiteBroadcastsCreate(t.Context(), in, siteapi.SiteBroadcastsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)
	b := res
	return b
}

// Krusty's Segment "Bay Area numbers" holds two numbers, only Tess's confirmed.
func TestSiteSMSBroadcastToASegmentTextsTheConfirmedNumbersAndReportsItsFigures(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	account := env.KrustyTwilio(t)
	c := env.SiteActor(t, fixtures.KrustyOwnerKentEmail)
	segment := idStr(fixtures.SegmentKrustyBayAreaID)
	made := createSMSBroadcastIn(t, c, fixtures.KrustyID, account, "Hi {{ first_name }}, 20% off today", &segment)

	_, err := c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, int64(made.ID)))}, siteapi.SiteBroadcastsSendParams{WorkspaceId: fixtures.KrustyID, ID: made.ID})
	require.NoError(t, err)

	env.DeliverQueuedBroadcasts(t)
	got, err := c.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceId: fixtures.KrustyID, ID: made.ID})
	require.NoError(t, err)
	read := got

	assert.Equal(t, siteapi.BroadcastChannelSMS, made.Channel)
	content := testhelper.SiteSMSOf(made)
	assert.Equal(t, "Hi {{ first_name }}, 20% off today", content.Text)
	assert.Empty(t, made.Warnings, "email's lint does not apply to a text")
	texts := env.Twilio.Messages()
	textedTo := lo.Map(texts, func(m twiliotest.Message, _ int) string { return m.To })
	require.Equal(t, []string{fixtures.ContactKrustyBayConfirmedPhone}, textedTo, "the Segment's other phone has no Confirmation")
	assert.Equal(t, "Hi Tess, 20% off today", texts[0].Body)
	assert.Equal(t, siteapi.BroadcastStatusSent, read.Status)
	st := read.Stats
	assert.Equal(t, int32(1), st.RecipientsTotal)
	assert.Equal(t, int32(1), st.SentCount)
	assert.Zero(t, st.SkippedCount)
	assert.Zero(t, st.FailedCount)
	assert.Zero(t, st.PendingCount)
	assert.True(t, st.OpenedCount.Null)
	assert.True(t, st.MachineOpenedCount.Null)
	assert.Equal(t, siteapi.NewNilInt32(0), st.DeliveredCount, "SMS reports deliveries, none yet")
	assert.Equal(t, siteapi.NewNilInt32(0), st.UndeliveredCount)
	assert.True(t, st.BouncedCount.Null)
	assert.True(t, st.ComplainedCount.Null)
	assert.True(t, st.CapturedCount.Null)
	assert.True(t, st.DeliveryRate.Null)
	assert.True(t, st.OpenRate.Null)
	assert.True(t, st.ClickToOpenRate.Null)
}

// A Workspace with no SMS Integration has no SMS Broadcast to start: Globex has none.
func TestSiteSMSBroadcastIsRefusedWithoutAnSMSIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJaneEmail)

	_, err := c.SiteBroadcastsCreate(t.Context(), &siteapi.CreateBroadcastInput{Name: "Flash sale", Content: testhelper.SiteSMS("Hi"), SegmentId: siteapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID)},
		siteapi.SiteBroadcastsCreateParams{WorkspaceId: fixtures.GlobexID})

	refused := testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, refused.Detail.Value, "no integration of this channel")
}

// Lacuna's draft "Hi {{ first_name }}, stop: {{ unsubscribe_url }}".
func TestSiteSMSBroadcastTestSendGoesToTheTypedNumberAndLeavesNoMessage(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.LacunaTwilio(t)
	c := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	testSend := func(in siteapi.TestSendBroadcastInput) (*siteapi.SiteTestSendBroadcastResult, error) {
		return c.SiteBroadcastsTestSend(ctx, &in, siteapi.SiteBroadcastsTestSendParams{WorkspaceId: fixtures.LacunaID, ID: idStr(fixtures.BroadcastLacunaSmsStopID)})
	}
	result, err := testSend(siteapi.TestSendBroadcastInput{Phone: siteapi.NewOptString("+1 (415) 555-0199")})
	require.NoError(t, err)
	_, invalid := testSend(siteapi.TestSendBroadcastInput{Phone: siteapi.NewOptString("415 555 0199")})
	_, emailOnly := testSend(siteapi.TestSendBroadcastInput{Email: siteapi.NewOptEmailAddress("qa@acme.test")})

	assert.False(t, result.From.Set, "a text has no From address")
	assert.False(t, result.Captured)
	texts := env.Twilio.Messages()
	textedTo := lo.Map(texts, func(m twiliotest.Message, _ int) string { return m.To })
	require.Equal(t, []string{"+14155550199"}, textedTo, "the typed number in E.164")
	assert.Equal(t, testhelper.TwilioNumber, texts[0].From)
	assert.Equal(t, "Hi Alex, stop: ", texts[0].Body, "sample merge data, no unsubscribe link")
	assert.Empty(t, texts[0].StatusCallback, "no delivery report: there is no message for it to land on")
	messages := env.DB.OutboundMessage.Query().Where(outboundmessage.Or(
		outboundmessage.BroadcastID(fixtures.BroadcastLacunaSmsStopID), outboundmessage.Destination("+14155550199"),
	)).IDsX(ctx)
	assert.Empty(t, messages, "a Test send leaves no Outbound message")
	testhelper.SiteRefusal(t, invalid, http.StatusUnprocessableEntity, "a number without its country code is refused")
	testhelper.SiteRefusal(t, emailOnly, http.StatusUnprocessableEntity, "an SMS Broadcast is tested on a phone")
}

// An email Broadcast is tested on an address: a Test send naming only a phone names none.
func TestSiteEmailBroadcastTestSendWithoutAnEmailIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteBroadcastsTestSend(t.Context(), &siteapi.TestSendBroadcastInput{Phone: siteapi.NewOptString("+14155550199")},
		siteapi.SiteBroadcastsTestSendParams{WorkspaceId: fixtures.AcmeID, ID: idStr(fixtures.BroadcastDraftID)})

	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
	mails := env.CustomerMail.Messages()
	assert.Empty(t, mails)
	texts := env.Twilio.Messages()
	assert.Empty(t, texts)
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
		_, err := c.SiteBroadcastsTestSend(ctx, &siteapi.TestSendBroadcastInput{Phone: siteapi.NewOptString("+14155550199")},
			siteapi.SiteBroadcastsTestSendParams{WorkspaceId: fixtures.AcmeID, ID: draft})
		return err
	}

	env.Twilio.RefuseNextSend(twiliotest.NotMobile)
	deadNumber := testSend()
	env.Twilio.RefuseNextSend(twiliotest.AccountNotActive)
	refusedAccount := testSend()
	_, scheduled := c.SiteBroadcastsSchedule(ctx, &siteapi.ScheduleBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, int64(draft))), ScheduledAt: siteapi.Timestamp(time.Now().Add(time.Hour))},
		siteapi.SiteBroadcastsScheduleParams{WorkspaceId: fixtures.AcmeID, ID: draft})

	refused := testhelper.SiteRefusal(t, deadNumber, http.StatusUnprocessableEntity)
	assert.Contains(t, refused.Detail.Value, "not a valid mobile number (error 21614)")
	suppressed := env.DB.Suppression.Query().Where(entsuppression.Destination("+14155550199")).ExistX(ctx)
	assert.False(t, suppressed, "a typed number is not suppressed")
	testhelper.SiteRefusal(t, refusedAccount, http.StatusUnprocessableEntity)
	assert.NoError(t, scheduled, "the Integration is not held by a Test send")
}

// A save refuses a text longer than Twilio sends as written, as an SMS step's does: 1,600
// characters in GSM-7, 700 in UCS-2.
func TestSiteSMSBroadcastSaveRefusesATextOverTheLengthLimit(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	draft := siteapi.SiteBroadcastsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: idStr(fixtures.BroadcastSmsDraftID)}

	_, created := c.SiteBroadcastsCreate(ctx, &siteapi.CreateBroadcastInput{Name: "Long", Content: testhelper.SiteSMS(strings.Repeat("a", 1601)), SegmentId: siteapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID)},
		siteapi.SiteBroadcastsCreateParams{WorkspaceId: fixtures.AcmeID})
	_, fits := c.SiteBroadcastsUpdate(ctx, &siteapi.UpdateBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, int64(draft.ID))), Content: testhelper.SiteSMSEdit(strings.Repeat("я", 700))}, draft)
	_, edited := c.SiteBroadcastsUpdate(ctx, &siteapi.UpdateBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, int64(draft.ID))), Content: testhelper.SiteSMSEdit(strings.Repeat("я", 701))}, draft)

	refused := testhelper.SiteRefusal(t, created, http.StatusUnprocessableEntity)
	assert.Contains(t, refused.Detail.Value, "1601 characters in GSM-7")
	require.NoError(t, fits, "700 UCS-2 characters, eleven segments, go")
	testhelper.SiteRefusal(t, edited, http.StatusUnprocessableEntity, "701 UCS-2 characters are too long")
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
	untracked := testhelper.SiteSMS(text)
	untracked.OneOf.SmsBroadcastContentInput.LinkTracking = siteapi.NewOptBool(false)
	_, err = c.SiteBroadcastsUpdate(ctx, &siteapi.UpdateBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, int64(b.ID))), Content: siteapi.NewOptBroadcastContentInput(untracked)},
		siteapi.SiteBroadcastsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: b.ID})

	acme, found := lo.Find(spaces, func(w siteapi.SiteWorkspaceResource) bool { return w.ID == fixtures.AcmeID })
	require.True(t, found)
	assert.EqualValues(t, linkLength, acme.ShortLinkLength)
	assert.Equal(t, siteapi.SiteSmsLengthLimit{Gsm7: 1600, Ucs2: 700}, acme.SmsMaxLength, "Twilio's limit, for the counter")
	assert.Greater(t, linkLength, 22, "longer than https://x/c/ and a token of ten")
	content := testhelper.SiteSMSOf(b)
	assert.True(t, content.LinkTracking, "tracking is on by default")
	refused := testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, refused.Detail.Value, "1622 characters in GSM-7", "as written")
}

func TestSiteSMSBroadcastScheduleRefusesABlankText(t *testing.T) {
	env := testhelper.Setup(t)
	env.AcmeTwilio(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	schedule := func(id int64) error {
		_, err := c.SiteBroadcastsSchedule(t.Context(), &siteapi.ScheduleBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, int64(idStr(id)))), ScheduledAt: siteapi.Timestamp(time.Now().Add(time.Hour))},
			siteapi.SiteBroadcastsScheduleParams{WorkspaceId: fixtures.AcmeID, ID: idStr(id)})
		return err
	}

	blank := schedule(fixtures.BroadcastSmsBlankDraftID)
	testhelper.SiteRefusal(t, blank, http.StatusUnprocessableEntity)
	written := schedule(fixtures.BroadcastSmsDraftID)
	assert.NoError(t, written)
}

func TestSiteBroadcastListFiltersSMSBroadcasts(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	res, err := c.SiteBroadcastsList(t.Context(), siteapi.SiteBroadcastsListParams{
		WorkspaceId: fixtures.AcmeID, Channel: siteapi.NewOptBroadcastChannel(siteapi.BroadcastChannelSMS),
	})

	require.NoError(t, err)
	list := res
	ids := lo.Map(list.Items, func(b siteapi.SiteBroadcastResource, _ int) siteapi.EntityId { return b.ID })
	assert.ElementsMatch(t, []siteapi.EntityId{idStr(fixtures.BroadcastSmsDraftID), idStr(fixtures.BroadcastSmsBlankDraftID), idStr(fixtures.BroadcastSmsSentID)}, ids)
}
