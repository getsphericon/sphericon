package site_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smstranslator"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

type heldSMSHTTPBroadcast struct {
	env      *testhelper.TestEnv
	owner    *siteapi.Client
	ws       siteapi.EntityId
	id       siteapi.EntityId
	read     func() *siteapi.SiteSmsBroadcastResource
	send     func(int) error
	message  func(int) *ent.OutboundMessage
	requests map[smstranslator.EntityId]smstranslator.SmsTranslatorRequest
}

func newHeldSMSHTTPBroadcast(t *testing.T) heldSMSHTTPBroadcast {
	t.Helper()
	requests := make(map[smstranslator.EntityId]smstranslator.SmsTranslatorRequest)
	translator := recordTranslatorMessages(t, requests)
	env := testhelper.SetupAtFixturesNow(t, testhelper.WithSMSHTTPClient(&http.Client{Transport: translator}))
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	ws, id := idStr(fixtures.TranslatorID), idStr(fixtures.BroadcastTranslatorContentID)
	s := env.DB.Scoped(fixtures.TranslatorID)
	integrationsModule := testhelper.Module[*integrations.Module](env)
	hookPath := func(id int64) string {
		t.Helper()
		row, err := s.Integration().Get(ctx, id)
		require.NoError(t, err)
		hook, err := url.Parse(integrationsModule.HookURL(row))
		require.NoError(t, err)
		return hook.Path
	}
	hookURL := hookPath(fixtures.IntegrationTranslatorSMSID)
	otherURL := hookPath(fixtures.IntegrationTranslatorOtherID)

	message := func(recipient int) *ent.OutboundMessage {
		return s.OutboundMessage().Query().Where(outboundmessage.BroadcastRecipientID(int64(recipient))).OnlyX(ctx)
	}

	read := func() *siteapi.SiteSmsBroadcastResource {
		t.Helper()
		got, err := owner.SiteSmsBroadcastsGet(ctx, siteapi.SiteSmsBroadcastsGetParams{WorkspaceId: ws, ID: id})
		require.NoError(t, err)
		return got
	}
	worker := jobs.NewSendRecipientWorker(env.Unscoped, testhelper.Module[*broadcasts.Delivery](env))
	send := func(recipient int) error {
		return worker.Work(ctx, &river.Job[jobs.SendRecipientArgs]{JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: 25, CreatedAt: env.FixturesNow()}, Args: jobs.SendRecipientArgs{
			WorkspaceID: fixtures.TranslatorID, BroadcastID: fixtures.BroadcastTranslatorContentID, RecipientID: int64(recipient),
		}})
	}
	report := func(hook, eventID string, accepted int, reason string) {
		t.Helper()
		providerID := "translator-missing"
		if accepted > 1 {
			providerID = *message(fixtures.BroadcastRecipientTranslatorImmediateID + accepted - 1).ProviderMessageID
		}
		body, err := json.Marshal(map[string]string{
			"id": eventID, "channel": "sms", "kind": "undelivered", "message_id": providerID,
			"sms_refusal": reason, "error_code": "CARRIER_FILTER", "reason": "Provider explanation",
		})
		require.NoError(t, err)
		status := postTranslatorReport(t, env, env.FixturesNow(), hook, string(body))
		require.Equal(t, http.StatusOK, status)
	}

	consent := func(contactID int) *siteapi.ContactConsent {
		t.Helper()
		got, err := owner.SiteContactConsentsGet(ctx, siteapi.SiteContactConsentsGetParams{
			WorkspaceId: ws, ContactId: idStr(int64(contactID)),
		})
		require.NoError(t, err)
		return got
	}
	immediateConsent := consent(fixtures.ContactTranslatorImmediateID)
	undeliveredConsent := consent(fixtures.ContactTranslatorUndeliveredID)

	first := fixtures.BroadcastRecipientTranslatorImmediateID
	for offset := range 11 {
		err := send(first + offset)
		require.NoError(t, err)
	}
	err := send(first)
	require.NoError(t, err)
	for offset := range 11 {
		m := message(first + offset)
		wire := requests[convert.ID[smstranslator.EntityId](m.ID)]
		assert.Equal(t, smstranslator.SmsHttpSender("Sphericon"), wire.Sender)
		assert.Equal(t, m.Destination, wire.Destination)
		assert.Contains(t, wire.Text, "Hello. Stop: https://")
		assert.True(t, wire.LatestDeliveryAt.IsNull())
		reportURL, ok := wire.ReportUrl.Get()
		require.True(t, ok)
		assert.Equal(t, hookURL, reportURL.Path)
	}
	got := read()
	assert.EqualValues(t, 1, got.Stats.FailedCount)
	assert.EqualValues(t, 1, got.Stats.ContentRefusedCount)
	assert.EqualValues(t, 10, got.Stats.SentCount)

	for accepted := 2; accepted <= 9; accepted++ {
		report(hookURL, fmt.Sprintf("filter-%d", accepted), accepted, "content")
	}
	report(hookURL, "filter-2", 2, "content")         // Same event.
	report(hookURL, "filter-again", 2, "content")     // Distinct event for the same message.
	report(hookURL, "filter-refused", 1, "content")   // The immediate refusal was never accepted.
	report(otherURL, "foreign-filter", 10, "content") // A different Integration did not send this.
	report(hookURL, "other-refusal", 11, "destination")
	got = read()
	assert.True(t, got.HoldReason.Null)
	assert.EqualValues(t, 9, got.Stats.ContentRefusedCount)

	report(hookURL, "filter-10", 10, "content")
	got = read()
	assert.Equal(t, siteapi.HoldReasonContentRefused, got.HoldReason.Value)
	assert.Equal(t, siteapi.BroadcastSendStateSending, got.SendState)
	assert.EqualValues(t, 10, got.Stats.ContentRefusedCount)
	assert.EqualValues(t, 10, got.Stats.SentCount)
	assert.EqualValues(t, 10, got.Stats.UndeliveredCount)
	assert.EqualValues(t, 1, got.Stats.FailedCount)
	assert.EqualValues(t, 2, got.Stats.PendingCount)
	for accepted := 2; accepted <= 11; accepted++ {
		env.QueuedOne(t, systemevent.SmsUndelivered, map[string]any{
			"broadcastId": int64(fixtures.BroadcastTranslatorContentID), "errorCode": "CARRIER_FILTER",
			"destination": fmt.Sprintf("+12025557%03d", 99+accepted),
		})
	}
	assert.Equal(t, immediateConsent, consent(fixtures.ContactTranslatorImmediateID))
	assert.Equal(t, undeliveredConsent, consent(fixtures.ContactTranslatorUndeliveredID))
	assertTranslatorContentHoldAttention(t, owner, ws)

	var snoozed *river.JobSnoozeError
	err = send(fixtures.BroadcastRecipientTranslatorWaitingID)
	require.ErrorAs(t, err, &snoozed)
	waiting := s.OutboundMessage().Query().Where(outboundmessage.BroadcastRecipientID(fixtures.BroadcastRecipientTranslatorWaitingID)).AllX(ctx)
	assert.Empty(t, waiting)
	return heldSMSHTTPBroadcast{env: env, owner: owner, ws: ws, id: id, read: read, send: send, message: message, requests: requests}
}

func assertTranslatorContentHoldAttention(t *testing.T, owner *siteapi.Client, ws siteapi.EntityId) {
	t.Helper()
	attention, err := owner.SiteAttentionGet(t.Context(), siteapi.SiteAttentionGetParams{WorkspaceId: ws})
	require.NoError(t, err)
	item, ok := testhelper.AttentionItemAbout(attention.Items, siteapi.AttentionKindBroadcastHeld, fixtures.BroadcastTranslatorContentID)
	require.True(t, ok)
	for i := range attention.Items {
		entry := &attention.Items[i]
		assert.NotEqual(t, siteapi.AttentionKindIntegrationProviderRefused, entry.Kind)
		assert.NotEqual(t, siteapi.AttentionKindIntegrationProviderStopped, entry.Kind)
	}
	assert.Equal(t, siteapi.HoldReasonContentRefused, item.HoldReason.Value)
	assert.Equal(t, siteapi.AttentionContentRefusals{Refused: 10, Sent: 10, Left: 2}, item.ContentRefusals.Value)
}

func recordTranslatorMessages(t *testing.T, requests map[smstranslator.EntityId]smstranslator.SmsTranslatorRequest) translatorRoundTrip {
	t.Helper()
	return translatorRoundTrip(func(r *http.Request) (*http.Response, error) {
		var request smstranslator.SmsTranslatorRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			return nil, err
		}
		id, ok := request.OutboundMessageId.Get()
		if !ok {
			return nil, errors.New("translator request has no message id")
		}
		assert.NotContains(t, requests, id, "no request is repeated")
		requests[id] = request
		result := fmt.Sprintf(`{"status":"accepted","providerMessageId":"translator-%s"}`, id)
		status := http.StatusOK
		if request.Destination == fixtures.ContactTranslatorImmediatePhone {
			status = http.StatusBadRequest
			result = `{"status":"refused","reason":"content","code":"FILTERED","explanation":"Filtered text"}`
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(result))}, nil
	})
}

func TestSiteSMSHTTPContentHoldContinuesPendingRecipients(t *testing.T) {
	run := newHeldSMSHTTPBroadcast(t)
	held := run.read()
	_, err := run.owner.SiteBroadcastsContinue(t.Context(), &siteapi.RevisionInput{Revision: held.Revision}, siteapi.SiteBroadcastsContinueParams{
		WorkspaceId: run.ws, ID: run.id,
	})
	require.NoError(t, err)
	run.env.DeliverQueuedBroadcasts(t)
	got := run.read()
	assert.Equal(t, siteapi.BroadcastSendStateSent, got.SendState)
	assert.EqualValues(t, 12, got.Stats.SentCount)
	assert.EqualValues(t, 1, got.Stats.FailedCount)
	for _, recipient := range []int{fixtures.BroadcastRecipientTranslatorWaitingID, fixtures.BroadcastRecipientTranslatorLastID} {
		message := run.message(recipient)
		assert.Equal(t, outboundmessage.DeliveryStateSent, message.DeliveryState)
		assert.Contains(t, run.requests, convert.ID[smstranslator.EntityId](message.ID))
	}
	assert.True(t, got.HoldReason.Null)
}

func TestSiteSMSHTTPContentHoldCancelsPendingRecipients(t *testing.T) {
	run := newHeldSMSHTTPBroadcast(t)
	cancelled, err := run.owner.SiteBroadcastsCancel(t.Context(), siteapi.SiteBroadcastsCancelParams{
		WorkspaceId: run.ws, ID: run.id,
	})
	require.NoError(t, err)
	assert.EqualValues(t, 2, cancelled.Unsent.Value)
	err = run.send(fixtures.BroadcastRecipientTranslatorWaitingID)
	require.NoError(t, err)
	err = run.send(fixtures.BroadcastRecipientTranslatorLastID)
	require.NoError(t, err)
	got := run.read()
	assert.Equal(t, siteapi.BroadcastSendStateCancelled, got.SendState)
	assert.Empty(t, run.env.DB.Scoped(fixtures.TranslatorID).OutboundMessage().Query().
		Where(outboundmessage.BroadcastRecipientIDIn(fixtures.BroadcastRecipientTranslatorWaitingID, fixtures.BroadcastRecipientTranslatorLastID)).AllX(t.Context()))
	assert.True(t, got.HoldReason.Null)
}

type translatorRoundTrip func(*http.Request) (*http.Response, error)

func (f translatorRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSMSHTTPChecksTheEffectiveRouteAtHandOver(t *testing.T) {
	for _, tc := range []struct {
		name    string
		update  func(*ent.IntegrationScopedUpdateOne) *ent.IntegrationScopedUpdateOne
		outcome outboundmessages.Outcome
		hold    holdreason.Reason
		failure string
	}{
		{"disabled translator", func(u *ent.IntegrationScopedUpdateOne) *ent.IntegrationScopedUpdateOne {
			return u.SetEnabled(false)
		}, outboundmessages.Held, holdreason.NoIntegration, ""},
		{"no SMS replies with unsubscribe tag absent from the render", func(u *ent.IntegrationScopedUpdateOne) *ent.IntegrationScopedUpdateOne {
			return u.ClearInboundAdapter().ClearInboundSettingsEncrypted()
		}, outboundmessages.Failed, "", "include {{ unsubscribe_url }} in the text so recipients can unsubscribe"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			translator := translatorRoundTrip(func(*http.Request) (*http.Response, error) {
				t.Error("the fenced send called the translator")
				return nil, errors.New("unexpected translator call")
			})
			env := testhelper.SetupAtFixturesNow(t, testhelper.WithSMSHTTPClient(&http.Client{Transport: translator}))
			ctx := t.Context()
			s := env.DB.Scoped(fixtures.TranslatorID)
			rec, err := s.BroadcastRecipient().Get(ctx, fixtures.BroadcastRecipientTranslatorWaitingID)
			require.NoError(t, err)
			b, err := s.Broadcast().Get(ctx, rec.BroadcastID)
			require.NoError(t, err)
			c, err := s.Contact().Get(ctx, rec.ContactID)
			require.NoError(t, err)
			req, err := outboundmessages.BroadcastRecipient(b, rec, c)
			require.NoError(t, err)
			req.Content = outboundmessages.SMSContent{Text: "Hello.{% if false %} Stop: {{ unsubscribe_url }}{% endif %}"}
			req.BeforePendingOutcome = func(ctx context.Context, ts *ent.Scoped) (*outboundmessages.Result, error) {
				// test writes: the route change between the first route read and hand-over is the race under test.
				return nil, tc.update(ts.Integration().UpdateOneID(fixtures.IntegrationTranslatorSMSID)).Exec(ctx)
			}
			// test writes: send records the outcome of the Integration change at hand-over.
			result, err := testhelper.Module[*outboundmessages.Module](env).Send(ctx, s, req)
			require.NoError(t, err)
			assert.Equal(t, tc.outcome, result.Outcome)
			assert.Equal(t, tc.hold, result.Hold)
			assert.Equal(t, tc.failure, result.Failure)
			messages := s.OutboundMessage().Query().Where(outboundmessage.BroadcastRecipientID(rec.ID)).AllX(ctx)
			for _, message := range messages {
				assert.Nil(t, message.HandedOverAt)
			}
		})
	}
}

func TestSMSHTTPContentHoldWhenTheLastInFlightRecipientReturnsToPending(t *testing.T) {
	var env *testhelper.TestEnv
	var now time.Time
	var hook, lastPhone string
	knownIDs := make([]string, 0, 12)
	translator := translatorRoundTrip(func(r *http.Request) (*http.Response, error) {
		var request smstranslator.SmsTranslatorRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			return nil, err
		}
		if request.Destination == lastPhone {
			for _, id := range knownIDs[:10] {
				body := fmt.Sprintf(`{"id":"event-%s","channel":"sms","kind":"undelivered","message_id":"%s","sms_refusal":"content"}`, id, id)
				code := postTranslatorReport(t, env, now, hook, body)
				assert.Equal(t, http.StatusOK, code)
			}
			before, err := env.DB.Scoped(fixtures.TranslatorID).Broadcast().Get(t.Context(), fixtures.BroadcastTranslatorContentID)
			require.NoError(t, err)
			assert.Nil(t, before.HoldReason, "the only remaining recipient is in flight")
			return &http.Response{StatusCode: http.StatusServiceUnavailable, Body: io.NopCloser(strings.NewReader(`{"status":"refused","reason":"transient","code":"BUSY","explanation":"Try again"}`))}, nil
		}
		id := request.OutboundMessageId.Value
		knownIDs = append(knownIDs, string(id))
		body := fmt.Sprintf(`{"status":"accepted","providerMessageId":"%s"}`, id)
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	env = testhelper.SetupAtFixturesNow(t, testhelper.WithSMSHTTPClient(&http.Client{Transport: translator}))
	now = env.FixturesNow()
	s := env.DB.Scoped(fixtures.TranslatorID)
	route, err := s.Integration().Get(t.Context(), fixtures.IntegrationTranslatorSMSID)
	require.NoError(t, err)
	hookURL, err := url.Parse(testhelper.Module[*integrations.Module](env).HookURL(route))
	require.NoError(t, err)
	hook = hookURL.Path
	recipient, err := s.BroadcastRecipient().Get(t.Context(), fixtures.BroadcastRecipientTranslatorLastID)
	require.NoError(t, err)
	contact, err := s.Contact().Get(t.Context(), recipient.ContactID)
	require.NoError(t, err)
	require.NotNil(t, contact.Phone)
	lastPhone = *contact.Phone
	delivery := testhelper.Module[*broadcasts.Delivery](env)
	for offset := range 12 {
		// test writes: the accepted sends are each reported on while the final Recipient is in flight.
		err := delivery.SendRecipient(t.Context(), s, int64(fixtures.BroadcastRecipientTranslatorImmediateID+offset))
		require.NoError(t, err)
	}
	// test writes: the last send returns to pending and triggers the content Hold.
	err = delivery.SendRecipient(t.Context(), s, fixtures.BroadcastRecipientTranslatorLastID)
	require.Error(t, err)
	last := s.OutboundMessage().Query().Where(outboundmessage.BroadcastRecipientID(fixtures.BroadcastRecipientTranslatorLastID)).OnlyX(t.Context())
	assert.Nil(t, last.HandedOverAt)
	assert.Equal(t, outboundmessage.DeliveryStatePending, last.DeliveryState)
	row, err := s.Broadcast().Get(t.Context(), fixtures.BroadcastTranslatorContentID)
	require.NoError(t, err)
	assert.Equal(t, new(holdreason.ContentRefused), row.HoldReason)
}

func TestSMSHTTPAnAcceptedIDOutsideTheCallbackBoundIsUnconfirmed(t *testing.T) {
	translator := translatorRoundTrip(func(*http.Request) (*http.Response, error) {
		// This identifier fits 255 characters but cannot be reported through Ingest.
		body := fmt.Sprintf(`{"status":"accepted","providerMessageId":"%s"}`, strings.Repeat("é", 128))
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	env := testhelper.SetupAtFixturesNow(t, testhelper.WithSMSHTTPClient(&http.Client{Transport: translator}))
	s := env.DB.Scoped(fixtures.TranslatorID)
	recipient := int64(fixtures.BroadcastRecipientTranslatorWaitingID)
	// test writes: the send records Unconfirmed when the translator returns an unusable ID.
	err := testhelper.Module[*broadcasts.Delivery](env).SendRecipient(t.Context(), s, recipient)
	require.NoError(t, err)
	msg := s.OutboundMessage().Query().Where(outboundmessage.BroadcastRecipientID(recipient)).OnlyX(t.Context())
	assert.Equal(t, outboundmessage.DeliveryStateUnconfirmed, msg.DeliveryState)
	assert.Nil(t, msg.ProviderMessageID)
}
