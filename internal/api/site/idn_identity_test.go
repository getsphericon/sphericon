package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An account email on an internationalized domain is kept in its ASCII form, and the Unicode form
// reaches the same User (ADR 0244).
func TestSiteAnAccountEmailOnAnInternationalizedDomainIsStoredInASCIIAndFoundByItsUnicodeForm(t *testing.T) {
	env := testhelper.Setup(t)

	signUpAndVerify(t, env, "Ada Lovelace", "Ada@"+idnDomain, formPassword)

	stored := userByEmail(t, env, "ada@"+idnDomainASCII)
	_, err := env.SiteAnonymous(t).SiteAuthSessionCreate(t.Context(), &siteapi.SiteLoginInput{Email: "ADA@" + idnDomain, Password: formPassword})
	require.NoError(t, err)
	assert.Equal(t, "ada@"+idnDomainASCII, string(stored.Email))
}

// An Invitation to the Unicode form is accepted by the person who signs in with the ASCII form.
func TestSiteAnInvitationToTheUnicodeFormIsAcceptedByTheASCIIForm(t *testing.T) {
	env, fake := signinEnv(t)
	token := inviteAdminToAcme(t, env, "Nina@"+idnDomain)
	who := newcomer
	who.Email, who.HostedDomain = "nina@"+idnDomainASCII, idnDomainASCII

	resp := signInToAccept(t, fake, env.NewRedirectBrowser(t), who, token)

	assert.Equal(t, "/", resp.Header.Get("Location"))
	role := acmeRoleOf(t, env, who.Email)
	assert.Equal(t, "admin", role)
}

// An address on the Unicode form of a verified Join domain is admitted to the Workspace.
func TestSiteAnAddressOnTheUnicodeFormOfAVerifiedJoinDomainJoinsTheWorkspace(t *testing.T) {
	env, zone := joinDomainsEnv(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	claim := mustAddJoinDomain(t, owner, acme, idnDomain)
	zone.PublishTXT(t, claim.Record.Host, claim.Record.Value)
	_, err := verifyJoinDomain(owner, acme, claim.ID)
	require.NoError(t, err)
	_, err = setDomainJoin(owner, true)
	require.NoError(t, err)

	joiner := signUp(t, env, "newbie@"+idnDomain)

	assert.Equal(t, siteapi.NewNilEntityID(acme), joiner.landing)
	members := acmeMembers(t, owner)
	assert.Equal(t, []memberFacts{domainJoiner("newbie@" + idnDomainASCII)}, membershipFacts(acmeMembersNamed(members, "newbie@"+idnDomainASCII)))
}
