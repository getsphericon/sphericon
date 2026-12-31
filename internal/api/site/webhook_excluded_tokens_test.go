package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The frontend writes the list of the API tokens an endpoint leaves out with the endpoint, and reads it
// back wherever the endpoint is, a revoked token included.
func TestSiteWebhooksReadAndWriteTheTokensTheyLeaveOut(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	production, revoked := idStr(fixtures.ProductionTokenID), idStr(fixtures.RevokedTokenID)

	made, err := c.SiteWebhooksCreate(ctx, &siteapi.CreateWebhookInput{URL: "https://example.com/hook", ExcludedAPITokenIds: []siteapi.EntityID{production}},
		siteapi.SiteWebhooksCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	cleared, err := c.SiteWebhooksUpdate(ctx, &siteapi.SiteUpdateWebhookInput{ExcludedAPITokenIds: []siteapi.EntityID{}},
		siteapi.SiteWebhooksUpdateParams{WorkspaceID: workspaceID, WebhookID: made.ID})
	require.NoError(t, err)
	listed, err := c.SiteWebhooksList(ctx, siteapi.SiteWebhooksListParams{WorkspaceID: workspaceID})
	require.NoError(t, err)

	assert.Equal(t, []siteapi.EntityID{production}, made.ExcludedAPITokenIds)
	assert.Empty(t, cleared.ExcludedAPITokenIds)
	lists := lo.SliceToMap(listed.Items, func(w siteapi.SiteWebhookEndpointResource) (siteapi.EntityID, []siteapi.EntityID) {
		return w.ID, w.ExcludedAPITokenIds
	})
	assert.Equal(t, []siteapi.EntityID{production, revoked}, lists[idStr(fixtures.WebhookCodebasicsDisabledID)])
}

// A token of another Workspace is refused on the field of the form.
func TestSiteWebhooksRefuseToLeaveOutATokenOfAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteWebhooksUpdate(t.Context(), &siteapi.SiteUpdateWebhookInput{ExcludedAPITokenIds: []siteapi.EntityID{idStr(fixtures.TokenGlobexID)}},
		siteapi.SiteWebhooksUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), WebhookID: idStr(fixtures.WebhookCodebasicsID)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"excludedApiTokenIds"}, lo.Keys(refused.Fields))
}
