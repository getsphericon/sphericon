package site_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/samber/lo"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestSiteWebhookSecretRotationReturnsTheNewSecretAndIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhookSecretRotationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), WebhookID: idStr(fixtures.WebhookCodebasicsID)}

	rotation, err := owner.SiteWebhookSecretRotationsCreate(ctx, params)
	require.NoError(t, err)
	assert.NotEqual(t, "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw", rotation.Webhook.Secret)
	assert.Equal(t, 24*time.Hour, time.Time(rotation.PreviousSecretExpiresAt).Sub(time.Time(rotation.StartedAt)))

	got, err := owner.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), WebhookID: idStr(fixtures.WebhookCodebasicsID)})
	require.NoError(t, err)
	assert.Equal(t, rotation.Webhook.Secret, got.Secret)

	entries := env.AuditEntries(t, fixtures.AcmeID, "webhook_endpoint.update")
	targets := auditTargetIDs(entries)
	require.Equal(t, []string{strconv.FormatInt(fixtures.WebhookCodebasicsID, 10)}, targets)
	assert.Equal(t, events.ActorUser, entries[0].Actor.Kind)

	_, err = owner.SiteWebhookSecretRotationsCreate(ctx, params)
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	_, err = owner.SiteWebhookSecretRotationsCreate(ctx, siteapi.SiteWebhookSecretRotationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), WebhookID: idStr(fixtures.WebhookGlobexID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteWebhookTestSendReportsTheAnswerAndIsAudited(t *testing.T) {
	ctx := t.Context()
	rcv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusGone) }))
	t.Cleanup(rcv.Close)
	env := testhelper.Setup(t, testhelper.WithWebhookReceiver(rcv.URL))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhooksTestParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), WebhookID: idStr(fixtures.WebhookCodebasicsID)}

	got, err := owner.SiteWebhooksTest(ctx, &siteapi.TestWebhookInput{EventType: testhelper.SiteSystemWebhook(systemevent.EmailOpened)}, params)
	require.NoError(t, err)
	assert.False(t, got.Delivered)
	assert.Equal(t, siteapi.WebhookErrorKindHTTPStatus, got.Kind.Value)
	assert.Equal(t, int32(http.StatusGone), got.Status.Value)

	listed, err := owner.SiteWebhookAttemptsList(ctx, siteapi.SiteWebhookAttemptsListParams{WorkspaceID: params.WorkspaceID, WebhookID: params.WebhookID})
	require.NoError(t, err)
	require.NotEmpty(t, listed.Items)
	attempt := listed.Items[0]
	assert.Equal(t, siteapi.WebhookAttemptOutcomeFailed, attempt.Outcome)
	assert.Equal(t, siteapi.WebhookAttemptOriginTest, attempt.Origin)
	delivered, err := owner.SiteWebhookAttemptsList(ctx, siteapi.SiteWebhookAttemptsListParams{
		WorkspaceID: params.WorkspaceID, WebhookID: params.WebhookID, Outcome: siteapi.NewOptWebhookAttemptOutcome(siteapi.WebhookAttemptOutcomeDelivered),
	})
	require.NoError(t, err)
	assert.Empty(t, delivered.Items, "the filter keeps the failed attempt out of the delivered list")
	assert.EqualValues(t, 0, delivered.TotalItems)
	assert.Equal(t, systemevent.EmailOpened, attempt.EventType)
	assert.Equal(t, got.Status, attempt.HTTPStatus)
	assert.Equal(t, got.Kind, attempt.ErrorKind)
	assert.Contains(t, attempt.DeliveryID, "evt_test_")

	row, err := env.Unscoped.WebhookEndpoint.Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsID)).WithHealth().Only(ctx)
	require.NoError(t, err)
	assert.Nil(t, row.DisabledAt, "a 410 on a test does not disable the endpoint")
	assert.Nil(t, row.Edges.Health.ConsecutiveFailures)

	entries := env.AuditEntries(t, fixtures.AcmeID, events.ActionWebhookEndpointTest)
	targets := auditTargetIDs(entries)
	require.Equal(t, []string{strconv.FormatInt(fixtures.WebhookCodebasicsID, 10)}, targets)
	assert.Equal(t, "webhook_endpoint", entries[0].TargetType)

	_, err = owner.SiteWebhooksTest(ctx, &siteapi.TestWebhookInput{EventType: testhelper.SiteCustomerWebhook("")}, params)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// A test send that reaches no listener names its kind; the text of the error goes to the log with the
// attempt's id and into no answer (ADR 0039).
func TestSiteWebhookTestSendNamesATransportFailureAndKeepsItsTextInTheLog(t *testing.T) {
	ctx := t.Context()
	rcv := httptest.NewServer(http.NotFoundHandler())
	address := rcv.Listener.Addr().String()
	rcv.Close()
	env := testhelper.Setup(t, testhelper.WithWebhookReceiver(rcv.URL))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhooksTestParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), WebhookID: idStr(fixtures.WebhookCodebasicsID)}
	logs := captureLogs(t)

	got, err := owner.SiteWebhooksTest(ctx, &siteapi.TestWebhookInput{EventType: testhelper.SiteSystemWebhook(systemevent.EmailOpened)}, params)
	require.NoError(t, err)
	assert.Equal(t, siteapi.WebhookErrorKindConnectionRefused, got.Kind.Value)
	listed, err := owner.SiteWebhookAttemptsList(ctx, siteapi.SiteWebhookAttemptsListParams{WorkspaceID: params.WorkspaceID, WebhookID: params.WebhookID})
	require.NoError(t, err)
	require.NotEmpty(t, listed.Items)
	attempt := listed.Items[0]
	assert.Equal(t, got.Kind, attempt.ErrorKind)

	answers, err := json.Marshal([]any{got, listed})
	require.NoError(t, err)
	assert.NotContains(t, string(answers), "127.0.0.1")
	assert.NotContains(t, string(answers), "dial tcp")
	logged := logs.String()
	assert.Contains(t, logged, "dial tcp "+address+": connect: connection refused")
	assert.Contains(t, logged, "webhook_attempt_id="+string(attempt.ID))
}

func TestSiteWebhookComplaintSampleIsSignedAndNeverPublished(t *testing.T) {
	type delivery struct {
		body   []byte
		header http.Header
	}
	received := make(chan delivery, 2)
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		received <- delivery{body: body, header: req.Header.Clone()}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(receiver.Close)

	env := testhelper.Setup(t, testhelper.WithWebhookReceiver(receiver.URL))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	complaints := siteapi.SiteEventsListParams{WorkspaceID: workspaceID, Action: siteapi.NewOptString(systemevent.EmailComplained)}
	before, err := owner.SiteEventsList(t.Context(), complaints)
	require.NoError(t, err)

	selection := testhelper.SiteSystemWebhook(systemevent.EmailComplained)
	// test writes: an endpoint whose complaint-only subscription is used for a signed test delivery.
	endpoint, err := owner.SiteWebhooksCreate(t.Context(), &siteapi.CreateWebhookInput{
		URL: "https://example.com/complaints", EventTypes: []siteapi.WebhookEventSelectionInput{selection},
	}, siteapi.SiteWebhooksCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	require.NotEmpty(t, endpoint.EventTypes)
	subscribed, ok := endpoint.EventTypes[0].OneOf.GetSystemEventSelection()
	require.True(t, ok)
	assert.Equal(t, siteapi.SystemEventActionEmailComplained, subscribed.Action)

	got, err := owner.SiteWebhooksTest(t.Context(), &siteapi.TestWebhookInput{EventType: selection}, siteapi.SiteWebhooksTestParams{
		WorkspaceID: workspaceID, WebhookID: endpoint.ID,
	})
	require.NoError(t, err)
	require.True(t, got.Delivered)
	require.Equal(t, int32(http.StatusNoContent), got.Status.Value)
	require.NotEmpty(t, received)
	call := <-received
	signer, err := standardwebhooks.NewWebhook(endpoint.Secret)
	require.NoError(t, err)
	require.NoError(t, signer.Verify(call.body, call.header))
	var payload struct {
		ID   string `json:"id"`
		Type string `json:"type"`
	}
	require.NoError(t, json.Unmarshal(call.body, &payload))
	assert.Equal(t, systemevent.EmailComplained, payload.Type)
	assert.Contains(t, payload.ID, "evt_test_")
	published := testhelper.Queued[events.DomainEvent](t, env, systemevent.EmailComplained)
	assert.Empty(t, published)
	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{}, jobs.DeliverWebhookArgs{})
	assert.Empty(t, received, "the synthetic complaint is delivered only to the selected endpoint")

	after, err := owner.SiteEventsList(t.Context(), complaints)
	require.NoError(t, err)
	assert.Equal(t, before.Items, after.Items)
}

func TestSiteWebhookRefusesReservedCustomerActionsAndInapplicableChannels(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	path := siteapi.SiteWebhooksCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	for _, action := range []string{" AUDIT.ENTRY ", "email.future", "suppression.added", "instance_activity.signup_started"} {
		_, err := owner.SiteWebhooksCreate(t.Context(), &siteapi.CreateWebhookInput{
			URL: "https://example.com/invalid", EventTypes: []siteapi.WebhookEventSelectionInput{testhelper.SiteCustomerWebhook(action)},
		}, path)
		refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		fields := webhookRefusalFields(refusal.Fields)
		assert.Equal(t, []string{"eventTypes"}, fields)
	}
	invalid := testhelper.SiteSystemWebhook(systemevent.EmailComplained)
	selection, ok := invalid.OneOf.GetSystemWebhookSelectionInput()
	require.True(t, ok)
	selection.Channels = []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelSMS}
	invalid.OneOf = siteapi.NewSystemWebhookSelectionInputWebhookEventSelectionInputSum(selection)
	_, err := owner.SiteWebhooksCreate(t.Context(), &siteapi.CreateWebhookInput{
		URL: "https://example.com/invalid", EventTypes: []siteapi.WebhookEventSelectionInput{invalid},
	}, path)
	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	fields := webhookRefusalFields(refusal.Fields)
	assert.Equal(t, []string{"eventTypes"}, fields)
}

func TestInstanceActivityReachesAWebhookThatSelectsIt(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.ActivityDestinationID)
	selection := siteapi.InstanceActivityWebhookSelectionInput{
		Kind:   siteapi.InstanceActivityWebhookSelectionInputKindInstanceActivity,
		Action: siteapi.InstanceActivityActionInstanceActivitySignupStarted,
	}
	// test writes: the endpoint whose explicit Instance activity selection receives one sign-up.
	endpoint, err := owner.SiteWebhooksCreate(t.Context(), &siteapi.CreateWebhookInput{
		URL: "https://example.com/signups",
		EventTypes: []siteapi.WebhookEventSelectionInput{
			{OneOf: siteapi.NewInstanceActivityWebhookSelectionInputWebhookEventSelectionInputSum(selection)},
		},
	}, siteapi.SiteWebhooksCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)

	signUpLink(t, env, "New Subscriber", "webhook-subscriber@example.com")
	env.PerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})

	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})
	receipts := env.QueuedDeliveries(t)
	received := lo.FilterMap(receipts, func(queued testhelper.QueuedDelivery, _ int) (string, bool) {
		return queued.EventName, queued.EndpointID == testhelper.Key(endpoint.ID)
	})
	assert.Equal(t, []string{string(systemevent.InstanceActivitySignupStarted)}, received)
}

func webhookRefusalFields(fields siteapi.SiteErrorFields) []string {
	return lo.Keys(fields)
}

func TestSiteWebhookRedeliveryIsRefusedForAnUnkeptDeliveryAndADisabledEndpoint(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	params := siteapi.SiteWebhookRedeliveriesCreateParams{WorkspaceID: workspaceID, WebhookID: idStr(fixtures.WebhookCodebasicsID)}

	_, err := owner.SiteWebhookRedeliveriesCreate(ctx, &siteapi.SiteRedeliverWebhookInput{DeliveryID: "evt_unknown"}, params)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	_, err = owner.SiteWebhooksUpdate(ctx, &siteapi.SiteUpdateWebhookInput{Enabled: siteapi.NewOptBool(false)},
		siteapi.SiteWebhooksUpdateParams{WorkspaceID: workspaceID, WebhookID: params.WebhookID})
	require.NoError(t, err)
	_, err = owner.SiteWebhookRedeliveriesCreate(ctx, &siteapi.SiteRedeliverWebhookInput{DeliveryID: "evt_unknown"}, params)
	testhelper.SiteRefusal(t, err, http.StatusConflict)
}
