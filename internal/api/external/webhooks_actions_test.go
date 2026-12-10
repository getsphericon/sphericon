package external_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestExternalWebhookRegenerateSecretReplacesItAndNeverReturnsIt(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := entityIDString(fixtures.WebhookCodebasicsID)
	before, err := env.DB.WebhookEndpoint.Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsID)).WithHealth().Only(ctx)
	require.NoError(t, err)

	_, err = env.ExternalScoped(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite).WebhooksRegenerateSecret(ctx, externalapi.WebhooksRegenerateSecretParams{ID: id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	hook, err := env.ExternalScoped(t, apitokens.ScopeWebhooksRegenerate).WebhooksRegenerateSecret(ctx, externalapi.WebhooksRegenerateSecretParams{ID: id})
	require.NoError(t, err)
	assert.Equal(t, "https://codebasics.dev/webhooks/sphericon", hook.Response.URL)

	after, err := env.DB.WebhookEndpoint.Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsID)).WithHealth().Only(ctx)
	require.NoError(t, err)
	assert.NotEqual(t, before.SecretEncrypted, after.SecretEncrypted)

	_, err = env.ExternalScoped(t, apitokens.ScopeWebhooksRegenerate).WebhooksRegenerateSecret(ctx, externalapi.WebhooksRegenerateSecretParams{ID: entityIDString(fixtures.WebhookGlobexID)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExternalWebhookTestSendReportsTheReceiversAnswer(t *testing.T) {
	ctx := t.Context()
	status := http.StatusAccepted
	rcv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }))
	t.Cleanup(rcv.Close)
	u, err := url.Parse(rcv.URL)
	require.NoError(t, err)
	allow, err := webhook.ParseAllowlist(u.Host)
	require.NoError(t, err)
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.OutboundAllow = allow }))
	_, err = env.DB.Scoped(fixtures.AcmeID).WebhookEndpoint().UpdateOneID(fixtures.WebhookCodebasicsFailingID).SetURL(rcv.URL).Save(ctx)
	require.NoError(t, err)
	before, err := env.DB.WebhookEndpoint.Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsFailingID)).WithHealth().Only(ctx)
	require.NoError(t, err)
	params := externalapi.WebhooksTestParams{ID: entityIDString(fixtures.WebhookCodebasicsFailingID)}
	input := &externalapi.TestWebhookInput{EventType: systemevent.ContactCreated}

	_, err = env.ExternalScoped(t, apitokens.ScopeWebhooksWrite).WebhooksTest(ctx, input, params)
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	c := env.ExternalScoped(t, apitokens.ScopeWebhooksTest)
	res, err := c.WebhooksTest(ctx, input, params)
	require.NoError(t, err)
	ok := res
	assert.True(t, ok.Response.Delivered)
	assert.Equal(t, int32(http.StatusAccepted), ok.Response.Status.Value)

	status = http.StatusServiceUnavailable
	res, err = c.WebhooksTest(ctx, input, params)
	require.NoError(t, err)
	failed := res
	assert.False(t, failed.Response.Delivered)
	assert.Equal(t, externalapi.WebhookErrorKindHTTPStatus, failed.Response.Kind.Value)
	assert.Equal(t, int32(http.StatusServiceUnavailable), failed.Response.Status.Value)

	after, err := env.DB.WebhookEndpoint.Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsFailingID)).WithHealth().Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, before.Edges.Health.ConsecutiveFailures, after.Edges.Health.ConsecutiveFailures, "a test never touches the failure state")

	_, err = c.WebhooksTest(ctx, &externalapi.TestWebhookInput{EventType: " "}, params)
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

func TestExternalWebhookActionsAreAuditedAsTheAPIToken(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRegenerate, apitokens.ScopeWebhooksTest)
	id := entityIDString(fixtures.WebhookCodebasicsID)

	_, err := c.WebhooksRegenerateSecret(ctx, externalapi.WebhooksRegenerateSecretParams{ID: id})
	require.NoError(t, err)
	_, err = c.WebhooksTest(ctx, &externalapi.TestWebhookInput{EventType: systemevent.ContactCreated}, externalapi.WebhooksTestParams{ID: id})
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
