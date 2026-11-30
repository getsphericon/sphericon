package site_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/publicid"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteWebhookRegenerateSecretReturnsTheNewSecretAndIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhooksRegenerateSecretParams{WorkspaceId: fixtures.AcmePublicID, ID: idStr(fixtures.WebhookCodebasicsID)}

	hook, err := owner.SiteWebhooksRegenerateSecret(ctx, params)
	require.NoError(t, err)
	assert.NotEqual(t, "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw", hook.Secret)

	got, err := owner.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams{WorkspaceId: fixtures.AcmePublicID, ID: idStr(fixtures.WebhookCodebasicsID)})
	require.NoError(t, err)
	assert.Equal(t, hook.Secret, got.Secret)

	entries := entriesNamed(t, env, fixtures.OwnerJohnEmail, fixtures.AcmePublicID, "webhook_endpoint.update")
	targets := auditTargetIDs(entries)
	require.Equal(t, []string{publicid.Encode(fixtures.WebhookCodebasicsID)}, targets)
	assert.Equal(t, siteapi.AuditActorKindUser, entries[0].Actor.Kind)

	_, err = owner.SiteWebhooksRegenerateSecret(ctx, siteapi.SiteWebhooksRegenerateSecretParams{WorkspaceId: fixtures.AcmePublicID, ID: idStr(fixtures.WebhookGlobexID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteWebhookTestSendReportsTheAnswerAndIsAudited(t *testing.T) {
	ctx := t.Context()
	rcv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusGone) }))
	t.Cleanup(rcv.Close)
	u, err := url.Parse(rcv.URL)
	require.NoError(t, err)
	allow, err := webhook.ParseAllowlist(u.Host)
	require.NoError(t, err)
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.OutboundAllow = allow }))
	_, err = env.DB.Scoped(fixtures.AcmeID).WebhookEndpoint().UpdateOneID(fixtures.WebhookCodebasicsID).SetURL(rcv.URL).Save(ctx)
	require.NoError(t, err)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhooksTestParams{WorkspaceId: fixtures.AcmePublicID, ID: idStr(fixtures.WebhookCodebasicsID)}

	got, err := owner.SiteWebhooksTest(ctx, &siteapi.TestWebhookInput{EventType: systemevent.EmailOpened}, params)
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

	row, err := env.DB.WebhookEndpoint.Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsID)).WithHealth().Only(ctx)
	require.NoError(t, err)
	assert.Nil(t, row.DisabledAt, "a 410 on a test does not disable the endpoint")
	assert.Nil(t, row.Edges.Health.ConsecutiveFailures)

	entries := entriesNamed(t, env, fixtures.OwnerJohnEmail, fixtures.AcmePublicID, events.ActionWebhookEndpointTest)
	targets := auditTargetIDs(entries)
	require.Equal(t, []string{publicid.Encode(fixtures.WebhookCodebasicsID)}, targets)
	assert.Equal(t, "webhook_endpoint", entries[0].Target.Type)

	_, err = owner.SiteWebhooksTest(ctx, &siteapi.TestWebhookInput{EventType: ""}, params)
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
}
