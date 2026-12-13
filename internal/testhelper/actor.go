package testhelper

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	ht "github.com/ogen-go/ogen/http"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/rule"
	"github.com/getsphericon/sphericon/ent/segment"
	"github.com/getsphericon/sphericon/ent/user"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/apiversion"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
)

// An actor is a ready typed client for one API surface acting as one identity.
// JWT signing, token generation and hashing, security sources and the in-memory
// transport are internal to this file; tests only pick the identity.

const (
	siteBase     = "http://local/site"
	externalBase = "http://local/api"
	collectBase  = "http://local/collect"
)

// User is the User id as stored, the way a session loads it (use the fixtures.*ID constants).
func (env *TestEnv) User(t *testing.T, id int64) *ent.User {
	t.Helper()
	u, err := env.DB.User.Get(t.Context(), id)
	require.NoError(t, err)
	return u
}

// SiteActor returns a /site client authenticated as the fixture user with the
// given login email (use the fixtures.*Email constants). Each request carries a
// session token minted for it (see SiteToken); hold a SiteToken for a session
// that must outlive an epoch bump.
func (env *TestEnv) SiteActor(t *testing.T, email string) *siteapi.Client {
	t.Helper()
	c, err := siteapi.NewClient(siteBase, sessionSource{env, email}, siteapi.WithClient(env.Transport(nil)))
	require.NoError(t, err)
	return c
}

// SiteWithToken returns a /site client carrying the given raw session token (for
// tests of tokens in states a login never issues, minted with SiteToken).
func (env *TestEnv) SiteWithToken(t *testing.T, token string) *siteapi.Client {
	t.Helper()
	return env.siteClient(t, token)
}

// SiteActorVia is SiteActor with the in-memory transport wrapped by wrap, for
// tests that observe the wire (e.g. raw response bodies).
func (env *TestEnv) SiteActorVia(t *testing.T, email string, wrap func(inner ht.Client) ht.Client) *siteapi.Client {
	t.Helper()
	c, err := siteapi.NewClient(siteBase, sessionSource{env, email}, siteapi.WithClient(wrap(env.Transport(nil))))
	require.NoError(t, err)
	return c
}

// SiteAnonymous returns a /site client carrying no credential.
func (env *TestEnv) SiteAnonymous(t *testing.T) *siteapi.Client {
	t.Helper()
	return env.siteClient(t, "")
}

// ExternalAnchor returns an /api client bearing the fixture anchor token
// (scopes contacts, tokens and events, read and write).
func (env *TestEnv) ExternalAnchor(t *testing.T) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, credentials.APIToken.Value(fixtures.AnchorTokenPrefix, fixtures.AnchorTokenSecret))
}

// ExternalScoped returns an /api client bearing a fresh Acme token that has
// exactly the given scopes, created through the production token code.
func (env *TestEnv) ExternalScoped(t *testing.T, scopes ...apitokens.Scope) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearer(t, scopes...))
}

// ScopedBearer returns the raw bearer value of a fresh Acme token that has
// exactly the given scopes, for tests that must speak raw HTTP or MCP.
func (env *TestEnv) ScopedBearer(t *testing.T, scopes ...apitokens.Scope) string {
	t.Helper()
	return env.ScopedBearerFor(t, fixtures.AcmeID, scopes...)
}

// ScopedBearerFor is ScopedBearer for another fixture Workspace (tenant-isolation
// tests, e.g. fixtures.GlobexID).
func (env *TestEnv) ScopedBearerFor(t *testing.T, workspaceID int64, scopes ...apitokens.Scope) string {
	t.Helper()
	issued := credentials.APIToken.Generate()
	// test writes: a token of exactly the scopes the caller names, through the production hash
	// (internal/AGENTS.md, Actors): no fixture can hold every scope set a test asks for.
	_, err := env.Unscoped.ApiToken.Create().
		SetName("actor-token").SetPrefix(issued.Prefix).SetSecretHash(credentials.HashSecret(issued.Secret)).SetScopes(scopeStrings(scopes)).
		SetWorkspaceID(workspaceID).
		Save(t.Context())
	require.NoError(t, err)
	return issued.Value
}

// fixtureOAuthClientID is the anchor OAuth client of fixtures/oauth_clients.yml.
const fixtureOAuthClientID = 1

// PinnedBearer returns the raw bearer value of a fresh Acme token that pins version, as no token
// does when it is made: it pins the current one (ADR 0222). A version the API does not serve is
// a retired one; WithAPIVersions makes an older one served.
func (env *TestEnv) PinnedBearer(t *testing.T, version apiversion.Version) string {
	t.Helper()
	issued := credentials.APIToken.Generate()
	// test writes: the pin is set when a token is made and never moves, and no fixture token pins
	// another version than the current one.
	_, err := env.Unscoped.ApiToken.Create().
		SetName("pinned-token").SetPrefix(issued.Prefix).SetSecretHash(credentials.HashSecret(issued.Secret)).
		SetAPIVersion(version).SetWorkspaceID(fixtures.AcmeID).
		Save(t.Context())
	require.NoError(t, err)
	return issued.Value
}

// WithAPIVersions makes the API serve exactly versions (oldest first) until the test ends: the
// contract lists one version, and a test of a pin or a named version needs another that is served.
// It changes a package variable, so the test does not run in parallel with another that reads it.
func WithAPIVersions(t *testing.T, versions ...apiversion.Version) {
	t.Helper()
	was := apiversion.Versions
	apiversion.Versions = versions
	t.Cleanup(func() { apiversion.Versions = was })
}

// AgentConnectionBearer returns the raw bearer value of a fresh Agent connection (ADR 0061): a token the
// fixture OAuth client was issued for the Acme Membership of the User with email, with exactly the
// given scopes.
func (env *TestEnv) AgentConnectionBearer(t *testing.T, email string, scopes ...apitokens.Scope) string {
	t.Helper()
	return env.AgentConnectionBearerIn(t, fixtures.AcmeID, email, scopes...)
}

// AgentConnectionBearerIn is AgentConnectionBearer for the Membership of the User with email in another
// fixture Workspace.
func (env *TestEnv) AgentConnectionBearerIn(t *testing.T, workspaceID int64, email string, scopes ...apitokens.Scope) string {
	t.Helper()
	client := int64(fixtureOAuthClientID)
	return env.membershipBearer(t, workspaceID, email, "Fixture Connector", &client, scopes)
}

// metadataOAuthClientID is the OAuth client of fixtures/oauth_clients.yml whose client id is the
// URL of its Client ID Metadata Document: "Example Agent", host agent.example.
const metadataOAuthClientID = 2

// MetadataClientBearer is AgentConnectionBearer for an Agent connection of the client whose client id is the
// URL of its Client ID Metadata Document, so the client has a host: "Example Agent" at
// agent.example.
func (env *TestEnv) MetadataClientBearer(t *testing.T, email string, scopes ...apitokens.Scope) string {
	t.Helper()
	client := int64(metadataOAuthClientID)
	return env.membershipBearer(t, fixtures.AcmeID, email, "Example Agent", &client, scopes)
}

// PersonalBearer returns the raw bearer value of a fresh Personal token (ADR 0061): a token of the
// Acme Membership of the User with email that no OAuth client was issued, with exactly the given
// scopes.
func (env *TestEnv) PersonalBearer(t *testing.T, email string, scopes ...apitokens.Scope) string {
	t.Helper()
	return env.membershipBearer(t, fixtures.AcmeID, email, "personal script", nil, scopes)
}

// membershipBearer is a token of the Membership of the User with email in the Workspace, issued to
// the OAuth client (an Agent connection) or to none (a Personal token).
func (env *TestEnv) membershipBearer(t *testing.T, workspaceID int64, email, name string, client *int64, scopes []apitokens.Scope) string {
	t.Helper()
	m, err := env.Unscoped.Membership.Query().
		Where(membership.WorkspaceID(workspaceID), membership.HasUserWith(user.EmailEqualFold(email))).
		Only(t.Context())
	require.NoError(t, err)
	issued := credentials.APIToken.Generate()
	// test writes: as ScopedBearerFor, a User's token of exactly the scopes the caller names.
	_, err = env.Unscoped.ApiToken.Create().
		SetName(name).SetPrefix(issued.Prefix).SetSecretHash(credentials.HashSecret(issued.Secret)).SetScopes(scopeStrings(scopes)).
		SetWorkspaceID(workspaceID).SetMembershipID(m.ID).SetNillableOauthClientID(client).
		Save(t.Context())
	require.NoError(t, err)
	return issued.Value
}

// ExternalAnonymous returns an /api client carrying no credential.
func (env *TestEnv) ExternalAnonymous(t *testing.T) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, "")
}

// ExternalWithToken returns an /api client bearing the given raw token value
// (for wrong-credential tests).
func (env *TestEnv) ExternalWithToken(t *testing.T, bearer string) *externalapi.Client {
	t.Helper()
	c, err := externalapi.NewClient(externalBase, bearerSource{bearer}, externalapi.WithClient(env.Transport(nil)))
	require.NoError(t, err)
	return c
}

// ExternalVia is ExternalWithToken with the in-memory transport wrapped by wrap, for
// tests that change the request on the wire (e.g. RewriteURL).
func (env *TestEnv) ExternalVia(t *testing.T, bearer string, wrap func(inner ht.Client) ht.Client) *externalapi.Client {
	t.Helper()
	c, err := externalapi.NewClient(externalBase, bearerSource{bearer}, externalapi.WithClient(wrap(env.Transport(nil))))
	require.NoError(t, err)
	return c
}

// RewriteURL wraps a transport so every occurrence of from in a request's URL (path and
// query) becomes to. A typed client cannot spell a malformed id, so a test sends a valid
// sentinel id and swaps it on the wire.
func RewriteURL(from, to string) func(inner ht.Client) ht.Client {
	return func(inner ht.Client) ht.Client {
		return rewriteClient{inner: inner, from: from, to: to}
	}
}

type rewriteClient struct {
	inner    ht.Client
	from, to string
}

func (c rewriteClient) Do(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.URL.Path = strings.ReplaceAll(r.URL.Path, c.from, c.to)
	r.URL.RawPath = ""
	r.URL.RawQuery = strings.ReplaceAll(r.URL.RawQuery, c.from, c.to)
	return c.inner.Do(r)
}

// DropField wraps a transport so the JSON object body of every request loses its top-level field
// name. A typed client cannot leave out a required field, so a test sets it and drops it on the
// wire.
func DropField(name string) func(inner ht.Client) ht.Client {
	return EditBody(func(body map[string]any) { delete(body, name) })
}

// CollectAcme returns a /collect client carrying the Acme collect key.
func (env *TestEnv) CollectAcme(t *testing.T) *collectapi.Client {
	t.Helper()
	return env.CollectWithKey(t, fixtures.AcmeCollectKey)
}

// CollectAnonymous returns a /collect client carrying no key.
func (env *TestEnv) CollectAnonymous(t *testing.T) *collectapi.Client {
	t.Helper()
	return env.CollectWithKey(t, "")
}

// CollectWithKey returns a /collect client carrying the given raw key (for
// wrong-credential tests).
func (env *TestEnv) CollectWithKey(t *testing.T, key string) *collectapi.Client {
	t.Helper()
	return env.collectClient(t, key, env.Transport(nil))
}

// CollectVia is CollectAcme with the in-memory transport wrapped by wrap, for tests that change
// the request on the wire (EditBody).
func (env *TestEnv) CollectVia(t *testing.T, wrap func(inner ht.Client) ht.Client) *collectapi.Client {
	t.Helper()
	return env.collectClient(t, fixtures.AcmeCollectKey, wrap(env.Transport(nil)))
}

func (env *TestEnv) collectClient(t *testing.T, key string, transport ht.Client) *collectapi.Client {
	t.Helper()
	c, err := collectapi.NewClient(collectBase, collectKeySource{key}, collectapi.WithClient(transport))
	require.NoError(t, err)
	return c
}

func (env *TestEnv) siteClient(t *testing.T, jwtValue string) *siteapi.Client {
	t.Helper()
	c, err := siteapi.NewClient(siteBase, cookieSource{jwtValue}, siteapi.WithClient(env.Transport(nil)))
	require.NoError(t, err)
	return c
}

// SiteToken mints the session token a login issues for the fixture user with the
// given email: the production apiauth.NewSessionClaims (User id, current session epoch and the
// password method), signed with the test config's secret and valid for SPHERICON_SESSION_TTL
// from the env's clock. edit, when not nil, changes the claims before signing, for tests of
// tokens a login never issues (expired, without an epoch). The token is fixed at minting: a
// later epoch bump ends it.
func (env *TestEnv) SiteToken(t *testing.T, email string, edit func(*apiauth.SessionClaims)) string {
	t.Helper()
	tk, err := env.mintSiteToken(t.Context(), email, edit)
	require.NoError(t, err)
	return tk
}

func (env *TestEnv) mintSiteToken(ctx context.Context, email string, edit func(*apiauth.SessionClaims)) (string, error) {
	// An unknown email mints the claims of no User: the site rejects the token.
	u, err := env.DB.User.Query().Where(user.Email(email)).Only(ctx)
	if ent.IsNotFound(err) {
		u, err = &ent.User{}, nil
	}
	if err != nil {
		return "", err
	}
	cfg := Module[*config.Config](env)
	claims := apiauth.NewSessionClaims(u, apiauth.Session{Method: apiauth.MethodPassword}, Module[app.Clock](env)(), cfg.SessionTTL)
	if edit != nil {
		edit(&claims)
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(cfg.JWTSecret))
}

// sessionSource signs an actor in afresh on every request, under the request's
// context, so the actor always holds a current session.
type sessionSource struct {
	env   *TestEnv
	email string
}

func (s sessionSource) ApiKeyAuth(ctx context.Context, _ siteapi.OperationName) (siteapi.ApiKeyAuth, error) {
	tk, err := s.env.mintSiteToken(ctx, s.email, nil)
	return siteapi.ApiKeyAuth{APIKey: tk}, err
}

type cookieSource struct{ token string }

func (s cookieSource) ApiKeyAuth(context.Context, siteapi.OperationName) (siteapi.ApiKeyAuth, error) {
	return siteapi.ApiKeyAuth{APIKey: s.token}, nil
}

type bearerSource struct{ token string }

func (s bearerSource) BearerAuth(context.Context, externalapi.OperationName) (externalapi.BearerAuth, error) {
	return externalapi.BearerAuth{Token: s.token}, nil
}

type collectKeySource struct{ key string }

func (s collectKeySource) ApiKeyAuth(context.Context, collectapi.OperationName) (collectapi.ApiKeyAuth, error) {
	return collectapi.ApiKeyAuth{APIKey: s.key}, nil
}

// revisionOr1 is the revision rev reads off a row a read returned with err, or 1 for an id the
// call is refused for (another Workspace's, none at all): any revision does there.
func revisionOr1(tb testing.TB, err error, rev func() int64) int64 {
	tb.Helper()
	if ent.IsNotFound(err) {
		return 1
	}
	require.NoError(tb, err)
	return rev()
}

// AutomationRevision is the stored revision of the Automation id (ADR 0119): what an editor that
// read it now names in an edit, Publish or Revert.
func (env *TestEnv) AutomationRevision(ctx context.Context, tb testing.TB, id int64) int64 {
	tb.Helper()
	a, err := env.Unscoped.Automation.Get(ctx, id)
	return revisionOr1(tb, err, func() int64 { return a.Revision })
}

// RuleRevision is the stored revision of the Rule id (ADR 0119): what an editor that read it now
// names in an edit, Publish or Revert.
func (env *TestEnv) RuleRevision(ctx context.Context, tb testing.TB, id int64) int64 {
	tb.Helper()
	r, err := env.Unscoped.Rule.Get(ctx, id)
	return revisionOr1(tb, err, func() int64 { return r.Revision })
}

// SegmentRevision is the stored revision of the Segment id (ADR 0119): what an editor that read it
// now names in an edit.
func (env *TestEnv) SegmentRevision(ctx context.Context, tb testing.TB, id int64) int64 {
	tb.Helper()
	sg, err := env.Unscoped.Segment.Get(ctx, id)
	return revisionOr1(tb, err, func() int64 { return sg.Revision })
}

// BroadcastRevision is the stored revision of the Broadcast id (ADR 0119): what an editor that read it
// now names in an edit, a Send or a Schedule.
func (env *TestEnv) BroadcastRevision(ctx context.Context, tb testing.TB, id int64) int64 {
	tb.Helper()
	v, err := env.Unscoped.Broadcast.Get(ctx, id)
	return revisionOr1(tb, err, func() int64 { return v.Revision })
}

// ContactRevision is the stored revision of the Contact id (ADR 0119): what an editor that read it
// now names in an edit.
func (env *TestEnv) ContactRevision(ctx context.Context, tb testing.TB, id int64) int64 {
	tb.Helper()
	v, err := env.Unscoped.Contact.Get(ctx, id)
	return revisionOr1(tb, err, func() int64 { return v.Revision })
}

// ETag is the ETag of a resource at revision, as the external API answers it and as a conditional
// write names it in If-Match (ADR 0222).
func ETag(revision int64) string {
	return `"` + strconv.FormatInt(revision, 10) + `"`
}

// WebhookRevision is the stored revision of the Webhook id (ADR 0119): what an editor that read it
// now names in an edit.
func (env *TestEnv) WebhookRevision(ctx context.Context, tb testing.TB, id int64) int64 {
	tb.Helper()
	v, err := env.Unscoped.WebhookEndpoint.Get(ctx, id)
	return revisionOr1(tb, err, func() int64 { return v.Revision })
}

// IntegrationRevision is the stored revision of the Integration id (ADR 0119): what an editor that
// read it now names in an edit.
func (env *TestEnv) IntegrationRevision(ctx context.Context, tb testing.TB, id int64) int64 {
	tb.Helper()
	v, err := env.Unscoped.Integration.Get(ctx, id)
	return revisionOr1(tb, err, func() int64 { return v.Revision })
}

// WorkspaceRevision is the stored revision of the Workspace workspaceID (ADR 0119): what a settings
// form that read it now names in a change.
func (env *TestEnv) WorkspaceRevision(ctx context.Context, tb testing.TB, workspaceID int64) int64 {
	tb.Helper()
	w, err := env.DB.Workspace.Get(ctx, workspaceID)
	return revisionOr1(tb, err, func() int64 { return w.Revision })
}

// SiteWorkspaceRevision is the revision of the Workspace as c reads it, for a test helper with no
// TestEnv at hand: 1 when c may not read it, a call the test expects refused for its own reason.
func SiteWorkspaceRevision(ctx context.Context, c *siteapi.Client, workspaceID siteapi.EntityId) siteapi.Revision {
	read, err := c.SiteWorkspacesGet(ctx, siteapi.SiteWorkspacesGetParams{WorkspaceId: workspaceID})
	if err != nil {
		return 1
	}
	return read.Revision
}

// AutomationRevisionIn is AutomationRevision read through the scope s, for a test with no TestEnv
// at hand.
func AutomationRevisionIn(ctx context.Context, tb testing.TB, s *ent.Scoped, id int64) int64 {
	tb.Helper()
	a, err := s.Automation().QueryWithArchived().Where(automation.ID(id)).Only(ctx)
	return revisionOr1(tb, err, func() int64 { return a.Revision })
}

// RuleRevisionIn is RuleRevision read through the scope s, for a test with no TestEnv at hand.
func RuleRevisionIn(ctx context.Context, tb testing.TB, s *ent.Scoped, id int64) int64 {
	tb.Helper()
	r, err := s.Rule().QueryWithDiscarded().Where(rule.ID(id)).Only(ctx)
	return revisionOr1(tb, err, func() int64 { return r.Revision })
}

// SegmentRevisionIn is SegmentRevision read through the scope s, for a test with no TestEnv at hand.
func SegmentRevisionIn(ctx context.Context, tb testing.TB, s *ent.Scoped, id int64) int64 {
	tb.Helper()
	sg, err := s.Segment().QueryWithArchived().Where(segment.ID(id)).Only(ctx)
	return revisionOr1(tb, err, func() int64 { return sg.Revision })
}

// BroadcastRevisionIn is BroadcastRevision read through the scope s, for a test with no TestEnv at
// hand.
func BroadcastRevisionIn(ctx context.Context, tb testing.TB, s *ent.Scoped, id int64) int64 {
	tb.Helper()
	b, err := s.Broadcast().QueryWithArchived().Where(broadcast.ID(id)).Only(ctx)
	return revisionOr1(tb, err, func() int64 { return b.Revision })
}

// ContactRevisionIn is ContactRevision read through the scope s, for a test with no TestEnv at hand.
func ContactRevisionIn(ctx context.Context, tb testing.TB, s *ent.Scoped, id int64) int64 {
	tb.Helper()
	c, err := s.Contact().Get(ctx, id)
	return revisionOr1(tb, err, func() int64 { return c.Revision })
}

// CustomFieldRevisionIn is CustomFieldRevision read through the scope s, for a test with no TestEnv
// at hand.
func CustomFieldRevisionIn(ctx context.Context, tb testing.TB, s *ent.Scoped, id int64) int64 {
	tb.Helper()
	v, err := s.CustomField().Get(ctx, id)
	return revisionOr1(tb, err, func() int64 { return v.Revision })
}

// WebhookRevisionIn is WebhookRevision read through the scope s, for a test with no TestEnv at hand.
func WebhookRevisionIn(ctx context.Context, tb testing.TB, s *ent.Scoped, id int64) int64 {
	tb.Helper()
	v, err := s.WebhookEndpoint().Get(ctx, id)
	return revisionOr1(tb, err, func() int64 { return v.Revision })
}

// IntegrationRevisionIn is IntegrationRevision read through the scope s, for a test with no TestEnv
// at hand.
func IntegrationRevisionIn(ctx context.Context, tb testing.TB, s *ent.Scoped, id int64) int64 {
	tb.Helper()
	v, err := s.Integration().QueryWithDiscarded().Where(integration.ID(id)).Only(ctx)
	return revisionOr1(tb, err, func() int64 { return v.Revision })
}

// scopeStrings is the scopes as the token row stores them.
func scopeStrings(scopes []apitokens.Scope) []string {
	out := make([]string, len(scopes))
	for i, s := range scopes {
		out[i] = string(s)
	}
	return out
}
