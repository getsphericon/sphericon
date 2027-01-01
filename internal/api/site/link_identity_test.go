package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// larchSite is the one site of Larch, whose Link identity tokens are on (fixtures/workspaces.yml).
const larchSite = "shop.larch.test"

// Link identity tokens are off, with no site listed, until the Workspace turns them on (ADR 0160).
func TestLinkIdentityTokensAreOffUntilTurnedOn(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteWorkspacesGetParams{WorkspaceID: eid(fixtures.AcmeID)}

	workspace, err := mary.SiteWorkspacesGet(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, workspace.LinkIdentityEnabled)
	assert.Empty(t, workspace.LinkIdentityHosts)
}

func TestSiteWorkspacesGetShowsTheSitesOfTheLinkIdentityTokens(t *testing.T) {
	env := testhelper.Setup(t)
	neil := env.SiteActor(t, fixtures.LarchMemberNeilEmail)
	params := siteapi.SiteWorkspacesGetParams{WorkspaceID: eid(fixtures.LarchID)}

	workspace, err := neil.SiteWorkspacesGet(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, workspace.LinkIdentityEnabled)
	assert.Equal(t, []string{larchSite}, workspace.LinkIdentityHosts)
}

func TestWorkspaceGetOfTheAPIShowsTheSitesOfTheLinkIdentityTokens(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalWithToken(t, credentials.APIToken.Value(fixtures.LarchTokenPrefix, fixtures.LarchTokenSecret))

	workspace, err := reader.WorkspaceGet(t.Context())

	require.NoError(t, err)
	assert.True(t, workspace.Response.LinkIdentityEnabled)
	assert.Equal(t, []string{larchSite}, workspace.Response.LinkIdentityHosts)
}

// Each host is normalized as a Sending domain is, and a repeated one is listed once.
func TestSiteWorkspacesSetLinkIdentityListsTheSitesNormalized(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesSetLinkIdentityParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeLinkIdentityForm(gofakeit.New(1))
	form.LinkIdentityHosts = []siteapi.ListedHostname{" Shop.Example.COM. ", "example.com", "shop.example.com"}

	set, err := john.SiteWorkspacesSetLinkIdentity(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, set.LinkIdentityEnabled)
	assert.Equal(t, []string{"shop.example.com", "example.com"}, set.LinkIdentityHosts)
	stored, err := env.Unscoped.Workspace.Get(t.Context(), fixtures.AcmeID)
	require.NoError(t, err)
	assert.True(t, stored.LinkIdentityEnabled)
	assert.Equal(t, []string{"shop.example.com", "example.com"}, stored.LinkIdentityHosts)
}

func TestSiteWorkspacesSetLinkIdentityTurnsTheTokensOffWithTheSitesSent(t *testing.T) {
	env := testhelper.Setup(t)
	lea := env.SiteActor(t, fixtures.LarchOwnerLeaEmail)
	params := siteapi.SiteWorkspacesSetLinkIdentityParams{WorkspaceID: eid(fixtures.LarchID)}
	form := fakeLinkIdentityForm(gofakeit.New(1))
	form.LinkIdentityEnabled = false
	form.LinkIdentityHosts = []siteapi.ListedHostname{"blog.larch.test"}

	set, err := lea.SiteWorkspacesSetLinkIdentity(t.Context(), form, params)

	require.NoError(t, err)
	assert.False(t, set.LinkIdentityEnabled)
	assert.Equal(t, []string{"blog.larch.test"}, set.LinkIdentityHosts)
	stored, err := env.Unscoped.Workspace.Get(t.Context(), fixtures.LarchID)
	require.NoError(t, err)
	assert.False(t, stored.LinkIdentityEnabled)
	assert.Equal(t, []string{"blog.larch.test"}, stored.LinkIdentityHosts)
}

// They cannot be on with no site listed, a site is a domain name, and a member does not change them.
func TestSiteWorkspacesSetLinkIdentityIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteWorkspacesSetLinkIdentityParams{WorkspaceID: eid(fixtures.LarchID)}

	for name, tc := range map[string]struct {
		email  string
		hosts  []siteapi.ListedHostname
		status int
		fields []string
	}{
		"without a site":  {fixtures.LarchOwnerLeaEmail, []siteapi.ListedHostname{}, http.StatusBadRequest, []string{"linkIdentityHosts"}},
		"for a bare host": {fixtures.LarchOwnerLeaEmail, []siteapi.ListedHostname{"localhost"}, http.StatusBadRequest, []string{"linkIdentityHosts"}},
		"for an address":  {fixtures.LarchOwnerLeaEmail, []siteapi.ListedHostname{"203.0.113.7"}, http.StatusBadRequest, []string{"linkIdentityHosts"}},
		"for a link":      {fixtures.LarchOwnerLeaEmail, []siteapi.ListedHostname{"https://example.com/"}, http.StatusBadRequest, []string{"linkIdentityHosts"}},
		"to a member":     {fixtures.LarchMemberNeilEmail, []siteapi.ListedHostname{"example.com"}, http.StatusForbidden, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)
			form := fakeLinkIdentityForm(gofakeit.New(1))
			form.LinkIdentityHosts = tc.hosts

			_, err := actor.SiteWorkspacesSetLinkIdentity(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, tc.status)
			fields := lo.Keys(refused.Fields)
			assert.Equal(t, tc.fields, fields)
			stored, err := env.Unscoped.Workspace.Get(t.Context(), fixtures.LarchID)
			require.NoError(t, err)
			assert.True(t, stored.LinkIdentityEnabled)
			assert.Equal(t, []string{larchSite}, stored.LinkIdentityHosts)
		})
	}
}
