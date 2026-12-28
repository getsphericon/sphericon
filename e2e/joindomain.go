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
	// Landing is the Workspace the verify link opened, null for none.
	Landing siteapi.NilEntityID
	// site is the SPA's API under the session the verify link started.
	site *siteapi.Client
}

// AddVerifiedJoinDomain is the Owner adding a domain unique to this test in the members
// settings, publishing the TXT record the settings show in the suite's DNS and verifying it. The
// domain gets a mail exchanger too, as a company's domain has one: a colleague signs up at it, and
// Sign-up refuses an address at a domain without mail. It returns the domain.
func (w *Workspace) AddVerifiedJoinDomain() string {
	w.t.Helper()
	ctx := w.t.Context()
	domain := "join-" + uniq() + "." + ownersDomain
	res, err := w.site.SiteJoinDomainsCreate(ctx, &siteapi.SiteAddJoinDomainInput{Domain: domain},
		siteapi.SiteJoinDomainsCreateParams{WorkspaceID: w.workspaceID})
	added := ok[siteapi.SiteJoinDomainResource](w.t, "add join domain", res, err)
	require.NoError(w.t, w.env.dns.PublishTXT(added.Record.Host, added.Record.Value))
	require.NoError(w.t, w.env.dns.PublishMX(domain))

	verified, err := w.site.SiteJoinDomainsVerify(ctx,
		siteapi.SiteJoinDomainsVerifyParams{WorkspaceID: w.workspaceID, JoinDomainID: added.ID})
	row := ok[siteapi.SiteJoinDomainResource](w.t, "verify join domain", verified, err)
	require.True(w.t, row.Verified, "the domain %s reads as verified", domain)
	return domain
}

// EnableDomainJoin is the Owner switching domain join on in the Domain access section.
func (w *Workspace) EnableDomainJoin() {
	w.t.Helper()
	res, err := w.site.SiteDomainJoinSet(w.t.Context(), &siteapi.SiteSetDomainJoinInput{Enabled: true},
		siteapi.SiteDomainJoinSetParams{WorkspaceID: w.workspaceID})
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

	signedUp, err := anonymous.SiteAuthSignUpsCreate(ctx, &siteapi.SiteSignUpInput{
		Name: "Colleague", Email: siteapi.EmailAddress(email), Password: siteapi.NewOptString(colleaguePassword),
	})
	ok[siteapi.SiteVerificationRequestAcceptedHeaders](w.t, "sign up", signedUp, err)

	return w.verifySignUp(anonymous, email)
}

// verifySignUp follows the verify mail of a Sign-up: its link opens the verify page, which reads
// its token from its own address and sends it with the password it asks for.
func (w *Workspace) verifySignUp(anonymous *siteapi.Client, email string) *Colleague {
	w.t.Helper()
	mail := w.Inbox.Wait(Match{To: email, Subject: "Verify your Sphericon email"})
	link := mail.TextLink("/verify-email")
	require.NotEmpty(w.t, link, "the verify mail carries a link: %q", mail.Text)
	page, err := url.Parse(link)
	require.NoError(w.t, err)
	token := w.pageToken(page, "/verify-email")
	verified, err := anonymous.SiteAuthEmailVerificationsCreate(w.t.Context(),
		&siteapi.SiteVerifyEmailInput{Token: token, Password: siteapi.NewOptString(colleaguePassword)},
		siteapi.SiteAuthEmailVerificationsCreateParams{})
	landed := ok[siteapi.SiteVerifyEmailResultHeaders](w.t, "follow the verify link", verified, err)

	cookie, err := http.ParseSetCookie(landed.SetCookie)
	require.NoError(w.t, err)
	return &Colleague{Email: email, Landing: landed.Response.LandingWorkspaceID, site: w.siteAs(cookie.Value)}
}

// RequireJoinedByDomain asserts that the Colleague landed in this Workspace and that the
// Owner's members list shows them as a member who joined by domain.
func (w *Workspace) RequireJoinedByDomain(c *Colleague) {
	w.t.Helper()
	ctx := w.t.Context()
	require.Equal(w.t, siteapi.NewNilEntityID(w.workspaceID), c.Landing, "the verify link opens the joined Workspace")

	listed, err := c.site.SiteWorkspacesList(ctx)
	require.NoError(w.t, err)
	roles := lo.Map(listed, func(ws siteapi.SiteWorkspaceResource, _ int) siteapi.SiteMembershipRole { return ws.Role })
	require.Equal(w.t, []siteapi.SiteMembershipRole{siteapi.SiteMembershipRoleMember}, roles, "no Workspace of their own beside the joined one")
	joinedWorkspace, found := lo.Find(listed, func(ws siteapi.SiteWorkspaceResource) bool { return ws.ID == w.workspaceID })
	require.True(w.t, found)
	require.Equal(w.t, siteapi.SiteMembershipRoleMember, joinedWorkspace.Role)

	members, err := w.site.SiteMembershipsList(ctx, siteapi.SiteMembershipsListParams{WorkspaceID: w.workspaceID})
	require.NoError(w.t, err)
	joined, found := lo.Find(members, func(m siteapi.SiteMembershipResource) bool { return string(m.Email) == c.Email })
	require.True(w.t, found, "%s is a member", c.Email)
	require.Equal(w.t, siteapi.SiteMembershipRoleMember, joined.Role)
	require.Equal(w.t, siteapi.SiteMembershipSourceDomain, joined.Source)
}
