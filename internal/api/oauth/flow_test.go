package oauth_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/apitoken"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/oauth"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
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

func TestTokenEndpointIssuesAnAgentConnectionOfTheApprovingUser(t *testing.T) {
	env := testhelper.Setup(t)
	issuer := appURL(t)
	back := consent(t, env, consentInput("contacts:read segments:read", false))
	require.Equal(t, "xyz", back.Query().Get("state"))
	assert.Equal(t, issuer, back.Query().Get("iss"), "the client checks that the issuer it asked answered (RFC 9207)")

	rec := exchange(t, env, tokenForm(back.Query().Get("code")))

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	var tok map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &tok))
	assert.Equal(t, "Bearer", tok["token_type"])
	assert.Equal(t, "contacts:read segments:read", tok["scope"])

	// It is an Agent connection: a scoped token of the workspace tied to the owner's Membership, and /mcp
	// accepts it.
	row := agentConnectionOf(t, env, tok["access_token"].(string))
	assert.Equal(t, []string{string(tokenscope.GrantableScopeContactsRead), string(tokenscope.GrantableScopeSegmentsRead)}, row.Scopes)
	assert.Equal(t, int64(fixtures.AcmeID), row.WorkspaceID)
	assert.Equal(t, new(int64(fixtures.AcmeOwnerMembershipID)), row.MembershipID)
	assert.Nil(t, row.RevokedAt)

	session := env.MCPClient(t, tok["access_token"].(string))
	_, err := session.ListTools(t.Context(), nil)
	require.NoError(t, err)
}

func TestSendClassScopesNeedAnExplicitOptIn(t *testing.T) {
	env := testhelper.Setup(t)
	scope := "contacts:read emails:send broadcasts:send automations:publish"

	for allowSend, want := range map[bool][]string{
		false: {string(tokenscope.GrantableScopeContactsRead)},
		true: {
			string(tokenscope.GrantableScopeContactsRead), string(tokenscope.SendScopeEmailsSend),
			string(tokenscope.SendScopeBroadcastsSend), string(tokenscope.SendScopeAutomationsPublish),
			string(tokenscope.SendScopeMcpSend),
		},
	} {
		back := consent(t, env, consentInput(scope, allowSend))
		rec := exchange(t, env, tokenForm(back.Query().Get("code")))
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var tok map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &tok))
		assert.Equal(t, strings.Join(want, " "), tok["scope"], "allowSend=%v", allowSend)
	}
}

// A Persistent approval (ADR 0365) is the User's to give on a box of its own, under the send box: a
// client that asks for its scope is not given it, and it means nothing without sending.
func TestAPersistentApprovalNeedsItsOwnBoxUnderTheSendBox(t *testing.T) {
	env := testhelper.Setup(t)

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
			in := consentInput(tc.scope, tc.allowSend)
			in.AllowPersistentApproval = siteapi.NewOptBool(tc.persistent)
			back := consent(t, env, in)
			rec := exchange(t, env, tokenForm(back.Query().Get("code")))
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			var tok map[string]any
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &tok))
			assert.ElementsMatch(t, strings.Fields(tc.want), strings.Fields(tok["scope"].(string)))
		})
	}
}

// The setup scopes (Sending domains, Integrations) have a box of their own: only a client that
// asked for them and a user who ticked it get them, and neither the send box nor a send-class
// grant brings them or the other way round (ADR 0016).
func TestSetupScopesNeedTheirOwnExplicitOptIn(t *testing.T) {
	env := testhelper.Setup(t)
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
			in := consentInput(tc.scope, tc.allowSend)
			in.AllowSetup = siteapi.NewOptBool(tc.allowSetup)
			back := consent(t, env, in)
			rec := exchange(t, env, tokenForm(back.Query().Get("code")))
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			var tok map[string]any
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &tok))
			assert.ElementsMatch(t, strings.Fields(tc.want), strings.Fields(tok["scope"].(string)))
		})
	}
}

// A connector approved with the setup box can add a Sending domain through MCP; one approved
// without it is refused when it calls the tool (the tool is listed either way: only the
// send class is hidden without its key).
func TestApprovedSetupScopeLetsAConnectorAddASendingDomain(t *testing.T) {
	env := testhelper.Setup(t)

	for _, allowSetup := range []bool{false, true} {
		in := consentInput("sending_domains:read sending_domains:write", false)
		in.AllowSetup = siteapi.NewOptBool(allowSetup)
		back := consent(t, env, in)
		rec := exchange(t, env, tokenForm(back.Query().Get("code")))
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var tok map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &tok))

		session := env.MCPClient(t, tok["access_token"].(string))
		res, err := session.CallTool(t.Context(), &mcp.CallToolParams{
			Name:      "sending_domains_create",
			Arguments: map[string]any{"domain": "oauth.example.com"},
		})
		require.NoError(t, err)
		assert.Equal(t, !allowSetup, res.IsError, "allowSetup=%v", allowSetup)
	}
}

func TestAuthorizationCodeIsSingleUse(t *testing.T) {
	env := testhelper.Setup(t)
	code := fixtures.OAuthCodeFlow01Code

	first := exchange(t, env, tokenForm(code))
	second := exchange(t, env, tokenForm(code))

	assert.Equal(t, http.StatusOK, first.Code)
	assert.Equal(t, http.StatusBadRequest, second.Code)
	assert.Contains(t, second.Body.String(), "invalid_grant")
}

func TestTokenEndpointChecksPKCEAndTheOriginalRequest(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		code   string
		mutate func(url.Values)
	}{
		"wrong verifier":         {fixtures.OAuthCodeFlow02Code, func(f url.Values) { f.Set("code_verifier", strings.Repeat("a", 43)) }},
		"missing verifier":       {fixtures.OAuthCodeFlow03Code, func(f url.Values) { f.Del("code_verifier") }},
		"different redirect":     {fixtures.OAuthCodeFlow04Code, func(f url.Values) { f.Set("redirect_uri", "https://connector.example/other") }},
		"different client":       {fixtures.OAuthCodeFlow05Code, func(f url.Values) { f.Set("client_id", "someone-else") }},
		"unsupported grant":      {fixtures.OAuthCodeFlow06Code, func(f url.Values) { f.Set("grant_type", "password") }},
		"unknown code":           {fixtures.OAuthCodeFlow07Code, func(f url.Values) { f.Set("code", "nope") }},
		"client credentials too": {fixtures.OAuthCodeFlow08Code, func(f url.Values) { f.Set("grant_type", "client_credentials") }},
	} {
		t.Run(name, func(t *testing.T) {
			form := tokenForm(tc.code)
			tc.mutate(form)

			rec := exchange(t, env, form)

			assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
			assert.NotContains(t, rec.Body.String(), "access_token")
		})
	}
}

func TestResourceIndicatorMustBeTheMCPResource(t *testing.T) {
	env := testhelper.Setup(t)
	assertResourceIndicator(t, env, [3]string{fixtures.OAuthCodeFlow09Code, fixtures.OAuthCodeFlow10Code, fixtures.OAuthCodeFlow11Code}, oauth.ResourceURL(origin.Origin(appURL(t))), "https://elsewhere.example/mcp")
}

func TestSplitHostResourceIndicatorIsTheMCPHostResource(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.MCPURL = splitMCPURL }))
	// the issuer-host resource is no longer the protected resource
	assertResourceIndicator(t, env, [3]string{fixtures.OAuthCodeFlow12Code, fixtures.OAuthCodeFlow13Code, fixtures.OAuthCodeFlow14Code}, oauth.ResourceURL(splitMCPURL), oauth.ResourceURL(origin.Origin(appURL(t))))
}

// assertResourceIndicator exchanges the three authorization codes in codes: one with the wrong resource, one with the right one and one with none.
func assertResourceIndicator(t *testing.T, env *testhelper.TestEnv, codes [3]string, mcpResource, wrong string) {
	t.Helper()

	t.Run("authorize", func(t *testing.T) {
		rec := authorize(t, env, authorizeQuery(url.Values{"resource": {wrong}}))
		require.Equal(t, http.StatusFound, rec.Code)
		loc, err := url.Parse(rec.Header().Get("Location"))
		require.NoError(t, err)
		assert.Equal(t, "invalid_target", loc.Query().Get("error"))

		ok := authorize(t, env, authorizeQuery(url.Values{"resource": {mcpResource}}))
		loc, err = url.Parse(ok.Header().Get("Location"))
		require.NoError(t, err)
		assert.Empty(t, loc.Query().Get("error"))
	})

	t.Run("token", func(t *testing.T) {
		bad := tokenForm(codes[0])
		bad.Set("resource", wrong)
		rec := exchange(t, env, bad)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Contains(t, rec.Body.String(), "invalid_target")
		assert.NotContains(t, rec.Body.String(), "access_token")

		good := tokenForm(codes[1])
		good.Set("resource", mcpResource)
		goodRec := exchange(t, env, good)
		assert.Equal(t, http.StatusOK, goodRec.Code)

		omitted := tokenForm(codes[2])
		omittedRec := exchange(t, env, omitted)
		assert.Equal(t, http.StatusOK, omittedRec.Code, "a missing resource stays accepted")
	})
}

// roundTripper serves requests straight from the in-memory app.
type roundTripper struct{ env *testhelper.TestEnv }

func (r roundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	rec := r.env.Serve(req)
	return rec.Result(), nil
}

// A standard MCP client (the official go-sdk) discovers the server from the 401
// challenge, registers itself, runs the PKCE flow through the consent screen and
// ends up connected to /mcp with an Agent connection.
func TestStandardMCPClientConnectsThroughOAuth(t *testing.T) {
	env := testhelper.Setup(t)
	httpClient := &http.Client{Transport: roundTripper{env}}
	noFollow := &http.Client{
		Transport:     roundTripper{env},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	const callback = "https://agent.example/callback"

	handler, err := auth.NewAuthorizationCodeHandler(&auth.AuthorizationCodeHandlerConfig{
		DynamicClientRegistrationConfig: &auth.DynamicClientRegistrationConfig{
			Metadata: &oauthex.ClientRegistrationMetadata{
				ClientName:   "Test Agent",
				RedirectURIs: []string{callback},
			},
		},
		RedirectURL: callback,
		Client:      httpClient,
		// The user's browser: follow /oauth/authorize to the consent screen, then
		// approve as the signed-in owner and collect the code from the redirect.
		AuthorizationCodeFetcher: func(ctx context.Context, args *auth.AuthorizationArgs) (*auth.AuthorizationResult, error) {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, args.URL, http.NoBody)
			if err != nil {
				return nil, err
			}
			resp, err := noFollow.Do(req)
			if err != nil {
				return nil, err
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != http.StatusFound {
				t.Errorf("authorize answered %d", resp.StatusCode)
			}
			consentURL, err := url.Parse(resp.Header.Get("Location"))
			if err != nil {
				return nil, err
			}
			q := consentURL.Query()

			// test writes: the consent decision is the operation under test: the issued code or the refusal is asserted
			decision, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteOAuthConsent(ctx, &siteapi.SiteOAuthConsentInput{
				ClientID:      q.Get("client_id"),
				RedirectURI:   q.Get("redirect_uri"),
				State:         siteapi.NewOptString(q.Get("state")),
				CodeChallenge: q.Get("code_challenge"),
				Scope:         siteapi.NewOptString(q.Get("scope")),
				WorkspaceID:   siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.AcmeID)),

				CurrentPassword: siteapi.NewOptString(fixtures.OwnerJohnPassword),
			})
			if err != nil {
				return nil, err
			}
			back, err := url.Parse(decision.RedirectURL)
			if err != nil {
				return nil, err
			}
			return &auth.AuthorizationResult{Code: back.Query().Get("code"), State: back.Query().Get("state"), Iss: back.Query().Get("iss")}, nil
		},
	})
	require.NoError(t, err)

	transport := &mcp.StreamableClientTransport{
		Endpoint:             applink.At(paths.MCP).On(origin.Origin(appURL(t))),
		HTTPClient:           httpClient,
		OAuthHandler:         handler,
		DisableStandaloneSSE: true,
		MaxRetries:           -1,
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test-agent", Version: "0"}, nil).Connect(t.Context(), transport, nil)
	require.NoError(t, err, "connect through OAuth")
	t.Cleanup(func() { cleanup.Close(session, "session") })

	tools, err := session.ListTools(t.Context(), nil)
	require.NoError(t, err)
	assert.NotEmpty(t, tools.Tools)

	row, err := env.Unscoped.APIToken.Query().Where(apitoken.Name("Test Agent")).Only(t.Context())
	require.NoError(t, err)
	assert.NotContains(t, row.Scopes, "emails:send", "send-class scopes are opt-in")
	assert.NotContains(t, row.Scopes, "mcp:send", "so is the MCP send lock's key")
	assert.Contains(t, row.Scopes, string(tokenscope.GrantableScopeContactsRead))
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

// An authorization code a member approved just before their Deactivation is worth nothing after it,
// and a Reactivation does not bring it back (ADR 0354).
func TestACodeOfADeactivatedMemberIsNotExchanged(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	mary := siteapi.SiteMembershipsDeactivateParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), MembershipID: testhelper.EID[siteapi.EntityID](fixtures.AcmeMemberMembershipID),
	}
	code := consentAs(t, env, fixtures.MemberMaryEmail, consentInput("contacts:read", false)).Query().Get("code")
	require.NotEmpty(t, code)

	// test writes: the Deactivation between the approval and the exchange is the operation under test
	_, err := owner.SiteMembershipsDeactivate(t.Context(), mary)
	require.NoError(t, err)
	refused := exchange(t, env, tokenForm(code))
	assert.Equal(t, http.StatusBadRequest, refused.Code)
	assert.Contains(t, refused.Body.String(), "invalid_grant")

	// test writes: the Reactivation must not bring the code back
	_, err = owner.SiteMembershipsReactivate(t.Context(), siteapi.SiteMembershipsReactivateParams(mary))
	require.NoError(t, err)
	refused = exchange(t, env, tokenForm(code))
	assert.Equal(t, http.StatusBadRequest, refused.Code)
}

// A native client comes back on a port of its own choosing, and its token request names the URI of
// the authorization request, port included.
func TestALoopbackClientExchangesItsCodeOnThePortItAuthorizedWith(t *testing.T) {
	env := testhelper.Setup(t)
	const clientID, redirectURI = "native-client", "http://127.0.0.1:51234/callback"
	rec := authorize(t, env, authorizeQuery(url.Values{"client_id": {clientID}, "redirect_uri": {redirectURI}}))
	require.Equal(t, http.StatusFound, rec.Code, rec.Body.String())
	decision := consentInput("contacts:read", false)
	decision.ClientID, decision.RedirectURI = clientID, redirectURI
	form := tokenForm(consent(t, env, decision).Query().Get("code"))
	form.Set("client_id", clientID)

	form.Set("redirect_uri", "http://127.0.0.1:51235/callback")
	otherPort := exchange(t, env, form)
	form.Set("redirect_uri", redirectURI)
	samePort := exchange(t, env, form)

	assert.Equal(t, http.StatusBadRequest, otherPort.Code, otherPort.Body.String())
	assert.Contains(t, otherPort.Body.String(), "invalid_grant")
	assert.Equal(t, http.StatusOK, samePort.Code, samePort.Body.String())
}
