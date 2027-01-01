package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/organizationtoken"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteOrganizationTokensListAnswersTheTokensOfTheOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	params := siteapi.SiteOrganizationTokensListParams{OrganizationID: eid(fixtures.TidewaterOrganizationID)}

	tokens, err := ivy.SiteOrganizationTokensList(t.Context(), params)

	require.NoError(t, err)
	prefixes := lo.Map(tokens, func(token siteapi.SiteOrganizationTokenResource, _ int) string { return token.Prefix })
	assert.ElementsMatch(t, []string{fixtures.OrganizationTokenTidewaterPrefix, fixtures.OrganizationTokenTidewaterJoinersPrefix}, prefixes)
}

func TestSiteOrganizationTokensCreateIsRecorded(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	params := siteapi.SiteOrganizationTokensCreateParams{OrganizationID: eid(fixtures.TidewaterOrganizationID)}
	form := fakeOrganizationTokenForm(gofakeit.New(1))
	form.Name = "reporting"

	made, err := ivy.SiteOrganizationTokensCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "reporting", made.Resource.Name)
	assert.Equal(t, []siteapi.OrganizationTokenScope{siteapi.OrganizationTokenScopeWorkspacesRead}, made.Resource.Scopes)
	assert.Contains(t, made.Token, made.Resource.Prefix)
	stored := env.Unscoped.OrganizationToken.GetX(t.Context(), testhelper.Key(made.Resource.ID))
	assert.Equal(t, int64(fixtures.TidewaterOrganizationID), stored.OrganizationID)
	assert.Equal(t, new(int64(fixtures.TidewaterOwnerIvyID)), stored.CreatedByID)
	assert.Equal(t, []string{"workspaces:read"}, stored.Scopes)
	assert.Equal(t, made.Resource.Prefix, stored.Prefix)
	parsed := credentials.OrganizationToken.Parse(made.Token)
	require.NotNil(t, parsed)
	assert.Equal(t, stored.Prefix, parsed.Prefix)
	verified := credentials.VerifySecret(parsed.Secret, stored.SecretHash)
	assert.True(t, verified)
	entries := env.OrganizationAuditEntries(t, fixtures.TidewaterOrganizationID, "organization_token.create")
	actors := lo.Map(entries, func(e *ent.OrganizationAuditEntry, _ int) string { return lo.FromPtr(e.ActorName) })
	assert.Equal(t, []string{fixtures.TidewaterOwnerIvyName}, actors)
}

func TestSiteOrganizationTokensListRefusesWhoIsNoOwner(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteOrganizationTokensListParams{OrganizationID: eid(fixtures.AcmeOrganizationID)}

	for name, tc := range withNoOrganizationOwnerRole {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)

			_, err := actor.SiteOrganizationTokensList(t.Context(), params)

			testhelper.SiteRefusal(t, err, tc.status)
		})
	}
}

func TestSiteOrganizationTokensCreateRefusesWhoIsNoOwner(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteOrganizationTokensCreateParams{OrganizationID: eid(fixtures.AcmeOrganizationID)}

	for name, tc := range withNoOrganizationOwnerRole {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)
			form := fakeOrganizationTokenForm(gofakeit.New(1))
			before := env.Unscoped.OrganizationToken.Query().
				Where(organizationtoken.OrganizationID(fixtures.AcmeOrganizationID)).IDsX(t.Context())

			_, err := actor.SiteOrganizationTokensCreate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, tc.status)
			made, err := env.Unscoped.OrganizationToken.Query().
				Where(organizationtoken.OrganizationID(fixtures.AcmeOrganizationID)).IDs(t.Context())
			require.NoError(t, err)
			assert.ElementsMatch(t, before, made)
			entries := env.OrganizationAuditEntries(t, fixtures.AcmeOrganizationID)
			assert.Empty(t, entries)
		})
	}
}
