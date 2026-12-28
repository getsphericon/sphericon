//go:build e2e

package e2e

import (
	"net/url"
	"strings"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// CreateOrganizationWorkspace is an Organization Owner creating another Workspace in their
// Organization.
func (w *Workspace) CreateOrganizationWorkspace(owner *Colleague, name string) siteapi.EntityID {
	w.t.Helper()
	res, err := owner.site.SiteWorkspacesCreate(w.t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: siteapi.Name(name)})
	return ok[siteapi.SiteWorkspaceResource](w.t, "create a workspace", res, err).ID
}

// InviteIntoWorkspaces is an Organization Owner inviting email into the Workspaces as a member from
// the Organization's People page.
func (w *Workspace) InviteIntoWorkspaces(owner *Colleague, organizationID siteapi.EntityID, email string, workspaces ...siteapi.EntityID) {
	w.t.Helper()
	res, err := owner.site.SiteOrganizationInvitationsCreate(w.t.Context(), &siteapi.SiteCreateOrganizationInvitationInput{
		Emails: []siteapi.SiteInvitationAddress{siteapi.SiteInvitationAddress(email)},
		Workspaces: lo.Map(workspaces, func(id siteapi.EntityID, _ int) siteapi.SiteOrganizationInvitationWorkspace {
			return siteapi.SiteOrganizationInvitationWorkspace{WorkspaceID: id, Role: siteapi.SiteInvitableRoleMember}
		}),
	}, siteapi.SiteOrganizationInvitationsCreateParams{OrganizationID: organizationID})
	invited := ok[siteapi.SiteCreateOrganizationInvitationsResponse](w.t, "invite from the organization", res, err)
	require.Equal(w.t, []siteapi.EmailAddress{siteapi.EmailAddress(email)},
		lo.Map(invited.Invitations, func(i siteapi.SiteIssuedOrganizationInvitation, _ int) siteapi.EmailAddress { return i.Email }))
}

// AcceptInvitation is the signed-in invitee following the link in their invitation email.
func (w *Workspace) AcceptInvitation(c *Colleague, subject string) {
	w.t.Helper()
	mail := w.Inbox.Wait(Match{To: c.Email, Subject: subject})
	link, err := url.Parse(mail.TextLink("/invitations/"))
	require.NoError(w.t, err)
	token := link.Path[strings.LastIndex(link.Path, "/")+1:]
	require.NotEmpty(w.t, token, "the invitation mail carries a link: %q", mail.Text)
	err = c.site.SitePublicInvitationsAccept(w.t.Context(), &siteapi.SiteAcceptInvitationInput{},
		siteapi.SitePublicInvitationsAcceptParams{Token: token})
	require.NoError(w.t, err, "accept the invitation")
}

// DeactivateEverywhere is an Organization Owner taking the person with email out of every Workspace
// of the Organization, from their row on the People page.
func (w *Workspace) DeactivateEverywhere(owner *Colleague, organizationID siteapi.EntityID, email string) {
	w.t.Helper()
	ctx := w.t.Context()
	res, err := owner.site.SiteOrganizationPeopleList(ctx, siteapi.SiteOrganizationPeopleListParams{
		OrganizationID: organizationID, Search: siteapi.NewOptString(email),
	})
	listed := ok[siteapi.SiteOrganizationPeopleListOK](w.t, "search the people", res, err)
	person, found := lo.Find(listed.Items, func(p siteapi.SiteOrganizationPerson) bool { return string(p.Email) == email })
	require.True(w.t, found, "%s is among the people", email)
	err = owner.site.SiteOrganizationPeopleDeactivateEverywhere(ctx, siteapi.SiteOrganizationPeopleDeactivateEverywhereParams{
		OrganizationID: organizationID, UserID: person.UserID.Value,
	})
	require.NoError(w.t, err, "deactivate everywhere")
}

// SeenBy is the Workspaces the person can open.
func (w *Workspace) SeenBy(c *Colleague) []siteapi.EntityID {
	w.t.Helper()
	listed, err := c.site.SiteWorkspacesList(w.t.Context())
	require.NoError(w.t, err)
	return lo.Map(listed, func(ws siteapi.SiteWorkspaceResource, _ int) siteapi.EntityID { return ws.ID })
}
