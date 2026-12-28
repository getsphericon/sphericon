package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestOnlyAnOrganizationOwnerMakesOrListsAnOrganizationToken(t *testing.T) {
	env := testhelper.Setup(t)

	for name, want := range map[string]struct {
		email  string
		status int
	}{
		"a Billing member of it":  {fixtures.ProviderOnlyPiaEmail, http.StatusForbidden},
		"a member of a Workspace": {fixtures.MemberMaryEmail, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			c := env.SiteActor(t, want.email)
			id := organizationID(fixtures.AcmeOrganizationID)

			_, listed := c.SiteOrganizationTokensList(t.Context(), siteapi.SiteOrganizationTokensListParams{OrganizationID: id})
			// test writes: the creation is the operation under test, which is refused
			_, made := c.SiteOrganizationTokensCreate(t.Context(), &siteapi.SiteCreateOrganizationTokenInput{
				Name: "mine", Scopes: []siteapi.OrganizationTokenScope{siteapi.OrganizationTokenScopeWorkspacesWrite},
			}, siteapi.SiteOrganizationTokensCreateParams{OrganizationID: id})

			testhelper.SiteRefusal(t, listed, want.status)
			testhelper.SiteRefusal(t, made, want.status)
			entries := env.OrganizationAuditEntries(t, fixtures.AcmeOrganizationID, "organization_token.create")
			assert.Empty(t, entries)
		})
	}
}
