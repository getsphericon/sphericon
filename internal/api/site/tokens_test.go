package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/apitoken"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteTokensCreateListRevoke(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	// Create returns the full secret once.
	created, err := c.SiteTokensCreate(ctx,
		&siteapi.SiteCreateTokenInput{Name: "CI", Scopes: []siteapi.ApiTokenScope{siteapi.ApiTokenScopeContactsRead}},
		siteapi.SiteTokensCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	resp := created
	assert.NotEmpty(t, resp.Token)
	assert.NotNil(t, credentials.APIToken.Parse(resp.Token), "returned a well-formed token value")
	assert.Equal(t, "CI", resp.Resource.Name)

	// The new token is persisted and live (selected from the DB by its public prefix).
	row, err := env.Unscoped.ApiToken.Query().Where(apitoken.Prefix(resp.Resource.Prefix)).Only(ctx)
	require.NoError(t, err)
	assert.Nil(t, row.RevokedAt, "freshly created token is not revoked")

	// Revoke the new token; the row is then marked revoked (a soft delete).
	err = c.SiteTokensDelete(ctx, siteapi.SiteTokensDeleteParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		TokenId:     resp.Resource.ID,
	})
	require.NoError(t, err)

	revoked, err := env.Unscoped.ApiToken.Query().Where(apitoken.Prefix(resp.Resource.Prefix)).Only(ctx)
	require.NoError(t, err)
	assert.NotNil(t, revoked.RevokedAt, "revoked token carries a revoked_at timestamp")
}

func TestSiteTokensListIsInCreationOrderAndKeepsRevoked(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SxTokensOwnerEmail)
	ctx := t.Context()

	list, err := c.SiteTokensList(ctx, siteapi.SiteTokensListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.SxTokensID)})
	require.NoError(t, err)
	got := lo.Map(list, func(it siteapi.SiteApiTokenResource, _ int) int64 { return testhelper.Key(it.ID) })

	assert.Equal(t, []int64{fixtures.SxTokensAnchorID, fixtures.SxTokensProductionID, fixtures.SxTokensRevokedID, fixtures.SxTokensExpiredID}, got,
		"the Workspace's own tokens in creation order, the revoked one kept")
}

func TestSiteTokensWorkspaceNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteTokensList(t.Context(), siteapi.SiteTokensListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](999999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteTokensNeedAnOwnerOrAdmin(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	ctx := t.Context()

	_, err := c.SiteTokensCreate(ctx,
		&siteapi.SiteCreateTokenInput{Name: "sneaky", Scopes: []siteapi.ApiTokenScope{siteapi.ApiTokenScopeContactsWrite}},
		siteapi.SiteTokensCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	tok := env.Unscoped.ApiToken.Query().FirstX(ctx)
	err = c.SiteTokensDelete(ctx, siteapi.SiteTokensDeleteParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), TokenId: testhelper.EID[siteapi.EntityId](tok.ID)})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	_, err = env.SiteActor(t, fixtures.AdminAliceEmail).SiteTokensCreate(ctx,
		&siteapi.SiteCreateTokenInput{Name: "ci", Scopes: []siteapi.ApiTokenScope{siteapi.ApiTokenScopeContactsRead}},
		siteapi.SiteTokensCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
}

func TestSiteTokensRename(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	params := siteapi.SiteTokensUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), TokenId: testhelper.EID[siteapi.EntityId](fixtures.ProductionTokenID)}

	renamed, err := c.SiteTokensUpdate(ctx, &siteapi.SiteUpdateTokenInput{Name: "  Deploys "}, params)
	require.NoError(t, err)
	res := renamed
	assert.Equal(t, "Deploys", res.Name)

	_, err = c.SiteTokensUpdate(ctx, &siteapi.SiteUpdateTokenInput{Name: " "}, params)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	_, err = c.SiteTokensUpdate(ctx, &siteapi.SiteUpdateTokenInput{Name: "late"},
		siteapi.SiteTokensUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), TokenId: testhelper.EID[siteapi.EntityId](fixtures.RevokedTokenID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound, "a revoked token cannot be renamed")

	_, err = env.SiteActor(t, fixtures.MemberMaryEmail).SiteTokensUpdate(ctx, &siteapi.SiteUpdateTokenInput{Name: "x"}, params)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}
