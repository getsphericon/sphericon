// Package auth holds the security handlers of the API surfaces (session cookie, API token, collect
// key), the session issuer and the cookies the sign-in flows set.
package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationtokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

// ErrUnauthorized is returned by security handlers when a request is not authorized.
var ErrUnauthorized = validation.Unauthorized("unauthorized", i18n.ErrorsUnauthorized)

// TokenAuth holds the authenticated api-token context for external API requests.
type TokenAuth struct {
	TokenID     int64
	WorkspaceID int64
	Scopes      []string
	// ExpiresAt is when the token stops authenticating, nil for never.
	ExpiresAt *time.Time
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
	Scoped *scoped.Scoped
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
// domain modules; they never build a *scoped.Scoped from an id themselves.
func TokenScoped(ctx context.Context) *scoped.Scoped {
	if a := GetTokenAuth(ctx); a != nil {
		return a.Scoped
	}
	return nil
}

// ExternalSecurityHandler authenticates raw Bearer tokens.
type ExternalSecurityHandler struct {
	ent                *scoped.Unscoped
	bus                *events.Bus
	tokens             *apitokens.Module
	organizationTokens *organizationtokens.Module
}

// ExternalSecurityDeps is what the Bearer-token handler is built from.
type ExternalSecurityDeps struct {
	// Ent builds the scope of the token's Workspace (ADR 0017).
	Ent *scoped.Unscoped
	// Bus opens the transactions of audited writes made under the token (ADR 0022).
	Bus *events.Bus
	// Tokens accepts the token and names who acts with it (apitokens.Module.Authenticate).
	Tokens *apitokens.Module
	// OrganizationTokens accepts an Organization token (ADR 0412).
	OrganizationTokens *organizationtokens.Module
}

// NewExternalSecurityHandler builds the Bearer-token handler.
func NewExternalSecurityHandler(d ExternalSecurityDeps) *ExternalSecurityHandler {
	return &ExternalSecurityHandler{ent: d.Ent, bus: d.Bus, tokens: d.Tokens, organizationTokens: d.OrganizationTokens}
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
// operation's scopes in the external driver. An Organization token or an agent connection to an
// Organization is no Workspace's: a valid one is refused with ErrAPITokenRequired (ADR 0412), and
// /mcp takes it through AuthenticateMCP.
func (h *ExternalSecurityHandler) Authenticate(ctx context.Context, raw string) (context.Context, error) {
	if GetTokenAuth(ctx) != nil {
		return ctx, nil
	}
	if GetOrganizationTokenAuth(ctx) != nil {
		return ctx, ErrAPITokenRequired
	}
	if credentials.OrganizationToken.Parse(raw) != nil {
		if _, err := h.organizationToken(ctx, raw); err != nil {
			return ctx, err
		}
		return ctx, ErrAPITokenRequired
	}
	authed, err := guardedAuth(ctx,
		func() (context.Context, error) { return h.authenticate(ctx, raw) },
		func(limits *ratelimit.Exchange, authed context.Context) error {
			return limits.ChargeWorkspace(GetTokenAuth(authed).WorkspaceID)
		})
	if err != nil {
		return ctx, err
	}
	return authed, nil
}

// AuthenticateMCP is Authenticate for /mcp, which takes a credential of either kind: an
// Organization token or an agent connection to an Organization resolves to its
// OrganizationTokenAuth (ADR 0412).
func (h *ExternalSecurityHandler) AuthenticateMCP(ctx context.Context, raw string) (context.Context, error) {
	if credentials.OrganizationToken.Parse(raw) != nil {
		return h.organizationToken(ctx, raw)
	}
	return h.Authenticate(ctx, raw)
}

// OrganizationTokenAuth is the authenticated Organization token or agent connection of a request
// (ADR 0412). It is
// no TokenAuth: it has no Workspace, so what reads a Workspace's token finds none.
type OrganizationTokenAuth struct {
	TokenID int64
	// Caller is the credential as who acts in its Organization: an Organization token acts with no
	// User and is the actor, an agent connection acts for its User.
	Caller organizations.Caller
	Scopes []string
	// AgentConnection is true for an agent connection, which /mcp alone accepts.
	AgentConnection bool
	// MadeByID is the User who made the token, nil once they are deleted.
	MadeByID   *int64
	APIVersion apiversion.Version
}

var organizationTokenAuthKey = struct{ name string }{"organizationTokenAuth"}

// GetOrganizationTokenAuth is the Organization token of the request, nil when it has none.
func GetOrganizationTokenAuth(ctx context.Context) *OrganizationTokenAuth {
	v, _ := ctx.Value(organizationTokenAuthKey).(*OrganizationTokenAuth)
	return v
}

// AuthenticateOrganization resolves the Bearer token of an operation of an Organization to its
// OrganizationTokenAuth, under the rate limits Authenticate applies, charged to the Organization.
// A valid token of a Workspace is refused with ErrOrganizationTokenRequired (403), and an agent
// connection's token that a request brings from outside with ErrIssuedForMCP.
func (h *ExternalSecurityHandler) AuthenticateOrganization(ctx context.Context, raw string) (context.Context, error) {
	if GetOrganizationTokenAuth(ctx) != nil {
		return ctx, nil
	}
	if credentials.OrganizationToken.Parse(raw) == nil {
		if _, err := h.Authenticate(ctx, raw); err != nil {
			return ctx, err
		}
		return ctx, ErrOrganizationTokenRequired
	}
	authed, err := h.organizationToken(ctx, raw)
	if err != nil {
		return ctx, err
	}
	if GetOrganizationTokenAuth(authed).AgentConnection {
		return ctx, ErrIssuedForMCP
	}
	return authed, nil
}

// organizationToken is AuthenticateOrganization for a value shaped like an Organization token.
func (h *ExternalSecurityHandler) organizationToken(ctx context.Context, raw string) (context.Context, error) {
	return guardedAuth(ctx,
		func() (context.Context, error) {
			got, err := h.organizationTokens.Authenticate(ctx, raw)
			if errors.Is(err, organizationtokens.ErrInvalidToken) {
				return ctx, errors.Join(err, ErrUnauthorized)
			}
			if err != nil {
				return ctx, err
			}
			token := got.Token
			marked := events.WithChangeSource(ctx, events.TokenSource(got.Actor.Credential.Kind, token.ID))
			return context.WithValue(marked, organizationTokenAuthKey, &OrganizationTokenAuth{
				TokenID: token.ID,
				// What an operation of an Organization may do is the token's scopes' to say: its caller
				// stands where an Organization Owner does.
				Caller:          organizations.Caller{OrganizationID: token.OrganizationID, UserID: got.UserID, TokenID: token.ID, Role: orgrole.Owner, Actor: got.Actor},
				AgentConnection: got.UserID != 0,
				Scopes:          token.Scopes,
				MadeByID:        token.CreatedByID,
				APIVersion:      token.APIVersion,
			}), nil
		},
		func(limits *ratelimit.Exchange, authed context.Context) error {
			return limits.ChargeOrganization(GetOrganizationTokenAuth(authed).Caller.OrganizationID)
		})
}

// RequireOrganizationScopes is nil when the Organization token of ctx carries each scope an
// operation declares.
func RequireOrganizationScopes(ctx context.Context, required []organizationtokens.Scope) error {
	token := GetOrganizationTokenAuth(ctx)
	missing := lo.Reject(required, func(s organizationtokens.Scope, _ int) bool { return lo.Contains(token.Scopes, string(s)) })
	if len(missing) == 0 {
		return nil
	}
	return ErrScopeRequired.With(i18n.Raw(strings.Join(lo.Map(missing, func(s organizationtokens.Scope, _ int) string { return string(s) }), ", ")))
}

// RequireTokenScopes checks the additional scopes a specific request body needs.
func RequireTokenScopes(ctx context.Context, required ...apitokens.Scope) error {
	auth := GetTokenAuth(ctx)
	missing := lo.Reject(required, func(s apitokens.Scope, _ int) bool { return HasScope(auth, s) })
	if len(missing) > 0 {
		return ErrScopeRequired.With(i18n.Raw(strings.Join(lo.Map(missing, func(s apitokens.Scope, _ int) string { return string(s) }), ", ")))
	}
	if auth.Membership == nil {
		return nil
	}
	return memberships.MayGrant(auth.Membership.Role, lo.Map(required, func(s apitokens.Scope, _ int) string { return string(s) }))
}

// RequireAccess is nil when the authenticated token may call an operation the contract declares scopes
// and permissions for (ADR 0061): it carries each scope, and the User of an Agent connection or a
// Personal token holds, in their current Role, the Permission each scope needs and each of
// permissions. /api refuses a call by it and /mcp lists a tool by it.
func RequireAccess(ctx context.Context, scopes []apitokens.Scope, permissions []memberships.Permission) error {
	if err := RequireTokenScopes(ctx, scopes...); err != nil {
		return err
	}
	token := GetTokenAuth(ctx)
	if token.Membership == nil {
		return nil
	}
	for _, p := range permissions {
		if err := memberships.Require(token.Membership.Role, p); err != nil {
			return err
		}
	}
	return nil
}

// ErrScopeRequired refuses a valid API token an operation it lacks a scope of (403), with the
// missing scopes as its detail.
var ErrScopeRequired = validation.Denied("auth: the API token lacks a scope this operation needs", i18n.ErrorsTokenScopeRequired)

// ErrIssuedForMCP refuses an Agent connection's token a request to /api from outside (403, not 401,
// so its client does not refresh a token that is good): it was issued for the /mcp resource (ADR 0016).
var ErrIssuedForMCP = validation.Denied("auth: the token was issued for /mcp", i18n.ErrorsTokenIssuedForMcp)

// ErrOrganizationTokenRequired refuses a Workspace's token an operation of an Organization, and
// ErrAPITokenRequired an Organization token anything else (403, ADR 0412): each names the
// credential the operation takes.
var (
	ErrOrganizationTokenRequired = validation.Denied("auth: the operation takes an Organization token", i18n.ErrorsOrganizationTokenRequired).
					Coded(validation.CodeOrganizationTokenRequired)
	ErrAPITokenRequired = validation.Denied("auth: the operation takes a Workspace's token", i18n.ErrorsApiTokenRequired).
				Coded(validation.CodeAPITokenRequired)
)

// AuthenticateAPI is Authenticate for /api: it refuses an Agent connection's token that a request
// brings from outside (ErrIssuedForMCP). A call /mcp dispatches in the process comes authenticated,
// and so does the second look at a request the Idempotency-Key was read from.
func (h *ExternalSecurityHandler) AuthenticateAPI(ctx context.Context, raw string) (context.Context, error) {
	dispatched := GetTokenAuth(ctx) != nil
	authed, err := h.Authenticate(ctx, raw)
	if err != nil {
		return ctx, err
	}
	if !dispatched && GetTokenAuth(authed).AgentConnection {
		return ctx, ErrIssuedForMCP
	}
	return authed, nil
}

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

func (h *ExternalSecurityHandler) authenticate(ctx context.Context, raw string) (context.Context, error) {
	got, err := h.tokens.Authenticate(ctx, raw)
	if errors.Is(err, apitokens.ErrInvalidToken) {
		// Counted as a failed authentication, and answered as the refusal the module declares: 401.
		return ctx, errors.Join(err, ErrUnauthorized)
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
		ExpiresAt:       token.ExpiresAt,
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
	// The events the request publishes say which kind of credential made the change (ADR 0421), and name the
	// Workspace's API token alone, whose changes a Webhook endpoint may leave out (ADR 0420).
	ctx = events.WithChangeSource(ctx, events.TokenSource(got.Actor.Credential.Kind, token.ID))
	return WithTokenAuth(ctx, auth), nil
}

// CollectAuth holds the workspace resolved from the per-workspace collect key.
type CollectAuth struct {
	WorkspaceID int64
	// Scoped is the client confined to WorkspaceID. This file is the collect
	// API's construction point of it (ADR 0017); read it with CollectScoped.
	Scoped *scoped.Scoped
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
func CollectScoped(ctx context.Context) *scoped.Scoped {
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

// CollectSecurityHandler resolves the
// per-workspace collect write-key (x-collect-key) to its workspace.
type CollectSecurityHandler struct {
	workspaces *workspaces.Module
}

func NewCollectSecurityHandler(w *workspaces.Module) *CollectSecurityHandler {
	return &CollectSecurityHandler{workspaces: w}
}

// Authenticate authenticates the collect key and applies the rate limits that
// need it (ADR 0025): a client address that spent its failed-authentication budget
// is refused before the key is looked at, a wrong key counts against it, and a
// success charges the Workspace's /collect budget. Rejections surface as
// *ratelimit.LimitedError.
func (h *CollectSecurityHandler) Authenticate(ctx context.Context, raw string) (context.Context, error) {
	key, err := guardedAuth(ctx,
		func() (workspaces.CollectKeyScope, error) { return h.resolve(ctx, raw) },
		func(limits *ratelimit.Exchange, key workspaces.CollectKeyScope) error {
			return limits.ChargeCollect(key.WorkspaceID)
		})
	if err != nil {
		return ctx, err
	}
	return WithCollectAuth(ctx, &CollectAuth{WorkspaceID: key.WorkspaceID, Scoped: events.Ingest(key.Scoped)}), nil
}

// FormWorkspace resolves the public Workspace configuration and scopes On-site form lookups.
func (h *CollectSecurityHandler) FormWorkspace(ctx context.Context, key string) (*scoped.Scoped, bool, error) {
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

// SiteSecurityHandler validates the JWT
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

// Authenticate verifies the session and carries the resolved User and session in the context.
func (h *SiteSecurityHandler) Authenticate(ctx context.Context, raw string) (context.Context, error) {
	u, claims, err := h.verify(ctx, raw)
	if err != nil {
		return ctx, err
	}
	return WithSiteAuth(ctx, &SiteAuth{User: u, Session: claims.session(), Token: raw}), nil
}

// verify checks a raw session token (signature, expiry, User id and epoch) and
// returns the User it belongs to and the token's claims, or ErrUnauthorized.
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
