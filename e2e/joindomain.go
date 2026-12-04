//go:build e2e

package e2e

import (
	"net/http"
	"net/url"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// colleaguePassword is the password every Colleague signs up with.
const colleaguePassword = "colleague-password-1"

// Colleague is a person who signed up with an address on the Workspace's Join domain and
// followed the verify link from Mailpit.
type Colleague struct {
	// Email is the address they signed up with.
	Email string
	// Landing is the Workspace the verify link opened.
	Landing siteapi.EntityId
	// site is the SPA's API under the session the verify link started.
	site *siteapi.Client
}

// AddVerifiedJoinDomain is the Owner adding a domain unique to this test in the members
// settings, publishing the TXT record the settings show in the suite's DNS and verifying it. It
// returns the domain.
func (w *Workspace) AddVerifiedJoinDomain() string {
	w.t.Helper()
	ctx := w.t.Context()
	domain := "join-" + uniq() + "." + ownersDomain
	res, err := w.site.SiteJoinDomainsAdd(ctx, &siteapi.SiteAddJoinDomainInput{Domain: domain},
		siteapi.SiteJoinDomainsAddParams{WorkspaceId: w.workspaceID})
	added := ok[siteapi.SiteJoinDomainResource](w.t, "add join domain", res, err)
	require.NoError(w.t, w.env.dns.PublishTXT(added.Record.Host, added.Record.Value))

	verified, err := w.site.SiteJoinDomainsVerify(ctx,
		siteapi.SiteJoinDomainsVerifyParams{WorkspaceId: w.workspaceID, ID: added.ID})
	row := ok[siteapi.SiteJoinDomainResource](w.t, "verify join domain", verified, err)
	require.True(w.t, row.Verified, "the domain %s reads as verified", domain)
	return domain
}

// EnableDomainJoin is the Owner switching domain join on in the Domain access section.
func (w *Workspace) EnableDomainJoin() {
	w.t.Helper()
	// The switch names the revision it shows (ADR 0119), so the section reads it first.
	read, err := w.site.SiteDomainJoinGet(w.t.Context(), siteapi.SiteDomainJoinGetParams{WorkspaceId: w.workspaceID})
	shown := ok[siteapi.SiteDomainJoinResource](w.t, "read domain join", read, err)
	res, err := w.site.SiteDomainJoinSet(w.t.Context(), &siteapi.SiteSetDomainJoinInput{Revision: siteapi.NewOptRevision(shown.Revision), Enabled: true},
		siteapi.SiteDomainJoinSetParams{WorkspaceId: w.workspaceID})
	got := ok[siteapi.SiteDomainJoinResource](w.t, "switch domain join on", res, err)
	require.True(w.t, got.Enabled)
}

// SignUpColleague signs up a person on the Join domain through the real flow: the
// Sign-up form, the verify mail from Mailpit and the link in it.
func (w *Workspace) SignUpColleague(domain string) *Colleague {
	w.t.Helper()
	ctx := w.t.Context()
	email := "colleague-" + uniq() + "@" + domain
	anonymous := w.anonymousSite()

	signedUp, err := anonymous.SiteAuthSignUp(ctx, &siteapi.SiteSignUpInput{
		Name: "Colleague", Email: siteapi.EmailAddress(email), Password: siteapi.NewOptString(colleaguePassword),
	})
	ok[siteapi.SiteAuthSignUpAccepted](w.t, "sign up", signedUp, err)

	// The link opens the verify page, which reads its token from its own address and sends it
	// with the password it asks for.
	mail := w.Inbox.Wait(Match{To: email, Subject: "Verify your Sphericon email"})
	link := mail.TextLink("/verify-email")
	require.NotEmpty(w.t, link, "the verify mail carries a link: %q", mail.Text)
	page, err := url.Parse(link)
	require.NoError(w.t, err)
	token := w.pageToken(page, "/verify-email")
	verified, err := anonymous.SiteAuthVerifyEmail(ctx,
		&siteapi.SiteVerifyEmailInput{Token: token, Password: siteapi.NewOptString(colleaguePassword)},
		siteapi.SiteAuthVerifyEmailParams{})
	landed := ok[siteapi.SiteVerifyEmailResultHeaders](w.t, "follow the verify link", verified, err)

	cookie, err := http.ParseSetCookie(landed.SetCookie)
	require.NoError(w.t, err)
	return &Colleague{Email: email, Landing: landed.Response.LandingWorkspaceId, site: w.siteAs(cookie.Value)}
}

// RequireJoinedByDomain asserts that the Colleague landed in this Workspace and that the
// Owner's members list shows them as a member who joined by domain.
func (w *Workspace) RequireJoinedByDomain(c *Colleague) {
	w.t.Helper()
	ctx := w.t.Context()
	require.Equal(w.t, w.workspaceID, c.Landing, "the verify link opens the joined Workspace")

	listed, err := c.site.SiteWorkspacesList(ctx)
	require.NoError(w.t, err)
	roles := lo.Map(listed, func(ws siteapi.SiteWorkspaceResource, _ int) siteapi.SiteMembershipRole { return ws.Role })
	require.ElementsMatch(w.t, []siteapi.SiteMembershipRole{siteapi.SiteMembershipRoleOwner, siteapi.SiteMembershipRoleMember}, roles)
	joinedWorkspace, found := lo.Find(listed, func(ws siteapi.SiteWorkspaceResource) bool { return ws.ID == w.workspaceID })
	require.True(w.t, found)
	require.Equal(w.t, siteapi.SiteMembershipRoleMember, joinedWorkspace.Role)

	members, err := w.site.SiteMembershipsList(ctx, siteapi.SiteMembershipsListParams{WorkspaceId: w.workspaceID})
	require.NoError(w.t, err)
	var joined *siteapi.SiteMembershipResource
	for i := range members {
		if string(members[i].Email) == c.Email {
			joined = &members[i]
		}
	}
	require.NotNil(w.t, joined, "%s is a member", c.Email)
	require.Equal(w.t, siteapi.SiteMembershipRoleMember, joined.Role)
	require.Equal(w.t, siteapi.SiteMembershipSourceDomain, joined.Source)
}
