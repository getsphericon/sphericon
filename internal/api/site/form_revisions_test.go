package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Two renames of a Custom field made on one revision: the second is a 409 revision_changed, and the
// field keeps the first's name (ADR 0119).
func TestSiteCustomFieldUpdateOnAStaleRevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	field := fieldByKey(t, c, fixtures.AcmeID, "plan")

	first, err := updateField(c, fixtures.AcmeID, field.ID, &siteapi.SiteUpdateCustomFieldInput{Revision: siteapi.NewOptRevision(field.Revision), Name: siteapi.NewOptName("First")})
	require.NoError(t, err)
	_, err = updateField(c, fixtures.AcmeID, field.ID, &siteapi.SiteUpdateCustomFieldInput{Revision: siteapi.NewOptRevision(field.Revision), Name: siteapi.NewOptName("Second")})

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.ProblemCodeRevisionChanged, refused.Code.Value)
	stored := env.DB.CustomField.GetX(t.Context(), int64(field.ID))
	assert.Equal(t, "First", stored.Name)
	assert.EqualValues(t, first.Revision, stored.Revision)
}

// Two saves of a Webhook made on one revision: the second is a 409 revision_changed, and the endpoint
// keeps the first's URL.
func TestSiteWebhookUpdateOnAStaleRevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteWebhooksUpdateParams{WorkspaceId: fixtures.AcmeID, ID: idStr(fixtures.WebhookCodebasicsID)}
	read, err := c.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams(params))
	require.NoError(t, err)

	first, err := c.SiteWebhooksUpdate(ctx, &siteapi.SiteUpdateWebhookInput{Revision: siteapi.NewOptRevision(read.Revision), URL: siteapi.NewOptString("https://hooks.example.com/first")}, params)
	require.NoError(t, err)
	_, err = c.SiteWebhooksUpdate(ctx, &siteapi.SiteUpdateWebhookInput{Revision: siteapi.NewOptRevision(read.Revision), URL: siteapi.NewOptString("https://hooks.example.com/second")}, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.ProblemCodeRevisionChanged, refused.Code.Value)
	stored := env.DB.WebhookEndpoint.GetX(ctx, fixtures.WebhookCodebasicsID)
	assert.Equal(t, "https://hooks.example.com/first", stored.URL)
	assert.EqualValues(t, first.Revision, stored.Revision)
}

// A delivery that fails while the Webhook's editor is open writes its failure beside the endpoint
// (ADR 0168): the endpoint's row is left as it was, the Webhook shows the failure, and the save goes
// through. One that turns the endpoint off changes what the editor sends (enabled): the save, which
// would turn it back on, is refused, and the endpoint stays off.
func TestSiteWebhookSaveSurvivesAFailureRecordButNotATurnOff(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteWebhooksUpdateParams{WorkspaceId: fixtures.AcmeID, ID: idStr(fixtures.WebhookCodebasicsID)}
	read, err := c.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams(params))
	require.NoError(t, err)
	before := env.DB.WebhookEndpoint.GetX(ctx, fixtures.WebhookCodebasicsID)

	failure := &webhook.DeliveryError{Kind: webhook.KindHTTPStatus, Status: http.StatusServiceUnavailable}
	require.NoError(t, testhelper.Module[*webhookendpoints.Module](env).RecordDelivery(ctx, env.DB.Scoped(fixtures.AcmeID), before, failure))
	failed, err := c.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams(params))
	require.NoError(t, err)
	assert.Equal(t, int32(1), failed.Failure.Value.ConsecutiveFailures, "the Webhook shows the failure")
	assert.Equal(t, read.Revision, failed.Revision)
	afterFailure := env.DB.WebhookEndpoint.GetX(ctx, fixtures.WebhookCodebasicsID)
	assert.Equal(t, before.UpdatedAt, afterFailure.UpdatedAt, "the failure leaves the endpoint's row")
	saved, err := c.SiteWebhooksUpdate(ctx, &siteapi.SiteUpdateWebhookInput{Revision: siteapi.NewOptRevision(read.Revision), URL: siteapi.NewOptString("https://hooks.example.com/kept")}, params)
	require.NoError(t, err, "a failure record leaves the revision")

	env.DB.WebhookEndpoint.UpdateOneID(fixtures.WebhookCodebasicsID).
		SetDisabledAt(time.Now()).SetDisabledReason(webhookendpoint.DisabledReasonPersistentFailure).ExecX(ctx)
	_, err = c.SiteWebhooksUpdate(ctx, &siteapi.SiteUpdateWebhookInput{Revision: siteapi.NewOptRevision(saved.Revision), Enabled: siteapi.NewOptBool(true)}, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.ProblemCodeRevisionChanged, refused.Code.Value)
	assert.NotNil(t, env.DB.WebhookEndpoint.GetX(ctx, fixtures.WebhookCodebasicsID).DisabledAt, "the endpoint stays off")
}

// Two saves of the Brand kit made on one revision: the second is a 409 revision_changed, and the kit
// keeps the first's values (ADR 0119).
func TestSiteBrandKitSaveOnAStaleRevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	ctx := t.Context()
	read := getBrandKit(t, c, fixtures.InitechID)
	first, second := brandKitInput(), brandKitInput()
	first.Revision, first.AccentColor = siteapi.NewOptRevision(read.Revision), "#111111"
	second.Revision, second.AccentColor = siteapi.NewOptRevision(read.Revision), "#222222"

	saved, err := c.SiteBrandKitSave(ctx, first, siteapi.SiteBrandKitSaveParams{WorkspaceId: fixtures.InitechID})
	require.NoError(t, err)
	_, err = c.SiteBrandKitSave(ctx, second, siteapi.SiteBrandKitSaveParams{WorkspaceId: fixtures.InitechID})

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.ProblemCodeRevisionChanged, refused.Code.Value)
	stored := env.DB.BrandKit.GetX(ctx, fixtures.BrandKitInitechID)
	assert.Equal(t, "#111111", stored.AccentColor)
	assert.EqualValues(t, saved.Revision, stored.Revision)
}

// Two renames of an Integration made on one revision: the second is a 409 revision_changed, and the
// Integration keeps the first's name (ADR 0119). The quota read every credentials save schedules
// writes the provider's reading beside the Integration (ADR 0168): run between the load and a save,
// it leaves the Integration's row as it was, so it does not refuse that save, and the Integration
// still shows the limit it read.
func TestSiteIntegrationUpdateOnAStaleRevisionIsRefusedButNotOverAQuotaRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	env.SES.SetQuota(messaging.Quota{PerSecond: new(14), PerDay: new(50000)})
	created, err := c.SiteIntegrationsCreate(ctx, &siteapi.CreateIntegrationInput{
		Params: sesTopicParams, Name: "SES", Config: sesInput("eu-west-1", "AKIA1234", "secret"),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: created.ID}
	before := env.DB.Integration.GetX(ctx, int64(created.ID))

	env.PerformEnqueuedJobs(t, integrations.RefreshQuotaArgs{})
	read, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceId: fixtures.AcmeID, ID: created.ID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilInt32(14), read.ProviderLimit.PerSecond.Limit, "the Integration shows the limit the read found")
	assert.Equal(t, created.Revision, read.Revision)
	afterRead := env.DB.Integration.GetX(ctx, int64(created.ID))
	assert.Equal(t, before.UpdatedAt, afterRead.UpdatedAt, "the quota read leaves the Integration's row")
	first, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{Revision: siteapi.NewOptRevision(created.Revision), Name: siteapi.NewOptName("First")}, params)
	require.NoError(t, err, "the quota read leaves the revision the editor loaded")
	_, err = c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{Revision: siteapi.NewOptRevision(created.Revision), Name: siteapi.NewOptName("Second")}, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.ProblemCodeRevisionChanged, refused.Code.Value)
	stored := env.DB.Integration.GetX(ctx, int64(created.ID))
	assert.Equal(t, "First", stored.Name)
	assert.EqualValues(t, first.Revision, stored.Revision)
}

// A new ingest key is a write of the Integration (its own POST, no revision named): an edit made on
// the revision read before it is refused, so a form that kept the old revision learns of it.
func TestSiteIntegrationRegeneratedKeyMovesTheRevision(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	id := idStr(fixtures.IntegrationAcmeGenericAID)
	read, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceId: fixtures.AcmeID, ID: id})
	require.NoError(t, err)

	regenerated, err := c.SiteIntegrationsRegenerateKey(ctx, siteapi.SiteIntegrationsRegenerateKeyParams{WorkspaceId: fixtures.AcmeID, ID: id})
	require.NoError(t, err)
	assert.Equal(t, read.Revision+1, regenerated.Revision)
	_, err = c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{Revision: siteapi.NewOptRevision(read.Revision), Name: siteapi.NewOptName("Stale")},
		siteapi.SiteIntegrationsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: id})

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.ProblemCodeRevisionChanged, refused.Code.Value)
}
