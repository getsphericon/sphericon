package oauthclients_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/oauthcode"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/admission"
	"github.com/getsphericon/sphericon/internal/domain/identity/oauthclients"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The fixture client (fixtures/oauth_clients.yml) and a fixed PKCE verifier.
const (
	fixtureClientID    = "fixture-client"
	fixtureRedirectURI = "https://connector.example/callback"
	verifier           = "0123456789012345678901234567890123456789012"
	// The registered client with loopback redirect URIs.
	nativeClientID = "native-client"
)

// What cannot be undone or gives a standing way in is never grantable to a connector: no
// token management, no erasure, no bulk export, no audit log (ADR 0016, ADR 0022).
func TestScopesThatStayTokenOnlyAreNotOAuthScopes(t *testing.T) {
	supported := oauthclients.SupportedScopes()
	for _, scope := range []externalapi.APITokenScope{
		externalapi.APITokenScopeTokensRead, externalapi.APITokenScopeTokensWrite,
		externalapi.APITokenScopeContactsErase, externalapi.APITokenScopeAuditRead,
		externalapi.APITokenScopeCapturedMessagesRead, externalapi.APITokenScopeCapturedMessagesWrite,
	} {
		assert.NotContains(t, supported, string(scope))
	}
}

func TestDescribeValidatesClientRedirectAndScope(t *testing.T) {
	env := testhelper.Setup(t)
	s := newModule(env, env.DB)

	_, err := s.Describe(t.Context(), oauthclients.Authorization{ClientID: "no-such-client", RedirectURI: fixtureRedirectURI})
	require.ErrorIs(t, err, oauthclients.ErrUnknownClient)
	_, err = s.Describe(t.Context(), oauthclients.Authorization{ClientID: fixtureClientID, RedirectURI: fixtureRedirectURI + "/"})
	require.ErrorIs(t, err, oauthclients.ErrInvalidRequest, "the redirect_uri must match exactly, not by prefix")
	_, err = s.Describe(t.Context(), oauthclients.Authorization{ClientID: fixtureClientID, RedirectURI: fixtureRedirectURI, Scope: "bogus nonsense"})
	require.ErrorIs(t, err, oauthclients.ErrInvalidRequest, "a request for only unsupported scopes grants nothing")

	req, err := s.Describe(t.Context(), oauthclients.Authorization{ClientID: fixtureClientID, RedirectURI: fixtureRedirectURI})
	require.NoError(t, err)
	assert.NotEmpty(t, req.Scopes, "no scope asked means the default grant")

	_, err = newModule(env, testhelper.ClosedClient(t)).Describe(t.Context(), oauthclients.Authorization{ClientID: fixtureClientID, RedirectURI: fixtureRedirectURI})
	require.ErrorContains(t, err, "database is closed")
	assert.NotErrorIs(t, err, oauthclients.ErrUnknownClient, "an outage is not an unknown client")
}

// A native client listens on whatever port is free, so the port of an http loopback redirect URI is
// not part of the match (RFC 8252 section 7.3).
func TestALoopbackRedirectURIMatchesOnAnyPort(t *testing.T) {
	env := testhelper.Setup(t)
	s := newModule(env, env.DB)

	for _, uri := range []string{
		"http://127.0.0.1/callback",
		"http://127.0.0.1:51234/callback",
		"http://[::1]:51234/callback",
		"http://localhost/callback",
		"http://localhost:51234/callback",
	} {
		_, err := s.Client(t.Context(), nativeClientID, uri)
		require.NoError(t, err, uri)
	}
}

func TestOnlyThePortOfAnHTTPLoopbackRedirectURIIsIgnored(t *testing.T) {
	env := testhelper.Setup(t)
	s := newModule(env, env.DB)

	for name, uri := range map[string]string{
		"another path":             "http://127.0.0.1:51234/other",
		"a longer path":            "http://127.0.0.1:51234/callback/",
		"an added query":           "http://127.0.0.1:51234/callback?next=1",
		"https on loopback":        "https://localhost:51234/callback",
		"another host's port":      "https://native.example:51234/callback",
		"a name after localhost":   "http://localhost.evil.example/callback",
		"loopback as the userinfo": "http://localhost:51234@evil.example/callback",
		"another loopback address": "http://127.0.0.2:51234/callback",
		"a port that is no number": "http://127.0.0.1:x/callback",
	} {
		_, err := s.Client(t.Context(), nativeClientID, uri)
		require.ErrorIs(t, err, oauthclients.ErrInvalidRequest, name)
	}
}

func TestDecideRecordsOnlyWellFormedApprovals(t *testing.T) {
	env := testhelper.Setup(t)
	s := newModule(env, env.DB)
	good := oauthclients.Decision{
		ClientID: fixtureClientID, RedirectURI: fixtureRedirectURI, State: "st",
		CodeChallenge: oauth2.S256ChallengeFromVerifier(verifier), Scope: "contacts:read", Admission: johnInAcme(t, env), Consent: true, Proof: johnsProof(),
	}
	// The codes minted for this test's request in Acme: the fixtures hold codes of their own, those of
	// Expiring with the same challenge (internal/api/oauth's verifier).
	codes := func() int {
		n, err := env.Unscoped.OAuthCode.Query().Where(oauthcode.CodeChallenge(good.CodeChallenge), oauthcode.WorkspaceID(fixtures.AcmeID)).Count(t.Context())
		require.NoError(t, err)
		return n
	}

	for name, mutate := range map[string]func(*oauthclients.Decision){
		"short challenge":         func(d *oauthclients.Decision) { d.CodeChallenge = "short" },
		"challenge with a plus":   func(d *oauthclients.Decision) { d.CodeChallenge = strings.Repeat("a", 42) + "+" },
		"overlong challenge":      func(d *oauthclients.Decision) { d.CodeChallenge = strings.Repeat("a", 129) },
		"only unsupported scopes": func(d *oauthclients.Decision) { d.Scope = "bogus" },
		"unregistered redirect":   func(d *oauthclients.Decision) { d.RedirectURI = "https://evil.example/cb" },
	} {
		d := good
		mutate(&d)
		target, err := s.Decide(t.Context(), d)
		require.ErrorIs(t, err, oauthclients.ErrInvalidRequest, name)
		assert.Empty(t, target, name)
	}
	assert.Zero(t, codes(), "no refused approval leaves a code behind")

	d := good
	d.ClientID = "no-such-client"
	_, err := s.Decide(t.Context(), d)
	require.ErrorIs(t, err, oauthclients.ErrUnknownClient)

	// A denial needs no PKCE or scope, only a registered client and redirect.
	denied := good
	denied.Consent, denied.CodeChallenge = false, ""
	target, err := s.Decide(t.Context(), denied)
	require.NoError(t, err)
	u, err := url.Parse(target)
	require.NoError(t, err)
	assert.Equal(t, "access_denied", u.Query().Get("error"))
	assert.Equal(t, "st", u.Query().Get("state"))
	assert.Zero(t, codes())

	target, err = s.Decide(t.Context(), good)
	require.NoError(t, err)
	u, err = url.Parse(target)
	require.NoError(t, err)
	assert.NotEmpty(t, u.Query().Get("code"))
	assert.Equal(t, "st", u.Query().Get("state"))
	stored, err := env.Unscoped.OAuthCode.Query().Where(oauthcode.CodeChallenge(good.CodeChallenge), oauthcode.WorkspaceID(fixtures.AcmeID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{"contacts:read"}, stored.Scopes)
	assert.EqualValues(t, fixtures.AcmeID, stored.WorkspaceID)
	assert.EqualValues(t, fixtures.AcmeOwnerMembershipID, stored.MembershipID, "the code names the approving Membership")
	assert.WithinDuration(t, time.Now().Add(5*time.Minute), stored.ExpiresAt, 10*time.Second)
	assert.NotContains(t, target, stored.CodeHash, "only the hash is stored")

	_, err = newModule(env, testhelper.ClosedClient(t)).Decide(t.Context(), good)
	require.ErrorContains(t, err, "database is closed")
	assert.NotErrorIs(t, err, oauthclients.ErrUnknownClient)
}

// The User is admitted to the Workspace the decision names before anything else, as every
// operation of a Workspace is (ADR 0061): a Workspace they are no member of, or none, refuses
// even a denial, and no code is left behind.
func TestDecideAdmitsTheUserToTheWorkspaceFirst(t *testing.T) {
	env := testhelper.Setup(t)
	s := newModule(env, env.DB)
	approval := oauthclients.Decision{
		ClientID: fixtureClientID, RedirectURI: fixtureRedirectURI,
		CodeChallenge: oauth2.S256ChallengeFromVerifier(verifier), Scope: "contacts:read", Admission: johnInAcme(t, env), Consent: true, Proof: johnsProof(),
	}
	denial := approval
	denial.Consent = false
	denial.Admission.WorkspaceID = fixtures.UmbrellaID
	unnamed := approval
	unnamed.Admission.WorkspaceID = 0

	_, notMember := s.Decide(t.Context(), denial)
	_, none := s.Decide(t.Context(), unnamed)

	require.ErrorIs(t, notMember, workspaces.ErrNotFound)
	require.ErrorIs(t, none, workspaces.ErrNotFound)
	// Expiring's fixture codes share the challenge (internal/api/oauth's verifier); the decision names no other Workspace.
	minted, err := env.Unscoped.OAuthCode.Query().Where(oauthcode.CodeChallenge(approval.CodeChallenge), oauthcode.WorkspaceIDNEQ(fixtures.ExpiringID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, minted)
}

// The User can lose their sessions while the client's metadata document is fetched, as at the first
// proof of the address: the approval is checked again where the code is stored, and leaves none.
func TestAnApprovalOfAnEndedSessionStoresNoCode(t *testing.T) {
	env := testhelper.Setup(t)
	s := newModule(env, env.DB)
	approval := oauthclients.Decision{
		ClientID: fixtureClientID, RedirectURI: fixtureRedirectURI,
		CodeChallenge: oauth2.S256ChallengeFromVerifier(verifier), Scope: "contacts:read", Admission: johnInAcme(t, env), Consent: true, Proof: johnsProof(),
	}
	// test writes: the sessions end between the read of the User and the approval
	require.NoError(t, testhelper.Module[*users.Module](env).EndSessions(t.Context(), fixtures.OwnerJohnID))

	_, err := s.Decide(t.Context(), approval)

	require.ErrorIs(t, err, users.ErrSessionEnded)
	minted, err := env.Unscoped.OAuthCode.Query().Where(oauthcode.CodeChallenge(approval.CodeChallenge), oauthcode.WorkspaceID(fixtures.AcmeID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, minted)
}

// A code is spent only by the request it was issued for: a refused claim (another client, another
// redirect URI, a verifier that does not match the challenge) leaves it to the right one, which
// gets the grant once.
func TestClaimCodeChecksTheRequestBeforeItSpendsTheCode(t *testing.T) {
	env := testhelper.Setup(t)
	clients := newModule(env, env.DB)
	target, err := clients.Decide(t.Context(), oauthclients.Decision{
		ClientID: fixtureClientID, RedirectURI: fixtureRedirectURI,
		CodeChallenge: oauth2.S256ChallengeFromVerifier(verifier), Scope: "contacts:read", Admission: johnInAcme(t, env), Consent: true, Proof: johnsProof(),
	})
	require.NoError(t, err)
	u, err := url.Parse(target)
	require.NoError(t, err)
	good := oauthclients.CodeClaim{
		Code: u.Query().Get("code"), ClientID: fixtureClientID, RedirectURI: fixtureRedirectURI, Verifier: verifier,
	}
	otherRedirect, err := url.JoinPath(fixtureRedirectURI, "other")
	require.NoError(t, err)
	for name, mutate := range map[string]func(*oauthclients.CodeClaim){
		"unknown code":       func(c *oauthclients.CodeClaim) { c.Code = "nope" },
		"another client":     func(c *oauthclients.CodeClaim) { c.ClientID = "someone-else" },
		"another redirect":   func(c *oauthclients.CodeClaim) { c.RedirectURI = otherRedirect },
		"wrong verifier":     func(c *oauthclients.CodeClaim) { c.Verifier = strings.Repeat("a", 43) },
		"malformed verifier": func(c *oauthclients.CodeClaim) { c.Verifier = "short" },
	} {
		c := good
		mutate(&c)
		_, err := clients.ClaimCodeIn(t.Context(), env.Unscoped, c)
		require.ErrorIs(t, err, oauthclients.ErrInvalidGrant, name)
	}

	grant, err := clients.ClaimCodeIn(t.Context(), env.Unscoped, good)
	require.NoError(t, err, "no refused claim spent the code")
	assert.EqualValues(t, fixtures.AcmeID, grant.WorkspaceID)
	assert.EqualValues(t, fixtures.AcmeOwnerMembershipID, grant.MembershipID)
	assert.Equal(t, []string{"contacts:read"}, grant.Scopes)
	assert.Equal(t, "Fixture Connector", grant.Edges.Client.Name)

	_, err = clients.ClaimCodeIn(t.Context(), env.Unscoped, good)
	require.ErrorIs(t, err, oauthclients.ErrInvalidGrant, "a code is spent once")
}

// johnInAcme is a request of John, the Owner of Acme, on his session, deciding for Acme.
func johnInAcme(t *testing.T, env *testhelper.TestEnv) admission.Request {
	t.Helper()
	return admission.Request{User: env.User(t, fixtures.OwnerJohnID), WorkspaceID: fixtures.AcmeID}
}

// johnsProof is the proof of identity John approves with (ADR 0382).
func johnsProof() users.IdentityProof {
	return users.IdentityProof{Password: fixtures.OwnerJohnPassword}
}

// newModule is the OAuth clients module over client with the production metadata fetcher, which
// admits the User over the test's database.
func newModule(env *testhelper.TestEnv, client *ent.Client) *oauthclients.Module {
	admit := testhelper.Module[*admission.Module](env)
	profile := testhelper.Module[*users.Profile](env)
	return oauthclients.New(oauthclients.Deps{
		Client: client, Bus: env.Bus, Fetcher: oauthclients.NewFetcher(), Admit: admit, Profile: profile, Issuer: "https://app.test", Now: time.Now,
	})
}
