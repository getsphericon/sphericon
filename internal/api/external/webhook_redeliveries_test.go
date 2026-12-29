package external_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/riverqueue/river/rivertype"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// received is one request the receiver of a redelivery harness got.
type received struct {
	path   string
	header http.Header
	body   []byte
}

// redeliveryPath is where the harness's endpoint receives, which tells its requests from those of the
// Workspace's other endpoints.
const redeliveryPath = "/hooks/redelivery"

type webhookRedeliveriesHarness struct {
	*webhookAttemptsHarness

	mu       sync.Mutex
	requests []received
	writer   *externalapi.Client
	// retryAfter is the Retry-After the receiver answers with, none while empty.
	retryAfter atomic.Value
	// during runs while the endpoint's receiver has a request, between what it decides to answer and the
	// answer.
	during atomic.Pointer[func()]
}

func newWebhookRedeliveriesHarness(t *testing.T, opts ...testhelper.Option) *webhookRedeliveriesHarness {
	t.Helper()
	status := &atomic.Int32{}
	status.Store(http.StatusNoContent)
	h := &webhookRedeliveriesHarness{}
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		h.mu.Lock()
		h.requests = append(h.requests, received{path: r.URL.Path, header: r.Header.Clone(), body: body})
		h.mu.Unlock()
		if after, ok := h.retryAfter.Load().(string); ok {
			w.Header().Set("Retry-After", after)
		}
		answer := int(status.Load())
		if during := h.during.Load(); during != nil && r.URL.Path == redeliveryPath {
			(*during)()
		}
		w.WriteHeader(answer)
	}))
	t.Cleanup(receiver.Close)
	clock := testhelper.NewClock(time.Now().Truncate(time.Second))
	env := testhelper.Setup(t, append(opts, testhelper.WithClock(clock.Now), testhelper.WithWebhookReceiver(receiver.URL))...)
	manager := env.ExternalScoped(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)
	h.webhookAttemptsHarness = &webhookAttemptsHarness{t: t, env: env, clock: clock, status: status, manager: manager,
		contacts: env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeContactsErase)}
	h.writer = manager
	h.id = h.subscribe()
	return h
}

// subscribe makes an endpoint at the harness's URL that hears of new Contacts, and returns its id.
func (h *webhookRedeliveriesHarness) subscribe() externalapi.EntityID {
	h.t.Helper()
	// test writes: the endpoint whose deliveries are under test
	created, err := h.manager.WebhooksCreate(h.t.Context(), &externalapi.CreateWebhookInput{
		URL:        "https://example.com" + redeliveryPath,
		EventTypes: []externalapi.WebhookEventSelectionInput{testhelper.ExternalSystemWebhook(systemevent.ContactCreated)},
	}, externalapi.WebhooksCreateParams{})
	require.NoError(h.t, err)
	return created.Response.ID
}

// requestsOf are the requests the receiver got for the delivery, in the order it got them.
func (h *webhookRedeliveriesHarness) requestsOf(deliveryID string) []received {
	h.mu.Lock()
	defer h.mu.Unlock()
	return lo.Filter(h.requests, func(r received, _ int) bool { return r.header.Get(standardwebhooks.HeaderWebhookID) == deliveryID })
}

// deliverOne makes the Contact the endpoint hears of and returns the delivery's id.
func (h *webhookRedeliveriesHarness) deliverOne(email string) (contactID externalapi.EntityID, deliveryID string) {
	h.t.Helper()
	// test writes: the Contact whose creation the endpoint hears of
	c, err := h.contacts.ContactsCreate(h.t.Context(), &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email))}, externalapi.ContactsCreateParams{})
	require.NoError(h.t, err)
	h.env.TryPerformEnqueuedJobs(h.t, jobs.WebhookEventArgs{}, webhookendpoints.DeliverArgs{})
	return c.Response.ID, h.list(externalapi.OptWebhookAttemptOutcome{}, 1, 1).Items[0].DeliveryID
}

func (h *webhookRedeliveriesHarness) redeliver(deliveryID string) (*externalapi.WebhookRedelivery, error) {
	// test writes: the Redelivery under test
	return h.writer.WebhookRedeliveriesCreate(h.t.Context(), &externalapi.RedeliverWebhookInput{DeliveryID: deliveryID},
		externalapi.WebhookRedeliveriesCreateParams{WebhookID: h.id})
}

func TestExternalWebhookRedeliverySendsTheSameBodyAndIDSignedAgain(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	_, deliveryID := h.deliverOne("redeliver.same@example.com")
	// The Workspace's other endpoints hear of the Contact too, so the first requests are several.
	first := h.requestsOf(deliveryID)
	firstBodies := lo.Map(first, func(r received, _ int) []byte { return r.body })

	h.clock.Advance(time.Minute)
	accepted, err := h.redeliver(deliveryID)
	require.NoError(t, err)
	assert.Equal(t, deliveryID, accepted.DeliveryID)
	assert.Equal(t, first, h.requestsOf(deliveryID), "202 queues the send: nothing went out yet")
	h.env.TryPerformEnqueuedJobs(t, webhookendpoints.RedeliverArgs{})

	sent := h.requestsOf(deliveryID)
	assert.Equal(t, first, sent[:len(first)], "the first requests are as they were")
	sentAgain := sent[len(first):]
	again := lo.FirstOrEmpty(sentAgain)
	assert.Equal(t, []received{again}, sentAgain, "exactly one request went out")
	assert.Contains(t, firstBodies, again.body, "the same body as the first delivery")
	assert.Equal(t, deliveryID, again.header.Get(standardwebhooks.HeaderWebhookID))
	firstTimestamps := lo.Map(first, func(r received, _ int) string { return r.header.Get(standardwebhooks.HeaderWebhookTimestamp) })
	assert.NotContains(t, firstTimestamps, again.header.Get(standardwebhooks.HeaderWebhookTimestamp), "signed at the time of sending")
	assert.NotEmpty(t, again.header.Get(standardwebhooks.HeaderWebhookSignature))

	attempts := h.list(externalapi.OptWebhookAttemptOutcome{}, 1, 25)
	require.EqualValues(t, 2, attempts.TotalItems)
	assert.Equal(t, externalapi.WebhookAttemptOriginRedelivery, attempts.Items[0].Origin)
	assert.Equal(t, externalapi.WebhookAttemptOutcomeDelivered, attempts.Items[0].Outcome)
	assert.Equal(t, deliveryID, attempts.Items[0].DeliveryID)
	assert.Equal(t, externalapi.WebhookAttemptOriginSchedule, attempts.Items[1].Origin)
}

func TestExternalWebhookRedeliveryThatFailsIsOneAttemptAndLeavesTheFailureRunAlone(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	_, deliveryID := h.deliverOne("redeliver.failing@example.com")

	h.status.Store(http.StatusServiceUnavailable)
	_, err := h.redeliver(deliveryID)
	require.NoError(t, err)
	h.env.PerformEnqueuedJobs(t, webhookendpoints.RedeliverArgs{})

	attempts := h.list(externalapi.NewOptWebhookAttemptOutcome(externalapi.WebhookAttemptOutcomeFailed), 1, 25)
	require.EqualValues(t, 1, attempts.TotalItems, "one attempt, with no retry scheduled")
	assert.Equal(t, externalapi.WebhookAttemptOriginRedelivery, attempts.Items[0].Origin)
	states := lo.Map(h.env.JobRowsOf(t, webhookendpoints.RedeliverArgs{}.Kind()), func(r *rivertype.JobRow, _ int) rivertype.JobState { return r.State })
	assert.Equal(t, []rivertype.JobState{rivertype.JobStateCompleted}, states, "a failed redelivery is not retried: its job is done")

	hook, err := h.manager.WebhooksGet(t.Context(), externalapi.WebhooksGetParams{WebhookID: h.id})
	require.NoError(t, err)
	assert.False(t, hook.Response.Failure.Set, "the failure run is unchanged")
	assert.True(t, hook.Response.Enabled)
}

func TestExternalWebhookRedeliveryIsRefusedOrNotFound(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	contactID, deliveryID := h.deliverOne("redeliver.refused@example.com")

	_, err := h.redeliver("evt_unknown")
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	reader := h.env.ExternalScoped(t, apitokens.ScopeWebhooksRead)
	_, err = reader.WebhookRedeliveriesCreate(t.Context(), &externalapi.RedeliverWebhookInput{DeliveryID: deliveryID},
		externalapi.WebhookRedeliveriesCreateParams{WebhookID: h.id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	// Disabled: 409 with its code.
	hook, err := h.manager.WebhooksGet(t.Context(), externalapi.WebhooksGetParams{WebhookID: h.id})
	require.NoError(t, err)
	_, err = h.manager.WebhooksUpdate(t.Context(), &externalapi.UpdateWebhookInput{Enabled: externalapi.NewOptBool(false)},
		externalapi.WebhooksUpdateParams{WebhookID: h.id, IfMatch: hook.ETag})
	require.NoError(t, err)
	_, err = h.redeliver(deliveryID)
	problem := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Equal(t, externalapi.ProblemCodeWebhookEndpointDisabled, problem.Code)
	hook, err = h.manager.WebhooksGet(t.Context(), externalapi.WebhooksGetParams{WebhookID: h.id})
	require.NoError(t, err)
	_, err = h.manager.WebhooksUpdate(t.Context(), &externalapi.UpdateWebhookInput{Enabled: externalapi.NewOptBool(true)},
		externalapi.WebhooksUpdateParams{WebhookID: h.id, IfMatch: hook.ETag})
	require.NoError(t, err)

	// Erased with its Contact: 404.
	require.NoError(t, h.contacts.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ContactID: contactID}))
	_, err = h.redeliver(deliveryID)
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExternalWebhookDeliveriesOlderThanThirtyDaysArePruned(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	start := h.clock.Now()
	_, old := h.deliverOne("redeliver.old@example.com")

	h.clock.Advance(30*24*time.Hour + time.Hour)
	_, young := h.deliverOne("redeliver.young@example.com")
	_, err := h.redeliver(old)
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	h.env.EnqueueJob(t, jobs.PruneWebhookDeliveriesArgs{})
	h.env.PerformEnqueuedJobs(t, jobs.PruneWebhookDeliveriesArgs{})

	// Back at the time the old delivery was kept, it would be sent again if the job had not deleted it.
	h.clock.Set(start)
	_, err = h.redeliver(old)
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = h.redeliver(young)
	require.NoError(t, err, "pruning keeps the deliveries within 30 days")
}
