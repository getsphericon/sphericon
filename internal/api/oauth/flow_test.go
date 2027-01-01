package oauth_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/oauthcode"
	"github.com/getsphericon/sphericon/ent/oauthrefreshtoken"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/oauth"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/tokenscope"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// consent plays the signed-in owner of workspace acme answering the consent screen.
func consent(t *testing.T, env *testhelper.TestEnv, in siteapi.SiteOAuthConsentInput) *url.URL {
	t.Helper()
	return consentAs(t, env, fixtures.OwnerJohnEmail, in)
}

// consentAs plays the signed-in User email answering the consent screen.
func consentAs(t *testing.T, env *testhelper.TestEnv, email string, in siteapi.SiteOAuthConsentInput) *url.URL {
	t.Helper()
	// test writes: the consent decision is the operation under test: the issued code or the refusal is asserted
	decision, err := env.SiteActor(t, email).SiteOAuthConsent(t.Context(), &in)
	require.NoError(t, err)
	u, err := url.Parse(decision.RedirectURL)
	require.NoError(t, err)
	return u
}

func consentInput(scope string, allowSend bool) siteapi.SiteOAuthConsentInput {
	return siteapi.SiteOAuthConsentInput{
		ClientID:      fixtureClientID,
		RedirectURI:   fixtureRedirectURI,
		State:         siteapi.NewOptString("xyz"),
		CodeChallenge: oauth2.S256ChallengeFromVerifier(verifier),
		Scope:         siteapi.NewOptString(scope),
		WorkspaceID:   siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.AcmeID)),
		AllowSend:     siteapi.NewOptBool(allowSend),
		// Every fixture User who consents has this password: approving takes it (ADR 0382).
		CurrentPassword: siteapi.NewOptString(fixtures.OwnerJohnPassword),
	}
}

func exchange(t *testing.T, env *testhelper.TestEnv, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/oauth/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return env.Serve(req)
}

func tokenForm(code string) url.Values {
	return url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"client_id":     {fixtureClientID},
		"redirect_uri":  {fixtureRedirectURI},
		"code_verifier": {verifier},
	}
}

// issuedCode is the stored authorization code the consent's redirect carries.
func issuedCode(t *testing.T, env *testhelper.TestEnv, back *url.URL) *ent.OAuthCode {
	t.Helper()
	code := back.Query().Get("code")
	require.NotEmpty(t, code, back.String())
	return env.Unscoped.OAuthCode.Query().Where(oauthcode.CodeHash(credentials.HashSecret(code))).OnlyX(t.Context())
}

// codeIsUnused checks that the fixture code was not claimed.
func codeIsUnused(t *testing.T, env *testhelper.TestEnv, code string) {
	t.Helper()
	row := env.Unscoped.OAuthCode.Query().Where(oauthcode.CodeHash(credentials.HashSecret(code))).OnlyX(t.Context())
	assert.Nil(t, row.UsedAt)
}

func TestConsentScreenDescribesTheRequest(t *testing.T) {
	env := testhelper.Setup(t)

	got, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteOAuthDescribe(t.Context(), siteapi.SiteOAuthDescribeParams{
		ClientID:    fixtureClientID,
		RedirectURI: fixtureRedirectURI,
		Scope:       siteapi.NewOptString("contacts:read emails:send sending_domains:write bogus"),
	})
	require.NoError(t, err)
	assert.Equal(t, "Fixture Connector", got.ClientName)
	assert.Equal(t, []siteapi.GrantableScope{siteapi.GrantableScopeContactsRead}, got.Scopes)
	assert.Equal(t, []siteapi.SendScope{siteapi.SendScopeEmailsSend, siteapi.SendScopeMcpSend}, got.SendScopes, "send-class scopes await an explicit opt-in, and bring the MCP send lock's key")
	assert.Equal(t, []siteapi.SetupScope{siteapi.SetupScopeSendingDomainsWrite}, got.SetupScopes, "setup scopes await an opt-in of their own and bring no mcp:send")
	assert.Equal(t, siteapi.SiteOAuthAuthorizationRequestRequiredPermissions{string(siteapi.SetupScopeSendingDomainsWrite): siteapi.PermissionSendingDomainsManage}, got.RequiredPermissions,
		"the screen learns which requested scope needs a Permission to grant")
}

func TestConsentScreenRejectsMismatchedRedirect(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteOAuthDescribe(t.Context(), siteapi.SiteOAuthDescribeParams{
		ClientID:    fixtureClientID,
		RedirectURI: "https://evil.example/cb",
	})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestConsentRequiresASession(t *testing.T) {
	env := testhelper.Setup(t)
	_, err := env.SiteAnonymous(t).SiteOAuthDescribe(t.Context(), siteapi.SiteOAuthDescribeParams{ClientID: fixtureClientID, RedirectURI: fixtureRedirectURI})
	assert.ErrorContains(t, err, "code 401")
}

func TestDenyingConsentSendsAccessDeniedBack(t *testing.T) {
	env := testhelper.Setup(t)
	issuer := appURL(t)
	approved := consentInput("", false)
	// test writes: the denial is the operation under test: the redirect with access_denied is asserted
	denial, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteOAuthDenialsCreate(t.Context(), &siteapi.SiteOAuthDenialInput{
		ClientID: approved.ClientID, RedirectURI: approved.RedirectURI, State: approved.State, WorkspaceID: approved.WorkspaceID,
	})
	require.NoError(t, err)
	back, err := url.Parse(denial.RedirectURL)
	require.NoError(t, err)

	assert.Equal(t, "access_denied", back.Query().Get("error"))
	assert.Equal(t, issuer, back.Query().Get("iss"))
	assert.Equal(t, "xyz", back.Query().Get("state"))
	assert.Empty(t, back.Query().Get("code"))
}

func TestConsentToAWorkspaceTheUserDoesNotBelongToIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	in := consentInput("", false)
	in.WorkspaceID = siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](999999))

	// test writes: the consent decision is the operation under test: the issued code or the refusal is asserted
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteOAuthConsent(t.Context(), &in)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestConsentAnAdminMayApprove(t *testing.T) {
	env := testhelper.Setup(t)
	admin := fixtures.AdminAliceEmail
	in := consentInput("contacts:write", false)

	// test writes: the consent decision is the operation under test: the issued code or the refusal is asserted
	_, err := env.SiteActor(t, admin).SiteOAuthConsent(t.Context(), &in)

	require.NoError(t, err)
}

// The redirect back carries the client's state, the issuer it checks (RFC 9207) and a code of the
// approving User's Membership for the approved scopes.
func TestApprovingIssuesACodeForTheApprovedScopes(t *testing.T) {
	env := testhelper.Setup(t)
	in := consentInput("contacts:read segments:read", false)
	issuer := appURL(t)

	back := consent(t, env, in)

	assert.Equal(t, "xyz", back.Query().Get("state"))
	assert.Equal(t, issuer, back.Query().Get("iss"))
	code := issuedCode(t, env, back)
	assert.Equal(t, []string{string(tokenscope.GrantableScopeContactsRead), string(tokenscope.GrantableScopeSegmentsRead)}, code.Scopes)
	assert.Equal(t, int64(fixtures.AcmeOwnerMembershipID), code.MembershipID)
	assert.Equal(t, int64(fixtures.FixtureConnectorID), code.ClientID)
	assert.Equal(t, in.CodeChallenge, code.CodeChallenge)
	assert.Equal(t, fixtureRedirectURI, code.RedirectURI)
	assert.Nil(t, code.UsedAt)
	assert.WithinDuration(t, time.Now().Add(5*time.Minute), code.ExpiresAt, time.Minute)
}

// The exchange makes an Agent connection: a scoped token of the code's Workspace tied to the approving
// User's Membership.
func TestTokenEndpointIssuesAnAgentConnectionOfTheApprovingUser(t *testing.T) {
	env := testhelper.Setup(t)
	form := tokenForm(fixtures.OAuthCodeTrailheadOwnerCode)

	rec := exchange(t, env, form)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	var tok map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &tok))
	assert.Equal(t, "Bearer", tok["token_type"])
	assert.Equal(t, "contacts:read segments:read", tok["scope"])
	row := agentConnectionOf(t, env, tok["access_token"].(string))
	assert.Equal(t, []string{string(tokenscope.GrantableScopeContactsRead), string(tokenscope.GrantableScopeSegmentsRead)}, row.Scopes)
	assert.Equal(t, int64(fixtures.TrailheadID), row.WorkspaceID)
	assert.Equal(t, new(int64(fixtures.TrailheadOwnerMembershipID)), row.MembershipID)
	assert.Nil(t, row.RevokedAt)
	issued := credentials.APIToken.Parse(tok["access_token"].(string))
	require.NotNil(t, issued)
	assert.Equal(t, credentials.HashSecret(issued.Secret), row.SecretHash, "the returned token works")
	refresh := env.Unscoped.OAuthRefreshToken.Query().Where(oauthrefreshtoken.APITokenID(row.ID)).OnlyX(t.Context())
	assert.Equal(t, credentials.HashSecret(tok["refresh_token"].(string)), refresh.TokenHash, "the returned refresh token works")
	code := env.Unscoped.OAuthCode.GetX(t.Context(), fixtures.OAuthCodeTrailheadOwnerID)
	assert.NotNil(t, code.UsedAt)
}

func TestSendClassScopesNeedAnExplicitOptIn(t *testing.T) {
	for name, tc := range map[string]struct {
		allowSend bool
		want      []string
	}{
		"without the box": {want: []string{string(tokenscope.GrantableScopeContactsRead)}},
		"with the box": {allowSend: true, want: []string{
			string(tokenscope.GrantableScopeContactsRead), string(tokenscope.SendScopeEmailsSend),
			string(tokenscope.SendScopeBroadcastsSend), string(tokenscope.SendScopeAutomationsPublish),
			string(tokenscope.SendScopeMcpSend),
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			in := consentInput("contacts:read emails:send broadcasts:send automations:publish", tc.allowSend)

			back := consent(t, env, in)

			issued := issuedCode(t, env, back)
			assert.ElementsMatch(t, tc.want, issued.Scopes)
		})
	}
}

// A Persistent approval (ADR 0365) is the User's to give on a box of its own, under the send box: a
// client that asks for its scope is not given it, and it means nothing without sending.
func TestAPersistentApprovalNeedsItsOwnBoxUnderTheSendBox(t *testing.T) {
	for name, tc := range map[string]struct {
		scope      string
		allowSend  bool
		persistent bool
		want       string
	}{
		"both boxes":              {scope: "contacts:read emails:send", allowSend: true, persistent: true, want: "contacts:read emails:send mcp:send mcp:persistent_approval"},
		"without the send box":    {scope: "contacts:read emails:send", persistent: true, want: "contacts:read"},
		"asked for by the client": {scope: "contacts:read emails:send mcp:persistent_approval", allowSend: true, want: "contacts:read emails:send mcp:send"},
		"no send asked for":       {scope: "contacts:read", allowSend: true, persistent: true, want: "contacts:read"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			in := consentInput(tc.scope, tc.allowSend)
			in.AllowPersistentApproval = siteapi.NewOptBool(tc.persistent)

			back := consent(t, env, in)

			issued := issuedCode(t, env, back)
			assert.ElementsMatch(t, strings.Fields(tc.want), issued.Scopes)
		})
	}
}

// The setup scopes (Sending domains, Integrations) have a box of their own: only a client that
// asked for them and a user who ticked it get them, and neither the send box nor a send-class
// grant brings them or the other way round (ADR 0016).
func TestSetupScopesNeedTheirOwnExplicitOptIn(t *testing.T) {
	asked := "contacts:read sending_domains:write integrations:write"

	for name, tc := range map[string]struct {
		scope      string
		allowSend  bool
		allowSetup bool
		want       string
	}{
		"no opt-in":                        {scope: asked, want: "contacts:read"},
		"the send box is not it":           {scope: asked, allowSend: true, want: "contacts:read"},
		"the setup box":                    {scope: asked, allowSetup: true, want: asked},
		"not asked, not granted":           {scope: "contacts:read", allowSetup: true, want: "contacts:read"},
		"setup beside send":                {scope: asked + " emails:send", allowSend: true, allowSetup: true, want: asked + " emails:send mcp:send"},
		"the setup box brings no mcp:send": {scope: asked + " emails:send", allowSetup: true, want: asked},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			in := consentInput(tc.scope, tc.allowSend)
			in.AllowSetup = siteapi.NewOptBool(tc.allowSetup)

			back := consent(t, env, in)

			issued := issuedCode(t, env, back)
			assert.ElementsMatch(t, strings.Fields(tc.want), issued.Scopes)
		})
	}
}

// A code is exchanged once.
func TestAuthorizationCodeIsSingleUse(t *testing.T) {
	env := testhelper.Setup(t)
	form := tokenForm(fixtures.OAuthCodeTrailheadUsedCode)
	connections := env.Unscoped.APIToken.Query().Order(apitoken.ByID())
	before := connections.Clone().IDsX(t.Context())

	rec := exchange(t, env, form)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	refusal := decodeToken(t, rec)
	assert.Equal(t, "invalid_grant", refusal.Error)
	after := connections.IDsX(t.Context())
	assert.Equal(t, before, after, "a used code makes no Agent connection")
}

func TestTokenEndpointChecksPKCEAndTheOriginalRequest(t *testing.T) {
	for name, tc := range map[string]struct {
		code   string
		mutate func(url.Values)
	}{
		"wrong verifier":         {fixtures.OAuthCodeFlow02Code, func(f url.Values) { f.Set("code_verifier", strings.Repeat("a", 43)) }},
		"missing verifier":       {fixtures.OAuthCodeFlow03Code, func(f url.Values) { f.Del("code_verifier") }},
		"different redirect":     {fixtures.OAuthCodeFlow04Code, func(f url.Values) { f.Set("redirect_uri", "https://connector.example/other") }},
		"different client":       {fixtures.OAuthCodeFlow05Code, func(f url.Values) { f.Set("client_id", "someone-else") }},
		"another known client":   {fixtures.OAuthCodeFlow06Code, func(f url.Values) { f.Set("client_id", "native-client") }},
		"unsupported grant":      {fixtures.OAuthCodeFlow06Code, func(f url.Values) { f.Set("grant_type", "password") }},
		"unknown code":           {fixtures.OAuthCodeFlow07Code, func(f url.Values) { f.Set("code", "nope") }},
		"client credentials too": {fixtures.OAuthCodeFlow08Code, func(f url.Values) { f.Set("grant_type", "client_credentials") }},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			form := tokenForm(tc.code)
			tc.mutate(form)

			rec := exchange(t, env, form)

			assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
			assert.NotContains(t, rec.Body.String(), "access_token")
			codeIsUnused(t, env, tc.code)
		})
	}
}

// assertAuthorizeTakesResource checks the resource indicator of an authorization request: mcpResource
// is taken, wrong is sent back as invalid_target.
func assertAuthorizeTakesResource(t *testing.T, resource, wantError string, opts ...testhelper.Option) {
	t.Helper()
	env := testhelper.Setup(t, opts...)

	rec := authorize(t, env, authorizeQuery(url.Values{"resource": {resource}}))

	require.Equal(t, http.StatusFound, rec.Code)
	loc, err := url.Parse(rec.Header().Get("Location"))
	require.NoError(t, err)
	assert.Equal(t, wantError, loc.Query().Get("error"))
}

func TestAuthorizeTakesOnlyTheMCPResource(t *testing.T) {
	mcpResource := oauth.ResourceURL(origin.Origin(appURL(t)))
	for name, tc := range map[string]struct{ resource, wantError string }{
		"the MCP resource": {resource: mcpResource},
		"another":          {resource: "https://elsewhere.example/mcp", wantError: "invalid_target"},
	} {
		t.Run(name, func(t *testing.T) { assertAuthorizeTakesResource(t, tc.resource, tc.wantError) })
	}
}

// On a split host the issuer-host resource is no longer the protected resource.
func TestSplitHostAuthorizeTakesOnlyTheMCPHostResource(t *testing.T) {
	split := testhelper.WithConfig(func(c *config.Config) { c.MCPURL = splitMCPURL })
	for name, tc := range map[string]struct{ resource, wantError string }{
		"the MCP host's":    {resource: oauth.ResourceURL(splitMCPURL)},
		"the issuer host's": {resource: oauth.ResourceURL(origin.Origin(appURL(t))), wantError: "invalid_target"},
	} {
		t.Run(name, func(t *testing.T) { assertAuthorizeTakesResource(t, tc.resource, tc.wantError, split) })
	}
}

// assertTokenResource exchanges code with the resource indicator, none when empty, and checks whether
// a token is issued.
func assertTokenResource(t *testing.T, code, resource string, issued bool, opts ...testhelper.Option) {
	t.Helper()
	env := testhelper.Setup(t, opts...)
	form := tokenForm(code)
	if resource != "" {
		form.Set("resource", resource)
	}

	rec := exchange(t, env, form)

	tok := decodeToken(t, rec)
	want := tokenResponse{}
	if !issued {
		want.Error = "invalid_target"
	}
	assert.Equal(t, want.Error, tok.Error, rec.Body.String())
	assert.Equal(t, issued, tok.AccessToken != "", rec.Body.String())
}

// A missing resource stays accepted.
func TestTokenEndpointTakesOnlyTheMCPResource(t *testing.T) {
	mcpResource := oauth.ResourceURL(origin.Origin(appURL(t)))
	for name, tc := range map[string]struct {
		code, resource string
		issued         bool
	}{
		"another":          {code: fixtures.OAuthCodeFlow09Code, resource: "https://elsewhere.example/mcp"},
		"the MCP resource": {code: fixtures.OAuthCodeFlow10Code, resource: mcpResource, issued: true},
		"none":             {code: fixtures.OAuthCodeFlow11Code, issued: true},
	} {
		t.Run(name, func(t *testing.T) { assertTokenResource(t, tc.code, tc.resource, tc.issued) })
	}
}

func TestSplitHostTokenEndpointTakesOnlyTheMCPHostResource(t *testing.T) {
	split := testhelper.WithConfig(func(c *config.Config) { c.MCPURL = splitMCPURL })
	for name, tc := range map[string]struct {
		code, resource string
		issued         bool
	}{
		"the issuer host's": {code: fixtures.OAuthCodeFlow12Code, resource: oauth.ResourceURL(origin.Origin(appURL(t)))},
		"the MCP host's":    {code: fixtures.OAuthCodeFlow13Code, resource: oauth.ResourceURL(splitMCPURL), issued: true},
		"none":              {code: fixtures.OAuthCodeFlow14Code, issued: true},
	} {
		t.Run(name, func(t *testing.T) { assertTokenResource(t, tc.code, tc.resource, tc.issued, split) })
	}
}

// The default grant must cover the authoring tools the shipped prompts use, so a
// connector that asks for no particular scope can author (never send).
func TestDefaultGrantCoversTheAuthoringScopes(t *testing.T) {
	env := testhelper.Setup(t)

	got, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteOAuthDescribe(t.Context(), siteapi.SiteOAuthDescribeParams{
		ClientID:    fixtureClientID,
		RedirectURI: fixtureRedirectURI,
	})
	require.NoError(t, err)
	// The authoring scopes the shipped prompts use, a chosen subset of the contract's list.
	authoring := []tokenscope.GrantableScope{
		tokenscope.GrantableScopeContactsRead, tokenscope.GrantableScopeContactsWrite,
		tokenscope.GrantableScopeEventsRead, tokenscope.GrantableScopeEventsWrite,
		tokenscope.GrantableScopeSegmentsRead, tokenscope.GrantableScopeSegmentsWrite,
		tokenscope.GrantableScopeBroadcastsRead, tokenscope.GrantableScopeBroadcastsWrite,
		tokenscope.GrantableScopeAutomationsRead, tokenscope.GrantableScopeAutomationsWrite,
		tokenscope.GrantableScopeEnrollmentsRead, tokenscope.GrantableScopeTemplatesRead,
		tokenscope.GrantableScopeTemplatesWrite, tokenscope.GrantableScopeWebhooksRead,
		tokenscope.GrantableScopeWebhooksRotate,
		tokenscope.GrantableScopeWebhooksTest, tokenscope.GrantableScopeCustomFieldsRead,
		tokenscope.GrantableScopeSendingDomainsRead, tokenscope.GrantableScopeIntegrationsRead,
	}
	assert.Subset(t, got.Scopes, lo.Map(authoring, func(s tokenscope.GrantableScope, _ int) siteapi.GrantableScope {
		return siteapi.GrantableScope(s)
	}))
	assert.Empty(t, got.SendScopes)
	assert.NotContains(t, got.Scopes, siteapi.GrantableScope("tokens:write"), "a connector never mints credentials")
	assert.NotContains(t, got.Scopes, siteapi.GrantableScope("webhooks:write"), "a Webhook endpoint is a way out: a setup scope (ADR 0132)")
}

// An authorization code a member approved just before their Deactivation is worth nothing after it:
// the Deactivation removes it, so that a Reactivation does not bring it back (ADR 0354).
func TestDeactivatingAMemberRemovesTheirUnusedCodes(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.TrailheadOwnerTillyEmail)
	params := siteapi.SiteMembershipsDeactivateParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.TrailheadID), MembershipID: testhelper.EID[siteapi.EntityID](fixtures.TrailheadMemberMembershipID),
	}

	// test writes: the Deactivation is the operation under test: what it leaves of the member's code is asserted
	_, err := owner.SiteMembershipsDeactivate(t.Context(), params)

	require.NoError(t, err)
	left := env.Unscoped.OAuthCode.Query().Where(oauthcode.MembershipID(fixtures.TrailheadMemberMembershipID)).IDsX(t.Context())
	assert.Empty(t, left)
}

// A native client authorizes on a loopback port of its own choosing.
func TestALoopbackClientAuthorizesOnAPortOfItsOwn(t *testing.T) {
	env := testhelper.Setup(t)
	q := authorizeQuery(url.Values{"client_id": {"native-client"}, "redirect_uri": {"http://127.0.0.1:51234/callback"}})

	rec := authorize(t, env, q)

	require.Equal(t, http.StatusFound, rec.Code, rec.Body.String())
	loc, err := url.Parse(rec.Header().Get("Location"))
	require.NoError(t, err)
	assert.Equal(t, q, loc.Query())
}

// The code of a loopback client keeps the redirect URI of its authorization request, port included.
func TestALoopbackClientsCodeKeepsThePortItAuthorizedWith(t *testing.T) {
	env := testhelper.Setup(t)
	in := consentInput("contacts:read", false)
	in.ClientID, in.RedirectURI = "native-client", "http://127.0.0.1:51234/callback"

	back := consent(t, env, in)

	issued := issuedCode(t, env, back)
	assert.Equal(t, "http://127.0.0.1:51234/callback", issued.RedirectURI)
}

// A native client's token request names the URI of the authorization request, port included.
func TestALoopbackClientExchangesItsCodeOnThePortItAuthorizedWith(t *testing.T) {
	for name, tc := range map[string]struct {
		redirectURI string
		status      int
		refusal     string
	}{
		"another port":  {redirectURI: "http://127.0.0.1:51235/callback", status: http.StatusBadRequest, refusal: "invalid_grant"},
		"the same port": {redirectURI: "http://127.0.0.1:51234/callback", status: http.StatusOK},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			form := tokenForm(fixtures.OAuthCodeTrailheadLoopbackCode)
			form.Set("client_id", "native-client")
			form.Set("redirect_uri", tc.redirectURI)

			rec := exchange(t, env, form)

			assert.Equal(t, tc.status, rec.Code, rec.Body.String())
			tok := decodeToken(t, rec)
			assert.Equal(t, tc.refusal, tok.Error)
		})
	}
}
