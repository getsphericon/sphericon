package site_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/webhookattempt"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookattemptorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"
)

func webhookRefusalFields(fields siteapi.SiteErrorFields) []string {
	return lo.Keys(fields)
}

func TestSiteWebhookSecretRotationReturnsTheNewSecretAndIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhookSecretRotationsCreateParams{WorkspaceID: eid(fixtures.AcmeID), WebhookID: eid(fixtures.WebhookCodebasicsID)}

	rotation, err := john.SiteWebhookSecretRotationsCreate(t.Context(), params)

	require.NoError(t, err)
	assert.Regexp(t, "^whsec_.+", rotation.Webhook.Secret)
	assert.NotEqual(t, webhookSecret, rotation.Webhook.Secret)
	overlap := time.Time(rotation.PreviousSecretExpiresAt).Sub(time.Time(rotation.StartedAt))
	assert.Equal(t, 24*time.Hour, overlap)
	stored := env.Unscoped.WebhookEndpoint.GetX(t.Context(), fixtures.WebhookCodebasicsID)
	secret, err := env.Cipher.Decrypt(stored.SecretEncrypted)
	require.NoError(t, err)
	assert.Equal(t, rotation.Webhook.Secret, string(secret))
	require.NotNil(t, stored.PreviousSecretEncrypted)
	previous, err := env.Cipher.Decrypt(*stored.PreviousSecretEncrypted)
	require.NoError(t, err)
	assert.Equal(t, webhookSecret, string(previous), "the old secret signs beside the new one until it expires")
	entries := env.AuditEntries(t, fixtures.AcmeID, auditaction.WebhookEndpointUpdate)
	targets := auditTargetIDs(entries)
	require.Equal(t, []string{strconv.FormatInt(fixtures.WebhookCodebasicsID, 10)}, targets)
	assert.Equal(t, events.ActorUser, entries[0].Actor.Kind)
}

// WebhookAcmeFailing's secret was rotated an hour ago, and both of its secrets sign.
func TestSiteWebhookSecretRotationIsAConflictWhileTwoSecretsSign(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhookSecretRotationsCreateParams{WorkspaceID: eid(fixtures.AcmeID), WebhookID: eid(fixtures.WebhookAcmeFailingID)}
	before := env.Unscoped.WebhookEndpoint.GetX(t.Context(), fixtures.WebhookAcmeFailingID)

	_, err := john.SiteWebhookSecretRotationsCreate(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	after := env.Unscoped.WebhookEndpoint.GetX(t.Context(), fixtures.WebhookAcmeFailingID)
	assert.Equal(t, before.SecretEncrypted, after.SecretEncrypted)
	assert.Equal(t, before.PreviousSecretEncrypted, after.PreviousSecretEncrypted)
}

func TestSiteWebhookSecretRotationIsNotFoundForAnotherWorkspacesEndpoint(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhookSecretRotationsCreateParams{WorkspaceID: eid(fixtures.AcmeID), WebhookID: eid(fixtures.WebhookGlobexID)}
	before := env.Unscoped.WebhookEndpoint.GetX(t.Context(), fixtures.WebhookGlobexID)

	_, err := john.SiteWebhookSecretRotationsCreate(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	after := env.Unscoped.WebhookEndpoint.GetX(t.Context(), fixtures.WebhookGlobexID)
	assert.Equal(t, before.SecretEncrypted, after.SecretEncrypted)
}

// A test send reports the receiver's answer and keeps it as an attempt. A 410 to a test does not disable
// the endpoint, and no answer to one is a failure of it.
func TestSiteWebhookTestSendReportsTheAnswerAndIsAudited(t *testing.T) {
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusGone) }))
	t.Cleanup(receiver.Close)
	env := testhelper.Setup(t, testhelper.WithWebhookReceiver(receiver.URL))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhooksTestParams{WorkspaceID: eid(fixtures.AcmeID), WebhookID: eid(fixtures.WebhookCodebasicsID)}
	form := &siteapi.TestWebhookInput{EventType: testhelper.SiteSystemWebhook(systemevent.EmailOpened)}

	result, err := john.SiteWebhooksTest(t.Context(), form, params)

	require.NoError(t, err)
	assert.False(t, result.Delivered)
	assert.Equal(t, siteapi.NewOptWebhookErrorKind(siteapi.WebhookErrorKindHTTPStatus), result.Kind)
	assert.Equal(t, siteapi.NewOptInt32(http.StatusGone), result.Status)
	attempt := env.Unscoped.WebhookAttempt.Query().Where(webhookattempt.WebhookEndpointID(fixtures.WebhookCodebasicsID)).OnlyX(t.Context())
	assert.Equal(t, webhookattemptorigin.Test, attempt.Origin)
	assert.Equal(t, systemevent.EmailOpened, attempt.EventType)
	assert.Equal(t, new(http.StatusGone), attempt.HTTPStatus)
	assert.Equal(t, new(webhookerror.HTTPStatus), attempt.ErrorKind)
	assert.Regexp(t, "^evt_test_", attempt.DeliveryID)
	endpoint := env.Unscoped.WebhookEndpoint.Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsID)).WithHealth().OnlyX(t.Context())
	assert.Nil(t, endpoint.DisabledAt)
	assert.Nil(t, endpoint.Edges.Health.ConsecutiveFailures)
	entries := env.AuditEntries(t, fixtures.AcmeID, auditaction.WebhookEndpointTest)
	targets := auditTargetIDs(entries)
	require.Equal(t, []string{strconv.FormatInt(fixtures.WebhookCodebasicsID, 10)}, targets)
	assert.Equal(t, "webhook_endpoint", entries[0].TargetType)
}

func TestSiteWebhookTestSendRefusesAnEventTypeThatIsNone(t *testing.T) {
	var received []string
	receiver := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { received = append(received, r.URL.Path) }))
	t.Cleanup(receiver.Close)
	env := testhelper.Setup(t, testhelper.WithWebhookReceiver(receiver.URL))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhooksTestParams{WorkspaceID: eid(fixtures.AcmeID), WebhookID: eid(fixtures.WebhookCodebasicsID)}
	form := &siteapi.TestWebhookInput{EventType: testhelper.SiteCustomerWebhook("")}

	_, err := john.SiteWebhooksTest(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Empty(t, received)
	attempts, err := env.Unscoped.WebhookAttempt.Query().Where(webhookattempt.WebhookEndpointID(fixtures.WebhookCodebasicsID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, attempts)
}

func TestSiteWebhookAttemptsAreListedNewestFirstAndByOutcome(t *testing.T) {
	delivered := siteapi.SiteWebhookAttempt{
		ID: eid(fixtures.WebhookAttemptQuillDeliveredID), DeliveryID: "evt_quill", EventType: "email.complained",
		Outcome: siteapi.WebhookAttemptOutcomeDelivered, Origin: siteapi.WebhookAttemptOriginSchedule, HTTPStatus: siteapi.NewOptInt32(204),
	}
	failed := siteapi.SiteWebhookAttempt{
		ID: eid(fixtures.WebhookAttemptQuillFailedID), DeliveryID: "evt_test_quill", EventType: "email.opened",
		Outcome: siteapi.WebhookAttemptOutcomeFailed, Origin: siteapi.WebhookAttemptOriginTest, HTTPStatus: siteapi.NewOptInt32(410),
		ErrorKind: siteapi.NewOptWebhookErrorKind(siteapi.WebhookErrorKindHTTPStatus),
	}
	for name, tc := range map[string]struct {
		outcome siteapi.OptWebhookAttemptOutcome
		total   int32
		want    []siteapi.SiteWebhookAttempt
	}{
		"every attempt":      {siteapi.OptWebhookAttemptOutcome{}, 2, []siteapi.SiteWebhookAttempt{failed, delivered}},
		"the delivered ones": {siteapi.NewOptWebhookAttemptOutcome(siteapi.WebhookAttemptOutcomeDelivered), 1, []siteapi.SiteWebhookAttempt{delivered}},
		"the failed ones":    {siteapi.NewOptWebhookAttemptOutcome(siteapi.WebhookAttemptOutcomeFailed), 1, []siteapi.SiteWebhookAttempt{failed}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
			params := siteapi.SiteWebhookAttemptsListParams{WorkspaceID: eid(fixtures.QuillID), WebhookID: eid(fixtures.WebhookQuillComplaintsID), Outcome: tc.outcome}

			attempts, err := quinn.SiteWebhookAttemptsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.total, attempts.TotalItems)
			listed := lo.Map(attempts.Items, func(a siteapi.SiteWebhookAttempt, _ int) siteapi.SiteWebhookAttempt {
				a.CreatedAt = siteapi.Timestamp{}
				return a
			})
			assert.Equal(t, tc.want, listed)
		})
	}
}

// A test send that reaches no listener names its kind; the text of the error goes into no answer and
// not to the log, which holds nothing of a customer's own receiver (ADR 0039).
func TestSiteWebhookTestSendNamesATransportFailureAndNeverItsText(t *testing.T) {
	receiver := httptest.NewServer(http.NotFoundHandler())
	receiver.Close()
	env := testhelper.Setup(t, testhelper.WithWebhookReceiver(receiver.URL))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhooksTestParams{WorkspaceID: eid(fixtures.AcmeID), WebhookID: eid(fixtures.WebhookCodebasicsID)}
	form := &siteapi.TestWebhookInput{EventType: testhelper.SiteSystemWebhook(systemevent.EmailOpened)}
	logs := captureLogs(t)

	result, err := john.SiteWebhooksTest(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.WebhookTestResult{Kind: siteapi.NewOptWebhookErrorKind(siteapi.WebhookErrorKindConnectionRefused)}, *result)
	attempt := env.Unscoped.WebhookAttempt.Query().Where(webhookattempt.WebhookEndpointID(fixtures.WebhookCodebasicsID)).OnlyX(t.Context())
	assert.Equal(t, new(webhookerror.ConnectionRefused), attempt.ErrorKind)
	assert.Nil(t, attempt.HTTPStatus)
	logged := logs.String()
	assert.NotContains(t, logged, "dial tcp")
}

// The sample complaint goes signed to the endpoint under test, and is no Event: nothing publishes it.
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
	quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
	params := siteapi.SiteWebhooksTestParams{WorkspaceID: eid(fixtures.QuillID), WebhookID: eid(fixtures.WebhookQuillComplaintsID)}
	form := &siteapi.TestWebhookInput{EventType: testhelper.SiteSystemWebhook(systemevent.EmailComplained)}

	result, err := quinn.SiteWebhooksTest(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.WebhookTestResult{Delivered: true, Status: siteapi.NewOptInt32(http.StatusNoContent)}, *result)
	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{}, webhookendpoints.DeliverArgs{})
	require.NotEmpty(t, received)
	call := <-received
	assert.Empty(t, received, "the sample reaches the endpoint once")
	signer, err := standardwebhooks.NewWebhook(webhookSecret)
	require.NoError(t, err)
	err = signer.Verify(call.body, call.header)
	require.NoError(t, err)
	var payload struct {
		ID   string `json:"id"`
		Type string `json:"type"`
	}
	err = json.Unmarshal(call.body, &payload)
	require.NoError(t, err)
	assert.Equal(t, systemevent.EmailComplained, payload.Type)
	assert.Regexp(t, "^evt_test_", payload.ID)
	published := testhelper.Queued[events.DomainEvent](t, env, systemevent.EmailComplained)
	assert.Empty(t, published)
	recorded := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.QuillID), event.Action(systemevent.EmailComplained)).ExistX(t.Context())
	assert.False(t, recorded)
}

// A customer's own selection never names what the app publishes itself, and a system one never a Channel
// its Event does not have.
func TestSiteWebhookRefusesReservedCustomerActionsAndInapplicableChannels(t *testing.T) {
	for name, selection := range map[string]siteapi.WebhookEventSelectionInput{
		"the Audit log's action, as typed": testhelper.SiteCustomerWebhook(" AUDIT.ENTRY "),
		"the prefix of a system Event":     testhelper.SiteCustomerWebhook("email.future"),
		"an operational Event":             testhelper.SiteCustomerWebhook("suppression.added"),
		"an Event of the Instance":         testhelper.SiteCustomerWebhook("instance_activity.signup_started"),
		"an email Event by SMS": {OneOf: siteapi.NewSystemWebhookSelectionInputWebhookEventSelectionInputSum(siteapi.SystemWebhookSelectionInput{
			Kind: siteapi.SystemWebhookSelectionInputKindSystem, Action: siteapi.SystemEventActionEmailComplained,
			Channels: []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelSMS},
		})},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
			params := siteapi.SiteWebhooksUpdateParams{WorkspaceID: eid(fixtures.QuillID), WebhookID: eid(fixtures.WebhookQuillComplaintsID)}
			form := &siteapi.SiteUpdateWebhookInput{EventTypes: []siteapi.WebhookEventSelectionInput{selection}}

			_, err := quinn.SiteWebhooksUpdate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			fields := webhookRefusalFields(refused.Fields)
			assert.Equal(t, []string{"eventTypes"}, fields)
			stored := env.Unscoped.WebhookEndpoint.GetX(t.Context(), fixtures.WebhookQuillComplaintsID)
			assert.Equal(t, []string{"email.complained"}, stored.EventTypes)
		})
	}
}

// The Workspace that receives the Instance's activity may select it.
func TestSiteWebhooksCreateSelectsInstanceActivity(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)
	params := siteapi.SiteWebhooksCreateParams{WorkspaceID: eid(fixtures.ActivityDestinationID)}
	form := fakeNewWebhookForm(gofakeit.New(1))
	form.EventTypes = []siteapi.WebhookEventSelectionInput{{
		OneOf: siteapi.NewInstanceActivityWebhookSelectionInputWebhookEventSelectionInputSum(siteapi.InstanceActivityWebhookSelectionInput{
			Kind:   siteapi.InstanceActivityWebhookSelectionInputKindInstanceActivity,
			Action: siteapi.InstanceActivityActionInstanceActivitySignupStarted,
		}),
	}}

	created, err := owner.SiteWebhooksCreate(t.Context(), form, params)

	require.NoError(t, err)
	stored := env.Unscoped.WebhookEndpoint.GetX(t.Context(), testhelper.Key(created.ID))
	assert.Equal(t, []string{"instance_activity.signup_started"}, stored.EventTypes)
}

func TestInstanceActivityReachesAWebhookThatSelectsIt(t *testing.T) {
	env := testhelper.Setup(t)

	signUpLink(t, env, "New Subscriber", "webhook-subscriber@example.com")

	env.PerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})
	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})
	deliveries := env.QueuedDeliveries(t)
	received := lo.FilterMap(deliveries, func(queued testhelper.QueuedDelivery, _ int) (string, bool) {
		return queued.EventName, queued.EndpointID == fixtures.WebhookActivityDestinationSignupsID
	})
	assert.Equal(t, []string{string(systemevent.InstanceActivitySignupStarted)}, received)
}

func TestSiteWebhookRedeliveryIsNotFoundForADeliveryThatIsNotKept(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhookRedeliveriesCreateParams{WorkspaceID: eid(fixtures.AcmeID), WebhookID: eid(fixtures.WebhookCodebasicsID)}
	form := &siteapi.SiteRedeliverWebhookInput{DeliveryID: "evt_unknown"}

	_, err := john.SiteWebhookRedeliveriesCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	queued := env.JobsOf(t, webhookendpoints.RedeliverArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestSiteWebhookRedeliveryIsAConflictForADisabledEndpoint(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhookRedeliveriesCreateParams{WorkspaceID: eid(fixtures.AcmeID), WebhookID: eid(fixtures.WebhookCodebasicsDisabledID)}
	form := &siteapi.SiteRedeliverWebhookInput{DeliveryID: "msg_1"}

	_, err := john.SiteWebhookRedeliveriesCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	queued := env.JobsOf(t, webhookendpoints.RedeliverArgs{}.Kind())
	assert.Empty(t, queued)
}
