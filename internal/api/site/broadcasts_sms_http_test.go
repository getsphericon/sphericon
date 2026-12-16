package site_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/riverqueue/river"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func connectBroadcastTranslator(t *testing.T, c *siteapi.Client, workspaceID int64, endpoint string) *siteapi.SiteIntegrationResource {
	t.Helper()
	cfg := siteapi.SiteCreateSmsHttpConfigInput{
		Kind: siteapi.SiteCreateSmsHttpConfigInputKindSmsHttp, Endpoint: endpoint,
		AccountId: "test-account", Secret: siteapi.NewSecret("test-secret"), From: "Sphericon",
	}
	// test writes: the connected Integration is the route the caller's Broadcast uses.
	row, err := c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{
			OneOf: siteapi.NewSiteCreateSmsHttpConfigInputSiteCreateIntegrationConfigInputSum(cfg),
		},
		IsDefault: siteapi.NewOptBool(true),
		Inbound:   genericInbound(genericSecret, siteapi.GenericReportDelivery),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: idStr(workspaceID)})
	require.NoError(t, err)
	return row
}

func TestSiteOneWaySMSRequiresAnUnsubscribeTagAtArming(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace, id := idStr(fixtures.AcmeID), idStr(fixtures.BroadcastSmsDraftID)
	// test writes: the draft is saved with its HTTP route and a literal lookalike tag.
	route := connectBroadcastTranslator(t, c, fixtures.AcmeID, "https://sms.example.com/send")
	b, err := c.SiteSmsBroadcastsUpdate(ctx, testhelper.SiteSMSEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastSmsDraftID, func(in *siteapi.SiteUpdateSmsBroadcastInput) {
		in.IntegrationId = siteapi.NewNilEntityId(route.ID)
		in.Content.Text = `Sale. {% raw %}{{ unsubscribe_url }}{% endraw %}`
	}), siteapi.SiteSmsBroadcastsUpdateParams{WorkspaceId: workspace, ID: id})
	require.NoError(t, err)

	review, err := c.SiteBroadcastsReview(ctx, siteapi.SiteBroadcastsReviewParams{WorkspaceId: workspace, ID: id})
	require.NoError(t, err)
	require.NotEmpty(t, review.Refusals)
	assert.Equal(t, "/content/text", review.Refusals[0].Field.Value)
	assert.Contains(t, review.Refusals[0].Message, "{{ unsubscribe_url }}")

	_, err = c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: b.Revision}, siteapi.SiteBroadcastsSendParams{WorkspaceId: workspace, ID: id})
	send := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	_, err = c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{Revision: b.Revision, Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))},
		siteapi.SiteBroadcastsScheduleParams{WorkspaceId: workspace, ID: id})
	schedule := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	field := testhelper.FieldPointer("content.text")
	assert.Equal(t, []string{review.Refusals[0].Message}, testhelper.FieldDetails(send.Errors)[field])
	assert.Equal(t, testhelper.FieldDetails(send.Errors), testhelper.FieldDetails(schedule.Errors))

	external := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsSend)
	externalID := externalapi.EntityId(id)
	externalReview, err := external.BroadcastsReview(ctx, externalapi.BroadcastsReviewParams{ID: externalID})
	require.NoError(t, err)
	require.NotEmpty(t, externalReview.Refusals)
	assert.Equal(t, review.Refusals[0].Message, externalReview.Refusals[0].Message)
	// test writes: scheduling through the external API is the operation whose refusal must match the review.
	_, err = external.BroadcastsSchedule(ctx, &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))},
		externalapi.BroadcastsScheduleParams{ID: externalID, IfMatch: testhelper.ETag(int64(b.Revision))})
	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, testhelper.FieldDetails(schedule.Errors), testhelper.FieldDetails(refused.Errors))

	// test writes: the current reply capability determines whether the draft can send.
	inbound := genericInboundUpdate("", siteapi.GenericReportDelivery)
	inbound.Value.OneOf.SiteGenericInboundInput.ReceivesReplies = siteapi.NewOptBool(true)
	settings := siteapi.SiteIntegrationsUpdateParams{WorkspaceId: workspace, ID: route.ID}
	withReplies, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{Inbound: inbound}, settings)
	require.NoError(t, err)
	got := genericOf(t, withReplies)
	assert.True(t, got.ReceivesReplies)
	assert.Equal(t, []siteapi.GenericReport{siteapi.GenericReportDelivery}, got.Reports)
	review, err = c.SiteBroadcastsReview(ctx, siteapi.SiteBroadcastsReviewParams{WorkspaceId: workspace, ID: id})
	require.NoError(t, err)
	for _, refusal := range review.Refusals {
		assert.NotContains(t, refusal.Message, "{{ unsubscribe_url }}")
	}

	inbound.Value.OneOf.SiteGenericInboundInput.ReceivesReplies = siteapi.NewOptBool(false)
	withoutReplies, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{Inbound: inbound}, settings)
	require.NoError(t, err)
	got = genericOf(t, withoutReplies)
	assert.False(t, got.ReceivesReplies)
	assert.Equal(t, []siteapi.GenericReport{siteapi.GenericReportDelivery}, got.Reports)
	review, err = c.SiteBroadcastsReview(ctx, siteapi.SiteBroadcastsReviewParams{WorkspaceId: workspace, ID: id})
	require.NoError(t, err)
	require.NotEmpty(t, review.Refusals)
	assert.Contains(t, review.Refusals[0].Message, "{{ unsubscribe_url }}")
}

func TestSiteSMSBroadcastKeepsItsIdentityAcrossRetryableRefusals(t *testing.T) {
	var calls atomic.Int32
	type wireMessage struct {
		OutboundMessageID string     `json:"outboundMessageId"`
		Destination       string     `json:"destination"`
		Text              string     `json:"text"`
		ReportURL         string     `json:"reportUrl"`
		LatestDeliveryAt  *time.Time `json:"latestDeliveryAt"`
	}
	received := make(chan wireMessage, 4)
	translator := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m wireMessage
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		received <- m
		w.Header().Set("Content-Type", "application/json")
		response := `{"status":"accepted","providerMessageId":"translator-123"}`
		switch calls.Add(1) {
		case 1:
			w.WriteHeader(http.StatusTooManyRequests)
			response = `{"status":"refused","reason":"rate","code":"QUEUE_FULL","explanation":"Try again"}`
		case 2:
			w.WriteHeader(http.StatusServiceUnavailable)
			response = `{"status":"refused","reason":"transient","code":"BUSY","explanation":"Try again"}`
		}
		_, err := io.WriteString(w, response)
		assert.NoError(t, err)
	}))
	t.Cleanup(translator.Close)
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.WithSMSHTTPClient(translator.Client()))
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	workspace, id := idStr(fixtures.LacunaID), idStr(fixtures.BroadcastLacunaSmsLinksID)
	// test writes: this sending window is observed as the deadline on the translator's call.
	zone, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)
	year, month, day := env.FixturesNow().In(zone).Date()
	clock.Set(time.Date(year, month, day, 12, 0, 0, 0, zone))
	rules := asInput(nil, []siteapi.SiteSendingWindow{windowOf("", weekOf("08:00", "17:00", everyDay...))})
	_, err = c.SiteWorkspacesReplaceSendingRules(ctx, &rules, siteapi.SiteWorkspacesReplaceSendingRulesParams{WorkspaceId: workspace})
	require.NoError(t, err)
	// test writes: changing the draft to send through the default translator is part of the observed send.
	route := connectBroadcastTranslator(t, c, fixtures.LacunaID, translator.URL)
	b, err := c.SiteSmsBroadcastsUpdate(ctx, testhelper.SiteSMSEdit(ctx, t, c, fixtures.LacunaID, fixtures.BroadcastLacunaSmsLinksID, func(in *siteapi.SiteUpdateSmsBroadcastInput) {
		in.IntegrationId = siteapi.NilEntityId{Null: true}
	}), siteapi.SiteSmsBroadcastsUpdateParams{WorkspaceId: workspace, ID: id})
	require.NoError(t, err)
	_, err = c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: b.Revision}, siteapi.SiteBroadcastsSendParams{WorkspaceId: workspace, ID: id})
	require.NoError(t, err)

	err = env.TryDeliverQueuedBroadcasts(t)
	require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)
	hookURL, err := url.Parse(route.HookUrl)
	require.NoError(t, err)
	const earlyReport = `{"id":"report-early","channel":"sms","kind":"undelivered","message_id":"translator-123","sms_refusal":"dead_number","error_code":"CARRIER_NO_HANDSET"}`
	earlyStatus := postTranslatorReport(t, env, clock.Now(), hookURL.Path, earlyReport)
	assert.Equal(t, http.StatusOK, earlyStatus)
	earlyEvents := env.QueuedMatching(t, systemevent.SmsUndelivered, nil)
	assert.Empty(t, earlyEvents)

	clock.Advance(time.Minute)
	env.DeliverQueuedBroadcasts(t)

	gotCalls := calls.Load()
	require.EqualValues(t, 3, gotCalls)
	first, second, accepted := <-received, <-received, <-received
	assert.NotEmpty(t, first.OutboundMessageID)
	assert.Equal(t, first.OutboundMessageID, second.OutboundMessageID)
	assert.Equal(t, first.OutboundMessageID, accepted.OutboundMessageID)
	assert.Equal(t, fixtures.ContactLacunaBeaPhone, accepted.Destination)
	_, unsubscribeURL, ok := strings.Cut(accepted.Text, "Stop: ")
	require.True(t, ok)
	unsubscribe, err := url.Parse(unsubscribeURL)
	require.NoError(t, err)
	assert.Contains(t, unsubscribe.Path, "/e/u/")
	assert.NotContains(t, accepted.Text, "https://shop.test/")
	assert.Equal(t, route.HookUrl, accepted.ReportURL)
	require.NotNil(t, accepted.LatestDeliveryAt)
	assert.WithinDuration(t, time.Date(year, month, day, 17, 0, 0, 0, zone), *accepted.LatestDeliveryAt, 0)

	// test writes: the recipient follows the translator's actual unsubscribe link.
	_, err = env.SiteAnonymous(t).SitePublicPreferencesOptOut(ctx, &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesOptOutParams{Token: path.Base(unsubscribe.Path)})
	require.NoError(t, err)
	env.QueuedOne(t, systemevent.SmsUnsubscribed, map[string]any{"contactId": fixtures.ContactLacunaBeaID})

	queued := env.JobRowsOf(t, callbackinterpretation.LateNoticeArgs{}.Kind())
	require.NotEmpty(t, queued)
	var late callbackinterpretation.LateNoticeArgs
	err = json.Unmarshal(queued[0].EncodedArgs, &late)
	require.NoError(t, err)
	assert.Equal(t, "report-early", late.Notice.ID)
	const delivered = `{"id":"report-foreign","channel":"sms","kind":"delivery","message_id":"translator-123"}`
	const wrongChannel = `{"id":"report-email","channel":"email","kind":"delivery","message_id":"translator-123","destination":"person@example.com"}`
	// test writes: the other Integration receives a report with the same provider id but owns no matching message.
	other := connectBroadcastTranslator(t, c, fixtures.LacunaID, translator.URL+"/other")
	otherHook, err := url.Parse(other.HookUrl)
	require.NoError(t, err)
	otherIntegrationStatus := postTranslatorReport(t, env, clock.Now(), otherHook.Path, delivered)
	assert.Equal(t, http.StatusOK, otherIntegrationStatus)
	wrongChannelStatus := postTranslatorReport(t, env, clock.Now(), hookURL.Path, wrongChannel)
	assert.Equal(t, http.StatusOK, wrongChannelStatus)

	worker := jobs.NewLateNoticeWorker(env.Unscoped, testhelper.Module[*callbackinterpretation.Module](env))
	err = worker.Work(ctx, &river.Job[callbackinterpretation.LateNoticeArgs]{Args: late})
	require.NoError(t, err)
	duplicateStatus := postTranslatorReport(t, env, clock.Now(), hookURL.Path, earlyReport)
	assert.Equal(t, http.StatusOK, duplicateStatus)
	const conflictingReport = `{"id":"report-conflict","channel":"sms","kind":"delivery","message_id":"translator-123"}`
	conflictingStatus := postTranslatorReport(t, env, clock.Now(), hookURL.Path, conflictingReport)
	assert.Equal(t, http.StatusOK, conflictingStatus)
	env.QueuedOne(t, systemevent.SmsUndelivered, map[string]any{"broadcastId": int64(fixtures.BroadcastLacunaSmsLinksID), "destination": fixtures.ContactLacunaBeaPhone})
	deliveredEvents := env.QueuedMatching(t, systemevent.SmsDelivered, nil)
	assert.Empty(t, deliveredEvents)
}

func postTranslatorReport(t *testing.T, env *testhelper.TestEnv, at time.Time, hookPath, body string) int {
	t.Helper()
	wh, err := standardwebhooks.NewWebhook(genericSecret)
	require.NoError(t, err)
	signature, err := wh.Sign("translator-event", at, []byte(body))
	require.NoError(t, err)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, hookPath, strings.NewReader(body))
	req.Header.Set("Webhook-Id", "translator-event")
	req.Header.Set("Webhook-Timestamp", strconv.FormatInt(at.Unix(), 10))
	req.Header.Set("Webhook-Signature", signature)
	return env.Serve(req).Code
}

func TestSiteSMSBroadcastDoesNotResendAfterUnreliableAcceptance(t *testing.T) {
	var calls atomic.Int32
	translator := httptest.NewTLSServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		_, err := io.Copy(io.Discard, r.Body)
		assert.NoError(t, err)
		calls.Add(1)
		panic(http.ErrAbortHandler) // the translator read the request, then lost its response
	}))
	t.Cleanup(translator.Close)
	env := testhelper.Setup(t, testhelper.WithSMSHTTPClient(translator.Client()))
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	workspace, id := idStr(fixtures.LacunaID), idStr(fixtures.BroadcastLacunaSmsLinksID)
	// test writes: the selected route and the send are observed through the translator and the figures.
	route := connectBroadcastTranslator(t, c, fixtures.LacunaID, translator.URL)
	b, err := c.SiteSmsBroadcastsUpdate(ctx, testhelper.SiteSMSEdit(ctx, t, c, fixtures.LacunaID, fixtures.BroadcastLacunaSmsLinksID, func(in *siteapi.SiteUpdateSmsBroadcastInput) {
		in.IntegrationId = siteapi.NewNilEntityId(route.ID)
	}), siteapi.SiteSmsBroadcastsUpdateParams{WorkspaceId: workspace, ID: id})
	require.NoError(t, err)
	_, err = c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: b.Revision}, siteapi.SiteBroadcastsSendParams{WorkspaceId: workspace, ID: id})
	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)

	// test writes: a replay of the recipient's delivery must leave the unreliable acceptance Unconfirmed.
	env.EnqueueJob(t, jobs.SendRecipientArgs{
		WorkspaceID: fixtures.LacunaID,
		BroadcastID: fixtures.BroadcastLacunaSmsLinksID,
		RecipientID: env.RecipientOf(ctx, fixtures.BroadcastLacunaSmsLinksID, fixtures.ContactLacunaBeaID),
		Resumed:     true,
	})
	env.DeliverQueuedBroadcasts(t)
	result, err := c.SiteSmsBroadcastsGet(ctx, siteapi.SiteSmsBroadcastsGetParams{WorkspaceId: workspace, ID: id})
	require.NoError(t, err)
	assert.EqualValues(t, 1, result.Stats.UnconfirmedCount)
	assert.Zero(t, result.Stats.SentCount)
	gotCalls := calls.Load()
	assert.EqualValues(t, 1, gotCalls)
}

func TestSiteSMSBroadcastRechecksOneWayPolicyAfterDefaultChanges(t *testing.T) {
	var calls atomic.Int32
	translator := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		_, err := io.WriteString(w, `{"status":"accepted","providerMessageId":"should-not-send"}`)
		assert.NoError(t, err)
	}))
	t.Cleanup(translator.Close)
	env := testhelper.Setup(t, testhelper.WithSMSHTTPClient(translator.Client()))
	ctx := t.Context()
	env.LacunaTwilio(t)
	c := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	workspace, id := idStr(fixtures.LacunaID), idStr(fixtures.BroadcastLacunaSmsGreetingID)
	// test writes: the linkless draft is armed against the Twilio default, which the worker must
	// reconsider once the new default is installed.
	b, err := c.SiteSmsBroadcastsUpdate(ctx, testhelper.SiteSMSEdit(ctx, t, c, fixtures.LacunaID, fixtures.BroadcastLacunaSmsGreetingID, func(in *siteapi.SiteUpdateSmsBroadcastInput) {
		in.IntegrationId = siteapi.NilEntityId{Null: true}
	}), siteapi.SiteSmsBroadcastsUpdateParams{WorkspaceId: workspace, ID: id})
	require.NoError(t, err)
	_, err = c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: b.Revision}, siteapi.SiteBroadcastsSendParams{WorkspaceId: workspace, ID: id})
	require.NoError(t, err)
	connectBroadcastTranslator(t, c, fixtures.LacunaID, translator.URL)

	env.DeliverQueuedBroadcasts(t)

	result, err := c.SiteSmsBroadcastsGet(ctx, siteapi.SiteSmsBroadcastsGetParams{WorkspaceId: workspace, ID: id})
	require.NoError(t, err)
	assert.EqualValues(t, 1, result.Stats.FailedCount)
	assert.Zero(t, result.Stats.SentCount)
	gotCalls := calls.Load()
	assert.Zero(t, gotCalls)
	twilioMessages := env.Twilio.Messages()
	assert.Empty(t, twilioMessages)
}
