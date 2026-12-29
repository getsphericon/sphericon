package external_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// publish makes a Contact, whose creation the endpoint hears of, and queues the delivery of it, which
// no worker has reached yet.
func (h *webhookRedeliveriesHarness) publish(email string) externalapi.EntityID {
	h.t.Helper()
	// test writes: the Contact whose creation the endpoint hears of
	c, err := h.contacts.ContactsCreate(h.t.Context(), &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email))}, externalapi.ContactsCreateParams{})
	require.NoError(h.t, err)
	h.env.PerformEnqueuedJobs(h.t, jobs.WebhookEventArgs{})
	return c.Response.ID
}

// edit changes the endpoint of the id, as its owner does.
func (h *webhookRedeliveriesHarness) edit(id externalapi.EntityID, in *externalapi.UpdateWebhookInput) {
	h.t.Helper()
	hook, err := h.manager.WebhooksGet(h.t.Context(), externalapi.WebhooksGetParams{WebhookID: id})
	require.NoError(h.t, err)
	// test writes: the owner's edit under test
	_, err = h.manager.WebhooksUpdate(h.t.Context(), in, externalapi.WebhooksUpdateParams{WebhookID: id, IfMatch: hook.ETag})
	require.NoError(h.t, err)
}

// enable turns the endpoint on or off.
func (h *webhookRedeliveriesHarness) enable(enabled bool) {
	h.t.Helper()
	h.edit(h.id, &externalapi.UpdateWebhookInput{Enabled: externalapi.NewOptBool(enabled)})
}

// restart disables the endpoint of the id and enables it again, which ends the pause of its receiver.
func (h *webhookRedeliveriesHarness) restart(id externalapi.EntityID) {
	h.t.Helper()
	h.edit(id, &externalapi.UpdateWebhookInput{Enabled: externalapi.NewOptBool(false)})
	h.edit(id, &externalapi.UpdateWebhookInput{Enabled: externalapi.NewOptBool(true)})
}

// move gives the endpoint of the id another URL, at which the same receiver answers.
func (h *webhookRedeliveriesHarness) move(id externalapi.EntityID) {
	h.t.Helper()
	h.edit(id, &externalapi.UpdateWebhookInput{URL: externalapi.NewOptString("https://example.com" + redeliveryPath + "?moved")})
}

// work runs the queue until nothing in it is due.
func (h *webhookRedeliveriesHarness) work() {
	h.t.Helper()
	h.env.TryPerformEnqueuedJobs(h.t, jobs.WebhookEventArgs{}, webhookendpoints.DeliverArgs{}, webhookendpoints.RequeueArgs{}, webhookendpoints.RedeliverArgs{})
}

// got are the requests the endpoint's receiver got, in their order.
func (h *webhookRedeliveriesHarness) got() []received {
	h.mu.Lock()
	defer h.mu.Unlock()
	return lo.Filter(h.requests, func(r received, _ int) bool { return r.path == redeliveryPath })
}

// heardOf are the addresses of the Contacts the endpoint's receiver was told of, in their order.
func (h *webhookRedeliveriesHarness) heardOf() []string {
	h.t.Helper()
	return lo.Map(h.got(), func(r received, _ int) string {
		var payload struct {
			Data struct {
				Email string `json:"email"`
			} `json:"data"`
		}
		require.NoError(h.t, json.Unmarshal(r.body, &payload))
		return payload.Data.Email
	})
}

// attempts are the endpoint's attempts, newest first, as their outcome and the kind of a failure.
func (h *webhookRedeliveriesHarness) attempts() []string {
	h.t.Helper()
	return lo.Map(h.list(externalapi.OptWebhookAttemptOutcome{}, 1, 25).Items, func(a externalapi.WebhookAttemptResource, _ int) string {
		return string(a.Outcome) + " " + string(a.Kind.Value)
	})
}

// jobsUnderWay are the delivery jobs of the endpoint that still wait or are to be tried again.
func (h *webhookRedeliveriesHarness) jobsUnderWay() []*rivertype.JobRow {
	h.t.Helper()
	return lo.Filter(h.env.JobRowsOf(h.t, webhookendpoints.DeliverArgs{}.Kind()), func(j *rivertype.JobRow, _ int) bool {
		var args webhookendpoints.DeliverArgs
		require.NoError(h.t, json.Unmarshal(j.EncodedArgs, &args))
		return entityIDString(args.EndpointID) == h.id && j.FinalizedAt == nil
	})
}

func TestExternalWebhookDeliveriesQueuedBeforeTheOwnerDisabledTheEndpointGoOutOnceItIsEnabled(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.publish("waits.first@example.com")
	h.clock.Advance(time.Minute)
	h.publish("waits.second@example.com")
	h.enable(false)
	h.work()

	whileDisabled := h.got()
	attemptsWhileDisabled := h.attempts()
	jobsWhileDisabled := h.jobsUnderWay()
	h.enable(true)
	h.work()

	assert.Empty(t, whileDisabled, "a disabled endpoint receives nothing")
	assert.Empty(t, attemptsWhileDisabled)
	assert.Empty(t, jobsWhileDisabled)
	heard := h.heardOf()
	assert.Equal(t, []string{"waits.first@example.com", "waits.second@example.com"}, heard, "the oldest first, each once")
	recorded := lo.Map(h.list(externalapi.OptWebhookAttemptOutcome{}, 1, 25).Items, func(a externalapi.WebhookAttemptResource, _ int) string { return a.DeliveryID })
	carried := lo.Map(h.got(), func(r received, _ int) string { return r.header.Get(standardwebhooks.HeaderWebhookID) })
	assert.ElementsMatch(t, recorded, carried, "each goes out under the id its attempt is found by")
}

func TestExternalWebhookDeliveriesOfAnEndpointThatDisabledItselfGoOutOnceItIsEnabled(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.publish("gone.first@example.com")
	h.clock.Advance(time.Minute)
	h.publish("gone.second@example.com")
	h.status.Store(http.StatusGone)
	h.work()
	refused := h.heardOf()
	h.env.RetryFailedJobs(t, webhookendpoints.DeliverArgs{}) // the time of the first one's next attempt comes
	h.work()
	underWay := h.jobsUnderWay()
	h.status.Store(http.StatusNoContent)

	h.enable(true)
	h.work()

	require.Equal(t, []string{"gone.first@example.com"}, refused, "its 410 disabled the endpoint")
	assert.Empty(t, underWay)
	heard := h.heardOf()
	assert.Equal(t, []string{"gone.first@example.com", "gone.second@example.com"}, heard[len(refused):])
}

func TestExternalWebhookDeliveryTooOldWhenTheEndpointIsEnabledIsNotSentAndCanBeRedelivered(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.publish("expired.old@example.com")
	h.clock.Advance(time.Hour)
	h.publish("expired.young@example.com")
	h.enable(false)
	h.work()
	h.clock.Advance(71 * time.Hour)

	h.enable(true)
	h.work()

	heard := h.heardOf()
	assert.Equal(t, []string{"expired.young@example.com"}, heard)
	failures := h.list(externalapi.NewOptWebhookAttemptOutcome(externalapi.WebhookAttemptOutcomeFailed), 1, 25).Items
	kinds := lo.Map(failures, func(a externalapi.WebhookAttemptResource, _ int) externalapi.WebhookErrorKind { return a.Kind.Value })
	require.Equal(t, []externalapi.WebhookErrorKind{externalapi.WebhookErrorKindExpired}, kinds)
	assert.False(t, failures[0].Status.Set, "no request was made")
	onSite, err := h.env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWebhookAttemptsList(t.Context(), siteapi.SiteWebhookAttemptsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), WebhookID: siteapi.EntityID(h.id),
		Outcome: siteapi.NewOptWebhookAttemptOutcome(siteapi.WebhookAttemptOutcomeFailed),
	})
	require.NoError(t, err)
	siteKinds := lo.Map(onSite.Items, func(a siteapi.SiteWebhookAttempt, _ int) siteapi.WebhookErrorKind { return a.ErrorKind.Value })
	assert.Equal(t, []siteapi.WebhookErrorKind{siteapi.WebhookErrorKindExpired}, siteKinds)
	hook, err := h.manager.WebhooksGet(t.Context(), externalapi.WebhooksGetParams{WebhookID: h.id})
	require.NoError(t, err)
	assert.False(t, hook.Response.Failure.Set, "it is no failure of the endpoint")

	_, err = h.redeliver(failures[0].DeliveryID)
	require.NoError(t, err)
	h.work()

	heard = h.heardOf()
	assert.Equal(t, []string{"expired.young@example.com", "expired.old@example.com"}, heard)
}

func TestExternalWebhookDeliveryStartsItsRetriesAnewAfterAnEnableAndEndsAtTheHorizon(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.status.Store(http.StatusServiceUnavailable)
	h.publish("anew@example.com")
	h.work()
	h.env.RetryFailedJobs(t, webhookendpoints.DeliverArgs{})
	h.work()
	h.enable(false)
	h.env.RetryFailedJobs(t, webhookendpoints.DeliverArgs{})
	h.work()
	h.clock.Advance(71 * time.Hour)

	h.enable(true)
	h.work()

	spent := lo.Map(h.jobsUnderWay(), func(j *rivertype.JobRow, _ int) int { return j.Attempt })
	assert.Equal(t, []int{1}, spent, "the first attempt of a new schedule")
	attempts := h.attempts()
	require.Equal(t, []string{"failed http_status", "failed http_status", "failed http_status"}, attempts)

	h.clock.Advance(time.Hour)
	h.env.RetryFailedJobs(t, webhookendpoints.DeliverArgs{})
	h.work()

	attempts = h.attempts()
	assert.Equal(t, []string{"failed expired", "failed http_status", "failed http_status", "failed http_status"}, attempts, "72 hours after it was kept")
	underWay := h.jobsUnderWay()
	assert.Empty(t, underWay)
	heard := h.heardOf()
	assert.Equal(t, []string{"anew@example.com", "anew@example.com", "anew@example.com"}, heard, "it is not sent any more")
}

func TestExternalWebhookEventsWhileTheEndpointIsDisabledAreNotSentLater(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.enable(false)
	h.publish("missed@example.com")
	h.work()

	h.enable(true)
	h.publish("heard@example.com")
	h.work()

	heard := h.heardOf()
	assert.Equal(t, []string{"heard@example.com"}, heard)
}

func TestExternalWebhookDeliveriesThatWaitGoWithAnErasedContact(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	parked := h.publish("erased.parked@example.com")
	h.publish("stays@example.com")
	h.enable(false)
	h.work()
	require.NoError(t, h.contacts.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ContactID: parked}))
	h.enable(true)
	h.env.PerformEnqueuedJobs(t, webhookendpoints.RequeueArgs{})
	waiting := h.publish("erased.waiting@example.com")
	require.NoError(t, h.contacts.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ContactID: waiting}))

	h.work()

	heard := h.heardOf()
	assert.Equal(t, []string{"stays@example.com"}, heard)
	attempts := h.attempts()
	assert.Equal(t, []string{"delivered "}, attempts)
}

func TestExternalWebhookDeliveriesThatWaitGoWithADeletedEndpoint(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.publish("deleted.parked@example.com")
	h.enable(false)
	h.work()
	h.enable(true)
	h.publish("deleted.waiting@example.com")

	require.NoError(t, h.manager.WebhooksDelete(t.Context(), externalapi.WebhooksDeleteParams{WebhookID: h.id}))
	h.work()

	heard := h.heardOf()
	assert.Empty(t, heard)
	underWay := h.jobsUnderWay()
	assert.Empty(t, underWay)
}

func TestExternalWebhookDeliveriesAreSentOnceWhenTheirRequeueRunsTwice(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.publish("twice@example.com")
	h.enable(false)
	h.work()
	h.enable(true)
	h.env.PerformEnqueuedJobs(t, webhookendpoints.RequeueArgs{})

	h.env.RetryJobs(t, webhookendpoints.RequeueArgs{})
	h.env.PerformEnqueuedJobs(t, webhookendpoints.RequeueArgs{})
	h.work()

	heard := h.heardOf()
	assert.Equal(t, []string{"twice@example.com"}, heard)
}

// What a pause put off and what was parked while the endpoint was disabled go out in one order, that they
// were kept in.
func TestExternalWebhookDeliveriesPutOffByAPauseGoBeforeNewerOnesThatWereParked(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.publish("order.first@example.com")
	h.clock.Advance(time.Minute)
	h.publish("order.second@example.com")
	h.limit()
	h.work()
	refused := h.heardOf()
	h.clock.Advance(time.Minute)
	h.publish("order.third@example.com")
	h.enable(false)
	h.work()
	h.status.Store(http.StatusNoContent)

	h.enable(true)
	h.work()

	require.Equal(t, []string{"order.first@example.com"}, refused)
	heard := h.heardOf()
	assert.Equal(t, []string{"order.first@example.com", "order.second@example.com", "order.third@example.com"}, heard[len(refused):])
}

// A failed delivery whose retry did not come while the endpoint was disabled still has its job. An enable
// starts its retries anew, from an attempt made at once.
func TestExternalWebhookFailedDeliveryGoesOutAtOnceAfterAnEnable(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.status.Store(http.StatusServiceUnavailable)
	h.publish("retried@example.com")
	h.work()
	h.env.RetryFailedJobs(t, webhookendpoints.DeliverArgs{})
	h.work()
	spentBefore := lo.Map(h.jobsUnderWay(), func(j *rivertype.JobRow, _ int) int { return j.Attempt })

	h.restart(h.id)
	h.work()

	require.Equal(t, []int{2}, spentBefore)
	spent := lo.Map(h.jobsUnderWay(), func(j *rivertype.JobRow, _ int) int { return j.Attempt })
	assert.Equal(t, []int{1}, spent, "the first attempt of a new schedule")
	heard := h.heardOf()
	assert.Equal(t, []string{"retried@example.com", "retried@example.com", "retried@example.com"}, heard)
}

func TestExternalWebhookNewURLLeavesARetryItsTime(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.status.Store(http.StatusServiceUnavailable)
	h.publish("keeps.time@example.com")
	h.work()
	type try struct {
		id      int64
		at      time.Time
		attempt int
	}
	tryOf := func(j *rivertype.JobRow, _ int) try { return try{j.ID, j.ScheduledAt, j.Attempt} }
	before := lo.Map(h.jobsUnderWay(), tryOf)

	h.move(h.id)
	h.work()

	after := lo.Map(h.jobsUnderWay(), tryOf)
	require.NotEmpty(t, before)
	assert.Equal(t, before, after)
	heard := h.heardOf()
	assert.Equal(t, []string{"keeps.time@example.com"}, heard)
}

// pausedThenEnabled is a harness over transactions that really meet, whose endpoint refused one delivery with a
// pause and was enabled since. requeue runs the Requeue its enable queued, which still waits in the queue.
func pausedThenEnabled(t *testing.T) (h *webhookRedeliveriesHarness, requeue func() error) {
	t.Helper()
	h = newWebhookRedeliveriesHarness(t, testhelper.Committed())
	h.publish("raced@example.com")
	h.limit()
	h.work()
	h.status.Store(http.StatusNoContent)
	h.restart(h.id)
	queued := h.env.JobRowsOf(t, webhookendpoints.RequeueArgs{}.Kind())
	require.NotEmpty(t, queued)
	var args webhookendpoints.RequeueArgs
	require.NoError(t, json.Unmarshal(queued[len(queued)-1].EncodedArgs, &args))
	return h, func() error {
		// test writes: the Requeue is the operation under test, run beside another one
		return testhelper.Module[*webhookendpoints.Module](h.env).
			Requeue(context.WithoutCancel(t.Context()), h.env.DB.Scoped(fixtures.AcmeID), args, webhookendpoints.RequeueBatch).Err
	}
}

func TestExternalWebhookDeliveryIsSentOnceWhenTwoRequeuesMeet(t *testing.T) {
	h, requeue := pausedThenEnabled(t)
	release := h.env.HoldOpen(t, h.env.DB.Scoped(fixtures.AcmeID), func(ts *ent.Scoped) error {
		_, err := ts.WebhookEndpoint().Query().Where(webhookendpoint.URLHasSuffix(redeliveryPath)).ForUpdate().Only(t.Context())
		return err
	})

	errs := h.env.QueueBehind(t, release, testhelper.Writer{Name: "one", Run: requeue}, testhelper.Writer{Name: "other", Run: requeue})
	h.work()

	require.NoError(t, errs["one"])
	require.NoError(t, errs["other"])
	heard := h.heardOf()
	assert.Equal(t, []string{"raced@example.com", "raced@example.com"}, heard, "refused once, and sent once")
}

// The time of a job that was put off comes while a Requeue looks for the jobs that sleep.
func TestExternalWebhookDeliveryIsSentOnceWhenItsJobComesDueDuringTheRequeue(t *testing.T) {
	h, requeue := pausedThenEnabled(t)
	asleep := h.jobsUnderWay()
	require.NotEmpty(t, asleep)
	due, err := h.env.SQLDB.BeginTx(t.Context(), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = due.Rollback() })
	_, err = testhelper.RiverClientOn(t, h.env.SQLDB).JobRetryTx(t.Context(), due, asleep[0].ID)
	require.NoError(t, err)

	errDuring := requeue()
	require.NoError(t, due.Commit())
	h.env.TryPerformEnqueuedJobs(t, webhookendpoints.DeliverArgs{})
	heard := h.heardOf()
	errAfter := requeue()
	h.work()

	require.NoError(t, errDuring)
	require.NoError(t, errAfter)
	assert.Equal(t, []string{"raced@example.com", "raced@example.com"}, heard, "refused once, and sent once by its own job")
	heardAfter := h.heardOf()
	assert.Equal(t, heard, heardAfter, "a Requeue does not send again what was sent")
}
