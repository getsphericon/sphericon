package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// An endpoint carries its signing secret and decides where events are delivered: every
// operation on one, reads included, needs an Owner or an Admin.
func TestSiteWebhooksNeedAnOwnerOrAdmin(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	id := testhelper.EID[siteapi.EntityID](fixtures.WebhookCodebasicsID)

	member := env.SiteActor(t, fixtures.MemberMaryEmail)

	_, err := member.SiteWebhooksList(ctx, siteapi.SiteWebhooksListParams{WorkspaceID: workspaceID})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	_, err = member.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams{WorkspaceID: workspaceID, WebhookID: id})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	_, err = member.SiteWebhooksCreate(ctx, &siteapi.CreateWebhookInput{URL: "https://attacker.example/hook"},
		siteapi.SiteWebhooksCreateParams{WorkspaceID: workspaceID})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	_, err = member.SiteWebhooksUpdate(ctx, &siteapi.SiteUpdateWebhookInput{URL: siteapi.NewOptString("https://attacker.example/hook")},
		siteapi.SiteWebhooksUpdateParams{WorkspaceID: workspaceID, WebhookID: id})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	_, err = member.SiteWebhookSecretRotationsCreate(ctx, siteapi.SiteWebhookSecretRotationsCreateParams{WorkspaceID: workspaceID, WebhookID: id})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	_, err = member.SiteWebhooksTest(ctx, &siteapi.TestWebhookInput{EventType: testhelper.SiteSystemWebhook(systemevent.ContactCreated)},
		siteapi.SiteWebhooksTestParams{WorkspaceID: workspaceID, WebhookID: id})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	err = member.SiteWebhooksDelete(ctx, siteapi.SiteWebhooksDeleteParams{WorkspaceID: workspaceID, WebhookID: id})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	// The refused calls changed nothing: the owner still sees the endpoint, unchanged.
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	endpoint, err := owner.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams{WorkspaceID: workspaceID, WebhookID: id})
	require.NoError(t, err)
	assert.Equal(t, fixtures.WebhookCodebasicsURL, endpoint.URL)

	// An admin manages them.
	_, err = env.SiteActor(t, fixtures.AdminAliceEmail).SiteWebhooksList(ctx, siteapi.SiteWebhooksListParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
}
