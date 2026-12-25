package ee_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/eetest"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// audit.entry is selectable on a Webhook endpoint only with an Enterprise license
// (ADR 0022); without one the selection is rejected on create and update.
func TestWebhookEndpointSelectsAuditEntryOnlyUnderLicense(t *testing.T) {
	ctx := t.Context()
	create := func(env *testhelper.TestEnv) error {
		// test writes: the creation is the operation under test.
		_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWebhooksCreate(ctx,
			&siteapi.CreateWebhookInput{URL: "https://x.test/audit", EventTypes: []siteapi.WebhookEventSelectionInput{testhelper.SiteOperationalWebhook("audit.entry")}},
			siteapi.SiteWebhooksCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
		return err
	}

	err := create(eetest.Setup(t))
	require.NoError(t, err)
	testhelper.SiteRefusal(t, create(eetest.Setup(t, eetest.WithoutLicense())), http.StatusBadRequest)

	env := eetest.Setup(t, eetest.WithoutLicense())
	// test writes: the update is the operation under test.
	_, err = env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWebhooksUpdate(ctx,
		&siteapi.SiteUpdateWebhookInput{EventTypes: []siteapi.WebhookEventSelectionInput{testhelper.SiteOperationalWebhook("audit.entry")}},
		siteapi.SiteWebhooksUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), WebhookID: testhelper.EID[siteapi.EntityID](fixtures.WebhookCodebasicsID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	// test writes: the test delivery is the operation under test.
	_, err = env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWebhooksTest(ctx,
		&siteapi.TestWebhookInput{EventType: testhelper.SiteOperationalWebhook("audit.entry")},
		siteapi.SiteWebhooksTestParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), WebhookID: testhelper.EID[siteapi.EntityID](fixtures.WebhookCodebasicsID)})
	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	fields := lo.Keys(refusal.Fields)
	require.Equal(t, []string{"eventType"}, fields)
}

// audit.entry is selectable on a Webhook endpoint only with an Enterprise license,
// through /api as through /ui (ADR 0022).
func TestExternalWebhookSelectsAuditEntryOnlyUnderLicense(t *testing.T) {
	ctx := t.Context()
	auditTypes := []externalapi.WebhookEventSelectionInput{testhelper.ExternalOperationalWebhook("audit.entry")}

	licensed := eetest.Setup(t).ExternalScoped(t, apitokens.ScopeAuditRead, apitokens.ScopeWebhooksWrite)
	// test writes: the creation is the operation under test.
	_, err := licensed.WebhooksCreate(ctx, &externalapi.CreateWebhookInput{URL: "https://x.test/audit", EventTypes: auditTypes}, externalapi.WebhooksCreateParams{})
	require.NoError(t, err)

	env := eetest.Setup(t, eetest.WithoutLicense())
	c := env.ExternalScoped(t, apitokens.ScopeAuditRead, apitokens.ScopeWebhooksWrite)
	// test writes: the creation is the operation under test.
	_, err = c.WebhooksCreate(ctx, &externalapi.CreateWebhookInput{URL: "https://x.test/audit", EventTypes: auditTypes}, externalapi.WebhooksCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	// test writes: the update is the operation under test.
	_, err = c.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{EventTypes: auditTypes},
		externalapi.WebhooksUpdateParams{WebhookID: testhelper.EID[externalapi.EntityID](fixtures.WebhookCodebasicsID), IfMatch: testhelper.ETag(env.WebhookRevision(ctx, t, testhelper.Key(testhelper.EID[externalapi.EntityID](fixtures.WebhookCodebasicsID))))})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

// audit.entry carries the Audit log, so a token selects it, at creation or in an update, only with
// audit:read.
func TestExternalWebhookSelectsAuditEntryOnlyWithAuditRead(t *testing.T) {
	ctx := t.Context()
	auditTypes := []externalapi.WebhookEventSelectionInput{testhelper.ExternalOperationalWebhook("audit.entry")}
	env := eetest.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksWrite)
	id := testhelper.EID[externalapi.EntityID](fixtures.WebhookCodebasicsID)

	// test writes: the creation is the operation under test.
	_, created := c.WebhooksCreate(ctx, &externalapi.CreateWebhookInput{URL: "https://x.test/audit", EventTypes: auditTypes}, externalapi.WebhooksCreateParams{})
	// test writes: the update is the operation under test.
	_, updated := c.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{EventTypes: auditTypes},
		externalapi.WebhooksUpdateParams{WebhookID: id, IfMatch: testhelper.ETag(env.WebhookRevision(ctx, t, testhelper.Key(id)))})

	testhelper.ExternalRefusal(t, created, http.StatusForbidden)
	testhelper.ExternalRefusal(t, updated, http.StatusForbidden)
}
