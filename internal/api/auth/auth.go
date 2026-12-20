// Package auth holds the security handlers of the API surfaces (session cookie, API token, collect
// key), the session issuer and the cookies the sign-in flows set.
package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/ogen-go/ogen/ogenerrors"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
)

// ErrUnauthorized is returned by security handlers when a request is not authorized.
var ErrUnauthorized = errors.New("unauthorized")

// TokenAuth holds the authenticated api-token context for external API requests.
type TokenAuth struct {
	TokenID     int64
	WorkspaceID int64
	Scopes      []string
	// APIVersion is the version of the external API the credential pins (ADR 0222): a request that
	// names none is answered at it.
	APIVersion apiversion.Version
	// Membership is, for an Agent connection or a Personal token (ADR 0061), its User's Membership as this
	// request loaded it, with its User and Workspace: its current Role bounds what the scopes allow.
	// It is nil for the Workspace's API token.
	Membership *ent.Membership
	// AgentConnection is true for an Agent connection: a token an OAuth client was issued for its User (ADR 0061).
	AgentConnection bool
	// Scoped is the client confined to WorkspaceID. This file is the external
	// API's construction point of it (ADR 0017); read it with TokenScoped.
	Scoped *ent.Scoped
}

type contextKey struct{}

var tokenAuthKey = contextKey{}

func WithTokenAuth(ctx context.Context, auth *TokenAuth) context.Context {
	return context.WithValue(ctx, tokenAuthKey, auth)
}

func GetTokenAuth(ctx context.Context) *TokenAuth {
	v, _ := ctx.Value(tokenAuthKey).(*TokenAuth)
	return v
}

// HasScope reports whether the authenticated token carries scope; no token carries none.
func HasScope(auth *TokenAuth, scope apitokens.Scope) bool {
	if auth == nil {
		return false
	}
	return lo.Contains(auth.Scopes, string(scope))
}

// SendLocked reports whether the token is an Agent connection without mcp:send, whose User did not let the
// application send (ADR 0132): what it asks for may reach no one but that User.
func SendLocked(auth *TokenAuth) bool {
	return auth != nil && auth.AgentConnection && !HasScope(auth, apitokens.ScopeMcpSend)
}

// SendLockedTo is the one email address a send-locked token (SendLocked) may reach: the address of
// the User its Agent connection acts for. It is empty for a token that is not locked.
func SendLockedTo(auth *TokenAuth) string {
	if !SendLocked(auth) {
		return ""
	}
	return auth.Membership.Edges.User.Email.String()
}

// TokenScoped returns the Workspace-scoped client of the authenticated api token.
// It is nil on an unauthenticated context; the security handler runs before every
// operation that needs a token, so handlers can rely on it. Handlers pass it to the
// domain modules; they never build a *ent.Scoped from an id themselves.
func TokenScoped(ctx context.Context) *ent.Scoped {
	if a := GetTokenAuth(ctx); a != nil {
		return a.Scoped
	}
	return nil
}

// ExternalSecurityHandler implements externalapi.SecurityHandler (Bearer token auth).
type ExternalSecurityHandler struct {
	ent    *ent.Unscoped
	bus    *events.Bus
	tokens *apitokens.Module
}

// ExternalSecurityDeps is what the Bearer-token handler is built from.
type ExternalSecurityDeps struct {
	// Ent builds the scope of the token's Workspace (ADR 0017).
	Ent *ent.Unscoped
	// Bus opens the transactions of audited writes made under the token (ADR 0022).
	Bus *events.Bus
	// Tokens accepts the token and names who acts with it (apitokens.Module.Authenticate).
	Tokens *apitokens.Module
}

// NewExternalSecurityHandler builds the Bearer-token handler.
func NewExternalSecurityHandler(d ExternalSecurityDeps) *ExternalSecurityHandler {
	return &ExternalSecurityHandler{ent: d.Ent, bus: d.Bus, tokens: d.Tokens}
}

var _ externalapi.SecurityHandler = (*ExternalSecurityHandler)(nil)

// HandleBearerAuth authenticates the Bearer token (Authenticate) and then lets it call op only
// when it carries every scope the contract declares for op (ExternalOperationScopes, ADR 0061)
// and, for a User's own token (an Agent connection or a Personal token), when its User's current Role
// holds the Permission granting each of
// those scopes needs (memberships.MayGrant) and each Permission op itself declares
// (ExternalOperationPermissions). An operation absent from the scope table is refused to every
// token. A token that is missing, invalid, revoked or expired is ErrUnauthorized (401);
// a valid token without a scope of op is refused with 403, and a User's own token whose User's
// Role lacks the Permission with 403 permission_required; neither counts against the address's
// failed-authentication budget.
func (h *ExternalSecurityHandler) HandleBearerAuth(ctx context.Context, op externalapi.OperationName, t externalapi.BearerAuth) (context.Context, error) {
	authed, err := h.Authenticate(ctx, t)
	if err != nil {
		return ctx, err
	}
	// The answer is made at the version the credential pins, unless the request names one (ADR 0222);
	// a pin the API no longer serves is refused as a version the request names would be.
	if err := apiversion.Pin(authed, GetTokenAuth(authed).APIVersion); err != nil {
		return ctx, validation.UnknownAPIVersion(err)
	}
	if err := permitted(op, GetTokenAuth(authed)); err != nil {
		return ctx, err
	}
	return authed, nil
}

// bootstrapTokenKey is where HandleBootstrapTokenAuth keeps the presented bootstrap token.
type bootstrapTokenKeyType struct{}

var bootstrapTokenKey = bootstrapTokenKeyType{}

// HandleBootstrapTokenAuth carries the bootstrap token an initial-token request presents to its
// handler. It judges nothing: whether the token is the configured one is the apitokens module's
// call (apitokens.Module.Bootstrap), which refuses a wrong one and one that is not configured alike.
func (h *ExternalSecurityHandler) HandleBootstrapTokenAuth(ctx context.Context, _ externalapi.OperationName, t externalapi.BootstrapTokenAuth) (context.Context, error) {
	return context.WithValue(ctx, bootstrapTokenKey, t.APIKey), nil
}

// BootstrapToken is the bootstrap token HandleBootstrapTokenAuth carried, empty when none.
func BootstrapToken(ctx context.Context) string {
	v, _ := ctx.Value(bootstrapTokenKey).(string)
	return v
}

// Authenticate resolves the Bearer token to its TokenAuth whatever it is used for, and applies
// the rate limits that need it (ADR 0025): a client address that spent its failed-authentication
// budget is refused before the token is looked at, a failure counts against it, and a success
// charges the Workspace's shared /api and /mcp budget. Rejections surface as
// *ratelimit.LimitedError. A User's own token (an Agent connection or a Personal token) is admitted as the
// User's session is (admission.Module.AdmitMembership): refused with 403 second_factor_required
// once the Workspace's Two-factor requirement withholds its User (ADR 0020); the Workspace's API
// token does not meet it. /mcp authenticates its requests with it; each tool call it dispatches to
// /api carries that context, is neither authenticated nor charged again, and meets the
// operation's scopes in HandleBearerAuth.
func (h *ExternalSecurityHandler) Authenticate(ctx context.Context, t externalapi.BearerAuth) (context.Context, error) {
	if GetTokenAuth(ctx) != nil {
		return ctx, nil
	}
	authed, err := guardedAuth(ctx,
		func() (context.Context, error) { return h.authenticate(ctx, t) },
		func(limits *ratelimit.Exchange, authed context.Context) error {
			return limits.ChargeWorkspace(GetTokenAuth(authed).WorkspaceID)
		})
	if err != nil {
		return ctx, err
	}
	return authed, nil
}

// permitted reports, as a refusal, whether the token may call op: the contract must declare op,
// the token must carry each of its scopes, and the User of an Agent connection or a Personal token must
// hold, in their current Role, the Permission granting each scope needs (memberships.MayGrant) and
// each Permission op declares, so the token does no more than its User may on /site: a demotion
// takes effect on the next request.
func permitted(op externalapi.OperationName, auth *TokenAuth) error {
	required, declared := ExternalOperationScopes[op]
	if !declared {
		return ErrClosedToTokens.With(op)
	}
	if err := requireScopes(auth, required); err != nil {
		return err
	}
	if auth.Membership == nil {
		return nil
	}
	for _, p := range ExternalOperationPermissions[op] {
		if err := memberships.Require(auth.Membership.Role, p); err != nil {
			return err
		}
	}
	return nil
}

// RequireTokenScopes checks the additional scopes a specific request body needs.
func RequireTokenScopes(ctx context.Context, required ...apitokens.Scope) error {
	return requireScopes(GetTokenAuth(ctx), required)
}

func requireScopes(auth *TokenAuth, required []apitokens.Scope) error {
	missing := lo.Reject(required, func(s apitokens.Scope, _ int) bool { return HasScope(auth, s) })
	if len(missing) > 0 {
		return ErrScopeRequired.With(strings.Join(lo.Map(missing, func(s apitokens.Scope, _ int) string { return string(s) }), ", "))
	}
	if auth.Membership == nil {
		return nil
	}
	return memberships.MayGrant(auth.Membership.Role, lo.Map(required, func(s apitokens.Scope, _ int) string { return string(s) }))
}

// ErrScopeRequired refuses a valid API token an operation it lacks a scope of (403), with the
// missing scopes as its detail; ErrClosedToTokens one the contract does not open to tokens at all,
// with the operation's name.
var (
	ErrScopeRequired  = validation.Denied("auth: the API token lacks a scope this operation needs", i18n.ErrorsTokenScopeRequired)
	ErrClosedToTokens = validation.Denied("auth: the operation is not open to API tokens", i18n.ErrorsOperationClosedToTokens)
)

// guardedAuth is the sequence both token surfaces share (ADR 0025): a client address
// that spent its failed-authentication budget is refused before the credential is
// looked at, an ErrUnauthorized counts against that budget, and a success is charged
// by charge (the Workspace's budget of the surface).
func guardedAuth[T any](ctx context.Context, authenticate func() (T, error), charge func(*ratelimit.Exchange, T) error) (T, error) {
	var zero T
	limits := ratelimit.FromContext(ctx)
	if err := limits.AuthBlocked(ctx); err != nil {
		return zero, err
	}
	authed, err := authenticate()
	if errors.Is(err, ErrUnauthorized) {
		if limited := limits.AuthFailed(ctx); limited != nil {
			return zero, limited
		}
		return zero, err
	}
	if err != nil {
		return zero, err
	}
	if err := charge(limits, authed); err != nil {
		return zero, err
	}
	return authed, nil
}

func (h *ExternalSecurityHandler) authenticate(ctx context.Context, t externalapi.BearerAuth) (context.Context, error) {
	got, err := h.tokens.Authenticate(ctx, t.Token)
	if errors.Is(err, apitokens.ErrInvalidToken) {
		// Counted as a failed authentication, and answered as the refusal the module declares: 401.
		return ctx, errors.Join(ErrUnauthorized, err)
	}
	if err != nil {
		// A real DB error (timeout, pool exhaustion, ...) or a refused admission surfaces as it is,
		// not as a 401 for an otherwise-valid token.
		return ctx, err
	}
	token := got.Token
	auth := &TokenAuth{
		TokenID:         token.ID,
		WorkspaceID:     token.WorkspaceID,
		Scopes:          token.Scopes,
		APIVersion:      token.APIVersion,
		Membership:      token.Edges.Membership,
		AgentConnection: got.AgentConnection,
		Scoped:          h.bus.Act(h.ent.Scoped(token.WorkspaceID), got.Actor),
	}
	if SendLocked(auth) {
		// What an Agent connection without mcp:send writes starts nothing that sends (ADR 0132): the
		// events its writes publish carry the mark, and the Contact write reads it from ctx.
		ctx = events.SendLocked(ctx)
	}
	return WithTokenAuth(ctx, auth), nil
}

// CollectAuth holds the workspace resolved from the per-workspace collect key.
type CollectAuth struct {
	WorkspaceID int64
	// Scoped is the client confined to WorkspaceID. This file is the collect
	// API's construction point of it (ADR 0017); read it with CollectScoped.
	Scoped *ent.Scoped
}

var collectAuthKey = struct{ name string }{"collectAuth"}

func WithCollectAuth(ctx context.Context, auth *CollectAuth) context.Context {
	return context.WithValue(ctx, collectAuthKey, auth)
}

func GetCollectAuth(ctx context.Context) *CollectAuth {
	v, _ := ctx.Value(collectAuthKey).(*CollectAuth)
	return v
}

// CollectScoped returns the Workspace-scoped client of the resolved collect key. It
// is nil on an unauthenticated context; the security handler runs before every
// collect operation, so handlers can rely on it.
func CollectScoped(ctx context.Context) *ent.Scoped {
	if a := GetCollectAuth(ctx); a != nil {
		return a.Scoped
	}
	return nil
}

var hostWorkspaceKey = struct{ name string }{"hostWorkspace"}

// WithHostWorkspace marks a request that arrived on a Workspace's own Tracking host (ADR 0038,
// ADR 0059): the collect key must then be that Workspace's, so the host is no ingestion path for
// another key, and a tracked link must be one of that Workspace's.
func WithHostWorkspace(ctx context.Context, workspaceID int64) context.Context {
	return context.WithValue(ctx, hostWorkspaceKey, workspaceID)
}

// HostWorkspace is the Workspace whose Tracking host the request arrived on, 0 on the Instance's
// own host.
func HostWorkspace(ctx context.Context) int64 {
	id, _ := ctx.Value(hostWorkspaceKey).(int64)
	return id
}

// CollectSecurityHandler implements collectapi.SecurityHandler: resolves the
// per-workspace collect write-key (x-collect-key) to its workspace.
type CollectSecurityHandler struct {
	workspaces *workspaces.Module
}

func NewCollectSecurityHandler(w *workspaces.Module) *CollectSecurityHandler {
	return &CollectSecurityHandler{workspaces: w}
}

var _ collectapi.SecurityHandler = (*CollectSecurityHandler)(nil)

// HandleApiKeyAuth authenticates the collect key and applies the rate limits that
// need it (ADR 0025): a client address that spent its failed-authentication budget
// is refused before the key is looked at, a wrong key counts against it, and a
// success charges the Workspace's /collect budget. Rejections surface as
// *ratelimit.LimitedError.
func (h *CollectSecurityHandler) HandleApiKeyAuth(ctx context.Context, _ collectapi.OperationName, t collectapi.ApiKeyAuth) (context.Context, error) {
	key, err := guardedAuth(ctx,
		func() (workspaces.CollectKeyScope, error) { return h.resolve(ctx, t.APIKey) },
		func(limits *ratelimit.Exchange, key workspaces.CollectKeyScope) error {
			return limits.ChargeCollect(key.WorkspaceID)
		})
	if err != nil {
		return ctx, err
	}
	return WithCollectAuth(ctx, &CollectAuth{WorkspaceID: key.WorkspaceID, Scoped: events.Ingest(key.Scoped)}), nil
}

// FormWorkspace resolves the public Workspace configuration and scopes On-site form lookups.
func (h *CollectSecurityHandler) FormWorkspace(ctx context.Context, key string) (*ent.Scoped, bool, error) {
	k, err := h.resolve(ctx, key)
	if err != nil {
		return nil, false, err
	}
	return k.Scoped, k.RequireTrackerConsent, nil
}

// resolve asks the workspaces module what the key opens on the host the request arrived on. Its
// refusal is answered as ErrUnauthorized alone, as it always was, so it counts as a failed
// authentication and the problem keeps its detail.
func (h *CollectSecurityHandler) resolve(ctx context.Context, key string) (workspaces.CollectKeyScope, error) {
	k, err := h.workspaces.ResolveCollectKey(ctx, key, HostWorkspace(ctx))
	if errors.Is(err, workspaces.ErrInvalidCollectKey) {
		return k, ErrUnauthorized
	}
	return k, err
}

// SiteAuth holds the authenticated dashboard user resolved from the JWT cookie.
type SiteAuth struct {
	// Session is how the session began: its Method and, for a Sign-in provider login (ADR 0048),
	// the time of that login.
	sessions.Session

	// User is the session's User as the security handler loaded it: the actor of the request,
	// which a handler reads here rather than loading it again (ADR 0111).
	User *ent.User

	// Token is the session token the request carried: what binds a one-time download link to the
	// session that asked for it (ADR 0138).
	Token string
}

var siteAuthKey = struct{ name string }{"siteAuth"}

func WithSiteAuth(ctx context.Context, auth *SiteAuth) context.Context {
	return context.WithValue(ctx, siteAuthKey, auth)
}

func GetSiteAuth(ctx context.Context) *SiteAuth {
	v, _ := ctx.Value(siteAuthKey).(*SiteAuth)
	return v
}

// SiteSecurityHandler implements siteapi.SecurityHandler: validates the JWT
// cookie auth.Sessions issued and resolves the dashboard user from it.
//
// The parser enforces the token's expiry against the injected clock; there is no
// refresh (ADR 0020). The User is looked up by the id the token carries, and the token's epoch
// must equal the User's session_epoch: a bump ends every earlier session.
type SiteSecurityHandler struct {
	parser sessionParser
	users  *users.Module
}

// NewSiteSecurityHandler builds the cookie handler. now is the Instance clock the token's
// expiry is checked against, which is required. A token verifies against jwtSecret and then
// against each of verifyWith, the secondary key of a JWT secret rotation.
func NewSiteSecurityHandler(jwtSecret string, userModule *users.Module, now func() time.Time, verifyWith ...string) *SiteSecurityHandler {
	if now == nil {
		panic("auth: the site security handler needs the Instance clock")
	}
	return &SiteSecurityHandler{parser: newSessionParser(jwtSecret, verifyWith, now), users: userModule}
}

var _ siteapi.SecurityHandler = (*SiteSecurityHandler)(nil)

func (h *SiteSecurityHandler) HandleApiKeyAuth(ctx context.Context, op siteapi.OperationName, t siteapi.ApiKeyAuth) (context.Context, error) {
	u, claims, err := h.verify(ctx, t.APIKey)
	if errors.Is(err, ErrUnauthorized) && op == siteapi.SitePublicInvitationsAcceptOperation {
		// The session is optional here: a stale cookie is the same as none, so an
		// invitee with no Verified User is not blocked by it.
		return ctx, ogenerrors.ErrSkipServerSecurity
	}
	if err != nil {
		return ctx, err
	}
	return WithSiteAuth(ctx, &SiteAuth{User: u, Session: claims.session(), Token: t.APIKey}), nil
}

// Verify checks a raw session token (signature, expiry, User id and epoch) and
// returns the User it belongs to, or ErrUnauthorized.
func (h *SiteSecurityHandler) Verify(ctx context.Context, raw string) (*ent.User, error) {
	u, _, err := h.verify(ctx, raw)
	return u, err
}

// verify is Verify that also returns the token's claims.
func (h *SiteSecurityHandler) verify(ctx context.Context, raw string) (*ent.User, *SessionClaims, error) {
	claims, err := h.parser.parse(raw)
	if err != nil {
		return nil, nil, ErrUnauthorized
	}
	u, err := h.users.User(ctx, claims.UserID)
	if ent.IsNotFound(err) {
		return nil, nil, ErrUnauthorized
	}
	if err != nil {
		return nil, nil, err
	}
	if !sessions.Current(u, *claims.Epoch) {
		return nil, nil, ErrUnauthorized
	}
	return u, claims, nil
}
