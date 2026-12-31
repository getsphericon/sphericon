package site_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	entsuppression "github.com/getsphericon/sphericon/ent/suppression"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An SMS Broadcast on the site API (ADR 0080), created, read, saved and test sent through SMS's own
// endpoints (ADR 0210): its content is a plain text, it goes to the confirmed numbers of its Segment
// through the Provider, its figures are SMS's, and its Test send goes to a number the author
// types. What every Channel shares (Send, Schedule, the list) stays on /broadcasts.

// textedNumbers is the numbers the texts went to.
func textedNumbers(texts []testhelper.Text) []string {
	return lo.Map(texts, func(text testhelper.Text, _ int) string { return text.To })
}

// Its links are tracked unless the author turns that off.
func TestSiteSMSBroadcastsCreate(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSMSBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewSMSBroadcastForm(gofakeit.New(1))
	form.Variants[0].Text = siteapi.NewOptString("Hi {{ first_name }}, 20% off today")

	created, err := john.SiteSMSBroadcastsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, form.Name, created.Name)
	assert.Equal(t, siteapi.NewNilEntityID(form.SegmentID.Value), created.SegmentID)
	assert.Equal(t, siteapi.NewNilEntityID(form.IntegrationID.Value), created.IntegrationID)
	assert.Equal(t, "Hi {{ first_name }}, 20% off today", created.Variants[0].Text)
	assert.True(t, created.Variants[0].LinkTracking)
	assert.Equal(t, siteapi.BroadcastSendStateDraft, created.SendState)
}

func TestSiteSMSBroadcastsUpdate(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSMSBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSmsDraftID)}
	form := fakeSMSBroadcastForm(gofakeit.New(1))
	form.Variants[0].LinkTracking = false

	updated, err := john.SiteSMSBroadcastsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, form.Name, updated.Name)
	assert.Equal(t, form.IntegrationID, updated.IntegrationID)
	assert.Equal(t, form.Variants[0].Text, updated.Variants[0].Text)
	assert.False(t, updated.Variants[0].LinkTracking)
}

func TestSiteSMSBroadcastsGet(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSMSBroadcastsGetParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSmsDraftID)}

	read, err := john.SiteSMSBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Name(fixtures.BroadcastSmsDraftName), read.Name)
	assert.Equal(t, "Hello", read.Variants[0].Text)
}

// Lacuna's Segment Textham holds Bea's confirmed number, Uma's without a Confirmation and Sal's
// suppressed one.
func TestSiteBroadcastsSendTextsTheConfirmedNumbersOfTheSegment(t *testing.T) {
	env := testhelper.Setup(t)
	lena := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.LacunaID), BroadcastID: eid(fixtures.BroadcastLacunaSmsGreetingID)}
	form := &siteapi.RevisionInput{Revision: 1}

	sent, err := lena.SiteBroadcastsSend(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateSending, sent.SendState)
	env.DeliverQueuedBroadcasts(t)
	texts := env.SMS.Texts()
	require.Equal(t, []string{fixtures.ContactLacunaBeaPhone}, textedNumbers(texts))
	assert.Equal(t, "Hi Bea & co, <sale> today", texts[0].Body)
}

// The figures of a Broadcast just sent: SMS reports deliveries, none yet.
func TestSiteSMSBroadcastsGetReportsItsFigures(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the sent Broadcast is the input of the read under test
	_, err := testhelper.Module[*broadcasts.Module](env).Send(t.Context(), env.DB.Scoped(fixtures.LacunaID), fixtures.BroadcastLacunaSmsGreetingID, 1)
	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)
	lena := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	params := siteapi.SiteSMSBroadcastsGetParams{WorkspaceID: eid(fixtures.LacunaID), BroadcastID: eid(fixtures.BroadcastLacunaSmsGreetingID)}

	read, err := lena.SiteSMSBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateSent, read.SendState)
	assert.Equal(t, int32(1), read.Stats.RecipientsTotal)
	assert.Equal(t, int32(1), read.Stats.SentCount)
	assert.Equal(t, int32(0), read.Stats.SkippedCount)
	assert.Equal(t, int32(0), read.Stats.FailedCount)
	assert.Equal(t, int32(0), read.Stats.PendingCount)
	assert.Equal(t, int32(0), read.Stats.DeliveredCount)
	assert.Equal(t, int32(0), read.Stats.UndeliveredCount)
}

// An archived SMS Broadcast keeps its report, so SMS's read finds it.
func TestSiteSMSBroadcastsGetFindsAnArchivedBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the archived SMS Broadcast is the input of the read under test
	_, err := testhelper.Module[*broadcasts.Module](env).Archive(t.Context(), env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastSmsSentID)
	require.NoError(t, err)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSMSBroadcastsGetParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSmsSentID)}

	read, err := john.SiteSMSBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, read.ArchivedAt.Null)
	assert.Equal(t, siteapi.BroadcastSendStateSent, read.SendState)
}

// notSMSBroadcasts are Acme's drafts of other Channels, which SMS's endpoints do not find (ADR 0210).
var notSMSBroadcasts = map[string]int64{"email": fixtures.BroadcastDraftID, "Telegram": fixtures.BroadcastTelegramDraftID}

func TestSiteSMSBroadcastsGetDoesNotFindAnotherChannelsBroadcast(t *testing.T) {
	for name, id := range notSMSBroadcasts {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteSMSBroadcastsGetParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(id)}

			_, err := john.SiteSMSBroadcastsGet(t.Context(), params)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
		})
	}
}

func TestSiteSMSBroadcastsUpdateDoesNotFindAnotherChannelsBroadcast(t *testing.T) {
	for name, id := range notSMSBroadcasts {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteSMSBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(id)}
			form := fakeSMSBroadcastForm(gofakeit.New(1))
			form.Name = "forged"

			_, err := john.SiteSMSBroadcastsUpdate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			assert.Empty(t, env.Unscoped.Broadcast.Query().Where(broadcast.Name("forged")).IDsX(t.Context()))
		})
	}
}

func TestSiteSMSBroadcastsTestSendDoesNotFindAnotherChannelsBroadcast(t *testing.T) {
	for name, id := range notSMSBroadcasts {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteSMSBroadcastsTestSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(id)}
			form := &siteapi.SiteTestSendSMSBroadcastInput{Phone: "+14155550199"}

			err := john.SiteSMSBroadcastsTestSend(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			assert.Empty(t, env.SMS.Texts())
			assert.Empty(t, env.CustomerMail.Messages())
		})
	}
}

// A Workspace with no SMS Integration has no SMS Broadcast to start: Globex has none.
func TestSiteSMSBroadcastsCreateRefusesAWorkspaceWithoutAnSMSIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteSMSBroadcastsCreateParams{WorkspaceID: eid(fixtures.GlobexID)}
	form := fakeNewSMSBroadcastForm(gofakeit.New(1))
	form.SegmentID = siteapi.NewOptEntityID(eid(fixtures.SegmentGlobexID))
	form.IntegrationID = siteapi.OptNilEntityID{}

	_, err := jane.SiteSMSBroadcastsCreate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refused), "no sender of this channel")
}

// Lacuna's draft "Hi {{ first_name }}, stop: {{ unsubscribe_url }}" goes to the typed number, in E.164,
// with sample merge data and no unsubscribe link. It leaves no Outbound message, so it asks for no
// delivery report: there is no message for one to land on.
func TestSiteSMSBroadcastsTestSend(t *testing.T) {
	env := testhelper.Setup(t)
	lena := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	params := siteapi.SiteSMSBroadcastsTestSendParams{WorkspaceID: eid(fixtures.LacunaID), BroadcastID: eid(fixtures.BroadcastLacunaSmsStopID)}
	form := &siteapi.SiteTestSendSMSBroadcastInput{Phone: "+1 (415) 555-0199"}

	err := lena.SiteSMSBroadcastsTestSend(t.Context(), form, params)

	require.NoError(t, err)
	texts := env.SMS.Texts()
	require.Equal(t, []string{"+14155550199"}, textedNumbers(texts))
	assert.Equal(t, testhelper.SMSNumber, texts[0].From)
	assert.Equal(t, "Hi Alex, stop: ", texts[0].Body)
	assert.Empty(t, texts[0].HookURL)
	messages := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.Or(
		outboundmessage.BroadcastID(fixtures.BroadcastLacunaSmsStopID), outboundmessage.Destination("+14155550199"),
	)).IDsX(t.Context())
	assert.Empty(t, messages)
}

func TestSiteSMSBroadcastsTestSendRefusesANumberWithoutItsCountryCode(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSMSBroadcastsTestSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSmsDraftID)}
	form := &siteapi.SiteTestSendSMSBroadcastInput{Phone: "415 555 0199"}

	err := john.SiteSMSBroadcastsTestSend(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"phone"}, lo.Keys(refused.Fields))
	assert.Empty(t, env.SMS.Texts())
}

// The Provider's refusal of a Test send is the author's to read: a typed number that reaches no
// handset is no Contact's and is not suppressed.
func TestSiteSMSBroadcastsTestSendToADeadNumberSuppressesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	env.SMS.RefuseNext(integrationv1.FailureKind_FAILURE_KIND_DEAD_NUMBER, 21614)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSMSBroadcastsTestSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSmsDraftID)}
	form := &siteapi.SiteTestSendSMSBroadcastInput{Phone: "+14155550199"}

	err := john.SiteSMSBroadcastsTestSend(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refused), "not a valid mobile number (error 21614)")
	assert.Empty(t, env.Unscoped.Suppression.Query().Where(entsuppression.Destination("+14155550199")).IDsX(t.Context()))
}

func TestSiteSMSBroadcastsTestSendIsRefusedWhenTheProviderRefusesTheAccount(t *testing.T) {
	env := testhelper.Setup(t)
	env.SMS.RefuseNext(integrationv1.FailureKind_FAILURE_KIND_AUTHENTICATION, 20005)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSMSBroadcastsTestSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSmsDraftID)}
	form := &siteapi.SiteTestSendSMSBroadcastInput{Phone: "+14155550199"}

	err := john.SiteSMSBroadcastsTestSend(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// The refusal of the account holds nothing: the Broadcast is still scheduled through the Integration.
func TestSiteBroadcastsScheduleAfterATestSendTheProviderRefusedTheAccountOf(t *testing.T) {
	env := testhelper.Setup(t)
	env.SMS.RefuseNext(integrationv1.FailureKind_FAILURE_KIND_AUTHENTICATION, 20005)
	// test writes: the refused Test send is the input of the schedule under test
	refused := testhelper.Module[*broadcasts.Module](env).SendSMSTest(t.Context(), env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastSmsDraftID, outboundmessages.SMSTestAddress{Phone: "+14155550199"})
	require.ErrorIs(t, refused, outboundmessages.ErrTestRefused)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSmsDraftID)}
	form := &siteapi.SiteScheduleBroadcastInput{Revision: 1, Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))}

	scheduled, err := john.SiteBroadcastsSchedule(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateScheduled, scheduled.SendState)
}

// A Test send of a Workspace on a Staff hold is refused with the hold's reason, and no text goes out.
func TestSiteSMSBroadcastsTestSendRefusesAHeldWorkspace(t *testing.T) {
	env, _ := testhelper.SetupInStaffHoldWindow(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSMSBroadcastsTestSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSmsDraftID)}
	form := &siteapi.SiteTestSendSMSBroadcastInput{Phone: "+14155550199"}

	err := john.SiteSMSBroadcastsTestSend(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refused), "the message was not sent")
	assert.Empty(t, env.SMS.Texts())
}

// A save takes a text as long as a Provider sends as written, as an SMS step's does: 1,600 characters
// in GSM-7, 700 in UCS-2.
func TestSiteSMSBroadcastsUpdateTakesATextAtTheLengthLimit(t *testing.T) {
	for name, text := range map[string]string{"GSM-7": strings.Repeat("a", 1600), "UCS-2": strings.Repeat("☃", 700)} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteSMSBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSmsDraftID)}
			form := fakeSMSBroadcastForm(gofakeit.New(1))
			form.Variants[0].Text = text

			updated, err := john.SiteSMSBroadcastsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, text, updated.Variants[0].Text)
		})
	}
}

// overlongTexts are texts one character over the limit, by what the refusal says of them.
var overlongTexts = map[string]string{
	"1601 characters in GSM-7": strings.Repeat("a", 1601),
	"701 characters in UCS-2":  strings.Repeat("☃", 701),
}

func TestSiteSMSBroadcastsUpdateRefusesATextOverTheLengthLimit(t *testing.T) {
	for reason, text := range overlongTexts {
		t.Run(reason, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteSMSBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSmsDraftID)}
			form := fakeSMSBroadcastForm(gofakeit.New(1))
			form.Variants[0].Text = text

			_, err := john.SiteSMSBroadcastsUpdate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, testhelper.SiteMessage(refused), reason)
		})
	}
}

func TestSiteSMSBroadcastsCreateRefusesATextOverTheLengthLimit(t *testing.T) {
	for reason, text := range overlongTexts {
		t.Run(reason, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteSMSBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewSMSBroadcastForm(gofakeit.New(1))
			form.Variants[0].Text = siteapi.NewOptString(text)

			_, err := john.SiteSMSBroadcastsCreate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, testhelper.SiteMessage(refused), reason)
		})
	}
}

// longLinkText is 1,622 characters as written, and under the limit of 1,600 once its link is counted as
// a short link.
var longLinkText = strings.Repeat("a", 1400) + " https://shop.example/" + strings.Repeat("p", 200)

// The length limit counts each link of a tracked text as the Workspace's short link (ADR 0083).
func TestSiteSMSBroadcastsUpdateCountsATrackedLinkAsAShortLink(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSMSBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSmsDraftID)}
	form := fakeSMSBroadcastForm(gofakeit.New(1))
	form.Variants[0].Text = longLinkText

	updated, err := john.SiteSMSBroadcastsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, longLinkText, updated.Variants[0].Text)
}

// Once tracking is off, the link goes out, and is counted, as written.
func TestSiteSMSBroadcastsUpdateCountsAnUntrackedLinkAsWritten(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSMSBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSmsDraftID)}
	form := fakeSMSBroadcastForm(gofakeit.New(1))
	form.Variants[0].Text = longLinkText
	form.Variants[0].LinkTracking = false

	_, err := john.SiteSMSBroadcastsUpdate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refused), "1622 characters in GSM-7")
}

// The Workspace names the limit and the length of its short link, which the editor's counter counts by.
func TestSiteWorkspacesListNamesWhatTheSMSCounterCountsBy(t *testing.T) {
	env := testhelper.Setup(t)
	linkLength, err := testhelper.Module[*outboundmessages.Module](env).ShortLinkLength(t.Context(), env.DB.Scoped(fixtures.AcmeID))
	require.NoError(t, err)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	workspaces, err := john.SiteWorkspacesList(t.Context())

	require.NoError(t, err)
	byID := lo.KeyBy(workspaces, func(w siteapi.SiteWorkspaceResource) siteapi.EntityID { return w.ID })
	assert.Equal(t, siteapi.SiteSMSLengthLimit{Gsm7: 1600, Ucs2: 700}, byID[eid(fixtures.AcmeID)].SMSMaxLength)
	assert.Equal(t, linkLength, int(byID[eid(fixtures.AcmeID)].ShortLinkLength))
	assert.Greater(t, linkLength, 22, "longer than https://x/c/ and a token of ten")
}

func TestSiteBroadcastsScheduleAnSMSBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSmsDraftID)}
	form := &siteapi.SiteScheduleBroadcastInput{Revision: 1, Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))}

	scheduled, err := john.SiteBroadcastsSchedule(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateScheduled, scheduled.SendState)
}

func TestSiteBroadcastsScheduleRefusesABlankSMSText(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSmsBlankDraftID)}
	form := &siteapi.SiteScheduleBroadcastInput{Revision: 1, Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))}

	_, err := john.SiteBroadcastsSchedule(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refused), "the text is empty")
}

func TestSiteBroadcastsListFiltersSMSBroadcasts(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsListParams{WorkspaceID: eid(fixtures.AcmeID), Channel: []siteapi.BroadcastChannel{siteapi.BroadcastChannelSMS}}

	list, err := john.SiteBroadcastsList(t.Context(), params)

	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{fixtures.BroadcastSmsDraftID, fixtures.BroadcastSmsBlankDraftID, fixtures.BroadcastSmsSentID}, broadcastIDs(list.Items))
}
