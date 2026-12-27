package external_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/libs/whatsapp"
)

// whatsAppBroadcasts is the WhatsApp env whose recipient is confirmed and whose account holds the
// spring_sale template, with a client that writes and schedules Broadcasts.
func whatsAppBroadcasts(t *testing.T, opts ...testhelper.Option) (whatsAppEnv, *externalapi.Client) {
	t.Helper()
	env := confirmedWhatsApp(t, opts...)
	env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"))
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite, apitokens.ScopeBroadcastsSend)
	return env, c
}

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

// draftWhatsApp creates a WhatsApp Broadcast to all of Acme's contacts through the first number.
func draftWhatsApp(ctx context.Context, t *testing.T, env whatsAppEnv, c *externalapi.Client, content externalapi.WhatsAppContent) externalapi.EntityID {
	t.Helper()
	// test writes: the create is the write under test.
	made, err := c.WhatsappBroadcastsCreate(ctx, &externalapi.CreateWhatsAppBroadcastInput{
		Name:          "Spring sale",
		IntegrationID: externalapi.NewOptNilEntityID(env.first),
		SegmentID:     externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsAcmeID)),
		Variants: []externalapi.WhatsAppBroadcastVariantInput{{
			Channel: externalapi.WhatsAppBroadcastVariantInputChannelWhatsapp, Content: externalapi.NewOptWhatsAppContent(content),
		}},
	}, externalapi.WhatsappBroadcastsCreateParams{})
	require.NoError(t, err)
	return made.Response.ID
}

// scheduleWhatsApp schedules the Broadcast an hour from now, on the revision it has.
func scheduleWhatsApp(ctx context.Context, t *testing.T, env whatsAppEnv, c *externalapi.Client, id externalapi.EntityID) error {
	t.Helper()
	// test writes: the schedule is the write under test.
	_, err := c.WhatsappBroadcastsSchedule(ctx, &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))},
		externalapi.WhatsappBroadcastsScheduleParams{IfMatch: testhelper.ETag(env.BroadcastRevision(ctx, t, testhelper.Key(id))), BroadcastID: id})
	return err
}

// The all-contacts segment holds contacts with a phone and no WhatsApp Confirmation: only the
// confirmed number is frozen and sent to.
func TestAWhatsAppBroadcastSendsOnlyToConfirmedNumbers(t *testing.T) {
	env, c := whatsAppBroadcasts(t)
	ctx := t.Context()
	id := draftWhatsApp(ctx, t, env, c, springSaleContent())

	report := sendWhatsApp(t, env, c, id)

	recipients := env.marketingRecipients(t)
	require.Equal(t, []string{whatsAppRecipient}, recipients)
	body := env.sentBody(t)
	assert.Contains(t, body, `{"type":"text","text":"`)
	assert.Equal(t, int32(1), report.RecipientsTotal)
	assert.Equal(t, int32(1), report.SentCount)
}

// executionModes are the two ways a Provider request is carried out.
func executionModes() map[string][]testhelper.Option {
	return map[string][]testhelper.Option{"embedded": nil, "remote": {testhelper.RemoteProviderExecution()}}
}

// sendWhatsApp sends the draft now, delivers it and answers its report.
func sendWhatsApp(t *testing.T, env whatsAppEnv, c *externalapi.Client, id externalapi.EntityID) *externalapi.BroadcastReport {
	t.Helper()
	// test writes: the delivery is the write under test.
	err := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env.TestEnv), testhelper.Key(id))
	require.NoError(t, err)
	report, err := c.WhatsappBroadcastsReport(t.Context(), externalapi.WhatsappBroadcastsReportParams{BroadcastID: id})
	require.NoError(t, err)
	return report
}

// Meta's two refusals of a marketing message: a person who stopped marketing (131050) is opted out
// of the Channel and Skipped, and the portfolio's per-person limit (131049) fails the one message,
// with neither an opt-out nor a retry. An answer that never comes leaves it Unconfirmed.
func TestAWhatsAppBroadcastRecordsWhatMetaAnswers(t *testing.T) {
	for mode, opts := range executionModes() {
		t.Run(mode, func(t *testing.T) {
			t.Run("sent", func(t *testing.T) {
				env, c := whatsAppBroadcasts(t, opts...)

				report := sendWhatsApp(t, env, c, draftWhatsApp(t.Context(), t, env, c, springSaleContent()))

				assert.Equal(t, int32(1), report.SentCount)
				recipients := env.marketingRecipients(t)
				assert.Equal(t, []string{whatsAppRecipient}, recipients)
			})
			t.Run("marketing stopped", func(t *testing.T) {
				env, c := whatsAppBroadcasts(t, opts...)
				env.Meta.Refuse(firstWhatsAppNumber, 131050)
				id := draftWhatsApp(t.Context(), t, env, c, springSaleContent())

				report := sendWhatsApp(t, env, c, id)

				assert.Equal(t, int32(1), report.SkippedCount)
				env.PerformEnqueuedJobs(t)
				env.QueuedOne(t, systemevent.WhatsappUnsubscribed, map[string]any{
					"phone": whatsAppRecipient, "via": "refused_send", "scope": "everything",
				})
			})
			t.Run("portfolio limit", func(t *testing.T) {
				env, c := whatsAppBroadcasts(t, opts...)
				env.Meta.Refuse(firstWhatsAppNumber, 131049)

				report := sendWhatsApp(t, env, c, draftWhatsApp(t.Context(), t, env, c, springSaleContent()))

				assert.Equal(t, int32(1), report.FailedCount)
				recipients := env.marketingRecipients(t)
				assert.Equal(t, []string{whatsAppRecipient}, recipients, "the message is not sent again")
				stopped := env.QueuedMatching(t, systemevent.WhatsappUnsubscribed, nil)
				assert.Empty(t, stopped)
			})
			t.Run("lost response", func(t *testing.T) {
				env, c := whatsAppBroadcasts(t, opts...)
				env.Meta.Break(firstWhatsAppNumber)

				report := sendWhatsApp(t, env, c, draftWhatsApp(t.Context(), t, env, c, springSaleContent()))

				assert.Equal(t, int32(1), report.UnconfirmedCount)
				recipients := env.marketingRecipients(t)
				assert.Equal(t, []string{whatsAppRecipient}, recipients, "a send that may have gone out is not repeated")
			})
		})
	}
}

// Schedule refuses a template that could not be sent, and leaves the Broadcast a draft.
func TestScheduleRefusesAWhatsAppTemplateThatCannotBeSent(t *testing.T) {
	paused, utility := marketingTemplate("paused_sale"), marketingTemplate("receipt")
	paused.Status = whatsapp.StatusPaused
	utility.Category = whatsapp.CategoryUtility
	named := func(name string) externalapi.WhatsAppContent {
		content := springSaleContent()
		content.TemplateName = name
		return content
	}
	unmapped := springSaleContent()
	unmapped.Body = nil
	// The content holds the button's URL as the template had it when it was picked.
	moved := marketingTemplate("moved_sale")
	moved.Components = append(moved.Components, whatsapp.Component{
		Type: whatsapp.ComponentButtons, Buttons: []whatsapp.Button{{Type: whatsapp.ButtonURL, Text: "Shop", URL: "https://shop.example.com/new/{{1}}"}},
	})
	stale := named("moved_sale")
	stale.Buttons = []externalapi.WhatsAppButtonValue{{Index: 0, URL: "https://shop.example.com/old/{{1}}", Suffix: "spring"}}

	env, c := whatsAppBroadcasts(t)
	// The button's address is on the tracking domain, and no unsubscribe link begins with it.
	clicks := env.trackingBase() + "c/{{1}}"
	tracked := marketingTemplate("tracked_sale")
	tracked.Components = append(tracked.Components, whatsapp.Component{
		Type: whatsapp.ComponentButtons, Buttons: []whatsapp.Button{{Type: whatsapp.ButtonURL, Text: "Stop", URL: clicks}},
	})
	broken := named("tracked_sale")
	broken.Buttons = []externalapi.WhatsAppButtonValue{{Index: 0, URL: clicks, Suffix: "{{ unsubscribe_url }}"}}
	env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"), paused, utility, moved, tracked)
	for name, refused := range map[string]struct {
		content externalapi.WhatsAppContent
		says    string
	}{
		"missing":       {named("gone_sale"), "not in the WhatsApp account"},
		"not approved":  {named("paused_sale"), "has not approved"},
		"not marketing": {named("receipt"), "marketing category"},
		"unmapped":      {unmapped, "do not match the template"},
		"not chosen":    {externalapi.WhatsAppContent{}, "pick the template"},
		"stale URL":     {stale, "do not match the template"},
		"broken link":   {broken, "cannot go into this button"},
	} {
		t.Run(name, func(t *testing.T) {
			id := draftWhatsApp(t.Context(), t, env, c, refused.content)

			err := scheduleWhatsApp(t.Context(), t, env, c, id)

			problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, fmt.Sprintf("%+v", problem), refused.says)
			got, err := c.WhatsappBroadcastsGet(t.Context(), externalapi.WhatsappBroadcastsGetParams{BroadcastID: id})
			require.NoError(t, err)
			assert.Equal(t, externalapi.BroadcastSendStateDraft, got.Response.SendState)
		})
	}
}

// A Broadcast whose time comes outside the default Sending window sends nothing then: its Recipient
// stays pending, to be queued again when the window opens (ADR 0398).
func TestAWhatsAppBroadcastWaitsForItsSendingWindow(t *testing.T) {
	// The recipient's number is in San Francisco.
	zone, err := time.LoadLocation("America/Los_Angeles")
	require.NoError(t, err)
	for hour, want := range map[int]struct {
		sentTo  []string
		pending int32
	}{3: {[]string{}, 1}, 9: {[]string{whatsAppRecipient}, 0}} {
		t.Run(fmt.Sprintf("at %d:00", hour), func(t *testing.T) {
			clock := testhelper.NewClock(time.Now())
			env, c := whatsAppBroadcasts(t, testhelper.WithClock(clock.Now))
			ctx := t.Context()
			open := siteapi.SendingWindowDayInput{Open: true, Opens: "08:00", Closes: "20:00"}
			env.replaceSendingRules(t, nil, []siteapi.SendingWindowInput{{
				Channel: siteapi.SendingWindowChannelWhatsapp, Country: siteapi.NilCountryCode{Null: true},
				Days: siteapi.SendingWindowWeekInput{Monday: open, Tuesday: open, Wednesday: open, Thursday: open, Friday: open, Saturday: open, Sunday: open},
			}})
			id := draftWhatsApp(ctx, t, env, c, springSaleContent())
			err := scheduleWhatsApp(ctx, t, env, c, id)
			require.NoError(t, err)
			day := time.Now().In(zone).AddDate(0, 0, 2)
			clock.Set(time.Date(day.Year(), day.Month(), day.Day(), hour, 0, 0, 0, zone))

			env.DeliverQueuedBroadcasts(t)

			report, err := c.WhatsappBroadcastsReport(ctx, externalapi.WhatsappBroadcastsReportParams{BroadcastID: id})
			require.NoError(t, err)
			assert.Equal(t, want.pending, report.PendingCount)
			recipients := env.marketingRecipients(t)
			assert.Equal(t, want.sentTo, recipients)
		})
	}
}

func TestAWhatsAppBroadcastSkipsANumberOverItsFrequencyCap(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env, c := whatsAppBroadcasts(t, testhelper.WithClock(clock.Now))
	ctx := t.Context()
	env.replaceSendingRules(t, []siteapi.FrequencyCapInput{{
		Channel: siteapi.FrequencyCapChannelWhatsapp, Country: siteapi.NilCountryCode{Null: true},
		MaxMessages:   siteapi.NewNilFrequencyCapMaxMessages(1),
		PeriodMinutes: siteapi.NewNilFrequencyCapPeriodMinutes(1440),
	}}, nil)
	first := sendWhatsApp(t, env, c, draftWhatsApp(ctx, t, env, c, springSaleContent()))
	require.Equal(t, int32(1), first.SentCount)
	clock.Advance(10 * time.Minute)

	second := sendWhatsApp(t, env, c, draftWhatsApp(ctx, t, env, c, springSaleContent()))

	assert.Equal(t, int32(1), second.SkippedCount)
	recipients := env.marketingRecipients(t)
	assert.Equal(t, []string{whatsAppRecipient}, recipients)
}

// replaceSendingRules replaces Acme's sending rules; a Channel left out has no cap and no window.
func (e whatsAppEnv) replaceSendingRules(t *testing.T, caps []siteapi.FrequencyCapInput, windows []siteapi.SendingWindowInput) {
	t.Helper()
	// test writes: the rules the send is to meet are the Workspace's own choice, which no fixture can
	// make for this test alone.
	_, err := e.SiteActor(t, fixtures.OwnerJohnEmail).SiteWorkspacesReplaceSendingRules(t.Context(), &siteapi.SiteReplaceSendingRulesInput{
		FrequencyCaps: append([]siteapi.FrequencyCapInput{}, caps...), SendingWindows: append([]siteapi.SendingWindowInput{}, windows...),
	}, siteapi.SiteWorkspacesReplaceSendingRulesParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
}

// liftMessagingLimit gives both numbers no 24-hour limit and reads it.
func (e whatsAppEnv) liftMessagingLimit(t *testing.T) {
	t.Helper()
	e.Meta.SetNumber(firstWhatsAppNumber, testhelper.MetaNumber{Status: "CONNECTED", Throughput: "STANDARD", MessagingLimit: "TIER_UNLIMITED"})
	e.Meta.SetNumber(secondWhatsAppNumber, testhelper.MetaNumber{Status: "CONNECTED", Throughput: "HIGH", MessagingLimit: "TIER_UNLIMITED"})
	e.refreshQuota(t)
}

// The plan queues the recipients a step of the number's throughput apart: standard is 80 a second.
func TestAWhatsAppBroadcastIsPacedByItsNumbersThroughput(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env, c := whatsAppBroadcasts(t, testhelper.WithClock(clock.Now))
	ctx := t.Context()
	consents := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	for _, number := range []string{fixtures.ContactTexterConfirmedPhone, fixtures.ContactTexterOptedOutPhone} {
		// test writes: two more confirmed numbers, so that the plan has two gaps; a fixture Confirmation
		// would put them in the audience of every WhatsApp Broadcast of the tests.
		_, err := consents.ConfirmationsCreate(ctx, whatsAppConsent(number), externalapi.ConfirmationsCreateParams{})
		require.NoError(t, err)
	}
	id := draftWhatsApp(ctx, t, env, c, springSaleContent())
	err := scheduleWhatsApp(ctx, t, env, c, id)
	require.NoError(t, err)
	// Past the schedule: a plan queues the sends due within seconds.
	clock.Advance(2 * time.Hour)

	env.PlanQueuedBroadcastsThrough(t, testhelper.Module[*outboundmessages.Module](env.TestEnv))

	times := env.JobSchedules(t, broadcasts.SendRecipientArgs{}.Kind())
	slices.SortFunc(times, time.Time.Compare)
	last, before := times[len(times)-1], times[len(times)-2]
	assert.InDelta(t, time.Second/80, last.Sub(before), float64(time.Millisecond))
}

// Two numbers of one Connection are two streams: standard is 80 a second, high 1,000.
func TestTwoWhatsAppNumbersAreEachPacedByTheirOwnThroughput(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env, c := whatsAppBroadcasts(t, testhelper.WithClock(clock.Now))
	ctx := t.Context()
	consents := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	for _, number := range []string{fixtures.ContactTexterConfirmedPhone, fixtures.ContactTexterOptedOutPhone} {
		// test writes: two more confirmed numbers, so that each plan has two gaps.
		_, err := consents.ConfirmationsCreate(ctx, whatsAppConsent(number), externalapi.ConfirmationsCreateParams{})
		require.NoError(t, err)
	}
	throughSecond := env
	throughSecond.first = env.second
	standard := draftWhatsApp(ctx, t, env, c, springSaleContent())
	high := draftWhatsApp(ctx, t, throughSecond, c, springSaleContent())
	for _, id := range []externalapi.EntityID{standard, high} {
		err := scheduleWhatsApp(ctx, t, env, c, id)
		require.NoError(t, err)
	}
	// Past the schedules: a plan queues the sends due within seconds.
	clock.Advance(2 * time.Hour)

	env.PlanQueuedBroadcastsThrough(t, testhelper.Module[*outboundmessages.Module](env.TestEnv))

	// The last of each Broadcast's three sends goes two of its own number's steps after the first.
	for id, step := range map[externalapi.EntityID]time.Duration{standard: time.Second / 80, high: time.Second / 1000} {
		paced := env.Unscoped.Broadcast.GetX(ctx, testhelper.Key(id)).PacedAt
		require.NotNil(t, paced)
		assert.WithinDuration(t, clock.Now().Add(2*step), *paced, time.Millisecond/2)
	}
}

// `{{ unsubscribe_url }}` reaches Meta whole in a body variable and as the rest of a URL button's
// address, and leaving by it stops the number's Broadcasts, not the Channel.
func TestAWhatsAppBroadcastsUnsubscribeLinkStopsItsSourceAlone(t *testing.T) {
	env, c := whatsAppBroadcasts(t)
	ctx := t.Context()
	base := env.trackingBase()
	template := marketingTemplate("spring_sale")
	template.Components = append(template.Components, whatsapp.Component{
		Type: whatsapp.ComponentButtons, Buttons: []whatsapp.Button{{Type: whatsapp.ButtonURL, Text: "Stop", URL: base + "{{1}}"}},
	})
	env.Meta.SetTemplates("2000000001", template)
	content := springSaleContent()
	content.Body[0].Value = "{{ unsubscribe_url }}"
	content.Buttons = []externalapi.WhatsAppButtonValue{{Index: 0, URL: base + "{{1}}", Suffix: "{{ unsubscribe_url }}"}}
	id := draftWhatsApp(ctx, t, env, c, content)

	sendWhatsApp(t, env, c, id)

	body := env.sentBody(t)
	found := regexp.MustCompile(`e/u/([A-Za-z0-9._~-]+)`).FindAllStringSubmatch(body, -1)
	require.NotEmpty(t, found, body)
	token := found[0][1]
	assert.Contains(t, body, `"text":"`+base+`e/u/`+token+`"`, "the body holds the whole link")
	assert.Contains(t, body, `"text":"e/u/`+token+`"`, "the button holds what follows the template's address")

	// test writes: leaving on the Preference page is the operation under test.
	_, err := env.SiteAnonymous(t).SitePublicPreferencesCreateOptOut(ctx, &siteapi.SitePreferenceOptOutInput{},
		siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})

	require.NoError(t, err)
	env.QueuedOne(t, systemevent.WhatsappUnsubscribed, map[string]any{
		"phone": whatsAppRecipient, "via": "link", "scope": "broadcasts", "broadcastId": testhelper.Key(id),
	})
}
