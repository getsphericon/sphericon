package external_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/webhookattempt"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookattemptorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// webhookAttemptsHarness is the endpoint of a fixtures Workspace that hears of new Contacts, and its
// receiver, which answers what status says.
type webhookAttemptsHarness struct {
	t         *testing.T
	env       *testhelper.TestEnv
	clock     *testhelper.Clock
	status    *atomic.Int32
	workspace int64
	// manager reads and writes webhooks.
	manager *externalapi.Client
	id      externalapi.EntityID
}

func newWebhookAttemptsHarness(t *testing.T) *webhookAttemptsHarness {
	t.Helper()
	status := &atomic.Int32{}
	status.Store(http.StatusNoContent)
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(int(status.Load())) }))
	t.Cleanup(receiver.Close)
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.WithWebhookReceiver(receiver.URL))
	return &webhookAttemptsHarness{t: t, env: env, clock: clock, status: status, workspace: fixtures.RelayHooksID,
		manager: env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RelayHooksID, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)),
		id:      entityIDString(fixtures.WebhookRelayHooksID)}
}

// create makes a Contact, whose creation the endpoint hears of, and returns its id.
func (h *webhookAttemptsHarness) create(email string) int64 {
	h.t.Helper()
	// test writes: the Contact whose creation queues the delivery under test, which no row can hold.
	created, err := testhelper.Module[*contacts.Module](h.env).Create(h.t.Context(), scoped.New(h.env.DB, h.workspace), createdvia.API,
		contacts.CreateInput{Email: new(email)})
	require.NoError(h.t, err)
	return created.Contact.ID
}

// deliver creates a Contact and works its delivery once.
func (h *webhookAttemptsHarness) deliver(email string) {
	h.t.Helper()
	h.create(email)
	h.env.TryPerformEnqueuedJobs(h.t, jobs.WebhookEventArgs{}, webhookendpoints.DeliverArgs{})
}

// rows are the endpoint's stored attempts, newest first.
func (h *webhookAttemptsHarness) rows() []*ent.WebhookAttempt {
	h.t.Helper()
	rows, err := h.env.Unscoped.WebhookAttempt.Query().
		Where(webhookattempt.WebhookEndpointID(testhelper.Key(h.id))).Order(ent.Desc(webhookattempt.FieldID)).All(h.t.Context())
	require.NoError(h.t, err)
	return rows
}

// A delivery records its attempt: how it was made, what the receiver answered and the failure's kind.
func TestExternalWebhookAttemptsRecordWhatTheAppSent(t *testing.T) {
	for name, tc := range map[string]struct {
		answer int32
		kind   *webhookerror.Kind
	}{
		"a taken one":   {http.StatusNoContent, nil},
		"a refused one": {http.StatusServiceUnavailable, new(webhookerror.HTTPStatus)},
	} {
		t.Run(name, func(t *testing.T) {
			h := newWebhookAttemptsHarness(t)
			h.status.Store(tc.answer)

			h.deliver("attempt.recorded@example.com")

			rows := h.rows()
			require.Equal(t, []webhookattemptorigin.Origin{webhookattemptorigin.Schedule},
				lo.Map(rows, func(a *ent.WebhookAttempt, _ int) webhookattemptorigin.Origin { return a.Origin }))
			assert.Equal(t, new(int(tc.answer)), rows[0].HTTPStatus)
			assert.Equal(t, tc.kind, rows[0].ErrorKind)
			assert.Equal(t, "contact.created", rows[0].EventType)
			assert.NotEmpty(t, rows[0].DeliveryID)
		})
	}
}

func TestExternalWebhookTestDeliveryIsRecordedAsATest(t *testing.T) {
	h := newWebhookAttemptsHarness(t)
	tester := h.env.ExternalWithToken(t, h.env.ScopedBearerFor(t, fixtures.RelayHooksID, apitokens.ScopeWebhooksTest))
	form := &externalapi.TestWebhookInput{EventType: testhelper.ExternalSystemWebhook(systemevent.ContactCreated)}

	test, err := tester.WebhooksCreateTestDelivery(t.Context(), form, externalapi.WebhooksCreateTestDeliveryParams{WebhookID: h.id})

	require.NoError(t, err)
	assert.True(t, test.Delivered)
	origins := lo.Map(h.rows(), func(a *ent.WebhookAttempt, _ int) webhookattemptorigin.Origin { return a.Origin })
	assert.Equal(t, []webhookattemptorigin.Origin{webhookattemptorigin.Test}, origins)
}

// relayAttempts is the client of Relay Twin, whose second endpoint has the fixtures' attempts.
func relayAttempts(t *testing.T, scopes ...apitokens.Scope) *externalapi.Client {
	t.Helper()
	env := testhelper.Setup(t)
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RelayTwinID, scopes...))
}

func TestExternalWebhookAttemptsList(t *testing.T) {
	failed, delivered, test := int64(fixtures.WebhookAttemptRelayFailedID), int64(fixtures.WebhookAttemptRelayDeliveredID), int64(fixtures.WebhookAttemptRelayTestID)
	for name, tc := range map[string]struct {
		outcome        externalapi.OptWebhookAttemptOutcome
		page, pageSize int32
		ids            []int64
		total, pages   int32
	}{
		"newest first, the retained alone": {externalapi.OptWebhookAttemptOutcome{}, 1, 25, []int64{test, delivered, failed}, 3, 1},
		"the failed":                       {externalapi.NewOptWebhookAttemptOutcome(externalapi.WebhookAttemptOutcomeFailed), 1, 25, []int64{failed}, 1, 1},
		"the delivered":                    {externalapi.NewOptWebhookAttemptOutcome(externalapi.WebhookAttemptOutcomeDelivered), 1, 25, []int64{test, delivered}, 2, 1},
		"the second page":                  {externalapi.OptWebhookAttemptOutcome{}, 2, 1, []int64{delivered}, 3, 3},
	} {
		t.Run(name, func(t *testing.T) {
			c := relayAttempts(t, apitokens.ScopeWebhooksRead)
			params := externalapi.WebhookAttemptsListParams{
				WebhookID: entityIDString(fixtures.WebhookRelayTwinSecondID), Outcome: tc.outcome,
				Page: externalapi.NewOptInt32(tc.page), PageSize: externalapi.NewOptInt32(tc.pageSize),
			}

			got, err := c.WebhookAttemptsList(t.Context(), params)

			require.NoError(t, err)
			ids := lo.Map(got.Items, func(a externalapi.WebhookAttemptResource, _ int) int64 { return testhelper.Key(a.ID) })
			assert.Equal(t, tc.ids, ids)
			assert.Equal(t, tc.total, got.TotalItems, "the totals are those of the filtered list")
			assert.Equal(t, tc.pages, got.TotalPages)
		})
	}
}

func TestExternalWebhookAttemptReadsHowItWasMade(t *testing.T) {
	c := relayAttempts(t, apitokens.ScopeWebhooksRead)
	params := externalapi.WebhookAttemptsGetParams{WebhookAttemptID: entityIDString(fixtures.WebhookAttemptRelayFailedID)}

	read, err := c.WebhookAttemptsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.WebhookAttemptOriginSchedule, read.Origin)
	assert.Equal(t, externalapi.WebhookAttemptOutcomeFailed, read.Outcome)
	assert.Equal(t, int32(http.StatusServiceUnavailable), read.Status.Value)
	assert.Equal(t, externalapi.WebhookErrorKindHTTPStatus, read.Kind.Value)
	assert.Equal(t, "contact.created", read.EventType)
	assert.Equal(t, entityIDString(fixtures.WebhookRelayTwinSecondID), read.WebhookID)
	assert.Equal(t, "evt_relay_failed", read.DeliveryID)
}

func TestExternalWebhookAttemptOfADeliveryThatArrivedHasNoKind(t *testing.T) {
	c := relayAttempts(t, apitokens.ScopeWebhooksRead)
	params := externalapi.WebhookAttemptsGetParams{WebhookAttemptID: entityIDString(fixtures.WebhookAttemptRelayDeliveredID)}

	read, err := c.WebhookAttemptsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.WebhookAttemptOutcomeDelivered, read.Outcome)
	assert.Equal(t, int32(http.StatusNoContent), read.Status.Value)
	assert.False(t, read.Kind.Set)
}

func TestExternalWebhookAttemptsAreReadOnlyWithTheWebhooksReadScope(t *testing.T) {
	for name, read := range map[string]func(context.Context, *externalapi.Client) error{
		"list": func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.WebhookAttemptsList(ctx, externalapi.WebhookAttemptsListParams{WebhookID: entityIDString(fixtures.WebhookRelayTwinSecondID)})
			return err
		},
		"get": func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.WebhookAttemptsGet(ctx, externalapi.WebhookAttemptsGetParams{WebhookAttemptID: entityIDString(fixtures.WebhookAttemptRelayFailedID)})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			c := relayAttempts(t, apitokens.ScopeContactsRead)

			err := read(t.Context(), c)

			testhelper.ExternalRefusal(t, err, http.StatusForbidden)
		})
	}
}

func TestExternalWebhookAttemptsOfAnotherWorkspacesEndpointAreNotFound(t *testing.T) {
	c := relayAttempts(t, apitokens.ScopeWebhooksRead)

	_, err := c.WebhookAttemptsList(t.Context(), externalapi.WebhookAttemptsListParams{WebhookID: entityIDString(fixtures.WebhookGlobexID)})

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExternalWebhookAttemptOlderThanThirtyDaysIsNotRead(t *testing.T) {
	c := relayAttempts(t, apitokens.ScopeWebhooksRead)
	params := externalapi.WebhookAttemptsGetParams{WebhookAttemptID: entityIDString(fixtures.WebhookAttemptRelayOldID)}

	_, err := c.WebhookAttemptsGet(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExternalWebhookAttemptsOlderThanThirtyDaysArePruned(t *testing.T) {
	env := testhelper.Setup(t)
	env.EnqueueJob(t, jobs.PruneWebhookAttemptsArgs{})

	env.PerformEnqueuedJobs(t, jobs.PruneWebhookAttemptsArgs{})

	kept := env.Unscoped.WebhookAttempt.Query().Where(webhookattempt.WebhookEndpointID(fixtures.WebhookRelayTwinSecondID)).
		Order(ent.Asc(webhookattempt.FieldID)).IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.WebhookAttemptRelayFailedID, fixtures.WebhookAttemptRelayDeliveredID, fixtures.WebhookAttemptRelayTestID}, kept)
}
