//go:build e2e

package e2e

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// CreateJoinLink is the Owner making the Workspace's Join link on the Access tab, ticking "Tell me
// when someone joins". It returns the link's token, the last part of the link the tab shows.
func (w *Workspace) CreateJoinLink() string {
	w.t.Helper()
	res, err := w.site.SiteJoinLinkCreate(w.t.Context(), &siteapi.SiteCreateJoinLinkInput{NotifyMe: true},
		siteapi.SiteJoinLinkCreateParams{WorkspaceID: w.workspaceID})
	link := ok[siteapi.SiteJoinLinkResource](w.t, "create the join link", res, err)
	shown, present := link.URL.Get()
	require.True(w.t, present, "the Access tab shows the link")
	return shown[strings.LastIndex(shown, "/")+1:]
}

// SignUpFromJoinLink signs a person up from the Join link through the real flow: the form the link's
// page shows, the verify mail from Mailpit and the link in it.
func (w *Workspace) SignUpFromJoinLink(token string) *Colleague {
	w.t.Helper()
	ctx := w.t.Context()
	email := "linkjoiner-" + uniq() + "@" + ownersDomain
	anonymous := w.anonymousSite()

	found, err := anonymous.SitePublicJoinLinksLookup(ctx, siteapi.SitePublicJoinLinksLookupParams{Token: token})
	require.NoError(w.t, err)
	require.NotEmpty(w.t, found.WorkspaceName, "the join page names the Workspace")
	signedUp, err := anonymous.SiteAuthSignUpsCreate(ctx, &siteapi.SiteSignUpInput{
		Name: "Link Joiner", Email: siteapi.EmailAddress(email), Password: siteapi.NewOptString(colleaguePassword),
		JoinLink: siteapi.NewOptString(token),
	})
	ok[siteapi.SiteVerificationRequestAcceptedHeaders](w.t, "sign up from the join link", signedUp, err)

	mail := w.Inbox.Wait(Match{To: email, Subject: "Verify your Sphericon email"})
	link := mail.TextLink("/verify-email")
	require.NotEmpty(w.t, link, "the verify mail carries a link: %q", mail.Text)
	page, err := url.Parse(link)
	require.NoError(w.t, err)
	verified, err := anonymous.SiteAuthEmailVerificationsCreate(ctx,
		&siteapi.SiteVerifyEmailInput{Token: w.pageToken(page, "/verify-email"), Password: siteapi.NewOptString(colleaguePassword)},
		siteapi.SiteAuthEmailVerificationsCreateParams{})
	landed := ok[siteapi.SiteVerifyEmailResultHeaders](w.t, "follow the verify link", verified, err)
	cookie, err := http.ParseSetCookie(landed.SetCookie)
	require.NoError(w.t, err)
	return &Colleague{Email: email, Landing: landed.Response.LandingWorkspaceID, site: w.siteAs(cookie.Value)}
}

// RequireJoinedByLink asserts that the person landed in this Workspace with no Workspace of their
// own, that the members list shows them as a member who joined by link, and that the link's creator
// was told.
func (w *Workspace) RequireJoinedByLink(c *Colleague) {
	w.t.Helper()
	ctx := w.t.Context()
	require.Equal(w.t, w.workspaceID, c.Landing, "the verify link opens the joined Workspace")

	listed, err := c.site.SiteWorkspacesList(ctx)
	require.NoError(w.t, err)
	require.Equal(w.t, []siteapi.EntityID{w.workspaceID}, lo.Map(listed, func(ws siteapi.SiteWorkspaceResource, _ int) siteapi.EntityID { return ws.ID }),
		"a join by link makes no Workspace of the person's own")

	members, err := w.site.SiteMembershipsList(ctx, siteapi.SiteMembershipsListParams{WorkspaceID: w.workspaceID})
	require.NoError(w.t, err)
	joined, found := lo.Find(members, func(m siteapi.SiteMembershipResource) bool { return string(m.Email) == c.Email })
	require.True(w.t, found, "%s is a member", c.Email)
	require.Equal(w.t, siteapi.SiteMembershipRoleMember, joined.Role)
	require.Equal(w.t, siteapi.SiteMembershipSourceLink, joined.Source)

	w.Inbox.Wait(Match{To: w.OwnerEmail, Subject: "Link Joiner joined " + w.Name})
}
