package external_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/webhookdelivery"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"

	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// publish makes a Contact, whose creation the endpoint hears of, and queues the delivery of it, which
// no worker has reached yet. It returns the Contact's id.
func (h *webhookRedeliveriesHarness) publish(email string) int64 {
	h.t.Helper()
	id := h.create(email)
	h.env.PerformEnqueuedJobs(h.t, jobs.WebhookEventArgs{})
	return id
}

// edit changes the endpoint of the id, as its owner does.
func (h *webhookRedeliveriesHarness) edit(id externalapi.EntityID, in webhookendpoints.UpdateInput) {
	h.t.Helper()
	in.Guard = func(context.Context, *scoped.WorkspaceLocked) error { return nil }
	// test writes: the owner's edit, part of the order of events whose deliveries are under test.
	_, err := testhelper.Module[*webhookendpoints.Module](h.env).Update(h.t.Context(), scoped.New(h.env.DB, h.workspace), testhelper.Key(id), in)
	require.NoError(h.t, err)
}

// enable turns the endpoint on or off.
func (h *webhookRedeliveriesHarness) enable(enabled bool) {
	h.t.Helper()
	h.edit(h.id, webhookendpoints.UpdateInput{Enabled: patch.Set(enabled)})
}

// restart disables the endpoint of the id and enables it again, which ends the pause of its receiver.
func (h *webhookRedeliveriesHarness) restart(id externalapi.EntityID) {
	h.t.Helper()
	h.edit(id, webhookendpoints.UpdateInput{Enabled: patch.Set(false)})
	h.edit(id, webhookendpoints.UpdateInput{Enabled: patch.Set(true)})
}

// move gives the endpoint of the id another URL, at which the same receiver answers.
func (h *webhookRedeliveriesHarness) move(id externalapi.EntityID) {
	h.t.Helper()
	h.edit(id, webhookendpoints.UpdateInput{URL: patch.Set("https://example.com" + redeliveryPath + "?moved")})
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
	return lo.Map(h.rows(), func(a *ent.WebhookAttempt, _ int) string {
		if a.ErrorKind == nil {
			return "delivered "
		}
		return "failed " + string(*a.ErrorKind)
	})
}

// jobsUnderWay are the delivery jobs of the endpoint that still wait or are to be tried again.
func (h *webhookRedeliveriesHarness) jobsUnderWay() []*rivertype.JobRow {
	h.t.Helper()
	return lo.Filter(h.env.JobRowsOf(h.t, webhookendpoints.DeliverArgs{}.Kind()), func(j *rivertype.JobRow, _ int) bool {
		var args webhookendpoints.DeliverArgs
		require.NoError(h.t, json.Unmarshal(j.EncodedArgs, &args))
		return args.EndpointID == testhelper.Key(h.id) && j.FinalizedAt == nil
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
	recorded := lo.Map(h.rows(), func(a *ent.WebhookAttempt, _ int) string { return a.DeliveryID })
	carried := lo.Map(h.got(), func(r received, _ int) string { return r.header.Get(standardwebhooks.HeaderWebhookID) })
	assert.ElementsMatch(t, recorded, carried, "each goes out under the id its attempt is found by")
	kept := h.env.Unscoped.WebhookDelivery.Query().Where(webhookdelivery.WebhookEndpointID(testhelper.Key(h.id))).AllX(t.Context())
	stored := lo.Map(kept, func(d *ent.WebhookDelivery, _ int) []byte { return d.Body })
	sent := lo.Map(h.got(), func(r received, _ int) []byte { return r.body })
	assert.ElementsMatch(t, stored, sent, "what is kept for a Redelivery is what was sent")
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

// expiredAttempt is the endpoint's one failed attempt: that of the delivery that was too old.
func expiredAttempt(h *webhookRedeliveriesHarness) *ent.WebhookAttempt {
	h.t.Helper()
	failed := lo.Filter(h.rows(), func(a *ent.WebhookAttempt, _ int) bool { return a.ErrorKind != nil })
	require.Equal(h.t, []webhookerror.Kind{webhookerror.Expired},
		lo.Map(failed, func(a *ent.WebhookAttempt, _ int) webhookerror.Kind { return *a.ErrorKind }))
	return failed[0]
}

func TestExternalWebhookDeliveryTooOldWhenTheEndpointIsEnabledIsNotSent(t *testing.T) {
	h := keptHarness(t, fixtures.WebhookRelayKeptDisabledID)

	_, err := h.manager.WebhooksUpdate(t.Context(), &externalapi.UpdateWebhookInput{Enabled: externalapi.NewOptBool(true)},
		externalapi.WebhooksUpdateParams{WebhookID: h.id, IfMatch: testhelper.ETag(1)})

	require.NoError(t, err)
	h.work()
	heard := h.heardOf()
	assert.Equal(t, []string{"msg_kept_parked_young@relay.test"}, heard)
	expired := expiredAttempt(h)
	assert.Equal(t, "msg_kept_parked_old", expired.DeliveryID)
	assert.Nil(t, expired.HTTPStatus, "no request was made")
	failures := h.failures()
	assert.Zero(t, failures, "it is no failure of the endpoint")
}

func TestExternalWebhookExpiredDeliveryIsListedAsExpired(t *testing.T) {
	h := keptHarness(t, fixtures.WebhookRelayKeptExpiredID)
	params := externalapi.WebhookAttemptsListParams{WebhookID: h.id, Outcome: externalapi.NewOptWebhookAttemptOutcome(externalapi.WebhookAttemptOutcomeFailed)}

	failures, err := h.manager.WebhookAttemptsList(t.Context(), params)

	require.NoError(t, err)
	kinds := lo.Map(failures.Items, func(a externalapi.WebhookAttemptResource, _ int) externalapi.WebhookErrorKind { return a.Kind.Value })
	require.Equal(t, []externalapi.WebhookErrorKind{externalapi.WebhookErrorKindExpired}, kinds)
	assert.False(t, failures.Items[0].Status.Set)
}

func TestExternalWebhookExpiredDeliveryIsListedAsExpiredInTheFrontend(t *testing.T) {
	h := keptHarness(t, fixtures.WebhookRelayKeptExpiredID)
	owner := h.env.SiteActor(t, fixtures.RelayOwnerEmail)
	params := siteapi.SiteWebhookAttemptsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](h.workspace), WebhookID: siteapi.EntityID(h.id),
		Outcome: siteapi.NewOptWebhookAttemptOutcome(siteapi.WebhookAttemptOutcomeFailed),
	}

	onSite, err := owner.SiteWebhookAttemptsList(t.Context(), params)

	require.NoError(t, err)
	kinds := lo.Map(onSite.Items, func(a siteapi.SiteWebhookAttempt, _ int) siteapi.WebhookErrorKind { return a.ErrorKind.Value })
	assert.Equal(t, []siteapi.WebhookErrorKind{siteapi.WebhookErrorKindExpired}, kinds)
}

func TestExternalWebhookExpiredDeliveryCanBeRedelivered(t *testing.T) {
	h := keptHarness(t, fixtures.WebhookRelayKeptExpiredID)

	_, err := h.redeliver("msg_kept_expired")

	require.NoError(t, err)
	h.work()
	heard := h.heardOf()
	assert.Equal(t, []string{"msg_kept_expired@relay.test"}, heard)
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

// erases deletes the Contact as a script does.
func (h *webhookRedeliveriesHarness) erases(contactID int64) error {
	eraser := h.env.ExternalWithToken(h.t, h.env.ScopedBearerFor(h.t, h.workspace, apitokens.ScopeContactsErase))
	// test writes: the erasure is what every caller checks
	return eraser.ContactsDelete(h.t.Context(), externalapi.ContactsDeleteParams{ContactID: entityIDString(contactID)})
}

// An erased Contact's deliveries go with it, the one still parked and the one already sent and kept for a
// Redelivery: neither can be sent any more.
func TestExternalWebhookKeptDeliveriesGoWithTheirErasedContact(t *testing.T) {
	h := keptHarness(t, fixtures.WebhookRelayKeptDisabledID)

	err := h.erases(fixtures.ContactRelayKeptID)

	require.NoError(t, err)
	kept := h.env.Unscoped.WebhookDelivery.Query().Where(webhookdelivery.WorkspaceID(h.workspace)).AllX(t.Context())
	ids := lo.Map(kept, func(d *ent.WebhookDelivery, _ int) string { return d.DeliveryID })
	assert.ElementsMatch(t, []string{
		"msg_kept_old", "msg_kept_gone", "msg_kept_parked_old", "msg_kept_waiting", "msg_kept_late", "msg_kept_expired",
	}, ids)
}

func TestExternalWebhookQueuedDeliveryGoesWithItsErasedContact(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	waiting := h.publish("erased.waiting@example.com")

	err := h.erases(waiting)

	require.NoError(t, err)
	h.work()
	heard := h.heardOf()
	assert.Empty(t, heard)
	attempts := h.attempts()
	assert.Empty(t, attempts)
}

func TestExternalWebhookDeliveriesThatWaitGoWithADeletedEndpoint(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.publish("deleted.parked@example.com")
	h.enable(false)
	h.work()
	h.enable(true)
	h.publish("deleted.waiting@example.com")

	err := h.manager.WebhooksDelete(t.Context(), externalapi.WebhooksDeleteParams{WebhookID: h.id})

	require.NoError(t, err)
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
			Requeue(context.WithoutCancel(t.Context()), scoped.New(h.env.DB, h.workspace), args, webhookendpoints.RequeueBatch).Err
	}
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
