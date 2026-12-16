package site_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteSMSBroadcastWaitsWhenTranslatorRefusesItsAccount(t *testing.T) {
	// test writes: Send leaves the Recipient waiting while the Integration is held.
	env, c, calls := sendSMSBroadcastToRefusingTranslator(t, "account", http.StatusForbidden)

	workErr := env.TryDeliverQueuedBroadcasts(t)
	require.ErrorIs(t, workErr, testhelper.ErrBroadcastWaits)
	workErr = env.TryDeliverQueuedBroadcasts(t)
	require.ErrorIs(t, workErr, testhelper.ErrBroadcastWaits, "the held Integration blocks the next job attempt")

	report, sms := readSMSRefusalOutcome(t, c)
	assert.Equal(t, siteapi.BroadcastSendStateSending, report.SendState)
	assert.Equal(t, siteapi.HoldReasonProviderRefused, report.HoldReason.Value)
	assert.EqualValues(t, 1, report.Stats.PendingCount)
	assert.Zero(t, report.Stats.FailedCount)
	assert.Zero(t, report.Stats.SkippedCount)
	assert.Zero(t, report.Stats.SentCount)
	assert.Zero(t, report.Stats.UnconfirmedCount)
	callCount := calls.Load()
	assert.EqualValues(t, 1, callCount)
	assert.Equal(t, siteapi.ChannelStateMayReceive, sms.State)
	assert.False(t, sms.Confirmation.Null)
	assert.True(t, sms.Suppression.Null)
	assert.True(t, sms.OptedOutBy.Null)
}

func TestSiteSMSBroadcastOutcomesForTerminalHTTPRefusals(t *testing.T) {
	cases := []struct {
		reason      string
		status      int
		failed      int32
		skipped     []siteapi.SkippedReasonCount
		consent     siteapi.ChannelState
		noConsent   bool
		suppression siteapi.SuppressionReason
		optOut      siteapi.SendingSourceKind
		via         siteapi.OptOutVia
	}{
		{reason: "destination", status: http.StatusUnprocessableEntity, failed: 1, consent: siteapi.ChannelStateMayReceive},
		{
			reason: "opted_out", status: http.StatusUnprocessableEntity,
			skipped: []siteapi.SkippedReasonCount{{Reason: siteapi.SkippedReasonUnsubscribedEverything, Count: 1}},
			consent: siteapi.ChannelStateOptedOut, noConsent: true,
			optOut: siteapi.SendingSourceKindEverything, via: siteapi.OptOutViaRefusedSend,
		},
		{
			reason: "dead_number", status: http.StatusUnprocessableEntity,
			skipped: []siteapi.SkippedReasonCount{{Reason: siteapi.SkippedReasonSuppressed, Count: 1}},
			consent: siteapi.ChannelStateSuppressed, suppression: siteapi.SuppressionReasonBounce,
		},
		{reason: "ambiguous", status: http.StatusUnprocessableEntity, failed: 1, consent: siteapi.ChannelStateMayReceive},
		{reason: "unknown_to_sphericon", status: http.StatusServiceUnavailable, failed: 1, consent: siteapi.ChannelStateMayReceive},
	}
	for _, tc := range cases {
		t.Run(tc.reason, func(t *testing.T) {
			// test writes: Send records the definite verdict, which is read in the Broadcast
			// report and the Contact's consent.
			env, c, calls := sendSMSBroadcastToRefusingTranslator(t, tc.reason, tc.status)
			env.DeliverQueuedBroadcasts(t)

			report, sms := readSMSRefusalOutcome(t, c)
			assert.Equal(t, siteapi.BroadcastSendStateSent, report.SendState)
			assert.True(t, report.HoldReason.Null)
			assert.Zero(t, report.Stats.PendingCount)
			assert.Equal(t, tc.failed, report.Stats.FailedCount)
			skips := lo.Filter(report.Stats.SkippedByReason, func(reason siteapi.SkippedReasonCount, _ int) bool {
				return reason.Count != 0
			})
			assert.ElementsMatch(t, tc.skipped, skips)
			assert.Zero(t, report.Stats.SentCount)
			assert.Zero(t, report.Stats.UnconfirmedCount)
			callCount := calls.Load()
			assert.EqualValues(t, 1, callCount)

			assert.Equal(t, tc.consent, sms.State)
			assert.Equal(t, tc.noConsent, sms.Confirmation.Null)
			assert.Equal(t, tc.suppression == "", sms.Suppression.Null)
			assert.Equal(t, tc.suppression, sms.Suppression.Value.Reason)
			assert.Equal(t, tc.optOut == "", sms.OptedOutBy.Null)
			assert.Equal(t, tc.optOut, sms.OptedOutBy.Value.SendingSource.Kind)
			assert.Equal(t, tc.via, sms.OptedOutBy.Value.Via.Value)
		})
	}
}

// Lacuna's SMS Links draft targets Textham, where Bea is the only Contact with a confirmed,
// reachable phone.
func sendSMSBroadcastToRefusingTranslator(t *testing.T, reason string, status int) (*testhelper.TestEnv, *siteapi.Client, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	translator := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var message struct {
			Destination string `json:"destination"`
		}
		err := json.NewDecoder(r.Body).Decode(&message)
		assert.NoError(t, err)
		assert.Equal(t, fixtures.ContactLacunaBeaPhone, message.Destination)
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		err = json.NewEncoder(w).Encode(map[string]string{
			"status": "refused", "reason": reason, "code": "CARRIER-42", "explanation": "The carrier refused the text.",
		})
		assert.NoError(t, err)
	}))
	t.Cleanup(translator.Close)
	env := testhelper.Setup(t, testhelper.WithSMSHTTPClient(translator.Client()))
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	workspace, id := idStr(fixtures.LacunaID), idStr(fixtures.BroadcastLacunaSmsLinksID)
	// test writes: callers observe the fixture draft's selected route and the outcome of Send.
	route := connectBroadcastTranslator(t, c, fixtures.LacunaID, translator.URL)
	body := testhelper.SiteSMSEdit(ctx, t, c, fixtures.LacunaID, fixtures.BroadcastLacunaSmsLinksID, func(in *siteapi.SiteUpdateSmsBroadcastInput) {
		in.IntegrationId = siteapi.NewNilEntityId(route.ID)
	})
	// test writes: the worker must send the fixture draft through the selected translator.
	draft, err := c.SiteSmsBroadcastsUpdate(ctx, body, siteapi.SiteSmsBroadcastsUpdateParams{WorkspaceId: workspace, ID: id})
	require.NoError(t, err)
	// test writes: callers observe the result of sending this Broadcast.
	_, err = c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: draft.Revision}, siteapi.SiteBroadcastsSendParams{WorkspaceId: workspace, ID: id})
	require.NoError(t, err)
	return env, c, &calls
}

func readSMSRefusalOutcome(t *testing.T, c *siteapi.Client) (*siteapi.SiteSmsBroadcastResource, siteapi.ChannelConsent) {
	t.Helper()
	ctx := t.Context()
	workspace := idStr(fixtures.LacunaID)
	report, err := c.SiteSmsBroadcastsGet(ctx, siteapi.SiteSmsBroadcastsGetParams{WorkspaceId: workspace, ID: idStr(fixtures.BroadcastLacunaSmsLinksID)})
	require.NoError(t, err)
	consent, err := c.SiteContactConsentsGet(ctx, siteapi.SiteContactConsentsGetParams{
		WorkspaceId: workspace, ContactId: idStr(fixtures.ContactLacunaBeaID),
	})
	require.NoError(t, err)
	sms, found := lo.Find(consent.Channels, func(channel siteapi.ChannelConsent) bool {
		return channel.Channel == siteapi.ChannelStateChannelSMS
	})
	require.True(t, found)
	assert.Equal(t, fixtures.ContactLacunaBeaPhone, sms.Destination.Value)
	return report, sms
}
