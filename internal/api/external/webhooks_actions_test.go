package external_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// signatureOf is the signature of secret over the body at the delivery header's own timestamp. The
// library's Verify is not used: its tolerance reads the wall clock, which a test with a moved Instance
// clock is not at.
func signatureOf(t *testing.T, secret string, body []byte, header http.Header) string {
	t.Helper()
	signer, err := standardwebhooks.NewWebhook(secret)
	require.NoError(t, err)
	seconds, err := strconv.ParseInt(header.Get(standardwebhooks.HeaderWebhookTimestamp), 10, 64)
	require.NoError(t, err)
	signature, err := signer.Sign(header.Get(standardwebhooks.HeaderWebhookID), time.Unix(seconds, 0), body)
	require.NoError(t, err)
	return signature
}

// signedCall is what the receiver of signedReceiver got.
type signedCall struct {
	header http.Header
	body   []byte
}

// signedReceiver is the application on a clock whose webhooks reach a receiver that keeps what it got
// and answers status.
func signedReceiver(t *testing.T, status int) (*testhelper.TestEnv, *testhelper.Clock, *[]signedCall) {
	t.Helper()
	calls := &[]signedCall{}
	rcv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		*calls = append(*calls, signedCall{r.Header.Clone(), body})
		w.WriteHeader(status)
	}))
	t.Cleanup(rcv.Close)
	// whole seconds: the contract carries timestamps to the second
	clock := testhelper.NewClock(time.Now().Truncate(time.Second))
	return testhelper.Setup(t, testhelper.WithWebhookReceiver(rcv.URL), testhelper.WithClock(clock.Now)), clock, calls
}

// storedSecrets are the secrets an endpoint of Acme signs with, opened.
func storedSecrets(t *testing.T, env *testhelper.TestEnv, id int64) []string {
	t.Helper()
	e, err := testhelper.Module[*webhookendpoints.Module](env).Get(t.Context(), scoped.New(env.DB, fixtures.AcmeID), id)
	require.NoError(t, err)
	return []string{e.Secret, e.PreviousSecret}
}

func TestExternalWebhookSecretRotationShowsTheNewSecretOnceAndKeepsThePreviousForADay(t *testing.T) {
	env, clock, _ := signedReceiver(t, http.StatusNoContent)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRotate)
	params := externalapi.WebhookSecretRotationsCreateParams{WebhookID: entityIDString(fixtures.WebhookCodebasicsID)}
	before := storedSecrets(t, env, fixtures.WebhookCodebasicsID)
	started := clock.Now()

	rotation, err := c.WebhookSecretRotationsCreate(t.Context(), params)

	require.NoError(t, err)
	assert.NotEqual(t, before[0], rotation.Secret)
	assert.True(t, started.Equal(time.Time(rotation.StartedAt)))
	assert.True(t, started.Add(24*time.Hour).Equal(time.Time(rotation.PreviousSecretExpiresAt)))
	stored := storedSecrets(t, env, fixtures.WebhookCodebasicsID)
	assert.Equal(t, []string{rotation.Secret, before[0]}, stored)
}

func TestExternalWebhookSecretRotationIsRefused(t *testing.T) {
	for name, tc := range map[string]struct {
		scope    apitokens.Scope
		endpoint int64
		status   int
	}{
		"without the rotate scope":       {apitokens.ScopeWebhooksWrite, fixtures.WebhookAcmeFailingID, http.StatusForbidden},
		"during the overlap of the last": {apitokens.ScopeWebhooksRotate, fixtures.WebhookAcmeFailingID, http.StatusConflict},
	} {
		t.Run(name, func(t *testing.T) {
			env, _, _ := signedReceiver(t, http.StatusNoContent)
			c := env.ExternalScoped(t, tc.scope)
			params := externalapi.WebhookSecretRotationsCreateParams{WebhookID: entityIDString(tc.endpoint)}
			before := storedSecrets(t, env, tc.endpoint)

			_, err := c.WebhookSecretRotationsCreate(t.Context(), params)

			testhelper.ExternalRefusal(t, err, tc.status)
			stored := storedSecrets(t, env, tc.endpoint)
			assert.Equal(t, before, stored)
		})
	}
}

func TestExternalWebhookSecretRotationOfAnotherWorkspacesEndpointIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRotate)
	before := env.Unscoped.WebhookEndpoint.GetX(t.Context(), fixtures.WebhookGlobexID)

	_, err := c.WebhookSecretRotationsCreate(t.Context(), externalapi.WebhookSecretRotationsCreateParams{WebhookID: entityIDString(fixtures.WebhookGlobexID)})

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	after := env.Unscoped.WebhookEndpoint.GetX(t.Context(), fixtures.WebhookGlobexID)
	assert.Equal(t, before.SecretEncrypted, after.SecretEncrypted)
}

// Both secrets sign during the overlap, in one header, and only the current one after it.
func TestExternalWebhookSignsWithThePreviousSecretDuringTheOverlapAlone(t *testing.T) {
	for name, tc := range map[string]struct {
		later time.Duration
		live  int // of the current and the previous secret, in that order
	}{
		"during the overlap": {0, 2},
		"after it":           {48 * time.Hour, 1},
	} {
		t.Run(name, func(t *testing.T) {
			env, clock, calls := signedReceiver(t, http.StatusNoContent)
			// WebhookAcmeFailing is in the overlap of a Key rotation (fixtures)
			secrets := storedSecrets(t, env, fixtures.WebhookAcmeFailingID)
			require.NotContains(t, secrets, "")
			clock.Advance(tc.later)
			tester := env.ExternalScoped(t, apitokens.ScopeWebhooksTest)
			form := &externalapi.TestWebhookInput{EventType: testhelper.ExternalSystemWebhook(systemevent.ContactCreated)}

			_, err := tester.WebhooksCreateTestDelivery(t.Context(), form, externalapi.WebhooksCreateTestDeliveryParams{WebhookID: entityIDString(fixtures.WebhookAcmeFailingID)})

			require.NoError(t, err)
			require.NotEmpty(t, *calls)
			sent := (*calls)[len(*calls)-1]
			signatures := strings.Fields(sent.header.Get(standardwebhooks.HeaderWebhookSignature))
			want := lo.Map(secrets[:tc.live], func(secret string, _ int) string { return signatureOf(t, secret, sent.body, sent.header) })
			assert.ElementsMatch(t, want, signatures)
		})
	}
}

func TestExternalWebhookKeepsShowingTheCurrentSecretInTheFrontend(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	secrets := storedSecrets(t, env, fixtures.WebhookAcmeFailingID)
	params := siteapi.SiteWebhooksGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), WebhookID: testhelper.EID[siteapi.EntityID](fixtures.WebhookAcmeFailingID)}

	shown, err := owner.SiteWebhooksGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, secrets[0], shown.Secret)
}

// A test send reports what the receiver answered and never touches the failure state. Fixtures:
// WebhookCodebasicsFailing failed seven times in a row.
func TestExternalWebhookTestSendReportsTheReceiversAnswer(t *testing.T) {
	for name, tc := range map[string]struct {
		answer    int32
		delivered bool
		kind      externalapi.OptWebhookErrorKind
	}{
		"taken":   {http.StatusAccepted, true, externalapi.OptWebhookErrorKind{}},
		"refused": {http.StatusServiceUnavailable, false, externalapi.NewOptWebhookErrorKind(externalapi.WebhookErrorKindHTTPStatus)},
	} {
		t.Run(name, func(t *testing.T) {
			env, _, _ := signedReceiver(t, int(tc.answer))
			c := env.ExternalScoped(t, apitokens.ScopeWebhooksTest)
			before := env.Unscoped.WebhookEndpointHealth.GetX(t.Context(), fixtures.WebhookCodebasicsFailingID)
			form := &externalapi.TestWebhookInput{EventType: testhelper.ExternalSystemWebhook(systemevent.ContactCreated)}

			sent, err := c.WebhooksCreateTestDelivery(t.Context(), form, externalapi.WebhooksCreateTestDeliveryParams{WebhookID: entityIDString(fixtures.WebhookCodebasicsFailingID)})

			require.NoError(t, err)
			assert.Equal(t, tc.delivered, sent.Delivered)
			assert.Equal(t, tc.answer, sent.Status.Value)
			assert.Equal(t, tc.kind, sent.Kind)
			after := env.Unscoped.WebhookEndpointHealth.GetX(t.Context(), fixtures.WebhookCodebasicsFailingID)
			assert.Equal(t, before.String(), after.String())
		})
	}
}

func TestExternalWebhookTestSendIsRefused(t *testing.T) {
	system := testhelper.ExternalSystemWebhook(systemevent.ContactCreated)
	for name, tc := range map[string]struct {
		scope     apitokens.Scope
		eventType externalapi.WebhookEventSelectionInput
		status    int
	}{
		"without the test scope":  {apitokens.ScopeWebhooksWrite, system, http.StatusForbidden},
		"of a blank customer one": {apitokens.ScopeWebhooksTest, testhelper.ExternalCustomerWebhook(" "), http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			env, _, calls := signedReceiver(t, http.StatusNoContent)
			c := env.ExternalScoped(t, tc.scope)
			params := externalapi.WebhooksCreateTestDeliveryParams{WebhookID: entityIDString(fixtures.WebhookCodebasicsFailingID)}

			_, err := c.WebhooksCreateTestDelivery(t.Context(), &externalapi.TestWebhookInput{EventType: tc.eventType}, params)

			testhelper.ExternalRefusal(t, err, tc.status)
			assert.Empty(t, *calls)
		})
	}
}

// auditEntries are the queued audit entries of the action.
func auditEntries(t *testing.T, env *testhelper.TestEnv, action auditaction.Action) []*events.AuditEntry {
	t.Helper()
	return lo.Filter(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(e *events.AuditEntry, _ int) bool {
		return e.Action == action
	})
}

func TestExternalWebhookSecretRotationIsAuditedAsTheAPIToken(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRotate)

	_, err := c.WebhookSecretRotationsCreate(t.Context(), externalapi.WebhookSecretRotationsCreateParams{WebhookID: entityIDString(fixtures.WebhookCodebasicsID)})

	require.NoError(t, err)
	entries := auditEntries(t, env, auditaction.Action("webhook_endpoint.update"))
	kinds := lo.Map(entries, func(e *events.AuditEntry, _ int) string { return e.Actor.Kind })
	require.Equal(t, []string{"api_token"}, kinds)
	assert.Equal(t, "changed", entries[0].Diff["secret_encrypted"])
}

func TestExternalWebhookTestSendIsAuditedAsTheAPIToken(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksTest)
	form := &externalapi.TestWebhookInput{EventType: testhelper.ExternalSystemWebhook(systemevent.ContactCreated)}

	_, err := c.WebhooksCreateTestDelivery(t.Context(), form, externalapi.WebhooksCreateTestDeliveryParams{WebhookID: entityIDString(fixtures.WebhookCodebasicsID)})

	require.NoError(t, err)
	kinds := lo.Map(auditEntries(t, env, auditaction.WebhookEndpointTest), func(e *events.AuditEntry, _ int) string { return e.Actor.Kind })
	assert.Equal(t, []string{"api_token"}, kinds)
}

// registryForm subscribes a new endpoint to the Suppression registry.
func registryForm() *externalapi.CreateWebhookInput {
	return &externalapi.CreateWebhookInput{
		URL: "https://example.com/new-registry", EventTypes: []externalapi.WebhookEventSelectionInput{testhelper.ExternalOperationalWebhook("suppression.added")},
	}
}

// storedEndpoints are the URLs of the stored endpoints that have the URL.
func storedEndpoints(t *testing.T, env *testhelper.TestEnv, url string) []string {
	t.Helper()
	return env.Unscoped.WebhookEndpoint.Query().Where(webhookendpoint.URL(url)).Select(webhookendpoint.FieldURL).StringsX(t.Context())
}

// A Suppression registry endpoint takes the authority over Suppressions to create, change or sample.
func TestSuppressionWebhookSubscriptionRequiresSuppressionAuthority(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksWrite)
	form := registryForm()

	_, err := c.WebhooksCreate(t.Context(), form, externalapi.WebhooksCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	stored := storedEndpoints(t, env, form.URL)
	assert.Empty(t, stored)
}

func TestSuppressionWebhookIsSubscribedWithBothAuthorities(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.Scopes...)
	form := registryForm()

	_, err := c.WebhooksCreate(t.Context(), form, externalapi.WebhooksCreateParams{})

	require.NoError(t, err)
	stored := storedEndpoints(t, env, form.URL)
	assert.Equal(t, []string{form.URL}, stored)
}

func TestSuppressionWebhookChangeRequiresSuppressionAuthority(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RelayID, apitokens.ScopeWebhooksWrite))
	before := env.Unscoped.WebhookEndpoint.GetX(t.Context(), fixtures.WebhookRelaySuppressionsID)
	params := externalapi.WebhooksUpdateParams{WebhookID: entityIDString(before.ID), IfMatch: testhelper.ETag(before.Revision)}

	_, err := c.WebhooksUpdate(t.Context(), &externalapi.UpdateWebhookInput{URL: externalapi.NewOptString("https://example.com/replacement")}, params)

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	after := env.Unscoped.WebhookEndpoint.GetX(t.Context(), fixtures.WebhookRelaySuppressionsID)
	assert.Equal(t, before.URL, after.URL)
	assert.Equal(t, before.Revision, after.Revision)
}

func TestSuppressionWebhookSampleRequiresSuppressionAuthority(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RelayID, apitokens.ScopeWebhooksTest))
	form := &externalapi.TestWebhookInput{EventType: testhelper.ExternalOperationalWebhook("suppression.added")}

	_, err := c.WebhooksCreateTestDelivery(t.Context(), form, externalapi.WebhooksCreateTestDeliveryParams{WebhookID: entityIDString(fixtures.WebhookRelaySuppressionsID)})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}
