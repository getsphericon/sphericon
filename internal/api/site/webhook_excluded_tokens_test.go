package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/webhookendpointexcludedtoken"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An endpoint leaves out the Events of the API tokens named in it. The frontend writes the list with the
// endpoint, and reads it back wherever the endpoint is, a revoked token included.
func TestSiteWebhooksCreateKeepsTheTokensTheEndpointLeavesOut(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhooksCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewWebhookForm(gofakeit.New(1))
	form.ExcludedAPITokenIds = []siteapi.EntityID{eid(fixtures.ProductionTokenID)}

	created, err := john.SiteWebhooksCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.EntityID{eid(fixtures.ProductionTokenID)}, created.ExcludedAPITokenIds)
	excluded := env.Unscoped.WebhookEndpointExcludedToken.Query().
		Where(webhookendpointexcludedtoken.WebhookEndpointID(testhelper.Key(created.ID))).AllX(t.Context())
	tokens := lo.Map(excluded, func(x *ent.WebhookEndpointExcludedToken, _ int) int64 { return x.APITokenID })
	assert.Equal(t, []int64{fixtures.ProductionTokenID}, tokens)
	stored := env.Unscoped.WebhookEndpoint.GetX(t.Context(), testhelper.Key(created.ID))
	assert.Equal(t, int64(fixtures.AcmeID), stored.WorkspaceID)
}

func TestSiteWebhooksUpdateClearsTheTokensTheEndpointLeavesOut(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhooksUpdateParams{WorkspaceID: eid(fixtures.AcmeID), WebhookID: eid(fixtures.WebhookCodebasicsDisabledID)}
	form := &siteapi.SiteUpdateWebhookInput{ExcludedAPITokenIds: []siteapi.EntityID{}}

	updated, err := john.SiteWebhooksUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Empty(t, updated.ExcludedAPITokenIds)
	excluded := env.Unscoped.WebhookEndpointExcludedToken.Query().
		Where(webhookendpointexcludedtoken.WebhookEndpointID(fixtures.WebhookCodebasicsDisabledID)).ExistX(t.Context())
	assert.False(t, excluded)
}

func TestSiteWebhooksListShowsTheTokensEachEndpointLeavesOut(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhooksListParams{WorkspaceID: eid(fixtures.AcmeID)}

	webhooks, err := john.SiteWebhooksList(t.Context(), params)

	require.NoError(t, err)
	excluded := lo.SliceToMap(webhooks.Items, func(w siteapi.SiteWebhookEndpointResource) (siteapi.EntityID, []siteapi.EntityID) {
		return w.ID, w.ExcludedAPITokenIds
	})
	excluding := lo.PickBy(excluded, func(_ siteapi.EntityID, tokens []siteapi.EntityID) bool { return len(tokens) > 0 })
	assert.Equal(t, map[siteapi.EntityID][]siteapi.EntityID{
		eid(fixtures.WebhookCodebasicsDisabledID): {eid(fixtures.ProductionTokenID), eid(fixtures.RevokedTokenID)},
	}, excluding)
}

// A token of another Workspace is refused on the field of the form.
func TestSiteWebhooksRefuseToLeaveOutATokenOfAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhooksUpdateParams{WorkspaceID: eid(fixtures.AcmeID), WebhookID: eid(fixtures.WebhookCodebasicsID)}
	form := &siteapi.SiteUpdateWebhookInput{ExcludedAPITokenIds: []siteapi.EntityID{eid(fixtures.TokenGlobexID)}}

	_, err := john.SiteWebhooksUpdate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"excludedApiTokenIds"}, lo.Keys(refused.Fields))
	excluded := env.Unscoped.WebhookEndpointExcludedToken.Query().
		Where(webhookendpointexcludedtoken.WebhookEndpointID(fixtures.WebhookCodebasicsID)).ExistX(t.Context())
	assert.False(t, excluded)
}
