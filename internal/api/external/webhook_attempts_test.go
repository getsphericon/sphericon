package external_test

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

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

// webhookAttemptsHarness is an endpoint of the Acme Workspace subscribed to contact.created, whose
// receiver answers what status says, and the token that manages and reads it.
type webhookAttemptsHarness struct {
	t      *testing.T
	env    *testhelper.TestEnv
	clock  *testhelper.Clock
	status *atomic.Int32
	// manager reads and writes webhooks, contacts creates the Contact the endpoint hears of, and
	// tester sends the test delivery: a fixture token has exactly the scopes of one family.
	manager, contacts, tester *externalapi.Client
	id                        externalapi.EntityID
}

func newWebhookAttemptsHarness(t *testing.T) *webhookAttemptsHarness {
	t.Helper()
	status := &atomic.Int32{}
	status.Store(http.StatusNoContent)
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(int(status.Load())) }))
	t.Cleanup(receiver.Close)
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.WithWebhookReceiver(receiver.URL))
	manager := env.ExternalScoped(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)
	// test writes: the endpoint is subscribed to the Contact's creation alone, which is the event every caller delivers and reads the attempts of
	created, err := manager.WebhooksCreate(t.Context(), &externalapi.CreateWebhookInput{
		URL:        "https://example.com/hooks/attempts",
		EventTypes: []externalapi.WebhookEventSelectionInput{testhelper.ExternalSystemWebhook(systemevent.ContactCreated)},
	}, externalapi.WebhooksCreateParams{})
	require.NoError(t, err)
	return &webhookAttemptsHarness{t: t, env: env, clock: clock, status: status, manager: manager,
		contacts: env.ExternalScoped(t, apitokens.ScopeContactsWrite), tester: env.ExternalScoped(t, apitokens.ScopeWebhooksTest), id: created.Response.ID}
}

// deliver creates a Contact, which the endpoint is subscribed to, and works its delivery once.
func (h *webhookAttemptsHarness) deliver(email string) {
	h.t.Helper()
	// test writes: the Contact's creation is the event whose delivery every caller reads back as an attempt
	_, err := h.contacts.ContactsCreate(h.t.Context(), &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email))}, externalapi.ContactsCreateParams{})
	require.NoError(h.t, err)
	h.env.TryPerformEnqueuedJobs(h.t, jobs.WebhookEventArgs{}, webhookendpoints.DeliverArgs{})
}

func (h *webhookAttemptsHarness) list(outcome externalapi.OptWebhookAttemptOutcome, page, pageSize int32) *externalapi.WebhookAttemptPage {
	h.t.Helper()
	got, err := h.manager.WebhookAttemptsList(h.t.Context(), externalapi.WebhookAttemptsListParams{
		WebhookID: h.id, Outcome: outcome, Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize),
	})
	require.NoError(h.t, err)
	return got
}

func TestExternalWebhookAttemptsListWhatTheAppSentAndHowItWasMade(t *testing.T) {
	h := newWebhookAttemptsHarness(t)
	ctx := t.Context()

	h.status.Store(http.StatusServiceUnavailable)
	h.deliver("attempt.failed@example.com")
	h.status.Store(http.StatusNoContent)
	h.deliver("attempt.delivered@example.com")
	test, err := h.tester.WebhooksCreateTestDelivery(ctx, &externalapi.TestWebhookInput{EventType: testhelper.ExternalSystemWebhook(systemevent.ContactCreated)},
		externalapi.WebhooksCreateTestDeliveryParams{WebhookID: h.id})
	require.NoError(t, err)
	require.True(t, test.Delivered)

	all := h.list(externalapi.OptWebhookAttemptOutcome{}, 1, 25)
	made := lo.Map(all.Items, func(a externalapi.WebhookAttemptResource, _ int) string {
		return string(a.Origin) + " " + string(a.Outcome)
	})
	require.Equal(t, []string{"test delivered", "schedule delivered", "schedule failed"}, made, "newest first")
	testAttempt, deliveredAttempt, failedAttempt := all.Items[0], all.Items[1], all.Items[2]
	assert.EqualValues(t, 3, all.TotalItems)
	assert.EqualValues(t, 1, all.TotalPages)

	assert.Equal(t, externalapi.WebhookAttemptOriginTest, testAttempt.Origin)
	assert.Equal(t, externalapi.WebhookAttemptOutcomeDelivered, testAttempt.Outcome)
	assert.Equal(t, externalapi.WebhookAttemptOriginSchedule, deliveredAttempt.Origin)
	assert.Equal(t, externalapi.WebhookAttemptOutcomeDelivered, deliveredAttempt.Outcome)
	assert.Equal(t, int32(http.StatusNoContent), deliveredAttempt.Status.Value)
	assert.False(t, deliveredAttempt.Kind.Set)
	assert.Equal(t, "contact.created", deliveredAttempt.EventType)

	assert.Equal(t, externalapi.WebhookAttemptOriginSchedule, failedAttempt.Origin)
	assert.Equal(t, externalapi.WebhookAttemptOutcomeFailed, failedAttempt.Outcome)
	assert.Equal(t, int32(http.StatusServiceUnavailable), failedAttempt.Status.Value)
	assert.Equal(t, externalapi.WebhookErrorKindHTTPStatus, failedAttempt.Kind.Value)
	assert.Equal(t, h.id, failedAttempt.WebhookID)
	assert.NotEmpty(t, failedAttempt.DeliveryID)

	failures := h.list(externalapi.NewOptWebhookAttemptOutcome(externalapi.WebhookAttemptOutcomeFailed), 1, 25)
	assert.Equal(t, []externalapi.EntityID{failedAttempt.ID}, lo.Map(failures.Items, func(a externalapi.WebhookAttemptResource, _ int) externalapi.EntityID { return a.ID }))
	assert.EqualValues(t, 1, failures.TotalItems, "the totals are those of the filtered list")
	delivered := h.list(externalapi.NewOptWebhookAttemptOutcome(externalapi.WebhookAttemptOutcomeDelivered), 1, 25)
	assert.Equal(t, []externalapi.EntityID{testAttempt.ID, deliveredAttempt.ID}, lo.Map(delivered.Items, func(a externalapi.WebhookAttemptResource, _ int) externalapi.EntityID { return a.ID }))

	second := h.list(externalapi.OptWebhookAttemptOutcome{}, 2, 1)
	assert.Equal(t, []externalapi.EntityID{deliveredAttempt.ID}, lo.Map(second.Items, func(a externalapi.WebhookAttemptResource, _ int) externalapi.EntityID { return a.ID }))
	assert.EqualValues(t, 3, second.TotalItems)
	assert.EqualValues(t, 3, second.TotalPages)

	read, err := h.manager.WebhookAttemptsGet(ctx, externalapi.WebhookAttemptsGetParams{WebhookAttemptID: failedAttempt.ID})
	require.NoError(t, err)
	assert.Equal(t, failedAttempt, *read)
}

func TestExternalWebhookAttemptsAreReadOnlyWithTheWebhooksReadScope(t *testing.T) {
	h := newWebhookAttemptsHarness(t)
	h.deliver("attempt.scope@example.com")
	attempt := h.list(externalapi.OptWebhookAttemptOutcome{}, 1, 25).Items[0]

	nothing := h.env.ExternalScoped(t, apitokens.ScopeContactsRead)
	_, err := nothing.WebhookAttemptsList(t.Context(), externalapi.WebhookAttemptsListParams{WebhookID: h.id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = nothing.WebhookAttemptsGet(t.Context(), externalapi.WebhookAttemptsGetParams{WebhookAttemptID: attempt.ID})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	reader := h.env.ExternalScoped(t, apitokens.ScopeWebhooksRead)
	_, err = reader.WebhookAttemptsList(t.Context(), externalapi.WebhookAttemptsListParams{WebhookID: h.id})
	require.NoError(t, err)

	_, err = reader.WebhookAttemptsList(t.Context(), externalapi.WebhookAttemptsListParams{WebhookID: entityIDString(fixtures.WebhookGlobexID)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExternalWebhookAttemptsOlderThanThirtyDaysArePruned(t *testing.T) {
	h := newWebhookAttemptsHarness(t)
	start := h.clock.Now()
	h.deliver("attempt.old@example.com")
	old := h.list(externalapi.OptWebhookAttemptOutcome{}, 1, 25).Items[0]

	h.clock.Advance(30*24*time.Hour + time.Hour)
	h.deliver("attempt.new@example.com")
	fresh := h.list(externalapi.OptWebhookAttemptOutcome{}, 1, 25)
	require.NotEmpty(t, fresh.Items)
	assert.NotContains(t, lo.Map(fresh.Items, func(a externalapi.WebhookAttemptResource, _ int) externalapi.EntityID { return a.ID }), old.ID, "the old attempt is no longer listed")
	assert.EqualValues(t, 1, fresh.TotalItems)

	_, err := h.manager.WebhookAttemptsGet(t.Context(), externalapi.WebhookAttemptsGetParams{WebhookAttemptID: old.ID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	h.env.EnqueueJob(t, jobs.PruneWebhookAttemptsArgs{})
	h.env.PerformEnqueuedJobs(t, jobs.PruneWebhookAttemptsArgs{})
	kept := h.list(externalapi.OptWebhookAttemptOutcome{}, 1, 25)
	assert.Equal(t, fresh.Items, kept.Items, "pruning keeps the attempts within 30 days")

	// Back at the time of the old attempt, the list would show it again if the job had not deleted it.
	h.clock.Set(start)
	_, err = h.manager.WebhookAttemptsGet(t.Context(), externalapi.WebhookAttemptsGetParams{WebhookAttemptID: old.ID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}
