package external_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/ent/broadcastrecipient"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/libs/whatsapp"
)

// springSaleContent is a full set of values for marketingTemplate.
func springSaleContent() externalapi.WhatsAppContent {
	return externalapi.WhatsAppContent{
		TemplateName: "spring_sale", TemplateLanguage: "en_US",
		Body: []externalapi.WhatsAppVariable{{Placeholder: "1", Value: "{{ first_name | default: 'there' }}"}},
	}
}

// marketingRecipients are the numbers the marketing messages Meta took went to, in their order.
func (e whatsAppEnv) marketingRecipients(t *testing.T) []string {
	t.Helper()
	return lo.Map(e.marketingSends(), func(s marketingSend, _ int) string {
		var body struct {
			To string `json:"to"`
		}
		require.NoError(t, json.Unmarshal([]byte(s.body), &body))
		return body.To
	})
}

// chatConfirmed are the numbers of Chatline's confirmed contacts, whom a Broadcast to all reaches.
func chatConfirmed() []string {
	return []string{fixtures.ContactChatlineTessPhone, fixtures.ContactChatlineDanaPhone, fixtures.ContactChatlineFrankPhone}
}

// deliverBroadcast sends the fixture draft now and works its jobs.
func (e whatsAppEnv) deliverBroadcast(t *testing.T, id int64) {
	t.Helper()
	// test writes: the delivery is the write under test.
	err := e.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](e.TestEnv), id)
	require.NoError(t, err)
}

// outcomesOf are how the Broadcast's messages ended: the state and, of a skipped one, its reason.
func (e whatsAppEnv) outcomesOf(t *testing.T, id int64) []string {
	t.Helper()
	rows := e.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastID(id)).AllX(t.Context())
	return lo.Map(rows, func(m *ent.OutboundMessage, _ int) string {
		return strings.TrimSpace(fmt.Sprintf("%s %s", m.DeliveryState, lo.FromPtr(m.SkippedReason)))
	})
}

// The all-contacts segment holds contacts with a phone and no WhatsApp Confirmation: only the
// confirmed numbers are frozen and sent to.
func TestAWhatsAppBroadcastSendsOnlyToConfirmedNumbers(t *testing.T) {
	env := chatline(t)
	env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"))

	env.deliverBroadcast(t, fixtures.BroadcastChatlineDraftID)

	recipients := env.marketingRecipients(t)
	outcomes := env.outcomesOf(t, fixtures.BroadcastChatlineDraftID)
	assert.ElementsMatch(t, chatConfirmed(), recipients)
	assert.Equal(t, []string{"sent", "sent", "sent"}, outcomes)
}

// executionModes are the two ways a Provider request is carried out.
func executionModes() map[string][]testhelper.Option {
	return map[string][]testhelper.Option{"embedded": nil, "remote": {testhelper.RemoteProviderExecution()}}
}

// Meta's answers of a marketing message: a person who stopped marketing (131050) is Skipped and opted
// out, the portfolio's per-person limit (131049) fails the one message, with neither an opt-out nor a
// retry, and an answer that never comes leaves it Unconfirmed.
func TestAWhatsAppBroadcastRecordsWhatMetaAnswers(t *testing.T) {
	for mode, opts := range executionModes() {
		t.Run(mode, func(t *testing.T) {
			for name, tc := range map[string]struct {
				refuses []int
				breaks  []string
				outcome string
				stopped []string
			}{
				"sent":              {outcome: "sent"},
				"marketing stopped": {refuses: []int{131050}, outcome: "skipped unsubscribed_everything", stopped: chatConfirmed()},
				"portfolio limit":   {refuses: []int{131049}, outcome: "failed"},
				"lost response":     {breaks: []string{chatFirstNumber}, outcome: "unconfirmed"},
			} {
				t.Run(name, func(t *testing.T) {
					env := chatline(t, opts...)
					env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"))
					lo.ForEach(tc.refuses, func(code, _ int) { env.Meta.Refuse(chatFirstNumber, code) })
					lo.ForEach(tc.breaks, func(number string, _ int) { env.Meta.Break(number) })

					env.deliverBroadcast(t, fixtures.BroadcastChatlineDraftID)

					env.PerformEnqueuedJobs(t)
					recipients := env.marketingRecipients(t)
					outcomes := env.outcomesOf(t, fixtures.BroadcastChatlineDraftID)
					stopped := lo.Map(env.QueuedMatching(t, systemevent.WhatsappUnsubscribed, map[string]any{"via": "refused_send", "scope": "everything"}),
						func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["phone"]) })
					assert.ElementsMatch(t, chatConfirmed(), recipients, "no message is sent again")
					assert.Equal(t, []string{tc.outcome, tc.outcome, tc.outcome}, outcomes)
					assert.ElementsMatch(t, tc.stopped, stopped)
				})
			}
		})
	}
}

// Schedule refuses a template that could not be sent, and leaves the Broadcast a draft.
func TestScheduleRefusesAWhatsAppTemplateThatCannotBeSent(t *testing.T) {
	for name, tc := range map[string]struct {
		broadcast int64
		says      string
	}{
		"missing":       {fixtures.BroadcastChatlineGoneDraftID, "not in the WhatsApp account"},
		"not approved":  {fixtures.BroadcastChatlinePausedDraftID, "has not approved"},
		"not marketing": {fixtures.BroadcastChatlineUtilityDraftID, "marketing category"},
		"unmapped":      {fixtures.BroadcastChatlineUnmappedDraftID, "do not match the template"},
		"not chosen":    {fixtures.BroadcastChatlineUnchosenDraftID, "pick the template"},
		"stale URL":     {fixtures.BroadcastChatlineStaleDraftID, "do not match the template"},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)
			paused, utility := marketingTemplate("paused_sale"), marketingTemplate("receipt")
			paused.Status = whatsapp.StatusPaused
			utility.Category = whatsapp.CategoryUtility
			// The content holds the button's URL as the template had it when it was picked.
			moved := marketingTemplate("moved_sale")
			moved.Components = append(moved.Components, whatsapp.Component{
				Type: whatsapp.ComponentButtons, Buttons: []whatsapp.Button{{Type: whatsapp.ButtonURL, Text: "Shop", URL: "https://shop.example.com/new/{{1}}"}},
			})
			env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"), paused, utility, moved)

			// test writes: the schedule is the write under test: it is refused.
			_, err := env.c.WhatsappBroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))},
				externalapi.WhatsappBroadcastsScheduleParams{IfMatch: testhelper.ETag(1), BroadcastID: testhelper.EID[externalapi.EntityID](tc.broadcast)})

			problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, fmt.Sprintf("%+v", problem), tc.says)
			kept := env.Unscoped.Broadcast.GetX(t.Context(), tc.broadcast)
			assert.Equal(t, "draft 1", fmt.Sprintf("%s %d", kept.SendState, kept.Revision))
			assert.Nil(t, kept.ScheduledAt)
		})
	}
}

// A button on the Tracking host takes no unsubscribe link after its address: Schedule refuses it.
//
// request sequence: the button's URL holds the test Instance's tracking origin, which no fixture can
// name, so the draft is saved first.
func TestScheduleRefusesAnUnsubscribeLinkOnATrackingHostButton(t *testing.T) {
	env := chatline(t)
	clicks := env.trackingBase() + "c/{{1}}"
	tracked := marketingTemplate("tracked_sale")
	tracked.Components = append(tracked.Components, whatsapp.Component{
		Type: whatsapp.ComponentButtons, Buttons: []whatsapp.Button{{Type: whatsapp.ButtonURL, Text: "Stop", URL: clicks}},
	})
	env.Meta.SetTemplates("2000000001", tracked)
	broken := springSaleContent()
	broken.TemplateName = "tracked_sale"
	broken.Buttons = []externalapi.WhatsAppButtonValue{{Index: 0, URL: clicks, Suffix: "{{ unsubscribe_url }}"}}
	// test writes: the draft whose button holds the tracking origin
	made, err := env.c.WhatsappBroadcastsCreate(t.Context(), &externalapi.CreateWhatsAppBroadcastInput{
		Name:          "Spring sale",
		IntegrationID: externalapi.NewOptNilEntityID(env.first),
		SegmentID:     externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsChatlineID)),
		Variants: []externalapi.WhatsAppBroadcastVariantInput{{
			Channel: externalapi.WhatsAppBroadcastVariantInputChannelWhatsapp, Content: externalapi.NewOptWhatsAppContent(broken),
		}},
	}, externalapi.WhatsappBroadcastsCreateParams{})
	require.NoError(t, err)

	// test writes: the schedule is the write under test: it is refused.
	_, err = env.c.WhatsappBroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))},
		externalapi.WhatsappBroadcastsScheduleParams{IfMatch: testhelper.ETag(1), BroadcastID: made.Response.ID})

	problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, fmt.Sprintf("%+v", problem), "cannot go into this button")
	id, err := strconv.ParseInt(string(made.Response.ID), 10, 64)
	require.NoError(t, err)
	kept := env.Unscoped.Broadcast.GetX(t.Context(), id)
	assert.Equal(t, "draft 1", fmt.Sprintf("%s %d", kept.SendState, kept.Revision))
	assert.Nil(t, kept.ScheduledAt)
}

// A Broadcast whose time comes outside the Sending window sends nothing then: its Recipients stay
// pending, to be queued again when the window opens (ADR 0398).
func TestAWhatsAppBroadcastWaitsForItsSendingWindow(t *testing.T) {
	// The recipient's number is in San Francisco.
	zone, err := time.LoadLocation("America/Los_Angeles")
	require.NoError(t, err)
	for hour, want := range map[int]struct {
		sentTo  []string
		pending []int64
	}{3: {[]string{}, []int64{fixtures.ContactNightfallTessID}}, 9: {[]string{fixtures.ContactNightfallTessPhone}, []int64{}}} {
		t.Run(fmt.Sprintf("at %d:00", hour), func(t *testing.T) {
			// A week after the message the fixtures counted against Nightfall's Frequency cap.
			now := time.Date(2026, 3, 18, hour, 0, 0, 0, zone)
			env := chatline(t, testhelper.WithClock(func() time.Time { return now }))
			env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"))

			env.deliverBroadcast(t, fixtures.BroadcastNightfallDraftID)

			recipients := env.marketingRecipients(t)
			waiting := env.Unscoped.BroadcastRecipient.Query().
				Where(broadcastrecipient.BroadcastID(fixtures.BroadcastNightfallDraftID), broadcasts.Pending()).AllX(t.Context())
			pending := lo.Map(waiting, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ContactID })
			assert.ElementsMatch(t, want.sentTo, recipients)
			assert.ElementsMatch(t, want.pending, pending)
		})
	}
}

// Nightfall allows a person one marketing WhatsApp a day, and counted one to Tess an hour ago.
func TestAWhatsAppBroadcastSkipsANumberOverItsFrequencyCap(t *testing.T) {
	now := time.Date(2026, 3, 11, 20, 0, 0, 0, time.UTC)
	env := chatline(t, testhelper.WithClock(func() time.Time { return now }))
	env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"))

	env.deliverBroadcast(t, fixtures.BroadcastNightfallDraftID)

	outcomes := env.outcomesOf(t, fixtures.BroadcastNightfallDraftID)
	sends := env.marketingSends()
	assert.Equal(t, []string{"skipped frequency_cap"}, outcomes)
	assert.Empty(t, sends)
}

// The plan times the estimate of each Broadcast's end by its own number's throughput: standard is 80 a
// second, high 1,000.
func TestTwoWhatsAppNumbersAreEachPacedByTheirOwnThroughput(t *testing.T) {
	for name, tc := range map[string]struct {
		broadcast int64
		step      time.Duration
	}{
		"standard": {fixtures.BroadcastChatlineDraftID, time.Second / 80},
		"high":     {fixtures.BroadcastChatlineSecondNumberDraftID, time.Second / 1000},
	} {
		t.Run(name, func(t *testing.T) {
			now := time.Date(2026, 3, 11, 20, 0, 0, 0, time.UTC)
			env := chatline(t, testhelper.WithClock(func() time.Time { return now }))
			env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"))
			// test writes: the Send whose plan is under test.
			_, err := testhelper.Module[*broadcasts.Module](env.TestEnv).Send(t.Context(), scoped.New(env.DB, fixtures.ChatlineID), tc.broadcast, 1)
			require.NoError(t, err)

			env.PlanQueuedBroadcastsThrough(t, testhelper.Module[*outboundmessages.Module](env.TestEnv))

			// The last of the three sends is expected two of the number's steps after the first.
			last := env.Unscoped.Broadcast.GetX(t.Context(), tc.broadcast).LastScheduledAt
			require.NotNil(t, last)
			assert.WithinDuration(t, now.Add(2*tc.step), *last, tc.step/10)
		})
	}
}

// `{{ unsubscribe_url }}` reaches Meta whole in a body variable and as the rest of a URL button's
// address, as the link of the Broadcast's number.
func TestAWhatsAppBroadcastSendsItsUnsubscribeLink(t *testing.T) {
	env := chatline(t)
	base := env.trackingBase()

	res := env.send(t, "link", env.first, outboundmessages.WhatsAppContent{
		TemplateName: "spring_sale", TemplateLanguage: "en_US",
		Body:    []outboundmessages.WhatsAppVariable{{Placeholder: "1", Value: "{{ unsubscribe_url }}"}},
		Buttons: []outboundmessages.WhatsAppButton{{Index: 0, URL: base + "{{1}}", Suffix: "{{ unsubscribe_url }}"}},
	})

	require.Equal(t, outboundmessages.Sent, res.Outcome, "%+v", res)
	body := env.sentBody(t)
	found := regexp.MustCompile(`e/u/([A-Za-z0-9._~-]+)`).FindAllStringSubmatch(body, -1)
	require.NotEmpty(t, found, body)
	token := found[0][1]
	assert.Contains(t, body, `"text":"`+base+`e/u/`+token+`"`, "the body holds the whole link")
	assert.Contains(t, body, `"text":"e/u/`+token+`"`, "the button holds what follows the template's address")
	target, err := env.Tracker.DecodeUnsub(token)
	require.NoError(t, err)
	assert.Equal(t, fmt.Sprintf("%d %s broadcasts", fixtures.ChatlineID, fixtures.ContactChatlineTessPhone),
		fmt.Sprintf("%d %s %s", target.WorkspaceID, target.Destination, target.Source))
}

// Leaving by a Broadcast's link stops the number's Broadcasts, not the Channel.
func TestAWhatsAppBroadcastsUnsubscribeLinkStopsItsSourceAlone(t *testing.T) {
	env := chatline(t)
	token := linkOf(t, env, fixtures.ContactChatlineTessID, fixtures.OutboundMessageChatlineSentID, fixtures.ContactChatlineTessPhone)

	// test writes: leaving on the Preference page is the operation under test.
	_, err := env.SiteAnonymous(t).SitePublicPreferencesCreateOptOut(t.Context(), &siteapi.SitePreferenceOptOutInput{},
		siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})

	require.NoError(t, err)
	env.QueuedOne(t, systemevent.WhatsappUnsubscribed, map[string]any{
		"phone": fixtures.ContactChatlineTessPhone, "via": "link", "scope": "broadcasts", "broadcastId": fixtures.BroadcastChatlineSentID,
	})
}
