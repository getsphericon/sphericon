package external_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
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

func TestExternalWebhookSecretRotationShowsTheNewSecretOnceAndSignsWithBothDuringTheOverlap(t *testing.T) {
	ctx := t.Context()
	var calls []http.Header
	var bodies [][]byte
	rcv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		calls = append(calls, r.Header.Clone())
		bodies = append(bodies, body)
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(rcv.Close)
	// whole seconds: the contract carries timestamps to the second
	clock := testhelper.NewClock(time.Now().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithWebhookReceiver(rcv.URL), testhelper.WithClock(clock.Now))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	// test writes: an endpoint whose first secret the receiver knows
	endpoint, err := owner.SiteWebhooksCreate(ctx, &siteapi.CreateWebhookInput{URL: "https://example.com/rotation"}, siteapi.SiteWebhooksCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	params := externalapi.WebhookSecretRotationsCreateParams{WebhookID: externalapi.EntityID(endpoint.ID)}
	test := externalapi.WebhooksCreateTestDeliveryParams{WebhookID: externalapi.EntityID(endpoint.ID)}
	input := &externalapi.TestWebhookInput{EventType: testhelper.ExternalSystemWebhook(systemevent.ContactCreated)}

	_, err = env.ExternalScoped(t, apitokens.ScopeWebhooksWrite).WebhookSecretRotationsCreate(ctx, params)
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	started := clock.Now()
	// test writes: the rotation under test
	rotation, err := env.ExternalScoped(t, apitokens.ScopeWebhooksRegenerate).WebhookSecretRotationsCreate(ctx, params)
	require.NoError(t, err)
	assert.NotEqual(t, endpoint.Secret, rotation.Secret)
	assert.Equal(t, started, time.Time(rotation.StartedAt))
	assert.True(t, started.Add(24*time.Hour).Equal(time.Time(rotation.PreviousSecretExpiresAt)))

	tester := env.ExternalScoped(t, apitokens.ScopeWebhooksTest)
	_, err = tester.WebhooksCreateTestDelivery(ctx, input, test)
	require.NoError(t, err)
	require.NotEmpty(t, calls)
	overlapHeader, overlapBody := calls[len(calls)-1], bodies[len(bodies)-1]
	overlapSignatures := strings.Fields(overlapHeader.Get(standardwebhooks.HeaderWebhookSignature))
	wantBoth := []string{signatureOf(t, rotation.Secret, overlapBody, overlapHeader), signatureOf(t, endpoint.Secret, overlapBody, overlapHeader)}
	assert.ElementsMatch(t, wantBoth, overlapSignatures, "both secrets sign during the overlap, in one header")

	clock.Advance(time.Hour)
	// test writes: a second rotation during the overlap is refused, which is what is under test
	_, err = env.ExternalScoped(t, apitokens.ScopeWebhooksRegenerate).WebhookSecretRotationsCreate(ctx, params)
	refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	require.True(t, refused.KeyRotation.Set)
	assert.True(t, started.Equal(time.Time(refused.KeyRotation.Value.StartedAt)))

	shown, err := owner.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams{WorkspaceID: workspaceID, WebhookID: endpoint.ID})
	require.NoError(t, err)
	assert.Equal(t, rotation.Secret, shown.Secret, "the console keeps showing the current secret")

	clock.Set(started.Add(24 * time.Hour))
	_, err = tester.WebhooksCreateTestDelivery(ctx, input, test)
	require.NoError(t, err)
	afterHeader, afterBody := calls[len(calls)-1], bodies[len(bodies)-1]
	afterSignatures := strings.Fields(afterHeader.Get(standardwebhooks.HeaderWebhookSignature))
	wantNew := []string{signatureOf(t, rotation.Secret, afterBody, afterHeader)}
	assert.Equal(t, wantNew, afterSignatures, "only the new secret signs after the overlap")

	_, err = env.ExternalScoped(t, apitokens.ScopeWebhooksRegenerate).WebhookSecretRotationsCreate(ctx, externalapi.WebhookSecretRotationsCreateParams{WebhookID: entityIDString(fixtures.WebhookGlobexID)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExternalWebhookTestSendReportsTheReceiversAnswer(t *testing.T) {
	ctx := t.Context()
	status := http.StatusAccepted
	rcv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }))
	t.Cleanup(rcv.Close)
	env := testhelper.Setup(t, testhelper.WithWebhookReceiver(rcv.URL))
	before, err := env.Unscoped.WebhookEndpoint.Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsFailingID)).WithHealth().Only(ctx)
	require.NoError(t, err)
	params := externalapi.WebhooksCreateTestDeliveryParams{WebhookID: entityIDString(fixtures.WebhookCodebasicsFailingID)}
	input := &externalapi.TestWebhookInput{EventType: testhelper.ExternalSystemWebhook(systemevent.ContactCreated)}

	_, err = env.ExternalScoped(t, apitokens.ScopeWebhooksWrite).WebhooksCreateTestDelivery(ctx, input, params)
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	c := env.ExternalScoped(t, apitokens.ScopeWebhooksTest)
	res, err := c.WebhooksCreateTestDelivery(ctx, input, params)
	require.NoError(t, err)
	ok := res
	assert.True(t, ok.Delivered)
	assert.Equal(t, int32(http.StatusAccepted), ok.Status.Value)

	status = http.StatusServiceUnavailable
	res, err = c.WebhooksCreateTestDelivery(ctx, input, params)
	require.NoError(t, err)
	failed := res
	assert.False(t, failed.Delivered)
	assert.Equal(t, externalapi.WebhookErrorKindHTTPStatus, failed.Kind.Value)
	assert.Equal(t, int32(http.StatusServiceUnavailable), failed.Status.Value)

	after, err := env.Unscoped.WebhookEndpoint.Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsFailingID)).WithHealth().Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, before.Edges.Health.ConsecutiveFailures, after.Edges.Health.ConsecutiveFailures, "a test never touches the failure state")

	_, err = c.WebhooksCreateTestDelivery(ctx, &externalapi.TestWebhookInput{EventType: testhelper.ExternalCustomerWebhook(" ")}, params)
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

func TestExternalWebhookActionsAreAuditedAsTheAPIToken(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRegenerate, apitokens.ScopeWebhooksTest)
	id := entityIDString(fixtures.WebhookCodebasicsID)

	_, err := c.WebhookSecretRotationsCreate(ctx, externalapi.WebhookSecretRotationsCreateParams{WebhookID: id})
	require.NoError(t, err)
	_, err = c.WebhooksCreateTestDelivery(ctx, &externalapi.TestWebhookInput{EventType: testhelper.ExternalSystemWebhook(systemevent.ContactCreated)}, externalapi.WebhooksCreateTestDeliveryParams{WebhookID: id})
	require.NoError(t, err)

	actions := map[string]*events.AuditEntry{}
	for _, e := range testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry) {
		actions[e.Action] = e
	}
	require.Contains(t, actions, "webhook_endpoint.update")
	assert.Equal(t, "api_token", actions["webhook_endpoint.update"].Actor.Kind)
	assert.Equal(t, "changed", actions["webhook_endpoint.update"].Diff["secret_encrypted"])
	require.Contains(t, actions, events.ActionWebhookEndpointTest)
	assert.Equal(t, "api_token", actions[events.ActionWebhookEndpointTest].Actor.Kind)
}

func TestSuppressionWebhookSubscriptionAndSampleRequireSuppressionAuthority(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	selection := testhelper.ExternalOperationalWebhook("suppression.added")
	create := &externalapi.CreateWebhookInput{
		URL: "https://example.com/registry", EventTypes: []externalapi.WebhookEventSelectionInput{selection},
	}
	writer := env.ExternalScoped(t, apitokens.ScopeWebhooksWrite)
	_, err := writer.WebhooksCreate(ctx, create, externalapi.WebhooksCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	// test writes: a caller with both authorities configures the registry endpoint.
	authorized := env.ExternalScoped(t, apitokens.Scopes...)
	endpoint, err := authorized.WebhooksCreate(ctx, create, externalapi.WebhooksCreateParams{})
	require.NoError(t, err)
	_, err = writer.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{
		URL: externalapi.NewOptString("https://example.com/replacement"),
	}, externalapi.WebhooksUpdateParams{WebhookID: endpoint.Response.ID, IfMatch: endpoint.ETag})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	unchanged, err := authorized.WebhooksGet(ctx, externalapi.WebhooksGetParams{WebhookID: endpoint.Response.ID})
	require.NoError(t, err)
	require.Equal(t, endpoint.Response.URL, unchanged.Response.URL)
	require.Equal(t, endpoint.ETag, unchanged.ETag)

	tester := env.ExternalScoped(t, apitokens.ScopeWebhooksTest)
	_, err = tester.WebhooksCreateTestDelivery(ctx, &externalapi.TestWebhookInput{EventType: selection},
		externalapi.WebhooksCreateTestDeliveryParams{WebhookID: endpoint.Response.ID})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}
