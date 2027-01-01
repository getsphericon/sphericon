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

// Access is by Membership: a User sees the Workspaces they are a member of and no other.
func TestSiteWorkspacesListAnswersTheWorkspacesOfTheUserAlone(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		email string
		ids   []siteapi.EntityID
	}{
		"an owner":                   {fixtures.OwnerJohnEmail, []siteapi.EntityID{eid(fixtures.AcmeID)}},
		"an owner of another tenant": {fixtures.OwnerJaneEmail, []siteapi.EntityID{eid(fixtures.GlobexID)}},
		"a member of two":            {fixtures.MemberMaryEmail, []siteapi.EntityID{eid(fixtures.AcmeID), eid(fixtures.GlobexID)}},
		"a member of none":           {fixtures.OutsiderOscarEmail, []siteapi.EntityID{}},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)

			workspaces, err := actor.SiteWorkspacesList(t.Context())

			require.NoError(t, err)
			ids := listedWorkspaceIDs(workspaces)
			assert.ElementsMatch(t, tc.ids, ids)
		})
	}
}

// Another tenant's rows are not found, not a data leak.
func TestSiteContactsListOfAForeignWorkspaceIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteContactsListParams{WorkspaceID: eid(fixtures.AcmeID)}

	for name, email := range map[string]string{
		"for an owner of another tenant": fixtures.OwnerJaneEmail,
		"for a member of none":           fixtures.OutsiderOscarEmail,
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, email)

			_, err := actor.SiteContactsList(t.Context(), params)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
		})
	}
}
