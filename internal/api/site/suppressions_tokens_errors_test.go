package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// SqLists holds three active Suppressions, the Third the newest, and a lifted one the count leaves out.
func TestSiteSuppressionsListPaginates(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	params := siteapi.SiteSuppressionsListParams{
		WorkspaceID: eid(fixtures.SqListsID), Page: siteapi.NewOptInt32(1), PageSize: siteapi.NewOptInt32(2),
	}

	page, err := owner.SiteSuppressionsList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.EntityID{eid(fixtures.SuppressionSqListsThirdID), eid(fixtures.SuppressionSqListsSecondID)}, suppressionIDs(page), "newest first")
	assert.Equal(t, int32(3), page.TotalItems)
	assert.Equal(t, int32(2), page.TotalPages)
}

// A revoked token stays in the list, marked as revoked.
func TestSiteTokensListHoldsTheLiveAndTheRevokedTokens(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTokensListParams{WorkspaceID: eid(fixtures.AcmeID)}

	tokens, err := john.SiteTokensList(t.Context(), params)

	require.NoError(t, err)
	revoked := lo.SliceToMap(tokens, func(r siteapi.SiteAPITokenResource) (siteapi.EntityID, bool) { return r.ID, !r.RevokedAt.Null })
	assert.Equal(t, map[siteapi.EntityID]bool{eid(fixtures.AnchorTokenID): false, eid(fixtures.RevokedTokenID): true},
		lo.PickByKeys(revoked, []siteapi.EntityID{eid(fixtures.AnchorTokenID), eid(fixtures.RevokedTokenID)}))
}

// A new token is named without the spaces around what was typed, lapses when it was told to, and is
// shown in full this once.
func TestSiteTokensCreateMintsATokenThatExpires(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTokensCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeTokenForm(gofakeit.New(1))
	form.Name = " CI "
	form.ExpiresAt = siteapi.NewOptNilTimestamp(siteapi.Timestamp(time.Now().Add(24 * time.Hour)))

	minted, err := john.SiteTokensCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.NotEmpty(t, minted.Token)
	assert.Equal(t, "CI", minted.Resource.Name)
	assert.Equal(t, form.Scopes, minted.Resource.Scopes)
	assert.False(t, minted.Resource.ExpiresAt.Null)
}

func TestSiteTokensDeleteRevokesTheToken(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTokensDeleteParams{WorkspaceID: eid(fixtures.AcmeID), TokenID: eid(fixtures.AnchorTokenID)}

	err := john.SiteTokensDelete(t.Context(), params)

	require.NoError(t, err)
	revoked := env.Unscoped.APIToken.GetX(t.Context(), fixtures.AnchorTokenID)
	assert.NotNil(t, revoked.RevokedAt)
}

func TestSiteTokensDeleteOfARevokedTokenIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTokensDeleteParams{WorkspaceID: eid(fixtures.AcmeID), TokenID: eid(fixtures.RevokedTokenID)}

	err := john.SiteTokensDelete(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteTokensCreateIsRefusedToAMember(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteTokensCreateParams{WorkspaceID: eid(fixtures.AcmeID)}

	_, err := mary.SiteTokensCreate(t.Context(), fakeTokenForm(gofakeit.New(1)), params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

func TestSiteTokensDeleteIsRefusedToAMember(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteTokensDeleteParams{WorkspaceID: eid(fixtures.AcmeID), TokenID: eid(fixtures.AnchorTokenID)}

	err := mary.SiteTokensDelete(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	live := env.Unscoped.APIToken.GetX(t.Context(), fixtures.AnchorTokenID)
	assert.Nil(t, live.RevokedAt, "the forbidden member did not revoke the token")
}
