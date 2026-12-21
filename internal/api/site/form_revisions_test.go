package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/webhookdisabled"

	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A delivery that fails while the Webhook's editor is open writes its failure beside the endpoint
// (ADR 0168): the endpoint's row is left as it was, the Webhook shows the failure, and the save goes
// through. One that turns the endpoint off changes what the editor sends (enabled): the save, made on
// the revision read before and not compared (ADR 0205), is written and turns it back on.
func TestSiteWebhookSaveSurvivesAFailureRecordAndATurnOff(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteWebhooksUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), WebhookId: idStr(fixtures.WebhookCodebasicsID)}
	read, err := c.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams(params))
	require.NoError(t, err)
	before := env.Unscoped.WebhookEndpoint.GetX(ctx, fixtures.WebhookCodebasicsID)

	failure := &webhook.DeliveryError{Kind: webhookerror.HTTPStatus, Status: http.StatusServiceUnavailable}
	// test writes: the recorded delivery failure is the write the Webhook's revision must survive
	require.NoError(t, testhelper.Module[*webhookendpoints.Module](env).RecordDelivery(ctx, env.DB.Scoped(fixtures.AcmeID), before, failure))
	failed, err := c.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams(params))
	require.NoError(t, err)
	assert.Equal(t, int32(1), failed.Failure.Value.ConsecutiveFailures, "the Webhook shows the failure")
	assert.Equal(t, read.Revision, failed.Revision)
	afterFailure := env.Unscoped.WebhookEndpoint.GetX(ctx, fixtures.WebhookCodebasicsID)
	assert.Equal(t, before.UpdatedAt, afterFailure.UpdatedAt, "the failure leaves the endpoint's row")
	_, err = c.SiteWebhooksUpdate(ctx, &siteapi.SiteUpdateWebhookInput{Revision: asRead(read.Revision), URL: siteapi.NewOptString("https://hooks.example.com/kept")}, params)
	require.NoError(t, err)

	// test writes: a delivery that turns the endpoint off while the editor is open is the concurrent writer the save is tested against.
	env.Unscoped.WebhookEndpoint.UpdateOneID(fixtures.WebhookCodebasicsID).
		SetDisabledAt(time.Now()).SetDisabledReason(webhookdisabled.ReasonPersistentFailure).ExecX(ctx)
	_, err = c.SiteWebhooksUpdate(ctx, &siteapi.SiteUpdateWebhookInput{Revision: asRead(read.Revision), Enabled: siteapi.NewOptBool(true)}, params)

	require.NoError(t, err)
	assert.Nil(t, env.Unscoped.WebhookEndpoint.GetX(ctx, fixtures.WebhookCodebasicsID).DisabledAt, "the save turned the endpoint back on")
}

// Two renames of an Integration made on one revision: the revision is not compared, so the second
// is written over the first (ADR 0205). The quota read every credentials save schedules writes the
// provider's reading beside the Integration (ADR 0168): run between the load and a save, it leaves
// the Integration's row and its revision as they were, and the Integration still shows the limit it
// read.
func TestSiteIntegrationRenamesOnOneRevisionAreWrittenOverAQuotaRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	env.SES.SetQuota(messaging.Quota{PerSecond: new(14), PerDay: new(50000)})
	created, err := c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("SES"), Config: sesInput(t, c, ""),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), IntegrationId: created.ID}
	before := env.Unscoped.Integration.GetX(ctx, testhelper.Key(created.ID))

	env.PerformEnqueuedJobs(t, integrations.RefreshQuotaArgs{})
	read, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), IntegrationId: created.ID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilInt32(14), read.ProviderLimit.PerSecond.Limit, "the Integration shows the limit the read found")
	assert.Equal(t, created.Revision, read.Revision)
	afterRead := env.Unscoped.Integration.GetX(ctx, testhelper.Key(created.ID))
	assert.Equal(t, before.UpdatedAt, afterRead.UpdatedAt, "the quota read leaves the Integration's row")
	first, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{Revision: asRead(read.Revision), Name: siteapi.NewOptName("First")}, params)
	require.NoError(t, err)
	_, err = c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{Revision: asRead(read.Revision), Name: siteapi.NewOptName("Second")}, params)

	require.NoError(t, err)
	stored := env.Unscoped.Integration.GetX(ctx, testhelper.Key(created.ID))
	assert.Equal(t, "Second", stored.Name)
	assert.EqualValues(t, first.Revision+1, stored.Revision)
}

// A new ingest key is a write of the Integration (its own POST, no revision named) and moves its
// revision. An edit made on the revision read before it is not compared (ADR 0205): it is written,
// and the new key stays, since the edit does not write the key.
func TestSiteIntegrationRegeneratedKeyMovesTheRevisionAndOutlivesAnOlderEdit(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	id := idStr(fixtures.IntegrationAcmeGenericAID)
	read, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), IntegrationId: id})
	require.NoError(t, err)

	regenerated, err := c.SiteIntegrationsRegenerateKey(ctx, siteapi.SiteIntegrationsRegenerateKeyParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), IntegrationId: id})
	require.NoError(t, err)
	assert.Equal(t, read.Revision+1, regenerated.Revision)
	key := env.Unscoped.Integration.GetX(ctx, testhelper.Key(id)).IngestKey
	_, err = c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{Revision: asRead(read.Revision), Name: siteapi.NewOptName("Renamed")},
		siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), IntegrationId: id})

	require.NoError(t, err)
	stored := env.Unscoped.Integration.GetX(ctx, testhelper.Key(id))
	assert.Equal(t, "Renamed", stored.Name)
	assert.Equal(t, key, stored.IngestKey)
}
