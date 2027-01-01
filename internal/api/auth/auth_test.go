package auth_test

import (
	"cmp"
	"context"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestHasScopeAndWorkspaceIDOfTheTokenContext(t *testing.T) {
	a := &auth.TokenAuth{TokenID: 7, WorkspaceID: 3, Scopes: []string{"contacts:read", "events:write"}}

	assert.True(t, auth.HasScope(a, "contacts:read"))
	assert.True(t, auth.HasScope(a, "events:write"))
	assert.False(t, auth.HasScope(a, "contacts:write"), "a read scope does not imply write")
	assert.False(t, auth.HasScope(a, ""))
	assert.False(t, auth.HasScope(nil, "contacts:read"), "no token has no scopes")

	assert.EqualValues(t, 3, a.WorkspaceID)
	assert.Nil(t, auth.TokenScoped(t.Context()), "unauthenticated has no scope, never a real tenant")
}

func TestAuthContextsRoundTrip(t *testing.T) {
	ctx := t.Context()
	assert.Nil(t, auth.GetTokenAuth(ctx))
	assert.Nil(t, auth.GetCollectAuth(ctx))
	assert.Nil(t, auth.GetSiteAuth(ctx))
	assert.Zero(t, collectWorkspaceID(ctx))

	token := &auth.TokenAuth{TokenID: 1, WorkspaceID: 2}
	assert.Same(t, token, auth.GetTokenAuth(auth.WithTokenAuth(ctx, token)))

	collect := &auth.CollectAuth{WorkspaceID: 5}
	withCollect := auth.WithCollectAuth(ctx, collect)
	assert.Same(t, collect, auth.GetCollectAuth(withCollect))
	assert.EqualValues(t, 5, collectWorkspaceID(withCollect))

	site := &auth.SiteAuth{User: &ent.User{ID: 9, Email: "u@example.com"}}
	assert.Same(t, site, auth.GetSiteAuth(auth.WithSiteAuth(ctx, site)))

	// The three identities live under distinct keys: one never reads as another.
	assert.Nil(t, auth.GetTokenAuth(withCollect))
	assert.Nil(t, auth.GetSiteAuth(withCollect))
}

func externalSecurity(env *testhelper.TestEnv) *auth.ExternalSecurityHandler {
	return auth.NewExternalSecurityHandler(auth.ExternalSecurityDeps{Ent: env.Unscoped, Bus: env.Bus, Tokens: testhelper.Module[*apitokens.Module](env)})
}

func TestBearerAuthResolvesAValidTokenToItsWorkspaceAndScopes(t *testing.T) {
	env := testhelper.Setup(t)
	h := externalSecurity(env)
	token := credentials.APIToken.Value(fixtures.AnchorTokenPrefix, fixtures.AnchorTokenSecret)

	ctx, err := h.Authenticate(t.Context(), token)

	require.NoError(t, err)
	got := auth.GetTokenAuth(ctx)
	require.NotNil(t, got)
	assert.EqualValues(t, fixtures.AnchorTokenID, got.TokenID)
	assert.EqualValues(t, fixtures.AcmeID, got.WorkspaceID)
	assert.Contains(t, got.Scopes, "contacts:read")
}

// The Workspace is the token's own, whichever it is.
func TestBearerAuthResolvesAnotherWorkspacesToken(t *testing.T) {
	env := testhelper.Setup(t)
	h := externalSecurity(env)
	scoped := env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeEventsRead)

	ctx, err := h.Authenticate(t.Context(), scoped)

	require.NoError(t, err)
	got := auth.GetTokenAuth(ctx)
	require.NotNil(t, got)
	assert.EqualValues(t, fixtures.GlobexID, got.WorkspaceID)
	assert.Equal(t, []string{"events:read"}, got.Scopes)
}

func TestBearerAuthRejectsEveryUnusableToken(t *testing.T) {
	valid := credentials.APIToken.Value(fixtures.AnchorTokenPrefix, fixtures.AnchorTokenSecret)
	for name, token := range map[string]string{
		"empty":            "",
		"malformed":        "not-a-token",
		"unknown prefix":   credentials.APIToken.Value("nosuchprefix", fixtures.AnchorTokenSecret),
		"wrong secret":     credentials.APIToken.Value(fixtures.AnchorTokenPrefix, fixtures.ContractTokenSecret),
		"short secret":     credentials.APIToken.Value(fixtures.AnchorTokenPrefix, fixtures.AnchorTokenSecret[1:]),
		"revoked":          credentials.APIToken.Value(fixtures.RevokedTokenPrefix, fixtures.RevokedTokenSecret),
		"expired":          credentials.APIToken.Value(fixtures.ExpiredTokenPrefix, fixtures.ExpiredTokenSecret),
		"valid prefix cut": valid[:len(valid)-len(fixtures.AnchorTokenSecret)-1],
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			h := externalSecurity(env)

			got, err := h.Authenticate(t.Context(), token)

			require.ErrorIs(t, err, auth.ErrUnauthorized)
			assert.Nil(t, auth.GetTokenAuth(got))
		})
	}
}

// A valid token calls an operation only with every scope the contract declares for it; an
// operation the table does not list is refused to every token. Neither refusal is an
// unauthorized credential.
func TestBearerAuthLetsATokenCallOnlyWhatItsScopesCover(t *testing.T) {
	for name, tc := range map[string]struct {
		operation externalapi.OperationName
		refused   error
	}{
		"a covered operation": {operation: externalapi.ContactsListOperation},
		"an operation that declares no scope is open to any valid token": {operation: externalapi.MeGetOperation},
		"an uncovered operation":  {operation: externalapi.ContactsCreateOperation, refused: auth.ErrScopeRequired},
		"an operation not listed": {operation: "NotListed", refused: external.ErrClosedToTokens},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			security := external.Security{Tokens: externalSecurity(env)}
			reader := externalapi.BearerAuth{Token: env.ScopedBearer(t, apitokens.ScopeContactsRead)}

			ctx, err := security.HandleBearerAuth(t.Context(), tc.operation, reader)

			require.ErrorIs(t, err, tc.refused)
			require.NotErrorIs(t, err, auth.ErrUnauthorized)
			assert.Equal(t, tc.refused == nil, auth.GetTokenAuth(ctx) != nil)
		})
	}
}

func TestBearerAuthStorageFailureIsNotAnUnauthorizedAnswer(t *testing.T) {
	h := auth.NewExternalSecurityHandler(auth.ExternalSecurityDeps{
		Tokens: apitokens.New(testhelper.UnscopedOf(testhelper.ClosedClient(t)), nil, nil, nil, nil, time.Now),
	})
	_, err := h.Authenticate(t.Context(), credentials.APIToken.Value(fixtures.AnchorTokenPrefix, fixtures.AnchorTokenSecret))
	require.ErrorContains(t, err, "database is closed")
	assert.NotErrorIs(t, err, auth.ErrUnauthorized, "a database outage is a 500, not a 401 for a valid token")
}

func TestCollectKeyResolvesTheOwningWorkspace(t *testing.T) {
	for key, ws := range map[string]int64{fixtures.AcmeCollectKey: fixtures.AcmeID, fixtures.GlobexCollectKey: fixtures.GlobexID} {
		t.Run(key, func(t *testing.T) {
			env := testhelper.Setup(t)
			h := auth.NewCollectSecurityHandler(testhelper.Module[*workspaces.Module](env))

			ctx, err := h.Authenticate(t.Context(), key)

			require.NoError(t, err)
			assert.Equal(t, ws, collectWorkspaceID(ctx))
		})
	}
}

func TestCollectKeyRefusesWhatIsNoCollectKey(t *testing.T) {
	for name, key := range map[string]string{"empty": "", "unknown": "omck_nope", "ingest key is not a collect key": fixtures.IntegrationAcmeGenericAIngestKey} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			h := auth.NewCollectSecurityHandler(testhelper.Module[*workspaces.Module](env))

			ctx, err := h.Authenticate(t.Context(), key)

			require.ErrorIs(t, err, auth.ErrUnauthorized)
			assert.Zero(t, collectWorkspaceID(ctx))
		})
	}
}

func TestCollectKeyStorageFailureIsNotAnUnauthorizedAnswer(t *testing.T) {
	h := auth.NewCollectSecurityHandler(workspaces.New(testhelper.ClosedClient(t), nil, time.Now))

	_, err := h.Authenticate(t.Context(), fixtures.AcmeCollectKey)

	require.ErrorContains(t, err, "database is closed")
	assert.NotErrorIs(t, err, auth.ErrUnauthorized)
}

func TestSiteAuthResolvesTheDashboardUserByTheIDInTheToken(t *testing.T) {
	env := testhelper.Setup(t)
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	h := auth.NewSiteSecurityHandler(cfg.JWTSecret, testhelper.Module[*users.Module](env), time.Now)

	ctx, err := h.Authenticate(t.Context(), env.SiteToken(t, fixtures.OwnerJohnEmail, nil))
	require.NoError(t, err)
	got := auth.GetSiteAuth(ctx)
	require.NotNil(t, got)
	assert.EqualValues(t, fixtures.OwnerJohnID, got.User.ID)
	assert.Equal(t, fixtures.OwnerJohnEmail, got.User.Email.String())
}

func TestSiteAuthRejectsEveryUnusableCredential(t *testing.T) {
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	// edited is a session token of John's with its claims edited.
	edited := func(edit func(*auth.SessionClaims)) func(*testing.T, *testhelper.TestEnv) string {
		return func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.SiteToken(t, fixtures.OwnerJohnEmail, edit)
		}
	}

	for name, tc := range map[string]struct {
		secret string
		token  func(*testing.T, *testhelper.TestEnv) string
	}{
		"empty":            {token: func(*testing.T, *testhelper.TestEnv) string { return "" }},
		"garbage":          {token: func(*testing.T, *testhelper.TestEnv) string { return "not.a.jwt" }},
		"signed elsewhere": {secret: "a-different-secret", token: edited(nil)},
		"unknown login": {token: func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.SiteToken(t, "ghost@nowhere.test", nil)
		}},
		"unknown user id":  {token: edited(func(c *auth.SessionClaims) { c.UserID = 999999999 })},
		"no user id":       {token: edited(func(c *auth.SessionClaims) { c.UserID = 0 })},
		"no epoch":         {token: edited(func(c *auth.SessionClaims) { c.Epoch = nil })},
		"other epoch":      {token: edited(func(c *auth.SessionClaims) { c.Epoch = new(int64(7)) })},
		"expired":          {token: edited(func(c *auth.SessionClaims) { c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Second)) })},
		"no expiry":        {token: edited(func(c *auth.SessionClaims) { c.ExpiresAt = nil })},
		"another issuer":   {token: edited(func(c *auth.SessionClaims) { c.Issuer = "sphericon-staff" })},
		"another audience": {token: edited(func(c *auth.SessionClaims) { c.Audience = jwt.ClaimStrings{"sphericon-staff"} })},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			secret := cmp.Or(tc.secret, cfg.JWTSecret)
			h := auth.NewSiteSecurityHandler(secret, testhelper.Module[*users.Module](env), time.Now)
			token := tc.token(t, env)

			ctx, err := h.Authenticate(t.Context(), token)

			require.ErrorIs(t, err, auth.ErrUnauthorized)
			assert.Nil(t, auth.GetSiteAuth(ctx))
		})
	}
}

func TestSiteAuthStorageFailureIsNotAnUnauthorizedAnswer(t *testing.T) {
	env := testhelper.Setup(t)
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	good := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	store := users.New(testhelper.ClosedClient(t), env.Bus, testhelper.Passwords(), testhelper.ConsentRecords(env.DB, env.Bus), testhelper.Module[*users.Joining](env), time.Now)

	_, err = auth.NewSiteSecurityHandler(cfg.JWTSecret, store, time.Now).Authenticate(t.Context(), good)

	require.ErrorContains(t, err, "database is closed")
	assert.NotErrorIs(t, err, auth.ErrUnauthorized)
}

// collectWorkspaceID is the resolved collect key's Workspace id, 0 when unauthenticated.
func collectWorkspaceID(ctx context.Context) int64 {
	if a := auth.GetCollectAuth(ctx); a != nil {
		return a.WorkspaceID
	}
	return 0
}

const rotatedSecret = "the-new-secret-the-new-secret-0123"

// A rotation: sessions signed with the old secret keep working while it is the secondary key, and
// stop once it is removed.
func TestSiteAuthAcceptsASessionSignedWithTheSecondarySecretOnlyWhileItIsConfigured(t *testing.T) {
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	for name, tc := range map[string]struct {
		secondary []string
		refused   error
	}{
		"while it is the secondary key": {secondary: []string{cfg.JWTSecret}},
		"once it is removed":            {refused: auth.ErrUnauthorized},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			old := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
			h := auth.NewSiteSecurityHandler(rotatedSecret, testhelper.Module[*users.Module](env), time.Now, tc.secondary...)

			_, err := h.Authenticate(t.Context(), old)

			require.ErrorIs(t, err, tc.refused)
		})
	}
}

// New sessions are signed with the primary secret and verify without the secondary one.
func TestSiteAuthSignsNewSessionsWithThePrimarySecret(t *testing.T) {
	env := testhelper.Setup(t)
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	cookie, err := auth.NewSessions(rotatedSecret, time.Hour, false, time.Now, cfg.JWTSecret).Issue(&ent.User{ID: fixtures.OwnerJohnID}, sessions.Session{Method: sessions.MethodPassword})
	require.NoError(t, err)
	h := auth.NewSiteSecurityHandler(rotatedSecret, testhelper.Module[*users.Module](env), time.Now)

	_, err = h.Authenticate(t.Context(), cookie.Value)

	require.NoError(t, err)
}

func TestSessionsHolderAcceptsTheSecondarySecret(t *testing.T) {
	user := &ent.User{ID: 7, SessionEpoch: 3}
	cookie, err := auth.NewSessions("old-secret-old-secret-old-secret-0", time.Hour, false, time.Now).Issue(user, sessions.Session{Method: sessions.MethodPassword})
	require.NoError(t, err)
	holder := auth.NewSessions("new-secret-new-secret-new-secret-0", time.Hour, false, time.Now, "old-secret-old-secret-old-secret-0")

	id, epoch, ok := holder.Holder(cookie.Value)

	require.True(t, ok)
	assert.EqualValues(t, 7, id)
	assert.EqualValues(t, 3, epoch)
}

func TestSessionsHolderRefusesASecretThatIsNotConfigured(t *testing.T) {
	user := &ent.User{ID: 7, SessionEpoch: 3}
	cookie, err := auth.NewSessions("old-secret-old-secret-old-secret-0", time.Hour, false, time.Now).Issue(user, sessions.Session{Method: sessions.MethodPassword})
	require.NoError(t, err)
	holder := auth.NewSessions("new-secret-new-secret-new-secret-0", time.Hour, false, time.Now)

	_, _, ok := holder.Holder(cookie.Value)

	assert.False(t, ok)
}
