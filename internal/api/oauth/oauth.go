// Package oauth is the OAuth 2.1 authorization server for MCP connectors (ADR 0016, phase 2), a
// driver beside the API surfaces (ADR 0102): it serves the protocol's endpoints, the discovery
// documents (RFC 9728, RFC 8414), dynamic client registration (RFC 7591) through the OAuth clients
// module, the authorize step that hands the browser to the SPA consent screen, and the token
// endpoint, whose exchange of a code or a refresh token for an Agent connection is
// internal/domain/identity/apitokens's.
package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/oauthex"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/oauthclients"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationtokens"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/usecase/organizationaccess"
)

// The endpoints the Go binary serves, each registered and linked to from the one value. The
// consent screen is the SPA's page pagelinks.OauthConsent.
var (
	resourceMetadataEndpoint = applink.NewEndpoint("/.well-known/oauth-protected-resource")
	// mcpResourceMetadataEndpoint is the protected resource metadata of /mcp: RFC 9728 inserts the
	// resource's path after the well-known prefix.
	mcpResourceMetadataEndpoint = applink.NewEndpoint("/.well-known/oauth-protected-resource" + paths.MCP)
	authServerEndpoint          = applink.NewEndpoint("/.well-known/oauth-authorization-server")
	registerEndpoint            = applink.NewEndpoint("/oauth/register")
	authorizeEndpoint           = applink.NewEndpoint("/oauth/authorize")
	tokenEndpoint               = applink.NewEndpoint("/oauth/token")
)

// ResourceURL is the canonical URI of the protected MCP resource, served from
// the MCP origin (the app origin unless SPHERICON_MCP_URL gives MCP its own host).
func ResourceURL(mcpOrigin origin.Origin) string { return applink.At(paths.MCP).On(mcpOrigin) }

// ResourceMetadataURL is where /mcp points unauthenticated clients (RFC 9728),
// on the MCP origin.
func ResourceMetadataURL(mcpOrigin origin.Origin) string {
	return mcpResourceMetadataEndpoint.Link().On(mcpOrigin)
}

const grantRefreshToken = "refresh_token"

// Server serves the OAuth protocol endpoints.
type Server struct {
	agentConnections *apitokens.Module
	// organizations exchanges the grants of connections to an Organization (ADR 0412).
	organizations *organizationtokens.Module
	// organizationAccess refreshes them: a replayed refresh token ends more than the connection.
	organizationAccess *organizationaccess.UseCase
	clients            *oauthclients.Module
	issuer             origin.Origin
	resource           string
}

// New builds the server over the API tokens module, which exchanges a grant for an Agent connection, and
// the OAuth clients module; appURL is the public origin and the OAuth issuer, and mcpURL the origin
// of the MCP resource (the same as appURL on a single host).
func New(agentConnections *apitokens.Module, organizations *organizationtokens.Module, organizationAccess *organizationaccess.UseCase, clients *oauthclients.Module, appURL, mcpURL origin.Origin) *Server {
	return &Server{agentConnections: agentConnections, organizations: organizations, organizationAccess: organizationAccess, clients: clients, issuer: appURL, resource: ResourceURL(mcpURL)}
}

// Mount registers discovery, registration, authorize and token endpoints.
func (s *Server) Mount(mux *http.ServeMux) {
	prm := auth.ProtectedResourceMetadataHandler(&oauthex.ProtectedResourceMetadata{
		Resource:               s.resource,
		AuthorizationServers:   []string{s.issuer.String()},
		ScopesSupported:        oauthclients.SupportedScopes(),
		BearerMethodsSupported: []string{"header"},
		ResourceName:           "sphericon",
	})
	// RFC 9728 inserts the resource path after the well-known prefix; the bare
	// path is served too for clients that probe the origin.
	mux.Handle(resourceMetadataEndpoint.Pattern(http.MethodGet), prm)
	mux.Handle(mcpResourceMetadataEndpoint.Pattern(http.MethodGet), prm)
	mux.HandleFunc(authServerEndpoint.Pattern(http.MethodGet), s.authServerMetadata)
	mux.HandleFunc(registerEndpoint.Pattern(http.MethodPost), s.register)
	mux.HandleFunc(authorizeEndpoint.Pattern(http.MethodGet), s.authorize)
	mux.HandleFunc(tokenEndpoint.Pattern(http.MethodPost), s.token)
}

func (s *Server) authServerMetadata(w http.ResponseWriter, r *http.Request) {
	meta := oauthex.AuthServerMeta{
		Issuer:                                     s.issuer.String(),
		AuthorizationEndpoint:                      authorizeEndpoint.Link().On(s.issuer),
		TokenEndpoint:                              tokenEndpoint.Link().On(s.issuer),
		RegistrationEndpoint:                       registerEndpoint.Link().On(s.issuer),
		ScopesSupported:                            oauthclients.SupportedScopes(),
		ResponseTypesSupported:                     []string{oauthclients.ResponseTypeCode},
		GrantTypesSupported:                        []string{oauthclients.GrantAuthorizationCode, grantRefreshToken},
		TokenEndpointAuthMethodsSupported:          []string{oauthclients.AuthMethodNone},
		CodeChallengeMethodsSupported:              []string{oauthclients.PKCEMethodS256},
		ClientIDMetadataDocumentSupported:          true,
		AuthorizationResponseIssParameterSupported: true,
	}
	w.Header().Set("Access-Control-Allow-Origin", "*")
	writeJSON(r.Context(), w, http.StatusOK, meta)
}

// register implements RFC 7591 dynamic client registration for public clients.
func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var meta oauthex.ClientRegistrationMetadata
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&meta); err != nil {
		registrationError(r.Context(), w, errInvalidClientMetadata, "body must be a JSON object")
		return
	}
	if err := oauthclients.CheckRegistration(meta.TokenEndpointAuthMethod, meta.GrantTypes); err != nil {
		registrationError(r.Context(), w, errInvalidClientMetadata, err.Error())
		return
	}

	row, err := s.clients.Register(r.Context(), meta.ClientName, meta.RedirectURIs)
	if errors.Is(err, oauthclients.ErrRedirectURIsCount) || errors.Is(err, oauthclients.ErrRedirectURIInvalid) {
		// RFC 7591 names the error of a refused redirect URI; the module's message says why.
		registrationError(r.Context(), w, errInvalidRedirectURI, validation.MessageIn(i18n.English, err))
		return
	}
	if err != nil {
		writeOAuthError(r.Context(), w, http.StatusInternalServerError, errServerError, "")
		return
	}

	resp := oauthex.ClientRegistrationResponse{
		RedirectURIs:            row.RedirectUris,
		TokenEndpointAuthMethod: oauthclients.AuthMethodNone,
		GrantTypes:              []string{oauthclients.GrantAuthorizationCode, grantRefreshToken},
		ResponseTypes:           []string{oauthclients.ResponseTypeCode},
		ClientName:              row.Name,
		ClientID:                row.ClientID,
		ClientIDIssuedAt:        row.CreatedAt,
	}
	w.Header().Set("Access-Control-Allow-Origin", "*")
	writeJSON(r.Context(), w, http.StatusCreated, &resp)
}

// authorize validates the request and hands the browser to the SPA consent
// screen, which asks the signed-in user and posts the decision to the site API.
func (s *Server) authorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	redirectURI := q.Get("redirect_uri")

	// Until the client and redirect URI check out, errors must not redirect.
	if _, err := s.clients.Client(r.Context(), q.Get("client_id"), redirectURI); err != nil {
		if errors.Is(err, oauthclients.ErrUnknownClient) || errors.Is(err, oauthclients.ErrInvalidRequest) {
			writeOAuthError(r.Context(), w, http.StatusBadRequest, errInvalidRequest, err.Error())
			return
		}
		writeOAuthError(r.Context(), w, http.StatusInternalServerError, errServerError, "")
		return
	}
	if kind, msg := checkAuthorizeParams(q, s.resource); msg != "" {
		target, err := s.clients.RedirectWith(redirectURI, url.Values{"error": {string(kind)}, "error_description": {msg}}, q.Get("state"))
		if err != nil {
			writeOAuthError(r.Context(), w, http.StatusBadRequest, kind, msg)
			return
		}
		http.Redirect(w, r, target, http.StatusFound)
		return
	}
	http.Redirect(w, r, pagelinks.OauthConsent().With(q).On(s.issuer), http.StatusFound)
}

// checkAuthorizeParams returns the OAuth error code and description for an
// invalid authorization request (oauthclients.CheckAuthorize holds the policy).
func checkAuthorizeParams(q url.Values, resource string) (kind errorCode, msg string) {
	err := oauthclients.CheckAuthorize(oauthclients.AuthorizeRequest{
		ResponseType: q.Get("response_type"), CodeChallengeMethod: q.Get("code_challenge_method"),
		CodeChallenge: q.Get("code_challenge"), Resource: q.Get("resource"),
	}, resource)
	switch {
	case err == nil:
		return "", ""
	case errors.Is(err, oauthclients.ErrResourceUnknown):
		return errInvalidTarget, err.Error()
	}
	return errInvalidRequest, err.Error()
}

// token serves the token endpoint: the authorization_code grant mints the Agent connection, the
// refresh_token grant rotates it.
func (s *Server) token(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeOAuthError(r.Context(), w, http.StatusBadRequest, errInvalidRequest, "body must be form encoded")
		return
	}
	if res := r.PostForm.Get("resource"); res != "" && res != s.resource {
		writeOAuthError(r.Context(), w, http.StatusBadRequest, errInvalidTarget, "unknown resource")
		return
	}

	var (
		out *apitokens.Issued
		err error
	)
	switch r.PostForm.Get("grant_type") {
	case oauthclients.GrantAuthorizationCode:
		out, err = s.exchangeCode(r.Context(), oauthclients.CodeClaim{
			Code: r.PostForm.Get("code"), ClientID: r.PostForm.Get("client_id"),
			RedirectURI: r.PostForm.Get("redirect_uri"), Verifier: r.PostForm.Get("code_verifier"),
		})
	case grantRefreshToken:
		out, err = s.refresh(r.Context(), apitokens.RefreshInput{
			RefreshToken: r.PostForm.Get("refresh_token"), ClientID: r.PostForm.Get("client_id"), Scope: r.PostForm.Get("scope"),
		})
	default:
		writeOAuthError(r.Context(), w, http.StatusBadRequest, errUnsupportedGrantType, "only authorization_code and refresh_token are supported")
		return
	}
	if code, ok := exchangeRefusal(err); ok {
		writeOAuthError(r.Context(), w, http.StatusBadRequest, code, validation.MessageIn(i18n.English, err))
		return
	}
	if err != nil {
		writeOAuthError(r.Context(), w, http.StatusInternalServerError, errServerError, "")
		return
	}

	writeJSON(r.Context(), w, http.StatusOK, map[string]any{
		"access_token":  out.AccessToken,
		"token_type":    "Bearer",
		"expires_in":    int(apitokens.AccessTokenTTL.Seconds()),
		"refresh_token": out.RefreshToken,
		"scope":         strings.Join(out.Scopes, " "),
	})
}

// exchangeCode exchanges the code where it was stored: a consent to an Organization or to a
// Workspace.
func (s *Server) exchangeCode(ctx context.Context, in oauthclients.CodeClaim) (*apitokens.Issued, error) {
	ofOrganization, err := s.organizations.HasCode(ctx, in.Code)
	if err != nil {
		return nil, err
	}
	if ofOrganization {
		return s.organizations.ExchangeCode(ctx, in)
	}
	return s.agentConnections.ExchangeCode(ctx, in)
}

// refresh is exchangeCode for a refresh token.
func (s *Server) refresh(ctx context.Context, in apitokens.RefreshInput) (*apitokens.Issued, error) {
	ofOrganization, err := s.organizations.HasRefreshToken(ctx, in.RefreshToken)
	if err != nil {
		return nil, err
	}
	if ofOrganization {
		return s.organizationAccess.Refresh(ctx, in)
	}
	return s.agentConnections.Refresh(ctx, in)
}

func writeJSON(ctx context.Context, w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.WarnContext(ctx, "write json response", "error", err)
	}
}

// exchangeRefusal is the RFC 6749 section 5.2 error code of a refused exchange: a scope beyond the
// grant is invalid_scope, any other refusal invalid_grant. An error that is no refusal is not one.
func exchangeRefusal(err error) (errorCode, bool) {
	switch {
	case errors.Is(err, apitokens.ErrScopeExceedsGrant):
		return errInvalidScope, true
	case errors.Is(err, oauthclients.ErrInvalidGrant):
		return errInvalidGrant, true
	}
	return "", false
}

// errorCode is the `error` of an OAuth error response: RFC 6749 section 5.2's, RFC 7591's for a
// registration and RFC 8707's for a resource.
type errorCode string

// The error codes this server answers with.
const (
	errInvalidRequest        errorCode = "invalid_request"
	errInvalidClientMetadata errorCode = "invalid_client_metadata"
	errInvalidRedirectURI    errorCode = "invalid_redirect_uri"
	errInvalidTarget         errorCode = "invalid_target"
	errInvalidScope          errorCode = "invalid_scope"
	errInvalidGrant          errorCode = "invalid_grant"
	errUnsupportedGrantType  errorCode = "unsupported_grant_type"
	errServerError           errorCode = "server_error"
)

// writeOAuthError renders an RFC 6749 section 5.2 error response. RFC 7591 gives a registration's
// refusal the same form, which is the body the SDK's ClientRegistrationError encodes to.
func writeOAuthError(ctx context.Context, w http.ResponseWriter, code int, kind errorCode, description string) {
	writeJSON(ctx, w, code, oauthex.ClientRegistrationError{ErrorCode: string(kind), ErrorDescription: description})
}

func registrationError(ctx context.Context, w http.ResponseWriter, kind errorCode, description string) {
	writeOAuthError(ctx, w, http.StatusBadRequest, kind, description)
}
