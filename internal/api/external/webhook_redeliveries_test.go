package external_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/webhookdelivery"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookattemptorigin"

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
	h.webhookAttemptsHarness = &webhookAttemptsHarness{t: t, env: env, clock: clock, status: status, workspace: fixtures.RelayHooksID,
		manager: env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RelayHooksID, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)),
		id:      entityIDString(fixtures.WebhookRelayHooksID)}
	return h
}

// requestsOf are the requests the receiver got for the delivery, in the order it got them.
func (h *webhookRedeliveriesHarness) requestsOf(deliveryID string) []received {
	h.mu.Lock()
	defer h.mu.Unlock()
	return lo.Filter(h.requests, func(r received, _ int) bool { return r.header.Get(standardwebhooks.HeaderWebhookID) == deliveryID })
}

// keptHarness is a redelivery harness whose endpoint is the fixture one of Relay Kept with the id: its
// deliveries, its attempts and its pause are rows.
func keptHarness(t *testing.T, endpointID int64) *webhookRedeliveriesHarness {
	t.Helper()
	h := newWebhookRedeliveriesHarness(t)
	h.workspace, h.id = fixtures.RelayKeptID, entityIDString(endpointID)
	h.manager = h.env.ExternalWithToken(t, h.env.ScopedBearerFor(t, fixtures.RelayKeptID, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite))
	return h
}

// deliverOne makes the Contact the endpoint hears of and returns the delivery's id.
func (h *webhookRedeliveriesHarness) deliverOne(email string) (deliveryID string) {
	h.t.Helper()
	h.create(email)
	h.env.TryPerformEnqueuedJobs(h.t, jobs.WebhookEventArgs{}, webhookendpoints.DeliverArgs{})
	return h.rows()[0].DeliveryID
}

func (h *webhookRedeliveriesHarness) redeliver(deliveryID string) (*externalapi.WebhookRedelivery, error) {
	// test writes: the Redelivery is what every caller checks
	return h.manager.WebhookRedeliveriesCreate(h.t.Context(), &externalapi.RedeliverWebhookInput{DeliveryID: deliveryID},
		externalapi.WebhookRedeliveriesCreateParams{WebhookID: h.id})
}

// askAgain asks for another Redelivery beside the one a test sends.
func (h *webhookRedeliveriesHarness) askAgain(deliveryID string) {
	h.t.Helper()
	// test writes: an earlier or a further Redelivery, whose queued job no row can hold.
	require.NoError(h.t, testhelper.Module[*webhookendpoints.Module](h.env).
		RequestRedelivery(h.t.Context(), scoped.New(h.env.DB, h.workspace), testhelper.Key(h.id), deliveryID))
}

// endpointRow is the endpoint as the application reads it.
func (h *webhookRedeliveriesHarness) endpointRow(id externalapi.EntityID) webhookendpoints.Endpoint {
	h.t.Helper()
	e, err := testhelper.Module[*webhookendpoints.Module](h.env).Get(h.t.Context(), scoped.New(h.env.DB, h.workspace), testhelper.Key(id))
	require.NoError(h.t, err)
	return e
}

// failures is how many deliveries the endpoint says failed in a row.
func (h *webhookRedeliveriesHarness) failures() int {
	h.t.Helper()
	return lo.FromPtr(webhookendpoints.HealthOf(h.endpointRow(h.id).WebhookEndpoint).ConsecutiveFailures)
}

func TestExternalWebhookRedeliverySendsTheSameBodyAndIDSignedAgain(t *testing.T) {
	h := keptHarness(t, fixtures.WebhookRelayKeptSentID)
	stored := h.env.Unscoped.WebhookDelivery.GetX(t.Context(), fixtures.WebhookDeliveryRelayKeptSentID)

	accepted, err := h.redeliver(stored.DeliveryID)

	require.NoError(t, err)
	assert.Equal(t, stored.DeliveryID, accepted.DeliveryID)
	queued := h.got()
	assert.Empty(t, queued, "202 queues the send: nothing went out yet")
	h.env.TryPerformEnqueuedJobs(t, webhookendpoints.RedeliverArgs{})
	sent := h.got()
	again := lo.FirstOrEmpty(sent)
	assert.Equal(t, []received{again}, sent, "exactly one request went out")
	assert.Equal(t, stored.Body, again.body, "the same body as the first delivery")
	assert.Equal(t, stored.DeliveryID, again.header.Get(standardwebhooks.HeaderWebhookID))
	signedAt := again.header.Get(standardwebhooks.HeaderWebhookTimestamp)
	assert.Equal(t, strconv.FormatInt(h.clock.Now().Unix(), 10), signedAt, "signed at the time of sending")
	assert.NotEmpty(t, again.header.Get(standardwebhooks.HeaderWebhookSignature))
	made := lo.Map(h.rows(), func(a *ent.WebhookAttempt, _ int) string {
		return fmt.Sprintf("%s %s %v", a.Origin, a.DeliveryID, a.ErrorKind == nil)
	})
	assert.Equal(t, []string{"redelivery msg_kept_sent true", "schedule msg_kept_sent true"}, made)
}

func TestExternalWebhookRedeliveryThatFailsIsOneAttemptAndLeavesTheFailureRunAlone(t *testing.T) {
	h := keptHarness(t, fixtures.WebhookRelayKeptSentID)
	h.status.Store(http.StatusServiceUnavailable)

	_, err := h.redeliver("msg_kept_sent")

	require.NoError(t, err)
	h.env.PerformEnqueuedJobs(t, webhookendpoints.RedeliverArgs{})
	failed := lo.FilterMap(h.rows(), func(a *ent.WebhookAttempt, _ int) (webhookattemptorigin.Origin, bool) {
		return a.Origin, a.ErrorKind != nil
	})
	require.Equal(t, []webhookattemptorigin.Origin{webhookattemptorigin.Redelivery}, failed, "one attempt, with no retry scheduled")
	states := lo.Map(h.env.JobRowsOf(t, webhookendpoints.RedeliverArgs{}.Kind()), func(r *rivertype.JobRow, _ int) rivertype.JobState { return r.State })
	assert.Equal(t, []rivertype.JobState{rivertype.JobStateCompleted}, states, "a failed redelivery is not retried: its job is done")
	failures := h.failures()
	assert.Zero(t, failures, "the failure run is unchanged")
	enabled := webhookendpoints.IsEnabled(h.endpointRow(h.id).WebhookEndpoint)
	assert.True(t, enabled)
}

func TestExternalWebhookRedeliveryOfAnUnknownDeliveryIsNotFound(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)

	_, err := h.redeliver("evt_unknown")

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	queued := h.env.JobSchedules(t, webhookendpoints.RedeliverArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestExternalWebhookRedeliveryTakesTheWebhooksWriteScope(t *testing.T) {
	h := keptHarness(t, fixtures.WebhookRelayKeptSentID)
	reader := h.env.ExternalWithToken(t, h.env.ScopedBearerFor(t, h.workspace, apitokens.ScopeWebhooksRead))

	_, err := reader.WebhookRedeliveriesCreate(t.Context(), &externalapi.RedeliverWebhookInput{DeliveryID: "msg_kept_sent"},
		externalapi.WebhookRedeliveriesCreateParams{WebhookID: h.id})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	queued := h.env.JobSchedules(t, webhookendpoints.RedeliverArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestExternalWebhookRedeliveryToADisabledEndpointIsRefused(t *testing.T) {
	h := keptHarness(t, fixtures.WebhookRelayKeptDisabledID)

	_, err := h.redeliver("msg_kept_gone")

	problem := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Equal(t, externalapi.ProblemCodeWebhookEndpointDisabled, problem.Code)
	queued := h.env.JobSchedules(t, webhookendpoints.RedeliverArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestExternalWebhookDeliveryOlderThanThirtyDaysIsNotRedelivered(t *testing.T) {
	h := keptHarness(t, fixtures.WebhookRelayKeptSentID)

	_, err := h.redeliver("msg_kept_old")

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	queued := h.env.JobSchedules(t, webhookendpoints.RedeliverArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestExternalWebhookDeliveriesOlderThanThirtyDaysArePruned(t *testing.T) {
	h := keptHarness(t, fixtures.WebhookRelayKeptSentID)
	h.env.EnqueueJob(t, jobs.PruneWebhookDeliveriesArgs{})

	h.env.PerformEnqueuedJobs(t, jobs.PruneWebhookDeliveriesArgs{})

	kept := h.env.Unscoped.WebhookDelivery.Query().Where(webhookdelivery.WebhookEndpointID(testhelper.Key(h.id))).AllX(t.Context())
	ids := lo.Map(kept, func(d *ent.WebhookDelivery, _ int) string { return d.DeliveryID })
	assert.Equal(t, []string{"msg_kept_sent"}, ids, "pruning keeps the deliveries within 30 days")
}
