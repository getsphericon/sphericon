package hooks_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Delivery notices end to end for an SES Integration (ADR 0053): the notices in
// testdata/sns name the provider message id of fixtures OutboundMessageSesAlice, and the hook
// links each Event to that message and stamps its delivery result. The adapter's own tests
// hold the mapping of each kind.

// deliveryNames are every action a Delivery notice becomes.
var deliveryNames = []string{
	systemevent.MessageDelivered, systemevent.EmailDelayed, systemevent.EmailDropped,
	systemevent.EmailBounced, systemevent.EmailComplained,
}

// sesAliceProviderMessageID is the provider message id of OutboundMessageSesAlice, the one the
// notices in testdata/sns name.
const sesAliceProviderMessageID = "ses-msg-alice-1"

func sesAliceMessage(t *testing.T, env *testhelper.TestEnv) *ent.OutboundMessage {
	t.Helper()
	m, err := env.Unscoped.OutboundMessage.Get(t.Context(), fixtures.OutboundMessageSesAliceID)
	require.NoError(t, err)
	return m
}

func postNotice(t *testing.T, env *testhelper.TestEnv, name string) {
	t.Helper()
	rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, snsNotification(t, name))
	require.Equal(t, http.StatusOK, rec.Code)
}

// A delivery notice for a sent message creates email.delivered linked to that message, and
// stamps it with the time the hook received it.
func TestSESDeliveryNoticeLinksAndStampsTheMessage(t *testing.T) {
	env := setupHooks(t)

	postNotice(t, env, "delivery")

	got := failuresFor(t, env, fixtures.ContactAliceEmail)
	actions := deliveryActions(got)
	require.Equal(t, []string{systemevent.MessageDelivered}, actions)
	assert.EqualValues(t, fixtures.OutboundMessageSesAliceID, got[0].OutboundMessageID)
	assert.Equal(t, sesAliceProviderMessageID, got[0].ProviderMessageID)
	assert.Equal(t, "transactional", string(got[0].Surface))
	assert.EqualValues(t, fixtures.ContactAliceID, got[0].ContactID)

	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	m := sesAliceMessage(t, env)
	require.NotNil(t, m.DeliveredAt)
	assert.True(t, hookClock.Equal(*m.DeliveredAt))
	assert.Nil(t, m.BouncedAt)
	assert.Nil(t, m.ComplainedAt)
}

// OutboundMessageHookDelivered was delivered a day before the hooks' clock: a later notice of the
// same kind is an Event of its own, and the first stamp stays.
func TestALaterDeliveryNoticeKeepsTheFirstStamp(t *testing.T) {
	env := setupHooks(t)
	body := sesEvent("Delivery", "delivered-again", map[string]any{
		"delivery": map[string]any{"recipients": []string{fixtures.ContactAliceEmail}},
	})

	rec := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, body)

	require.Equal(t, http.StatusOK, rec.Code)
	got := failuresFor(t, env, fixtures.ContactAliceEmail)
	messages := lo.Map(got, func(d sendingevents.MessageDelivery, _ int) int64 { return d.OutboundMessageID })
	require.Equal(t, []int64{fixtures.OutboundMessageHookDeliveredID}, messages)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	m, err := env.Unscoped.OutboundMessage.Get(t.Context(), fixtures.OutboundMessageHookDeliveredID)
	require.NoError(t, err)
	require.NotNil(t, m.DeliveredAt)
	assert.True(t, hookClock.Add(-24*time.Hour).Equal(*m.DeliveredAt), "the first stamp is never replaced: %s", m.DeliveredAt)
}

// A delay and a drop are Events with a reason, linked to the message, and stamp nothing.
func TestSESDelayAndDropAreEventsWithAReasonAndStampNothing(t *testing.T) {
	for _, tc := range []struct{ sample, action, reason string }{
		{"delay", systemevent.EmailDelayed, "smtp; 451 4.7.1 try again later"},
		{"drop", systemevent.EmailDropped, "Bad content"},
	} {
		t.Run(tc.sample, func(t *testing.T) {
			env := setupHooks(t)

			rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, snsNotification(t, tc.sample))

			require.Equal(t, http.StatusOK, rec.Code)
			got := failuresFor(t, env, fixtures.ContactAliceEmail)
			actions := deliveryActions(got)
			require.Equal(t, []string{tc.action}, actions)
			assert.Equal(t, tc.reason, got[0].Reason)
			assert.EqualValues(t, fixtures.OutboundMessageSesAliceID, got[0].OutboundMessageID)
			env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
			m := sesAliceMessage(t, env)
			assert.Nil(t, m.DeliveredAt)
			assert.Nil(t, m.BouncedAt)
			assert.Nil(t, m.ComplainedAt)
		})
	}
}

// A notice that names no message of ours keeps working at the level of the address: a hard
// bounce still suppresses.
func TestSESNoticeWithoutAMatchingMessageStaysAtTheAddress(t *testing.T) {
	for _, tc := range []struct {
		sample, action, providerMessageID string
		suppressed                        bool
	}{
		{"delivery-unmatched", systemevent.MessageDelivered, "ses-msg-unknown", false},
		{"hard-bounce", systemevent.EmailBounced, "", true},
	} {
		t.Run(tc.sample, func(t *testing.T) {
			env := setupHooks(t)

			rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, snsNotification(t, tc.sample))

			require.Equal(t, http.StatusOK, rec.Code)
			got := failuresFor(t, env, fixtures.ContactAliceEmail)
			actions := deliveryActions(got)
			require.Equal(t, []string{tc.action}, actions)
			assert.Zero(t, got[0].OutboundMessageID)
			assert.Equal(t, tc.providerMessageID, got[0].ProviderMessageID)
			env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
			m := sesAliceMessage(t, env)
			active := suppressed(t, env, fixtures.ContactAliceEmail)
			assert.Nil(t, m.DeliveredAt)
			assert.Nil(t, m.BouncedAt)
			assert.Equal(t, tc.suppressed, active)
		})
	}
}

// A hard bounce stamps the message as bounced, and suppresses.
func TestSESBounceStampsTheMessageAndSuppresses(t *testing.T) {
	env := setupHooks(t)

	postNotice(t, env, "bounce-for-message")

	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	m := sesAliceMessage(t, env)
	bounces := failuresFor(t, env, fixtures.ContactAliceEmail)
	actions := deliveryActions(bounces)
	active := suppressed(t, env, fixtures.ContactAliceEmail)
	require.NotNil(t, m.BouncedAt)
	assert.Nil(t, m.ComplainedAt)
	assert.Nil(t, m.DeliveredAt)
	require.Equal(t, []string{systemevent.EmailBounced}, actions)
	assert.Equal(t, "smtp; 550 5.1.1 user unknown", bounces[0].Reason)
	assert.Equal(t, systemevent.BounceKindHard, bounces[0].BounceKind)
	assert.True(t, active)
}

// A complaint stamps the message as complained, and suppresses.
func TestSESComplaintStampsTheMessageAndSuppresses(t *testing.T) {
	env := setupHooks(t)

	postNotice(t, env, "complaint-for-message")

	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	m := sesAliceMessage(t, env)
	active := suppressed(t, env, fixtures.ContactAliceEmail)
	assert.NotNil(t, m.ComplainedAt)
	assert.Nil(t, m.BouncedAt)
	assert.True(t, active)
}

// A bounce is the Provider's report, so its delivery to a Webhook endpoint says `system` (ADR 0421).
func TestABounceIsDeliveredAsTheSystems(t *testing.T) {
	env := setupHooks(t)

	postNotice(t, env, "bounce-for-message")
	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})

	delivered := lo.Filter(env.QueuedDeliveries(t), func(d testhelper.QueuedDelivery, _ int) bool { return d.EndpointID == fixtures.WebhookAcmeBouncesID })
	sources := lo.Map(delivered, func(d testhelper.QueuedDelivery, _ int) any { return d.ChangeSource(t) })
	assert.Equal(t, []any{map[string]any{"kind": "system", "apiTokenId": nil}}, sources)
}

// Delivery, delay, drop and a soft bounce never suppress.
func TestSESOnlyHardBouncesAndComplaintsSuppress(t *testing.T) {
	for _, tc := range []struct{ sample, address string }{
		{"delivery", fixtures.ContactAliceEmail},
		{"delay", fixtures.ContactAliceEmail},
		{"drop", fixtures.ContactAliceEmail},
		{"soft-bounce", "soft@example.com"},
	} {
		t.Run(tc.sample, func(t *testing.T) {
			env := setupHooks(t)

			postNotice(t, env, tc.sample)

			active := suppressed(t, env, tc.address)
			assert.False(t, active)
		})
	}
}
