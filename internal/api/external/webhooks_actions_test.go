package external_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestExternalWebhookRegenerateSecretReplacesItAndNeverReturnsIt(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := entityIDString(fixtures.WebhookCodebasicsID)
	before, err := env.Unscoped.WebhookEndpoint.Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsID)).WithHealth().Only(ctx)
	require.NoError(t, err)

	_, err = env.ExternalScoped(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite).WebhooksRegenerateSecret(ctx, externalapi.WebhooksRegenerateSecretParams{WebhookID: id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	hook, err := env.ExternalScoped(t, apitokens.ScopeWebhooksRegenerate).WebhooksRegenerateSecret(ctx, externalapi.WebhooksRegenerateSecretParams{WebhookID: id})
	require.NoError(t, err)
	assert.Equal(t, "https://codebasics.dev/webhooks/sphericon", hook.Response.URL)

	after, err := env.Unscoped.WebhookEndpoint.Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsID)).WithHealth().Only(ctx)
	require.NoError(t, err)
	assert.NotEqual(t, before.SecretEncrypted, after.SecretEncrypted)

	_, err = env.ExternalScoped(t, apitokens.ScopeWebhooksRegenerate).WebhooksRegenerateSecret(ctx, externalapi.WebhooksRegenerateSecretParams{WebhookID: entityIDString(fixtures.WebhookGlobexID)})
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

	_, err := c.WebhooksRegenerateSecret(ctx, externalapi.WebhooksRegenerateSecretParams{WebhookID: id})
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
