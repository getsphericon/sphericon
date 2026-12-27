package jobs_test

import (
	"net/http"
	"regexp"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/trackedlink"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Clicks in SMS (ADR 0083): every link of a sent text is a short link on the Tracking domain or the
// Instance's host, unless the message turns link tracking off, and following one records
// message.clicked before it redirects. A Test send shows the same form.

const (
	smsOffer = "https://shop.test/offer?a=1&b=2"
	smsCart  = "https://shop.test/cart"
	// whatsAppUA is WhatsApp fetching a link for its preview; iMessageUA is iMessage's preview.
	whatsAppUA = "WhatsApp/2.23.20.0 A"
	iMessageUA = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_11_1) AppleWebKit/601.2.4 (KHTML, like Gecko) Version/9.0.1 Safari/601.2.4 facebookexternalhit/1.1 Facebot Twitterbot/1.0"
)

// smsShortLink is a short tracked link inside a text: its `/c/<token>` path is the submatch.
var smsShortLink = regexp.MustCompile(`https?://[^/\s]+(/c/[A-Za-z0-9_-]{11})\b`)

// smsShortPaths are the `/c/<token>` paths of the links of the only text the Provider got.
func smsShortPaths(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	sent := env.SMS.Texts()
	require.NotEmpty(t, sent, "the Provider got a text")
	sids := lo.Map(sent, func(m testhelper.Text, _ int) string { return m.ID })
	require.Equal(t, []string{sent[0].ID}, sids, "the Provider got only one text")
	links := smsShortLink.FindAllStringSubmatch(sent[0].Body, -1)
	paths := make([]string, 0, len(links))
	for _, m := range links {
		paths = append(paths, m[1])
	}
	return paths
}

// trackedLinksOf are the tracked links of the Outbound messages the predicate selects, oldest first.
func trackedLinksOf(t *testing.T, env *testhelper.TestEnv, messages predicate.OutboundMessage) []*ent.TrackedLink {
	t.Helper()
	return env.Unscoped.TrackedLink.Query().Where(trackedlink.HasOutboundMessageWith(messages)).Order(trackedlink.ByID()).AllX(t.Context())
}

// shortPathsOf are the `/c/<token>` paths of the links, in their order.
func shortPathsOf(links []*ent.TrackedLink) []string {
	return lo.Map(links, func(link *ent.TrackedLink, _ int) string { return "/c/" + link.Token })
}

// destinationsOf are the URLs the links stand for, in their order.
func destinationsOf(links []*ent.TrackedLink) []string {
	return lo.Map(links, func(link *ent.TrackedLink, _ int) string { return link.URL })
}

// textRecipients are the numbers of the texts the Provider got, in their order.
func textRecipients(env *testhelper.TestEnv) []string {
	return lo.Map(env.SMS.Texts(), func(m testhelper.Text, _ int) string { return m.To })
}

// Lacuna's draft "Sale: <offer> or your cart <cart>. Stop: <unsubscribe link>" goes to Textham, whose
// one number that can be texted is Bea's.
func TestAnSMSBroadcastsLinksGoOutAsShortTrackedLinksAndAPersonsClickIsRecorded(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := int64(fixtures.BroadcastLacunaSmsLinksID)

	// test writes: the send is the operation under test: it must put short tracked links in place of the written ones and keep the opt-out link, which the test asserts on the text before following the links and asserting the clicks recorded
	sendErr := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), id)

	require.NoError(t, sendErr)
	sent := env.SMS.Texts()
	body := sent[0].Body
	assert.NotContains(t, body, "shop.test", "no link goes out as written")
	assert.Contains(t, body, "/e/u/", "the opt-out link goes straight to the unsubscribe page")
	paths := smsShortPaths(t, env)
	tracked := trackedLinksOf(t, env, outboundmessage.BroadcastID(id))
	trackedPaths := shortPathsOf(tracked)
	require.Equal(t, trackedPaths, paths)
	trackedURLs := destinationsOf(tracked)
	require.Equal(t, []string{smsOffer, smsCart}, trackedURLs)
	assert.NotEqual(t, paths[0], paths[1])
	linkLength, err := testhelper.Module[*outboundmessages.Module](env).ShortLinkLength(ctx, env.DB.Scoped(fixtures.LacunaID))
	require.NoError(t, err)
	links := smsShortLink.FindAllString(body, -1)
	lengths := lo.Map(links, func(link string, _ int) int { return len(link) })
	assert.Equal(t, []int{linkLength, linkLength}, lengths, "the counter's length is the length that goes out")
	assert.Regexp(t, `^Sale: https?://\S+/c/\S{11} or your cart https?://\S+/c/\S{11}\. Stop: `, body,
		"the punctuation after a link stays text")
	clicked := func() bool {
		return env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastID(id)).OnlyX(ctx).ClickedAt != nil
	}

	for _, preview := range []string{whatsAppUA, iMessageUA} {
		resp := follow(t, env, paths[0], preview)
		assert.Equal(t, http.StatusFound, resp.Code, "a preview fetch is redirected like anyone")
		assert.Equal(t, smsOffer, resp.Header().Get("Location"))
	}
	clickedAfterPreviews := clicked()
	assert.False(t, clickedAfterPreviews, "a preview fetch sets no rollup")

	resp := follow(t, env, paths[1], browserUA)

	assert.Equal(t, http.StatusFound, resp.Code)
	assert.Equal(t, smsCart, resp.Header().Get("Location"))
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	clickedAfterClick := clicked()
	assert.True(t, clickedAfterClick, "a person's click sets the recipient's rollup")
	report, err := testhelper.Module[*broadcasts.Views](env).Report(ctx, env.DB.Scoped(fixtures.LacunaID), id)
	require.NoError(t, err)
	assert.Equal(t, 1, report.Clicked, "the SMS report shows clicked")
	clicks := testhelper.Queued[*sendingevents.MessageClick](t, env, systemevent.MessageClicked)
	clickedURLs := lo.Map(clicks, func(c *sendingevents.MessageClick, _ int) string { return c.URL })
	require.Equal(t, []string{smsOffer, smsOffer, smsCart}, clickedURLs)
	assert.True(t, clicks[0].Machine)
	assert.True(t, clicks[1].Machine)
	human := clicks[2]
	assert.False(t, human.Machine)
	assert.Equal(t, id, human.BroadcastID)
	assert.EqualValues(t, fixtures.ContactLacunaBeaID, human.ContactID)
	assert.Equal(t, smsCart, human.URL)
	assert.Equal(t, fixtures.ContactLacunaBeaPhone, human.Destination, "the click names the number the message went to")
}

// Lacuna's untracked draft "Sale: <offer> or <cart>" goes to Textham, whose one number that can be
// texted is Bea's.
func TestAnSMSBroadcastWithLinkTrackingOffGoesOutAsWritten(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.BroadcastLacunaSmsUntrackedID)

	// test writes: the send of the untracked draft is the operation under test: its links must go out as written
	sendErr := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), id)

	require.NoError(t, sendErr)
	recipients := textRecipients(env)
	require.Equal(t, []string{fixtures.ContactLacunaBeaPhone}, recipients)
	sent := env.SMS.Texts()
	assert.Equal(t, "Sale: "+smsOffer+" or "+smsCart, sent[0].Body)
	tracked := trackedLinksOf(t, env, outboundmessage.BroadcastID(id))
	assert.Empty(t, tracked, "no short link was made")
}

// The Test send of Lacuna's untracked draft keeps its links as written, as the send does.
func TestATestSendOfAnSMSBroadcastWithLinkTrackingOffGoesOutAsWritten(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.BroadcastLacunaSmsUntrackedID)
	stored := env.Unscoped.Broadcast.GetX(t.Context(), id)
	content := env.VariantOf(t.Context(), id)
	b := outboundmessages.BroadcastTest{Content: outboundmessages.SMSContent{Text: lo.FromPtr(content.Text), NoLinkTracking: !content.LinkTracking}, IntegrationID: stored.IntegrationID}

	// test writes: the test send is the operation under test: its links must go out as written
	err := testhelper.Module[*outboundmessages.Module](env).SendSMSBroadcastTest(t.Context(), env.DB.Scoped(fixtures.LacunaID), b, outboundmessages.SMSTestAddress{Phone: "+14155550199"})

	require.NoError(t, err)
	bodies := lo.Map(env.SMS.Texts(), func(m testhelper.Text, _ int) string { return m.Body })
	assert.Equal(t, []string{"Sale: " + smsOffer + " or " + smsCart}, bodies)
}

// Lacuna's draft "Hi {{ first_name }}, see <offer>".
func TestATestSendOfAnSMSBroadcastShowsTheShortLinksAndTheirClicksRecordNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.LacunaID)
	id := int64(fixtures.BroadcastLacunaSmsOfferID)
	stored := env.Unscoped.Broadcast.GetX(ctx, id)
	content := env.VariantOf(ctx, id)
	b := outboundmessages.BroadcastTest{Content: outboundmessages.SMSContent{Text: lo.FromPtr(content.Text), NoLinkTracking: !content.LinkTracking}, IntegrationID: stored.IntegrationID}
	mod := testhelper.Module[*outboundmessages.Module](env)

	// test writes: the first test send is the operation under test: it must show the short links without recording any click
	err := mod.SendSMSBroadcastTest(ctx, s, b, outboundmessages.SMSTestAddress{Phone: "+14155550199"})
	require.NoError(t, err)
	// test writes: the second test send is the operation under test: it must repeat the first without recording a click either
	err = mod.SendSMSBroadcastTest(ctx, s, b, outboundmessages.SMSTestAddress{Phone: "+14155550199"})
	require.NoError(t, err)

	recipients := textRecipients(env)
	require.Equal(t, []string{"+14155550199", "+14155550199"}, recipients)
	sent := env.SMS.Texts()
	assert.Regexp(t, `^Hi Alex, see https?://\S+/c/\S{11}$`, sent[0].Body, "the same form a real send has")
	assert.Equal(t, sent[0].Body, sent[1].Body, "a later Test send reuses the link")
	path := smsShortLink.FindStringSubmatch(sent[0].Body)[1]
	resp := follow(t, env, path, browserUA)
	assert.Equal(t, http.StatusFound, resp.Code)
	assert.Equal(t, smsOffer, resp.Header().Get("Location"))
	smsClicked := env.QueuedMatching(t, systemevent.MessageClicked, nil)
	assert.Empty(t, smsClicked, "a Test send's click records nothing")
	messages := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastID(id)).IDsX(ctx)
	assert.Empty(t, messages, "a Test send records no message")
	unattached := env.Unscoped.TrackedLink.Query().Where(trackedlink.OutboundMessageIDIsNil()).AllX(ctx)
	unattachedPaths := shortPathsOf(unattached)
	assert.Equal(t, []string{path}, unattachedPaths)
}

// A person's click on an SMS step's link can start an Automation; a software fetch cannot.
func TestAnSMSStepsLinkClickRecordsTheAutomationAndTriggersAnother(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	sender := int64(fixtures.AutomationJobsSMSCartID)
	queueStep(t, env, fixtures.AutomationRunJobsSMSCartConfirmedID)
	runSteps(t, env)
	paths := smsShortPaths(t, env)
	tracked := trackedLinksOf(t, env, outboundmessage.AutomationRunID(fixtures.AutomationRunJobsSMSCartConfirmedID))
	trackedPaths := shortPathsOf(tracked)
	require.Equal(t, trackedPaths, paths)
	trackedURLs := destinationsOf(tracked)
	require.Equal(t, []string{smsCart}, trackedURLs)
	consume := func() []jobs.EvaluateTriggerArgs {
		return triggersOn(t, env, systemevent.MessageClicked)
	}

	follow(t, env, paths[0], whatsAppUA)
	previewTriggers := consume()
	assert.Empty(t, previewTriggers, "the preview fetch starts nothing")

	follow(t, env, paths[0], browserUA)
	triggers := consume()
	triggered := triggerContacts(triggers)
	require.Equal(t, []int64{fixtures.ContactTexterConfirmedID}, triggered)
	require.NoError(t, jobs.NewEvaluateTriggerWorker(env.Unscoped, testhelper.Module[*automations.StepExecution](env)).Work(ctx, job(triggers[0])))
	run, err := env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(fixtures.AutomationOnSmsClickedID), automationrun.ContactID(fixtures.ContactTexterConfirmedID)).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, systemevent.MessageClicked, *run.EventAction)
	assert.Equal(t, smsCart, run.EventProperties["url"])
	clicks := testhelper.Queued[*sendingevents.MessageClick](t, env, systemevent.MessageClicked)
	last := clicks[len(clicks)-1]
	assert.Equal(t, sender, last.AutomationID)
}

func TestAnSMSStepWithLinkTrackingOffSendsItsLinksAsWritten(t *testing.T) {
	env := testhelper.Setup(t)
	queueStep(t, env, fixtures.AutomationRunJobsSMSCartUntrackedConfirmedID)

	runSteps(t, env)

	recipients := textRecipients(env)
	require.Equal(t, []string{fixtures.ContactTexterConfirmedPhone}, recipients)
	sent := env.SMS.Texts()
	assert.Equal(t, "Your cart: "+smsCart, sent[0].Body)
}
