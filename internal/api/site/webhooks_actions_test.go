package site_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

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

func TestSiteWebhookRegenerateSecretReturnsTheNewSecretAndIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhooksRegenerateSecretParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), WebhookId: idStr(fixtures.WebhookCodebasicsID)}

	hook, err := owner.SiteWebhooksRegenerateSecret(ctx, params)
	require.NoError(t, err)
	assert.NotEqual(t, "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw", hook.Secret)

	got, err := owner.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), WebhookId: idStr(fixtures.WebhookCodebasicsID)})
	require.NoError(t, err)
	assert.Equal(t, hook.Secret, got.Secret)

	entries := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityId](fixtures.AcmeID), "webhook_endpoint.update")
	targets := auditTargetIDs(entries)
	require.Equal(t, []string{strconv.FormatInt(fixtures.WebhookCodebasicsID, 10)}, targets)
	assert.Equal(t, siteapi.AuditActorKindUser, entries[0].Actor.Kind)

	_, err = owner.SiteWebhooksRegenerateSecret(ctx, siteapi.SiteWebhooksRegenerateSecretParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), WebhookId: idStr(fixtures.WebhookGlobexID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteWebhookTestSendReportsTheAnswerAndIsAudited(t *testing.T) {
	ctx := t.Context()
	rcv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusGone) }))
	t.Cleanup(rcv.Close)
	env := testhelper.Setup(t, testhelper.WithWebhookReceiver(rcv.URL))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhooksTestParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), WebhookId: idStr(fixtures.WebhookCodebasicsID)}

	got, err := owner.SiteWebhooksTest(ctx, &siteapi.TestWebhookInput{EventType: testhelper.SiteSystemWebhook(systemevent.EmailOpened)}, params)
	require.NoError(t, err)
	assert.False(t, got.Delivered)
	assert.Equal(t, siteapi.WebhookErrorKindHTTPStatus, got.Kind.Value)
	assert.Equal(t, int32(http.StatusGone), got.Status.Value)

	detail, err := owner.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams(params))
	require.NoError(t, err)
	require.NotEmpty(t, detail.RecentAttempts)
	attempt := detail.RecentAttempts[0]
	assert.Equal(t, systemevent.EmailOpened, attempt.EventType)
	assert.Equal(t, got.Status, attempt.HttpStatus)
	assert.Equal(t, got.Kind, attempt.ErrorKind)
	assert.Contains(t, attempt.DeliveryId, "evt_test_")

	row, err := env.Unscoped.WebhookEndpoint.Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsID)).WithHealth().Only(ctx)
	require.NoError(t, err)
	assert.Nil(t, row.DisabledAt, "a 410 on a test does not disable the endpoint")
	assert.Nil(t, row.Edges.Health.ConsecutiveFailures)

	entries := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityId](fixtures.AcmeID), events.ActionWebhookEndpointTest)
	targets := auditTargetIDs(entries)
	require.Equal(t, []string{strconv.FormatInt(fixtures.WebhookCodebasicsID, 10)}, targets)
	assert.Equal(t, "webhook_endpoint", entries[0].Target.Type)

	_, err = owner.SiteWebhooksTest(ctx, &siteapi.TestWebhookInput{EventType: testhelper.SiteCustomerWebhook("")}, params)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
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
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	complaints := siteapi.SiteEventsListParams{WorkspaceId: workspaceID, Action: siteapi.NewOptString(systemevent.EmailComplained)}
	before, err := owner.SiteEventsList(t.Context(), complaints)
	require.NoError(t, err)

	selection := testhelper.SiteSystemWebhook(systemevent.EmailComplained)
	// test writes: an endpoint whose complaint-only subscription is used for a signed test delivery.
	endpoint, err := owner.SiteWebhooksCreate(t.Context(), &siteapi.CreateWebhookInput{
		URL: "https://example.com/complaints", EventTypes: []siteapi.WebhookEventSelectionInput{selection},
	}, siteapi.SiteWebhooksCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	require.NotEmpty(t, endpoint.EventTypes)
	subscribed, ok := endpoint.EventTypes[0].OneOf.GetSystemEventSelection()
	require.True(t, ok)
	assert.Equal(t, siteapi.SystemEventActionEmailComplained, subscribed.Action)

	got, err := owner.SiteWebhooksTest(t.Context(), &siteapi.TestWebhookInput{EventType: selection}, siteapi.SiteWebhooksTestParams{
		WorkspaceId: workspaceID, WebhookId: endpoint.ID,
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
	path := siteapi.SiteWebhooksCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)}
	for _, action := range []string{" AUDIT.ENTRY ", "email.future", "suppression.added", "instance_activity.signup_started"} {
		_, err := owner.SiteWebhooksCreate(t.Context(), &siteapi.CreateWebhookInput{
			URL: "https://example.com/invalid", EventTypes: []siteapi.WebhookEventSelectionInput{testhelper.SiteCustomerWebhook(action)},
		}, path)
		refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		fields := webhookRefusalFields(refusal.Errors)
		assert.Equal(t, []string{"/eventTypes"}, fields)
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
	fields := webhookRefusalFields(refusal.Errors)
	assert.Equal(t, []string{"/eventTypes"}, fields)
}

func TestInstanceActivityReachesAWebhookThatSelectsIt(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.ActivityDestinationID)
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
	}, siteapi.SiteWebhooksCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)

	signUpLink(t, env, "New Subscriber", "webhook-subscriber@example.com")
	env.PerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})

	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})
	receipts := env.QueuedDeliveries(t)
	received := lo.FilterMap(receipts, func(queued jobs.DeliverWebhookArgs, _ int) (string, bool) {
		return queued.EventName, queued.EndpointID == testhelper.Key(endpoint.ID)
	})
	assert.Equal(t, []string{string(systemevent.InstanceActivitySignupStarted)}, received)
}

func webhookRefusalFields(errors []siteapi.FieldProblem) []string {
	return lo.Map(errors, func(problem siteapi.FieldProblem, _ int) string { return problem.Pointer })
}
