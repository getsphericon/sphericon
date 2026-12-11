package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Fixture user info@getsphericon.com owns workspace fixtures.AcmeID (id 1), which owns the three
// seeded contacts. The dashboard addresses contacts via /w/{workspaceID}/contacts.
func TestSiteContactsScopedToWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	// Contacts of the owned workspace are listed (the workspace has seeded
	// contacts; assert presence, not an exact count).
	listed, err := c.SiteContactsList(ctx, siteapi.SiteContactsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	assert.NotEmpty(t, listed.Items, "owned workspace returns its contacts")

	// Creating a contact scopes it to the workspace.
	_, err = c.SiteContactsCreate(ctx, &siteapi.SiteCreateContactInput{Email: siteapi.NewOptString("site-new@example.com")}, siteapi.SiteContactsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)

	// An unknown / non-owned workspace workspaceID resolves to 404, not a data leak.
	_, err = c.SiteContactsList(ctx, siteapi.SiteContactsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](999999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteWorkspacesList(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	got, err := c.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	ids := listedWorkspaceIDs(got)
	assert.Equal(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.AcmeID)}, ids)
}

// Access is by Membership, not single ownership: a User with no Membership on a
// workspace can neither see it nor reach its scoped resources.
func TestSiteWorkspaceRequiresMembership(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// A real, authenticated User who is a member of no workspace.
	c := env.SiteActor(t, fixtures.OutsiderOscarEmail)

	// Sees no workspaces at all.
	got, err := c.SiteWorkspacesList(ctx)
	require.NoError(t, err)
	assert.Empty(t, got)

	// And cannot reach acme's contacts — 404, not a data leak.
	_, err = c.SiteContactsList(ctx, siteapi.SiteContactsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// A member of another tenant sees only their own workspace and cannot reach Acme.
func TestSiteWorkspaceIsolatedBetweenTenants(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJaneEmail)

	got, err := c.SiteWorkspacesList(ctx)
	require.NoError(t, err)
	ids := listedWorkspaceIDs(got)
	assert.Equal(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.GlobexID)}, ids)

	_, err = c.SiteContactsList(ctx, siteapi.SiteContactsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
