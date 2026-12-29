package external_test

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// limit makes the receiver answer 429 and ask for two hours.
func (h *webhookRedeliveriesHarness) limit() {
	h.status.Store(http.StatusTooManyRequests)
	h.retryAfter.Store("7200")
}

// overload makes the receiver answer 503 and ask for two hours.
func (h *webhookRedeliveriesHarness) overload() {
	h.status.Store(http.StatusServiceUnavailable)
	h.retryAfter.Store("7200")
}

// failures is how many deliveries the endpoint says failed in a row.
func (h *webhookRedeliveriesHarness) failures() int32 {
	h.t.Helper()
	return h.endpoint().Failure.Value.ConsecutiveFailures
}

// endpoint is the endpoint as /api shows it on its own.
func (h *webhookRedeliveriesHarness) endpoint() externalapi.WebhookResource {
	h.t.Helper()
	return h.endpointOf(h.id)
}

// endpointOf is endpoint for the one of the id.
func (h *webhookRedeliveriesHarness) endpointOf(id externalapi.EntityID) externalapi.WebhookResource {
	h.t.Helper()
	hook, err := h.manager.WebhooksGet(h.t.Context(), externalapi.WebhooksGetParams{WebhookID: id})
	require.NoError(h.t, err)
	return hook.Response
}

// shownPaused is until when each place that shows the endpoint says its receiver is paused: /api on
// its own and in the list, then /site likewise. The zero time stands for null.
func (h *webhookRedeliveriesHarness) shownPaused() []time.Time {
	h.t.Helper()
	at := func(set bool, v time.Time) time.Time {
		if !set {
			return time.Time{}
		}
		return v.UTC()
	}
	one := h.endpoint().PausedUntil
	shown := []time.Time{at(!one.Null, time.Time(one.Value))}
	list, err := h.manager.WebhooksList(h.t.Context(), externalapi.WebhooksListParams{PageSize: externalapi.NewOptInt32(100)})
	require.NoError(h.t, err)
	for i := range list.Items {
		if hook := &list.Items[i]; hook.ID == h.id {
			shown = append(shown, at(!hook.PausedUntil.Null, time.Time(hook.PausedUntil.Value)))
		}
	}
	owner := h.env.SiteActor(h.t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	onSite, err := owner.SiteWebhooksGet(h.t.Context(), siteapi.SiteWebhooksGetParams{WorkspaceID: workspace, WebhookID: siteapi.EntityID(h.id)})
	require.NoError(h.t, err)
	shown = append(shown, at(!onSite.PausedUntil.Null, time.Time(onSite.PausedUntil.Value)))
	siteList, err := owner.SiteWebhooksList(h.t.Context(), siteapi.SiteWebhooksListParams{WorkspaceID: workspace, PageSize: siteapi.NewOptInt32(100)})
	require.NoError(h.t, err)
	for i := range siteList.Items {
		if hook := &siteList.Items[i]; string(hook.ID) == string(h.id) {
			shown = append(shown, at(!hook.PausedUntil.Null, time.Time(hook.PausedUntil.Value)))
		}
	}
	return shown
}

// everywhere is what shownPaused answers when every place shows until.
func everywhere(until time.Time) []time.Time { return []time.Time{until, until, until, until} }

func TestExternalWebhookEndpointShowsUntilWhenItsReceiverIsPaused(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	before := h.shownPaused()
	h.publish("paused@example.com")
	revision := h.endpoint().Revision
	audited := testhelper.Queued[*events.AuditEntry](t, h.env, events.NameAuditEntry)
	mailed := h.env.SystemMail.Messages()
	until := h.clock.Now().Add(2 * time.Hour).UTC()
	h.limit()

	h.work()

	during, revisionDuring := h.shownPaused(), h.endpoint().Revision
	assert.Equal(t, everywhere(time.Time{}), before)
	assert.Equal(t, everywhere(until), during)
	assert.Equal(t, revision, revisionDuring, "a pause changes no revision")
	auditedSince := testhelper.Queued[*events.AuditEntry](t, h.env, events.NameAuditEntry)
	assert.Equal(t, audited, auditedSince, "nor the Audit log")
	mailedSince := h.env.SystemMail.Messages()
	assert.Equal(t, mailed, mailedSince, "and no email is sent")

	h.clock.Advance(2 * time.Hour)

	after := h.shownPaused()
	assert.Equal(t, everywhere(time.Time{}), after, "the time has passed")
}

func TestExternalWebhook503WithRetryAfterPausesTheReceiverAndIsOneFailure(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.publish("overloaded.first@example.com")
	h.clock.Advance(time.Minute)
	h.publish("overloaded.second@example.com")
	until := h.clock.Now().Add(2 * time.Hour).UTC()
	h.overload()
	h.work()
	h.env.RetryFailedJobs(t, webhookendpoints.DeliverArgs{}) // the retry of the first comes within the pause
	h.work()

	heard, shown, attempts, failures := h.heardOf(), h.shownPaused(), h.attempts(), h.failures()
	require.Equal(t, []string{"overloaded.first@example.com"}, heard, "nothing more goes out")
	assert.Equal(t, everywhere(until), shown)
	assert.Equal(t, []string{"failed http_status"}, attempts, "a held call records no attempt")
	assert.EqualValues(t, 1, failures, "and is no failure")
	spent := lo.Map(h.jobsUnderWay(), func(j *rivertype.JobRow, _ int) int { return j.Attempt })
	assert.ElementsMatch(t, []int{1, 0}, spent, "only the call that got the 503 spent an attempt")

	h.clock.Advance(2 * time.Hour)
	h.status.Store(http.StatusNoContent)
	h.env.RunScheduledJobs(t, webhookendpoints.DeliverArgs{})
	h.work()

	heard = h.heardOf()
	assert.ElementsMatch(t, []string{"overloaded.first@example.com", "overloaded.first@example.com", "overloaded.second@example.com"}, heard)
}

func TestExternalWebhook503WithoutAReadableRetryAfterPausesNothing(t *testing.T) {
	for _, retryAfter := range []string{"", "soon"} {
		t.Run(retryAfter, func(t *testing.T) {
			h := newWebhookRedeliveriesHarness(t)
			h.publish("unasked.first@example.com")
			h.publish("unasked.second@example.com")
			h.status.Store(http.StatusServiceUnavailable)
			h.retryAfter.Store(retryAfter)

			h.work()

			heard, shown, failures := h.heardOf(), h.shownPaused(), h.failures()
			assert.ElementsMatch(t, []string{"unasked.first@example.com", "unasked.second@example.com"}, heard)
			assert.Equal(t, everywhere(time.Time{}), shown)
			assert.EqualValues(t, 2, failures)
		})
	}
}

func TestExternalWebhookDeliveryGivenUpWhileA503HoldsItIsNoFailure(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.publish("given.up.first@example.com")
	h.publish("given.up.second@example.com")
	h.clock.Advance(71 * time.Hour)
	h.overload()
	h.work()
	h.clock.Advance(time.Hour) // 72 hours after they were kept, an hour of the pause left

	h.env.RunScheduledJobs(t, webhookendpoints.DeliverArgs{})
	h.work()

	heard, attempts, failures := h.heardOf(), h.attempts(), h.failures()
	assert.Equal(t, []string{"given.up.first@example.com"}, heard, "the second is not sent")
	assert.Equal(t, []string{"failed http_status", "failed http_status"}, attempts, "the refusal is its attempt")
	assert.EqualValues(t, 1, failures)
}

func TestExternalWebhookPauseEndsWhenTheOwnerDisablesAndEnablesTheEndpoint(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.publish("ended.first@example.com")
	h.clock.Advance(time.Minute)
	h.publish("ended.second@example.com")
	h.limit()
	h.work()
	refused := h.heardOf()
	h.status.Store(http.StatusNoContent)

	h.restart(h.id)
	h.work()

	require.Equal(t, []string{"ended.first@example.com"}, refused, "the second is held back")
	shown, heard := h.shownPaused(), h.heardOf()
	assert.Equal(t, everywhere(time.Time{}), shown)
	assert.Equal(t, []string{"ended.first@example.com", "ended.second@example.com"}, heard[len(refused):])
}

func TestExternalWebhookPauseEndsWithANewURL(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.publish("moved.first@example.com")
	h.publish("moved.second@example.com")
	h.limit()
	h.work()
	refused := h.heardOf()
	h.status.Store(http.StatusNoContent)

	h.move(h.id)
	h.work()

	shown, heard := h.shownPaused(), h.heardOf()
	assert.Equal(t, everywhere(time.Time{}), shown)
	assert.Equal(t, []string{"moved.first@example.com", "moved.second@example.com"}, heard[len(refused):])
}

func TestExternalWebhookTestDeliveryDuringAPauseGoesOutAndChangesNothing(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.publish("tested@example.com")
	h.limit()
	h.work()
	paused := h.shownPaused()
	tester := h.env.ExternalScoped(t, apitokens.ScopeWebhooksTest)
	send := func() {
		// test writes: the test delivery under test
		_, err := tester.WebhooksCreateTestDelivery(t.Context(), &externalapi.TestWebhookInput{EventType: testhelper.ExternalSystemWebhook(systemevent.ContactCreated)},
			externalapi.WebhooksCreateTestDeliveryParams{WebhookID: h.id})
		require.NoError(t, err)
	}

	h.retryAfter.Store("14400")
	send()
	h.status.Store(http.StatusNoContent)
	send()

	tests := lo.Map(h.got(), func(r received, _ int) bool {
		return strings.HasPrefix(r.header.Get(standardwebhooks.HeaderWebhookID), "evt_test_")
	})
	assert.Equal(t, []bool{false, true, true}, tests, "each test goes out at once")
	shown := h.shownPaused()
	assert.Equal(t, paused, shown)
}

// deliveredAndPaused is a harness whose endpoint took one delivery and, after gap, refused the next, which
// waits for the end of the pause. It returns the id of the one taken.
func deliveredAndPaused(t *testing.T, gap time.Duration) (h *webhookRedeliveriesHarness, deliveryID string) {
	t.Helper()
	h = newWebhookRedeliveriesHarness(t)
	h.publish("redelivered@example.com")
	h.work()
	deliveryID = h.list(externalapi.OptWebhookAttemptOutcome{}, 1, 1).Items[0].DeliveryID
	h.clock.Advance(gap)
	h.publish("waiting@example.com")
	h.limit()
	h.work()
	h.status.Store(http.StatusNoContent)
	return h, deliveryID
}

// comeBack runs the jobs that were put off, as the queue does when their time comes.
func (h *webhookRedeliveriesHarness) comeBack() {
	h.t.Helper()
	h.env.RunScheduledJobs(h.t, webhookendpoints.DeliverArgs{}, webhookendpoints.RedeliverArgs{})
	h.work()
}

func TestExternalWebhookRedeliveryAskedForDuringAPauseIsSentAfterIt(t *testing.T) {
	h, deliveryID := deliveredAndPaused(t, time.Minute)
	heard, attempts := h.heardOf(), h.attempts()

	_, err := h.redeliver(deliveryID)
	require.NoError(t, err)
	h.work()
	h.comeBack() // the pause still stands

	heardDuring, attemptsDuring := h.heardOf(), h.attempts()
	assert.Equal(t, heard, heardDuring)
	assert.Equal(t, attempts, attemptsDuring, "the attempt is recorded only once it is made")

	h.clock.Advance(2 * time.Hour)
	h.comeBack()

	after := h.heardOf()
	assert.Equal(t, []string{"redelivered@example.com", "waiting@example.com"}, after[len(heard):], "before what waited")
	origins := lo.CountValuesBy(h.list(externalapi.OptWebhookAttemptOutcome{}, 1, 25).Items,
		func(a externalapi.WebhookAttemptResource) externalapi.WebhookAttemptOrigin { return a.Origin })
	assert.Equal(t, 1, origins[externalapi.WebhookAttemptOriginRedelivery])
}

func TestExternalWebhookRedeliveryAnswered429PausesTheReceiver(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.publish("refused.again@example.com")
	h.work()
	deliveryID := h.list(externalapi.OptWebhookAttemptOutcome{}, 1, 1).Items[0].DeliveryID
	until := h.clock.Now().Add(2 * time.Hour).UTC()
	h.limit()

	_, err := h.redeliver(deliveryID)
	require.NoError(t, err)
	h.work()

	shown, failure := h.shownPaused(), h.endpoint().Failure
	assert.Equal(t, everywhere(until), shown)
	assert.False(t, failure.Set, "the failure run is unchanged")
	h.clock.Advance(2 * time.Hour)
	h.comeBack()
	attempts := h.attempts()
	assert.Equal(t, []string{"failed http_status", "delivered "}, attempts, "it made its one attempt")
}

func TestExternalWebhookRedeliveryAnswered503PausesTheReceiverAndIsNoFailure(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.publish("overloaded.again@example.com")
	h.work()
	deliveryID := h.list(externalapi.OptWebhookAttemptOutcome{}, 1, 1).Items[0].DeliveryID
	until := h.clock.Now().Add(2 * time.Hour).UTC()
	h.overload()

	_, err := h.redeliver(deliveryID)
	require.NoError(t, err)
	h.work()

	shown, failure := h.shownPaused(), h.endpoint().Failure
	assert.Equal(t, everywhere(until), shown)
	assert.False(t, failure.Set, "the failure run is unchanged")
}

func TestExternalWebhookRedeliveryHeldFor72HoursIsGivenUp(t *testing.T) {
	h, deliveryID := deliveredAndPaused(t, time.Minute)
	_, err := h.redeliver(deliveryID)
	require.NoError(t, err)
	h.work()

	// A later Redelivery is refused an hour before the first has waited for 72, and pauses the receiver for two.
	h.clock.Advance(71 * time.Hour)
	h.limit()
	_, err = h.redeliver(deliveryID)
	require.NoError(t, err)
	h.work()
	heard, attempts := h.heardOf(), h.attempts()
	h.clock.Advance(time.Hour)
	h.env.RunScheduledJobs(t, webhookendpoints.RedeliverArgs{})
	h.work()

	heardAfter, attemptsAfter := h.heardOf(), h.attempts()
	assert.Equal(t, heard, heardAfter, "no request is made")
	assert.Equal(t, append([]string{"failed http_status"}, attempts...), attemptsAfter, "the refusal is the attempt")
	h.clock.Advance(2 * time.Hour)
	h.env.RunScheduledJobs(t, webhookendpoints.RedeliverArgs{})
	h.work()
	later := h.attempts()
	assert.Equal(t, attemptsAfter, later, "the job ended")
}

func TestExternalWebhookHeldRedeliveryGoesOnceTheOwnerEndsThePause(t *testing.T) {
	h, deliveryID := deliveredAndPaused(t, time.Minute)
	_, err := h.redeliver(deliveryID)
	require.NoError(t, err)
	h.work()
	heard := h.heardOf()

	h.restart(h.id)
	h.work()

	after := h.heardOf()
	assert.Equal(t, []string{"redelivered@example.com", "waiting@example.com"}, after[len(heard):], "before what waited")
}

// A Redelivery accepted during a pause is not lost when the endpoint is disabled before the pause ends:
// its delivery waits for the enable, as the others do.
func TestExternalWebhookHeldRedeliveryToADisabledEndpointGoesOutOnceItIsEnabled(t *testing.T) {
	h, deliveryID := deliveredAndPaused(t, time.Minute)
	_, err := h.redeliver(deliveryID)
	require.NoError(t, err)
	h.work()
	heard, attempts := h.heardOf(), h.attempts()
	h.enable(false)
	h.comeBack()
	heardDisabled, attemptsDisabled := h.heardOf(), h.attempts()

	h.enable(true)
	h.work()

	assert.Equal(t, heard, heardDisabled)
	assert.Equal(t, attempts, attemptsDisabled)
	after := h.heardOf()
	assert.Equal(t, []string{"redelivered@example.com", "waiting@example.com"}, after[len(heard):])
}

// A delivery too old to be sent after an enable is given up when its Redelivery finds the endpoint
// disabled, and its owner sees that.
func TestExternalWebhookHeldRedeliveryOfAnOldDeliveryToADisabledEndpointIsGivenUp(t *testing.T) {
	h, deliveryID := deliveredAndPaused(t, 73*time.Hour)
	_, err := h.redeliver(deliveryID)
	require.NoError(t, err)
	h.work()
	heard := h.heardOf()
	h.enable(false)
	h.clock.Advance(time.Minute)
	h.comeBack()
	last := h.list(externalapi.OptWebhookAttemptOutcome{}, 1, 1).Items[0]

	h.enable(true)
	h.work()

	assert.Equal(t, deliveryID, last.DeliveryID)
	assert.Equal(t, externalapi.WebhookErrorKindExpired, last.Kind.Value)
	assert.Equal(t, externalapi.WebhookAttemptOriginRedelivery, last.Origin)
	after := h.heardOf()
	assert.Equal(t, []string{"waiting@example.com"}, after[len(heard):])
}

// refusedAndHeld is a harness with two endpoints of one URL that were sent an event each: the receiver
// refused the delivery to the one with a pause, which holds that to the other.
func refusedAndHeld(t *testing.T) (h *webhookRedeliveriesHarness, refused, held externalapi.EntityID) {
	t.Helper()
	h = newWebhookRedeliveriesHarness(t)
	refused, held = h.id, h.subscribe()
	h.publish("shared@example.com")
	h.limit()
	h.work()
	h.status.Store(http.StatusNoContent)
	if h.endpointOf(refused).PausedUntil.Null {
		refused, held = held, refused
	}
	require.False(t, h.endpointOf(refused).PausedUntil.Null)
	require.True(t, h.endpointOf(held).PausedUntil.Null)
	return h, refused, held
}

// Two endpoints of one URL have one receiver, so the enable of the one ends the pause the other's delivery
// was refused with.
func TestExternalWebhookEnableEndsThePauseForEveryEndpointOfTheURL(t *testing.T) {
	h, refused, held := refusedAndHeld(t)
	before := h.heardOf()

	h.restart(held)
	h.work()

	require.Equal(t, []string{"shared@example.com"}, before)
	pausedRefused, pausedHeld := h.endpointOf(refused).PausedUntil, h.endpointOf(held).PausedUntil
	assert.True(t, pausedRefused.Null)
	assert.True(t, pausedHeld.Null)
	heard := h.heardOf()
	assert.Equal(t, []string{"shared@example.com", "shared@example.com"}, heard[len(before):], "each endpoint's")
}

func TestExternalWebhookNewURLEndsNoPauseOfTheEndpointsThatKeepTheOld(t *testing.T) {
	h, refused, held := refusedAndHeld(t)
	before, paused := h.heardOf(), h.endpointOf(refused).PausedUntil

	h.move(held)
	h.work()

	require.Equal(t, []string{"shared@example.com"}, before)
	pausedAfter := h.endpointOf(refused).PausedUntil
	assert.Equal(t, paused, pausedAfter)
	heard := h.heardOf()
	assert.Equal(t, []string{"shared@example.com"}, heard[len(before):], "of the endpoint that moved alone")
}

// A delivery under way when its endpoint starts anew read it as it was, and is refused with the pause that
// was just ended. The Requeue looks at it again once it ended.
func TestExternalWebhookDeliveryUnderWayWhileThePauseEndsDoesNotWaitForIt(t *testing.T) {
	for name, startAnew := range map[string]func(h *webhookRedeliveriesHarness){
		"enable":  func(h *webhookRedeliveriesHarness) { h.restart(h.id) },
		"new URL": func(h *webhookRedeliveriesHarness) { h.move(h.id) },
	} {
		t.Run(name, func(t *testing.T) {
			h := newWebhookRedeliveriesHarness(t)
			h.publish("under.way@example.com")
			h.limit()
			h.during.Store(new(func() {
				h.during.Store(nil)
				startAnew(h)
				h.env.PerformEnqueuedJobs(t, webhookendpoints.RequeueArgs{})
				h.status.Store(http.StatusNoContent)
			}))
			h.work()
			refused := h.heardOf()

			h.env.RunScheduledJobs(t, webhookendpoints.RequeueArgs{}) // it looks again in ten seconds
			h.work()

			require.Equal(t, []string{"under.way@example.com"}, refused)
			heard, shown := h.heardOf(), h.shownPaused()
			assert.Equal(t, []string{"under.way@example.com"}, heard[len(refused):], "two hours before the end of the pause")
			assert.Equal(t, everywhere(time.Time{}), shown)
			underWay := h.jobsUnderWay()
			assert.Empty(t, underWay)
		})
	}
}

// Every refusal is a failure, and the next call goes out when its pause ends, so an endpoint that is
// overloaded for hours is disabled as one that fails without a Retry-After is.
func TestExternalWebhookEndpointThatAnswers503WithRetryAfterForLongEnoughIsDisabled(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.status.Store(http.StatusServiceUnavailable)
	h.retryAfter.Store("600")
	refuse := func(n int) {
		h.publish(fmt.Sprintf("overloaded.%d@example.com", n))
		h.work()
		h.clock.Advance(10 * time.Minute)
	}
	for n := range webhookendpoints.DisableFailures - 1 {
		refuse(n)
	}
	before := h.endpoint()

	refuse(webhookendpoints.DisableFailures)

	after := h.endpoint()
	assert.True(t, before.Enabled)
	assert.False(t, after.Enabled)
	assert.Equal(t, externalapi.WebhookDisabledReasonPersistentFailure, after.DisabledReason.Value)
}

// hang makes the endpoint's receiver leave its requests unanswered until release. most is how many of them it
// has had at once.
func (h *webhookRedeliveriesHarness) hang() (most func() int, release func()) {
	answer := make(chan struct{})
	var mu sync.Mutex
	var now, peak int
	h.during.Store(new(func() {
		mu.Lock()
		now++
		peak = max(peak, now)
		mu.Unlock()
		<-answer
		mu.Lock()
		now--
		mu.Unlock()
	}))
	most = func() int {
		mu.Lock()
		defer mu.Unlock()
		return peak
	}
	return most, sync.OnceFunc(func() { close(answer) })
}

// Twenty Redeliveries at once to a receiver that does not answer take half of the queue's workers, and
// the others are made once it does.
func TestExternalWebhookRedeliveriesTakeAtMostHalfOfTheWorkers(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t, testhelper.Committed())
	_, deliveryID := h.deliverOne("twenty@example.com")
	most, release := h.hang()
	for range 20 {
		_, err := h.redeliver(deliveryID)
		require.NoError(t, err)
	}
	queue := jobs.Queues()[jobkind.QueueWebhooks]
	h.env.StartWorkers(t, map[string]river.QueueConfig{jobkind.QueueWebhooks: queue})
	t.Cleanup(release) // before the workers stop, which wait for their calls

	redeliveries := func() []*rivertype.JobRow { return h.env.JobRowsOf(t, webhookendpoints.RedeliverArgs{}.Kind()) }
	putOff := func(job *rivertype.JobRow) bool { return strings.Contains(string(job.Metadata), `"snoozes"`) }
	require.Eventually(t, func() bool {
		return most() == queue.MaxWorkers/2 && lo.CountBy(redeliveries(), putOff) == 20-queue.MaxWorkers/2
	}, 20*time.Second, 20*time.Millisecond, "half of the workers have a call, and the other Redeliveries were put off")
	hanging := most()
	release()

	require.Eventually(t, func() bool {
		return lo.EveryBy(redeliveries(), func(job *rivertype.JobRow) bool { return job.State == rivertype.JobStateCompleted })
	}, 20*time.Second, 20*time.Millisecond, "every Redelivery is made")
	assert.Equal(t, queue.MaxWorkers/2, hanging)
}
