package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// audit.entry is selectable on a Webhook endpoint only with an Enterprise license
// (ADR 0022); without one the selection is rejected on create and update.
func TestWebhookEndpointSelectsAuditEntryOnlyUnderLicense(t *testing.T) {
	ctx := t.Context()
	create := func(env *testhelper.TestEnv) error {
		_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWebhooksCreate(ctx,
			&siteapi.CreateWebhookInput{URL: "https://x.test/audit", EventTypes: []siteapi.WebhookEventSelectionInput{testhelper.SiteOperationalWebhook("audit.entry")}},
			siteapi.SiteWebhooksCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
		return err
	}

	err := create(testhelper.Setup(t))
	require.NoError(t, err)
	testhelper.SiteRefusal(t, create(testhelper.Setup(t, testhelper.WithoutLicense())), http.StatusBadRequest)

	env := testhelper.Setup(t, testhelper.WithoutLicense())
	_, err = env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWebhooksUpdate(ctx,
		&siteapi.SiteUpdateWebhookInput{EventTypes: []siteapi.WebhookEventSelectionInput{testhelper.SiteOperationalWebhook("audit.entry")}},
		siteapi.SiteWebhooksUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), WebhookId: idStr(fixtures.WebhookCodebasicsID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	_, err = env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWebhooksTest(ctx,
		&siteapi.TestWebhookInput{EventType: testhelper.SiteOperationalWebhook("audit.entry")},
		siteapi.SiteWebhooksTestParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), WebhookId: idStr(fixtures.WebhookCodebasicsID)})
	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	fields := webhookRefusalFields(refusal.Errors)
	require.Equal(t, []string{"/eventType"}, fields)
}
