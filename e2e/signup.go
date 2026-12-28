//go:build e2e

package e2e

import (
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SignUpFounder signs up a person at a company address that no Workspace admits, through the real
// flow: the Sign-up form, the verify mail from Mailpit and the link in it, which lands them in no
// Workspace.
func (w *Workspace) SignUpFounder() *Colleague {
	w.t.Helper()
	email := "founder-" + uniq() + "@" + ownersDomain
	anonymous := w.anonymousSite()
	signedUp, err := anonymous.SiteAuthSignUpsCreate(w.t.Context(), &siteapi.SiteSignUpInput{
		Name: "Founder", Email: siteapi.EmailAddress(email), Password: siteapi.NewOptString(colleaguePassword),
	})
	ok[siteapi.SiteVerificationRequestAcceptedHeaders](w.t, "sign up", signedUp, err)
	founder := w.verifySignUp(anonymous, email)
	require.True(w.t, founder.Landing.Null, "the verify link opens no Workspace")
	return founder
}

// OfferedOrganizationName is the naming screen's read: the person is to name an Organization, and
// the name its field is filled in with.
func (w *Workspace) OfferedOrganizationName(c *Colleague) string {
	w.t.Helper()
	res, err := c.site.SiteFirstOrganizationGet(w.t.Context())
	offer := ok[siteapi.SiteFirstOrganizationResource](w.t, "read the naming screen", res, err)
	require.True(w.t, offer.Due)
	return offer.Name
}

// NameOrganization submits the naming screen and returns the Workspaces the person then sees.
func (w *Workspace) NameOrganization(c *Colleague, name string) []siteapi.SiteWorkspaceResource {
	w.t.Helper()
	ctx := w.t.Context()
	res, err := c.site.SiteFirstOrganizationCreate(ctx, &siteapi.SiteNameOrganizationInput{Name: siteapi.Name(name)})
	first := ok[siteapi.SiteFirstWorkspaceResult](w.t, "name the organization", res, err)
	listed, err := c.site.SiteWorkspacesList(ctx)
	require.NoError(w.t, err)
	ids := lo.Map(listed, func(ws siteapi.SiteWorkspaceResource, _ int) siteapi.EntityID { return ws.ID })
	require.Equal(w.t, []siteapi.EntityID{first.WorkspaceID}, ids)
	return listed
}
