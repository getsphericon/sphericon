// Package oauthclients owns the OAuth clients of the authorization server for MCP connectors
// (ADR 0016, phase 2) and what belongs to a client (ADR 0102): the client a connector registers
// (RFC 7591) or names by its Client ID Metadata Document, and the authorization code a signed-in
// User's consent records. The consent screen is a SPA route; the signed-in user's decision arrives
// through the site API and is handled by [Module.Decide], which admits the User to the Workspace
// the decision names first, as every operation of a Workspace is (admission, ADR 0061). A code is claimed by [ClaimCodeIn] only
// after its own check of the client, the redirect URI and the PKCE verifier; exchanging it for an
// Agent connection (ADR 0061), the API token the grant issues, and the Agent connection's refresh tokens are
// internal/domain/identity/apitokens's (ADR 0110); the protocol's endpoints are the driver
// internal/api/oauth.
//
// A client and its codes belong to no Workspace before a code is exchanged (a code names the
// Workspace its consent chose), so the package works on the raw *ent.Client.
package oauthclients

import (
	"cmp"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"maps"
	"net"
	"net/url"
	"slices"
	"strings"
	"time"

	"golang.org/x/oauth2"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/oauthclient"
	"github.com/getsphericon/sphericon/ent/oauthcode"
	"github.com/getsphericon/sphericon/ent/organizationoauthcode"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/domain/identity/admission"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships/access"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

// The unique constraints of the tables this package writes (ADR 0106).
var _ = db.Declare(
	db.Fault("oauth_clients_client_id_key", "Register draws the client_id at random, and a client of a metadata document is written with ON CONFLICT on its URL"),
	db.Fault("oauth_codes_code_hash_key", "the code is drawn at random and stored as its hash"),
	db.Fault("organization_oauth_codes_code_hash_key", "the code is drawn at random and stored as its hash"),
)

var (
	// ErrUnknownClient means the client_id was never registered.
	ErrUnknownClient = validation.NotFound("unknown client", i18n.ErrorsOauthClientUnknown)
	// ErrInvalidRequest means the authorization request is malformed or does not
	// match the client's registration (the message is safe to show).
	ErrInvalidRequest = validation.Refuse("invalid authorization request", i18n.ErrorsOauthRequestInvalid)
	// ErrInvalidGrant is a code or a refresh token that names no grant the token request may use:
	// unknown, expired, already used, or issued to another client or redirect URI (RFC 6749 section
	// 5.2, invalid_grant). A refresh token's refusal (internal/domain/identity/apitokens) is one too.
	ErrInvalidGrant = validation.InvalidReference("oauthclients: invalid grant", i18n.ErrorsOauthGrantInvalid)
)

// ErrSessionEnded refuses an approval made on a session that ended before its code was stored.
var ErrSessionEnded = validation.Unauthorized("oauthclients: the session ended", i18n.ErrorsUnauthorized)

var errUnknownCode = InvalidGrant("unknown or expired code")

// InvalidGrant is ErrInvalidGrant with what was wrong with the grant.
func InvalidGrant(description string) error { return ErrInvalidGrant.With(i18n.Raw(description)) }

const (
	// codeTTL is how long an authorization code can be exchanged.
	codeTTL = 5 * time.Minute

	// MaxRedirectURIs bounds the redirect URIs a client registers.
	MaxRedirectURIs = 10
	// maxClientName bounds a registered client's name; the registration protocol is not in the
	// contract, so the bound is this module's own.
	maxClientName = 100
	defaultClient = "MCP client"

	// pkce verifiers and challenges are 43-128 unreserved characters (RFC 7636).
	minPKCELength = 43
	maxPKCELength = 128
)

// Module reads and writes the OAuth clients and their codes.
type Module struct {
	ent *ent.Client
	// fetcher downloads Client ID Metadata Documents; it must be an SSRF-hardened client.
	fetcher webhook.Doer
	// bus opens the transaction that stores a code.
	bus *events.Bus
	// admit admits the User deciding to the Workspace their decision names.
	admit *admission.Module
	// orgs says who may decide for an Organization.
	orgs *organizations.Module
	// profile proves the identity of a User who approves.
	profile *users.Profile
	// issuer is this authorization server's issuer, the app's public origin.
	issuer origin.Origin
	// now is the Instance clock a code and a cached metadata document expire by.
	now func() time.Time
}

// Deps is what the module is built over: Bus opens the transaction of a code; Fetcher downloads
// Client ID Metadata Documents and must come from webhook.NewClient (NewFetcher); Admit admits the
// User whose decision Decide records; Profile proves the identity of a User who approves; Issuer is
// the app's public origin, which the authorization responses name; Now is the Instance clock.
type Deps struct {
	Client  *ent.Client
	Bus     *events.Bus
	Fetcher webhook.Doer
	Admit   *admission.Module
	// Organizations says who may consent to a connection to an Organization (ADR 0412).
	Organizations *organizations.Module
	Profile       *users.Profile
	Issuer        origin.Origin
	Now           func() time.Time
}

// New builds the module.
func New(deps Deps) *Module {
	return &Module{ent: deps.Client, bus: deps.Bus, fetcher: deps.Fetcher, admit: deps.Admit, orgs: deps.Organizations, profile: deps.Profile, issuer: deps.Issuer, now: deps.Now}
}

// Request is a validated authorization request, ready for the consent screen.
type Request struct {
	ClientName string
	// ClientHost is the host of a metadata client's client_id URL, empty for a registered client.
	ClientHost string
	// LocalRedirect is set when the redirect URI is on a loopback host, where any program
	// on the user's machine can be listening.
	LocalRedirect bool
	RedirectURI   string
	// Scopes are granted by default; SendScopes and SetupScopes only on an explicit opt-in
	// each (a box of its own on the consent screen).
	Scopes      []string
	SendScopes  []string
	SetupScopes []string
	// RequiredPermissions names, for each requested scope that needs one, the Permission a User
	// must hold to grant it (memberships.GrantPermissions, ADR 0061).
	RequiredPermissions map[string]memberships.Permission
}

// Decision is the signed-in user's answer to an authorization request. Admission is the request
// made on the User's session, naming the Workspace the Agent connection will belong to.
type Decision struct {
	// OrganizationID is the Organization the connection will belong to (ADR 0412), 0 for one to the
	// Workspace Admission names. The send, setup and Persistent approval choices mean nothing for it.
	OrganizationID int64
	ClientID       string
	RedirectURI    string
	State          string
	CodeChallenge  string
	Scope          string
	Admission      admission.Request
	Consent        bool
	// Proof is the proof of identity the User offers to approve (users.Profile.ProveIdentity). A
	// denial takes none.
	Proof     users.IdentityProof
	AllowSend bool
	// AllowPersistentApproval gives the Agent connection a Persistent approval (ADR 0365); it counts
	// only with AllowSend.
	AllowPersistentApproval bool
	AllowSetup              bool
}

// Authorization is an authorization request as the client sent it: the client, the redirect URI
// and the scope asked for (empty for the default).
type Authorization struct {
	ClientID    string
	RedirectURI string
	Scope       string
}

// Describe validates the client and redirect URI of an authorization request and
// reports what it asks for.
func (s *Module) Describe(ctx context.Context, a Authorization) (*Request, error) {
	client, err := s.Client(ctx, a.ClientID, a.RedirectURI)
	if err != nil {
		return nil, err
	}
	granted, send, setup, err := requestedScopes(a.Scope)
	if err != nil {
		return nil, err
	}
	return &Request{
		ClientName: client.Name, ClientHost: ClientHost(a.ClientID), LocalRedirect: IsLoopback(a.RedirectURI),
		RedirectURI: a.RedirectURI, Scopes: granted, SendScopes: send, SetupScopes: setup,
		RequiredPermissions: memberships.GrantRequires(slices.Concat(granted, send, setup)),
	}, nil
}

// Decide records the user's decision and returns the URL to send their browser
// to: back to the client with a one-time code, or with access_denied. The User is admitted to the
// Workspace the decision names, as Access admits the Membership of any
// operation of a Workspace: workspaces.ErrNotFound for a Workspace the User is no member of (or
// none named), then the refusals of the admission. Any member may consent, but only the scopes
// their Role may grant (memberships.MayGrant). An approval takes the User's proof of identity
// (users.Profile.ProveIdentity, ADR 0382); a denial takes none.
//
// The client is loaded first, since a metadata client is fetched from a server of its own, so
// nothing is checked about the User before a wait of its choosing. The code is stored in a
// transaction that reads the User and the Membership again (storeCode).
func (s *Module) Decide(ctx context.Context, d Decision) (string, error) {
	if d.OrganizationID != 0 {
		if d.Admission.WorkspaceID != 0 {
			return "", ErrInvalidRequest.With(i18n.Raw("a connection is of a Workspace or of an Organization, not both"))
		}
		return s.decideOrganization(ctx, d)
	}
	if d.Admission.WorkspaceID == 0 {
		return "", workspaces.ErrNotFound
	}
	client, err := s.Client(ctx, d.ClientID, d.RedirectURI)
	if err != nil {
		return "", err
	}
	admitted, err := s.admit.Admit(ctx, d.Admission)
	if err != nil {
		return "", err
	}
	if !d.Consent {
		return s.RedirectWith(d.RedirectURI, url.Values{"error": {"access_denied"}}, d.State)
	}
	if !ValidPKCE(d.CodeChallenge) {
		return "", ErrInvalidRequest.With(i18n.Raw("code_challenge must be a PKCE S256 challenge"))
	}
	granted, send, setup, err := requestedScopes(d.Scope)
	if err != nil {
		return "", err
	}
	if d.AllowSend {
		granted = append(granted, send...)
		if d.AllowPersistentApproval && len(send) > 0 {
			granted = append(granted, persistentApproval)
		}
	}
	if d.AllowSetup {
		granted = append(granted, setup...)
	}
	if err := s.profile.ProveIdentity(ctx, d.Admission.User, d.Proof); err != nil {
		return "", err
	}
	code := credentials.GenerateTokenSecret()
	err = s.storeCode(ctx, admitted, d.Admission.User, func(ts *ent.Scoped, member *ent.Membership) error {
		// Any member may consent, but only the scopes their Role may grant (ADR 0061): the consent
		// screen offers no other, and the first one beyond the Role refuses the whole decision.
		if err := memberships.MayGrant(member.Role, granted); err != nil {
			return err
		}
		return ts.OAuthCode().Create().
			SetCodeHash(credentials.HashSecret(code)).
			SetClientID(client.ID).
			SetMembershipID(member.ID).
			SetRedirectURI(d.RedirectURI).
			SetCodeChallenge(d.CodeChallenge).
			SetScopes(granted).
			SetExpiresAt(s.now().Add(codeTTL)).
			Exec(ctx)
	})
	if err != nil {
		return "", err
	}
	return s.RedirectWith(d.RedirectURI, url.Values{"code": {code}}, d.State)
}

// decideOrganization is Decide for a connection to an Organization (ADR 0412): the User is one of
// its Organization Owners (organizations.ErrNotFound without a role in it,
// organizations.ErrOwnerRequired for a Billing member). The connection takes the scopes of an
// Organization whatever the client asked for, so the code keeps none.
func (s *Module) decideOrganization(ctx context.Context, d Decision) (string, error) {
	client, err := s.Client(ctx, d.ClientID, d.RedirectURI)
	if err != nil {
		return "", err
	}
	u := d.Admission.User
	held, err := s.orgs.Admit(ctx, u.ID, d.OrganizationID)
	if err != nil {
		return "", err
	}
	if err := held.Require(orgrole.Owner); err != nil {
		return "", err
	}
	if !d.Consent {
		return s.RedirectWith(d.RedirectURI, url.Values{"error": {"access_denied"}}, d.State)
	}
	if !ValidPKCE(d.CodeChallenge) {
		return "", ErrInvalidRequest.With(i18n.Raw("code_challenge must be a PKCE S256 challenge"))
	}
	if err := s.profile.ProveIdentity(ctx, u, d.Proof); err != nil {
		return "", err
	}
	code := credentials.GenerateTokenSecret()
	err = s.bus.WithinTx(ctx, func(tx *ent.Client) error {
		unscoped, err := s.bus.UnscopedIn(tx)
		if err != nil {
			return err
		}
		if err := requireSession(ctx, unscoped, u); err != nil {
			return err
		}
		// The loss of the role, which deletes the codes, and the deletion of the Organization wait.
		if err := s.orgs.LockOwnersIn(ctx, tx, d.OrganizationID); err != nil {
			return err
		}
		if err := s.orgs.HoldIn(ctx, tx, d.OrganizationID); err != nil {
			return err
		}
		if err := s.orgs.RequireOwnerIn(ctx, tx, held); err != nil {
			return err
		}
		return unscoped.OrganizationOAuthCode.Create().
			SetCodeHash(credentials.HashSecret(code)).
			SetClientID(client.ID).
			SetOrganizationID(d.OrganizationID).
			SetUserID(u.ID).
			SetRedirectURI(d.RedirectURI).
			SetCodeChallenge(d.CodeChallenge).
			SetExpiresAt(s.now().Add(codeTTL)).
			Exec(ctx)
	})
	if err != nil {
		return "", err
	}
	return s.RedirectWith(d.RedirectURI, url.Values{"code": {code}}, d.State)
}

// requireSession locks the row of the User u for share and refuses a session that has ended since
// u was loaded (ErrSessionEnded) and a proof of identity that no longer holds against the row
// (users.RequireStillProven). A first proof of the address (ADR 0170) either commits first, and no
// code is stored, or waits and then deletes it.
func requireSession(ctx context.Context, unscoped *ent.Unscoped, u *ent.User) error {
	held, err := unscoped.User.Query().Where(user.ID(u.ID)).ForShare().Only(ctx)
	if err != nil {
		return db.NotFoundAs(err, ErrSessionEnded)
	}
	if !sessions.Current(held, u.SessionEpoch) {
		return ErrSessionEnded
	}
	return users.RequireStillProven(held, u)
}

// storeCode runs write, the insert of a code approved by the User u, in one transaction with the
// check of who approved it. It reads the User's row and then the Membership, both locked for share,
// and refuses a session that has ended since u was loaded (ErrSessionEnded), a proof of identity that
// no longer holds against the row (users.RequireStillProven) and a Membership that no
// longer has access (workspaces.ErrNotFound). A first proof of the address (ADR 0170) or a
// Deactivation either commits first, and no code is stored, or waits and then deletes it.
func (s *Module) storeCode(ctx context.Context, admitted admission.Admitted, u *ent.User, write func(ts *ent.Scoped, member *ent.Membership) error) error {
	return s.bus.WithinScopedTx(ctx, admitted.Scoped, func(ts *ent.Scoped) error {
		unscoped, err := s.bus.UnscopedIn(ts)
		if err != nil {
			return err
		}
		if err := requireSession(ctx, unscoped, u); err != nil {
			return err
		}
		member, err := ts.Membership().Query().
			Where(membership.ID(admitted.Caller.Membership.ID), access.Active()).
			ForShare().
			Only(ctx)
		if err != nil {
			return db.NotFoundAs(err, workspaces.ErrNotFound)
		}
		return write(ts, member)
	})
}

// Client loads a registered client, or the client a metadata client_id names, and checks
// redirectURI against its registered list: an exact match, never a prefix or pattern, but for the
// port of an http loopback URI (redirectURIMatches).
// ErrUnknownClient for a client_id never registered, ErrInvalidRequest for a redirect URI it
// does not list.
func (s *Module) Client(ctx context.Context, clientID, redirectURI string) (*ent.OAuthClient, error) {
	var c *ent.OAuthClient
	var err error
	if IsMetadataClientID(clientID) {
		c, err = s.metadataClient(ctx, clientID)
	} else {
		c, err = s.ent.OAuthClient.Query().Where(oauthclient.ClientID(clientID)).Only(ctx)
	}
	if err != nil {
		return nil, db.NotFoundAs(err, ErrUnknownClient)
	}
	registered := slices.ContainsFunc(c.RedirectUris, func(u string) bool { return redirectURIMatches(u, redirectURI) })
	if !registered {
		return nil, ErrInvalidRequest.With(i18n.Raw("redirect_uri is not registered for this client"))
	}
	return c, nil
}

// redirectURIMatches reports whether requested is the registered redirect URI: the same string, or,
// for http on a loopback host, the same but for the port, which a native client takes from whatever
// is free when it starts to listen (RFC 8252 section 7.3, OAuth 2.1).
func redirectURIMatches(registered, requested string) bool {
	if registered == requested {
		return true
	}
	want, loopback := withoutLoopbackPort(registered)
	got, _ := withoutLoopbackPort(requested)
	return loopback && got == want
}

// withoutLoopbackPort is raw without its port, and whether raw is http on 127.0.0.1, [::1] or
// localhost. It cuts the string rather than parse and print it again, so the rest is compared as
// written.
func withoutLoopbackPort(raw string) (string, bool) {
	for _, origin := range []string{"http://127.0.0.1", "http://[::1]", "http://localhost"} {
		rest, ok := strings.CutPrefix(raw, origin)
		if !ok {
			continue
		}
		if port, ok := strings.CutPrefix(rest, ":"); ok {
			rest = strings.TrimLeft(port, "0123456789")
		}
		if rest == "" || rest[0] == '/' || rest[0] == '?' {
			return origin + rest, true
		}
	}
	return "", false
}

// RedirectWith is redirectURI with params, the issuer and, when set, state added to its query: where
// the browser goes back to the client. A client that talks to several authorization servers checks by
// the issuer (`iss`, RFC 9207) that the one it asked is the one that answered.
func (s *Module) RedirectWith(redirectURI string, params url.Values, state string) (string, error) {
	u, err := url.Parse(redirectURI)
	if err != nil {
		return "", ErrInvalidRequest.With(i18n.Raw("bad redirect_uri"))
	}
	q := u.Query()
	maps.Copy(q, params)
	q.Set("iss", s.issuer.String())
	if state != "" {
		q.Set("state", state)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// ValidPKCE reports whether s has the shape of a PKCE verifier or S256 challenge: 43 to 128
// unreserved characters (RFC 7636).
func ValidPKCE(s string) bool {
	if len(s) < minPKCELength || len(s) > maxPKCELength {
		return false
	}
	for _, r := range s {
		ok := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("-._~", r)
		if !ok {
			return false
		}
	}
	return true
}

// The refusals of a registration's redirect URIs (RFC 7591 invalid_redirect_uri).

// The OAuth words of the one client kind this server registers (ADR 0016): a public client, which
// authenticates at the token endpoint with nothing (AuthMethodNone), takes the authorization code
// (ResponseTypeCode) and proves it with PKCE's S256 (PKCEMethodS256).
const (
	AuthMethodNone   = "none"
	ResponseTypeCode = "code"
	PKCEMethodS256   = "S256"

	GrantAuthorizationCode = "authorization_code"
)

// The refusals of the OAuth endpoints' policy (CheckRegistration, CheckAuthorize); each message is
// the description the endpoint returns.
var (
	ErrAuthMethodUnsupported = errors.New("only token_endpoint_auth_method none is supported (public clients with PKCE)")
	ErrGrantTypeUnsupported  = errors.New("grant_types must include authorization_code")
	ErrResponseTypeInvalid   = errors.New("response_type must be code")
	ErrPKCERequired          = errors.New("PKCE with code_challenge_method S256 is required")
	ErrResourceUnknown       = errors.New("unknown resource")
)

// CheckRegistration refuses the client metadata of a registration that asks for a kind of client
// this server does not register: an authentication method other than none, or grant types that
// leave out authorization_code. Absent values take the defaults (ErrAuthMethodUnsupported,
// ErrGrantTypeUnsupported).
func CheckRegistration(authMethod string, grantTypes []string) error {
	if authMethod != "" && authMethod != AuthMethodNone {
		return ErrAuthMethodUnsupported
	}
	if len(grantTypes) > 0 && !slices.Contains(grantTypes, GrantAuthorizationCode) {
		return ErrGrantTypeUnsupported
	}
	return nil
}

// AuthorizeRequest is the parameters of an authorization request that CheckAuthorize reads, as the
// client sent them.
type AuthorizeRequest struct {
	ResponseType        string
	CodeChallengeMethod string
	CodeChallenge       string
	Resource            string
}

// CheckAuthorize refuses an authorization request that is not a code request with PKCE's S256, or
// whose resource indicator (RFC 8707), when sent, is not the protected resource; an absent one is
// accepted (ErrResponseTypeInvalid, ErrPKCERequired, ErrResourceUnknown).
func CheckAuthorize(req AuthorizeRequest, protected string) error {
	switch {
	case req.ResponseType != ResponseTypeCode:
		return ErrResponseTypeInvalid
	case req.CodeChallengeMethod != PKCEMethodS256 || !ValidPKCE(req.CodeChallenge):
		return ErrPKCERequired
	case req.Resource != "" && req.Resource != protected:
		return ErrResourceUnknown
	}
	return nil
}

// fieldRedirectURIs is the client metadata field of the redirect URIs (RFC 7591): the dynamic
// registration is OAuth's endpoint, outside the contract, so its field names are the RFC's.
const fieldRedirectURIs = "redirect_uris"

var (
	// ErrRedirectURIsCount is a registration with no redirect URI or more than MaxRedirectURIs.
	ErrRedirectURIsCount = validation.RefuseField(fieldRedirectURIs, "oauthclients: wrong number of redirect URIs",
		i18n.ErrorsOauthRedirectUrisCount)
	// ErrRedirectURIInvalid is a redirect URI ValidRedirectURI refuses.
	ErrRedirectURIInvalid = validation.RefuseField(fieldRedirectURIs, "oauthclients: invalid redirect URI",
		i18n.ErrorsOauthRedirectUriInvalid)
)

// Register stores a client of dynamic client registration (RFC 7591) under a fresh client_id:
// named name, trimmed and bounded (a blank name is "MCP client"), and allowed those of
// redirectURIs that ValidRedirectURI accepts, which the stored client lists (RFC 7591 section 3.2.1
// lets the server replace requested values). One to MaxRedirectURIs are sent, and one at least is
// accepted (ErrRedirectURIsCount, ErrRedirectURIInvalid).
func (s *Module) Register(ctx context.Context, name string, redirectURIs []string) (*ent.OAuthClient, error) {
	if len(redirectURIs) == 0 || len(redirectURIs) > MaxRedirectURIs {
		return nil, ErrRedirectURIsCount.Args(map[string]any{"Max": MaxRedirectURIs})
	}
	accepted := acceptedRedirectURIs(redirectURIs)
	if len(accepted) == 0 {
		return nil, ErrRedirectURIInvalid
	}
	return s.ent.OAuthClient.Create().
		SetClientID(rand.Text()).
		SetName(clientName(name)).
		SetRedirectUris(accepted).
		Save(ctx)
}

// clientName is the name a client is stored with: raw trimmed and bounded, "MCP client" when
// that leaves none.
func clientName(raw string) string {
	return cmp.Or(lo.Substring(strings.TrimSpace(raw), 0, maxClientName), defaultClient)
}

// CodeClaim is a token request with an authorization code: the code, the client it was issued
// to, the redirect URI of the authorization request and the PKCE verifier.
type CodeClaim struct {
	Code        string
	ClientID    string
	RedirectURI string
	Verifier    string
}

// ClaimCodeIn spends the authorization code of the claim c on the transaction tx, at the module's
// clock, and returns it with its client loaded: the grant the consent recorded, whose Workspace it names. The code is
// read by its secret on the raw client, the Workspace coming from the row. It checks the request
// first (the client and the redirect URI of the authorization request, and the PKCE verifier against
// the code's challenge), so a refused request leaves the code to the right one; then it marks the
// code used through the scope of the code's Workspace, so it is exchanged once. ErrInvalidGrant for an unknown, expired or
// used code, one a concurrent request claimed first, or a request it was not issued for.
func (s *Module) ClaimCodeIn(ctx context.Context, unscoped *ent.Unscoped, c CodeClaim) (*ent.OAuthCode, error) {
	now := s.now()
	grant, err := unscoped.OAuthCode.Query().
		Where(oauthcode.CodeHash(credentials.HashSecret(c.Code))).
		WithClient().
		Only(ctx)
	if err != nil {
		return nil, db.NotFoundAs(err, errUnknownCode)
	}

	if err := checkClaim(c, grant.Edges.Client, grant.RedirectURI, grant.CodeChallenge); err != nil {
		return nil, err
	}

	// Single use: only the request that flips used_at wins.
	err = lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		claimed, err := unscoped.Scoped(grant.WorkspaceID).OAuthCode().Update().
			Where(oauthcode.ID(grant.ID), oauthcode.UsedAtIsNil(), oauthcode.ExpiresAtGT(now)).
			SetUsedAt(now).
			Save(ctx)
		return claimed > 0, err
	})
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return nil, errUnknownCode
	}
	if err != nil {
		return nil, err
	}
	return grant, nil
}

// checkClaim holds a token request to what the code was approved for: its client, redirect URI and
// PKCE challenge.
func checkClaim(c CodeClaim, client *ent.OAuthClient, redirectURI, challenge string) error {
	switch {
	case client.ClientID != c.ClientID, redirectURI != c.RedirectURI:
		return InvalidGrant("client or redirect_uri does not match the authorization request")
	case !ValidPKCE(c.Verifier),
		subtle.ConstantTimeCompare([]byte(oauth2.S256ChallengeFromVerifier(c.Verifier)), []byte(challenge)) != 1:
		return InvalidGrant("code_verifier does not match")
	}
	return nil
}

// OrganizationCode is the Organization's authorization code whose secret code is, with its client,
// claimed or not; ent's not-found error for a code that is no Organization's.
func (s *Module) OrganizationCode(ctx context.Context, unscoped *ent.Unscoped, code string) (*ent.OrganizationOAuthCode, error) {
	return unscoped.OrganizationOAuthCode.Query().
		Where(organizationoauthcode.CodeHash(credentials.HashSecret(code))).
		WithClient().
		Only(ctx)
}

// ClaimOrganizationCodeIn is ClaimCodeIn for grant, the Organization's code OrganizationCode read
// on the same transaction.
func (s *Module) ClaimOrganizationCodeIn(ctx context.Context, unscoped *ent.Unscoped, grant *ent.OrganizationOAuthCode, c CodeClaim) error {
	now := s.now()
	if err := checkClaim(c, grant.Edges.Client, grant.RedirectURI, grant.CodeChallenge); err != nil {
		return err
	}
	err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		claimed, err := unscoped.OrganizationOAuthCode.Update().
			Where(organizationoauthcode.ID(grant.ID), organizationoauthcode.UsedAtIsNil(), organizationoauthcode.ExpiresAtGT(now)).
			SetUsedAt(now).
			Save(ctx)
		return claimed > 0, err
	})
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return errUnknownCode
	}
	return err
}

// UnknownCode refuses a token request whose code names no grant.
func UnknownCode() error { return errUnknownCode }

// OrganizationCodes selects authorization codes of Organizations: those of the Organization
// OrganizationID, those the User UserID approved, or with both the User's for that Organization.
type OrganizationCodes struct {
	OrganizationID int64
	UserID         int64
}

// EndOrganizationCodesIn deletes, on tx, the codes of which, so none of them is exchanged any more.
// An exchange that has claimed one is waited for, so whoever ends the connections next finds the one
// it issued.
func (s *Module) EndOrganizationCodesIn(ctx context.Context, tx events.InTx, which OrganizationCodes) error {
	unscoped, err := s.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	var where []predicate.OrganizationOAuthCode
	if which.OrganizationID != 0 {
		where = append(where, organizationoauthcode.OrganizationID(which.OrganizationID))
	}
	if which.UserID != 0 {
		where = append(where, organizationoauthcode.UserID(which.UserID))
	}
	if len(where) == 0 {
		return errors.New("oauthclients: no codes are selected")
	}
	_, err = unscoped.OrganizationOAuthCode.Delete().Where(where...).Exec(ctx)
	return err
}

// EndCodesOfUser deletes the authorization codes the User approved in the Workspace s, so none of them
// is exchanged any more. An exchange that has claimed one is waited for, so whoever revokes the User's
// tokens next (apitokens.Module.RevokeOfUser) finds the Agent connection it issued.
func (s *Module) EndCodesOfUser(ctx context.Context, scoped *ent.Scoped, userID int64) error {
	_, err := scoped.OAuthCode().Delete().Where(oauthcode.HasMembershipWith(membership.UserID(userID))).Exec(ctx)
	return err
}

// acceptedRedirectURIs are those of uris that ValidRedirectURI accepts, in their order.
func acceptedRedirectURIs(uris []string) []string {
	return lo.Filter(uris, func(u string, _ int) bool { return ValidRedirectURI(u) })
}

// ValidRedirectURI accepts https URLs and http on a loopback host, with no fragment (RFC 6749
// 3.1.2, OAuth 2.1).
func ValidRedirectURI(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Fragment != "" || u.User != nil {
		return false
	}
	switch u.Scheme {
	case "https":
		return true
	case "http":
		return IsLoopback(raw)
	}
	return false
}

// IsLoopback reports whether a redirect URI points at this machine.
func IsLoopback(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := u.Hostname()
	ip := net.ParseIP(host)
	return host == "localhost" || ip != nil && ip.IsLoopback()
}
