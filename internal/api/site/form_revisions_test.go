package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/webhookendpointhealth"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"
)

// What changes a row beside an open editor (ADR 0168), and the save the editor then makes on the revision it
// read, which is not compared (ADR 0205): Quill's endpoint and Integration stand at revision 3, and the
// editors read revision 1.

// A delivery that fails writes its failure beside the endpoint: the endpoint's row is left as it was, its
// revision included.
func TestAFailedDeliveryLeavesTheWebhookEndpointsRow(t *testing.T) {
	env := testhelper.Setup(t)
	before := env.Unscoped.WebhookEndpoint.GetX(t.Context(), fixtures.WebhookCodebasicsID)
	failure := &webhook.DeliveryError{Kind: webhookerror.HTTPStatus, Status: http.StatusServiceUnavailable}

	// test writes: the recorded delivery failure is the operation under test: the Webhook's row must survive it
	err := testhelper.Module[*webhookendpoints.Module](env).RecordDelivery(t.Context(), scoped.New(env.DB, fixtures.AcmeID), before, failure)

	require.NoError(t, err)
	health := scoped.New(env.DB, fixtures.AcmeID).WebhookEndpointHealth().Query().
		Where(webhookendpointhealth.WebhookEndpointID(fixtures.WebhookCodebasicsID)).OnlyX(t.Context())
	assert.Equal(t, new(1), health.ConsecutiveFailures)
	after := env.Unscoped.WebhookEndpoint.GetX(t.Context(), fixtures.WebhookCodebasicsID)
	rows := asText(t, []*ent.WebhookEndpoint{before, after})
	assert.Equal(t, rows[0], rows[1])
}

// Sphericon turned the endpoint off while its editor was open: the save sends it enabled, and turns it on.
func TestSiteWebhooksUpdateOnAnOlderRevisionTurnsTheEndpointBackOn(t *testing.T) {
	env := testhelper.Setup(t)
	quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
	params := siteapi.SiteWebhooksUpdateParams{WorkspaceID: eid(fixtures.QuillID), WebhookID: eid(fixtures.WebhookQuillStoppedID)}
	form := &siteapi.SiteUpdateWebhookInput{Revision: asRead(1), Enabled: siteapi.NewOptBool(true)}

	updated, err := quinn.SiteWebhooksUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, updated.Enabled)
	assert.Equal(t, siteapi.Revision(4), updated.Revision)
	stored := env.Unscoped.WebhookEndpoint.GetX(t.Context(), fixtures.WebhookQuillStoppedID)
	assert.Nil(t, stored.DisabledAt)
}

// A rename made on an older revision is written over the newer row, and leaves what the edit does not
// write: the ingest key, which another Member may have replaced meanwhile.
func TestSiteIntegrationsUpdateOnAnOlderRevisionIsWritten(t *testing.T) {
	env := testhelper.Setup(t)
	quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.QuillID), IntegrationID: eid(fixtures.IntegrationQuillGenericID)}
	form := &siteapi.SiteUpdateIntegrationInput{Revision: asRead(1), Name: siteapi.NewOptName("Renamed")}

	_, err := quinn.SiteIntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	stored := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationQuillGenericID)
	assert.Equal(t, "Renamed", stored.Name)
	assert.Equal(t, int64(4), stored.Revision)
	assert.Equal(t, fixtures.IntegrationQuillGenericIngestKey, stored.IngestKey)
}

// The quota read writes the provider's reading beside the Integration: its row and its revision stay as
// they were.
func TestAQuotaReadLeavesTheIntegrationsRow(t *testing.T) {
	env := testhelper.Setup(t)
	env.SES.SetQuota(messaging.Quota{PerSecond: new(14), PerDay: new(50000)})
	before := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationAcmeSesID)

	env.EnqueueJob(t, integrations.RefreshQuotaArgs{WorkspaceID: fixtures.AcmeID, ConnectionID: *before.ConnectionID})
	env.PerformEnqueuedJobs(t, integrations.RefreshQuotaArgs{})

	after := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationAcmeSesID)
	rows := asText(t, []*ent.Integration{before, after})
	assert.Equal(t, rows[0], rows[1])
	read := env.Unscoped.ConnectionProviderState.Query().Where(connectionproviderstate.ConnectionID(*before.ConnectionID)).OnlyX(t.Context())
	assert.Equal(t, new(14), read.ProviderMaxPerSecond, "the reading was written, beside the Integration")
	assert.Equal(t, new(50000), read.ProviderMaxPerDay)
}

// A new ingest key is a write of the Integration (its own POST, no revision named) and moves its revision.
func TestSiteIntegrationsCreateKeyRotationMovesTheRevision(t *testing.T) {
	env := testhelper.Setup(t)
	quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
	params := siteapi.SiteIntegrationsCreateKeyRotationParams{WorkspaceID: eid(fixtures.QuillID), IntegrationID: eid(fixtures.IntegrationQuillGenericID)}

	rotation, err := quinn.SiteIntegrationsCreateKeyRotation(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Revision(4), rotation.Integration.Revision)
	stored := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationQuillGenericID)
	assert.NotEqual(t, fixtures.IntegrationQuillGenericIngestKey, stored.IngestKey)
	assert.Equal(t, int64(4), stored.Revision)
}
