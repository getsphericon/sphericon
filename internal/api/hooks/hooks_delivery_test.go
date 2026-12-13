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
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Delivery notices end to end for an SES Integration (ADR 0053): the notices in
// testdata/sns name the provider message id of fixtures OutboundMessageSesAlice, and the hook
// links each Event to that message and stamps its delivery result. The Preset's own `tests`
// hold the mapping of each kind.

// deliveryNames are every action a Delivery notice becomes.
var deliveryNames = []string{
	systemevent.EmailDelivered, systemevent.EmailDelayed, systemevent.EmailDropped,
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
	require.Equal(t, []string{systemevent.EmailDelivered}, actions)
	assert.EqualValues(t, fixtures.OutboundMessageSesAliceID, got[0].OutboundMessageID)
	assert.Equal(t, sesAliceProviderMessageID, got[0].ProviderMessageID)
	assert.Equal(t, "transactional", got[0].Surface)
	assert.EqualValues(t, fixtures.ContactAliceID, got[0].ContactID)

	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	m := sesAliceMessage(t, env)
	require.NotNil(t, m.DeliveredAt)
	assert.True(t, hookClock.Equal(*m.DeliveredAt))
	assert.Nil(t, m.BouncedAt)
	assert.Nil(t, m.ComplainedAt)
}

// A redelivered notice persists one Event and changes nothing on the message; so does a
// later notice of the same kind: the first stamp stays.
func TestSESDeliveryStampIsSetOnce(t *testing.T) {
	env := setupHooks(t)
	first := hookClock.Add(-time.Hour)
	require.NoError(t, env.Unscoped.OutboundMessage.UpdateOneID(fixtures.OutboundMessageSesAliceID).SetDeliveredAt(first).Exec(t.Context()))

	postNotice(t, env, "delivery")
	postNotice(t, env, "delivery")

	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	m := sesAliceMessage(t, env)
	require.NotNil(t, m.DeliveredAt)
	assert.True(t, first.Equal(*m.DeliveredAt), "the first stamp is never replaced")
	got := failuresFor(t, env, fixtures.ContactAliceEmail)
	actions := deliveryActions(got)
	assert.Equal(t, []string{systemevent.EmailDelivered}, actions)
}

// A delay and a drop are Events with a reason, linked to the message, and stamp nothing.
func TestSESDelayAndDropAreEventsWithAReasonAndStampNothing(t *testing.T) {
	env := setupHooks(t)

	postNotice(t, env, "delay")
	postNotice(t, env, "drop")

	got := failuresFor(t, env, fixtures.ContactAliceEmail)
	actions := deliveryActions(got)
	require.ElementsMatch(t, []string{systemevent.EmailDelayed, systemevent.EmailDropped}, actions)
	byAction := lo.KeyBy(got, func(ev events.EmailDelivery) string { return ev.Action })
	assert.Equal(t, "smtp; 451 4.7.1 try again later", byAction[systemevent.EmailDelayed].Reason)
	assert.Equal(t, "Bad content", byAction[systemevent.EmailDropped].Reason)
	for _, ev := range byAction {
		assert.EqualValues(t, fixtures.OutboundMessageSesAliceID, ev.OutboundMessageID)
	}
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	m := sesAliceMessage(t, env)
	assert.Nil(t, m.DeliveredAt)
	assert.Nil(t, m.BouncedAt)
	assert.Nil(t, m.ComplainedAt)
}

// A notice that names no message of ours keeps working at the level of the address.
func TestSESNoticeWithoutAMatchingMessageStaysAtTheAddress(t *testing.T) {
	env := setupHooks(t)

	postNotice(t, env, "delivery-unmatched")
	rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, snsNotification(t, "hard-bounce"))
	require.Equal(t, http.StatusOK, rec.Code)

	got := failuresFor(t, env, fixtures.ContactAliceEmail)
	actions := deliveryActions(got)
	require.Equal(t, []string{systemevent.EmailDelivered, systemevent.EmailBounced}, actions)
	for _, ev := range got {
		assert.Zero(t, ev.OutboundMessageID)
	}
	assert.Equal(t, "ses-msg-unknown", got[0].ProviderMessageID)
	m := sesAliceMessage(t, env)
	assert.Nil(t, m.DeliveredAt)
	active := suppressed(t, env, fixtures.ContactAliceEmail)
	assert.True(t, active, "the hard bounce still suppresses")
}

// A hard bounce stamps the message as bounced and a complaint stamps it as
// complained, both still suppress.
func TestSESBounceAndComplaintStampTheirKindAndSuppress(t *testing.T) {
	env := setupHooks(t)

	postNotice(t, env, "bounce-for-message")
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	m := sesAliceMessage(t, env)
	require.NotNil(t, m.BouncedAt)
	assert.Nil(t, m.ComplainedAt)
	assert.Nil(t, m.DeliveredAt)
	bounces := failuresFor(t, env, fixtures.ContactAliceEmail)
	actions := deliveryActions(bounces)
	require.Equal(t, []string{systemevent.EmailBounced}, actions)
	assert.Equal(t, "smtp; 550 5.1.1 user unknown", bounces[0].Reason)
	assert.Equal(t, systemevent.BounceKindHard, bounces[0].BounceKind)

	postNotice(t, env, "complaint-for-message")
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	complained := sesAliceMessage(t, env)
	assert.NotNil(t, complained.ComplainedAt)

	active := suppressed(t, env, fixtures.ContactAliceEmail)
	assert.True(t, active)
}

// Delivery, delay, drop and a soft bounce never suppress.
func TestSESOnlyHardBouncesAndComplaintsSuppress(t *testing.T) {
	env := setupHooks(t)

	for _, name := range []string{"delivery", "delay", "drop", "soft-bounce"} {
		postNotice(t, env, name)
	}

	aliceSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
	assert.False(t, aliceSuppressed)
	softSuppressed := suppressed(t, env, "soft@example.com")
	assert.False(t, softSuppressed)
}
