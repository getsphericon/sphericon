package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/apitoken"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteTokensCreateAnswersTheTokenOnce(t *testing.T) {
	for name, email := range map[string]string{
		"to an owner": fixtures.OwnerJohnEmail,
		"to an admin": fixtures.AdminAliceEmail,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			actor := env.SiteActor(t, email)
			params := siteapi.SiteTokensCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeAPITokenForm(gofakeit.New(1))
			form.Name = "CI"

			made, err := actor.SiteTokensCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, "CI", made.Resource.Name)
			assert.Equal(t, form.Scopes, made.Resource.Scopes)
			stored, err := env.Unscoped.APIToken.Get(t.Context(), testhelper.Key(made.Resource.ID))
			require.NoError(t, err)
			value := credentials.APIToken.Parse(made.Token)
			require.NotNil(t, value)
			assert.Equal(t, stored.Prefix, value.Prefix)
			assert.Nil(t, stored.RevokedAt)
		})
	}
}

func TestSiteTokensListIsInCreationOrderAndKeepsRevoked(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SxTokensOwnerEmail)
	params := siteapi.SiteTokensListParams{WorkspaceID: eid(fixtures.SxTokensID)}

	tokens, err := owner.SiteTokensList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(tokens, func(token siteapi.SiteAPITokenResource, _ int) siteapi.EntityID { return token.ID })
	assert.Equal(t, []siteapi.EntityID{
		eid(fixtures.SxTokensAnchorID), eid(fixtures.SxTokensProductionID), eid(fixtures.SxTokensRevokedID), eid(fixtures.SxTokensExpiredID),
	}, ids)
}

func TestSiteTokensListOfAForeignWorkspaceIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTokensListParams{WorkspaceID: eid(fixtures.SxTokensID)}

	_, err := john.SiteTokensList(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteTokensUpdateRenamesWithoutTheSpacesAround(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTokensUpdateParams{WorkspaceID: eid(fixtures.AcmeID), TokenID: eid(fixtures.ProductionTokenID)}
	form := fakeAPITokenUpdateForm(gofakeit.New(1))
	form.Name = "  Deploys "

	token, err := john.SiteTokensUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Deploys", token.Name)
	stored, err := env.Unscoped.APIToken.Get(t.Context(), fixtures.ProductionTokenID)
	require.NoError(t, err)
	assert.Equal(t, "Deploys", stored.Name)
}

func TestSiteTokensUpdateIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		email   string
		tokenID int64
		stored  string
		name    siteapi.Name
		status  int
		fields  []string
	}{
		"with a blank name":  {fixtures.OwnerJohnEmail, fixtures.ProductionTokenID, fixtures.ProductionTokenName, " ", http.StatusBadRequest, []string{"name"}},
		"of a revoked token": {fixtures.OwnerJohnEmail, fixtures.RevokedTokenID, fixtures.RevokedTokenName, "late", http.StatusNotFound, []string{}},
		"to a member":        {fixtures.MemberMaryEmail, fixtures.ProductionTokenID, fixtures.ProductionTokenName, "mine", http.StatusForbidden, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)
			params := siteapi.SiteTokensUpdateParams{WorkspaceID: eid(fixtures.AcmeID), TokenID: eid(tc.tokenID)}
			form := fakeAPITokenUpdateForm(gofakeit.New(1))
			form.Name = tc.name

			_, err := actor.SiteTokensUpdate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, tc.status)
			fields := lo.Keys(refused.Fields)
			assert.Equal(t, tc.fields, fields)
			stored, err := env.Unscoped.APIToken.Get(t.Context(), tc.tokenID)
			require.NoError(t, err)
			assert.Equal(t, tc.stored, stored.Name)
		})
	}
}

func TestSiteTokensCreateByAMemberMakesNoToken(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteTokensCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeAPITokenForm(gofakeit.New(1))
	form.Name = "sneaky"

	_, err := mary.SiteTokensCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	made, err := env.Unscoped.APIToken.Query().Where(apitoken.WorkspaceID(fixtures.AcmeID), apitoken.Name("sneaky")).All(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []*ent.APIToken{}, made)
}
