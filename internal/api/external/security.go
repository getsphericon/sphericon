package external

import (
	"context"

	"github.com/ogen-go/ogen/middleware"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationtokens"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
)

// Security adapts transport-neutral token authentication to the external contract.
type Security struct {
	Tokens *auth.ExternalSecurityHandler
}

var _ externalapi.SecurityHandler = Security{}

// HandleBearerAuth authenticates the Bearer token (AuthenticateAPI) and then lets it call op only
// when it carries every scope the contract declares for op (ExternalOperationScopes, ADR 0061)
// and, for a User's own token (an Agent connection or a Personal token), when its User's current Role
// holds the Permission granting each of
// those scopes needs (memberships.MayGrant) and each Permission op itself declares
// (ExternalOperationPermissions). An operation absent from the scope table is refused to every
// token. A token that is missing, invalid, revoked or expired is ErrUnauthorized (401);
// a valid token without a scope of op is refused with 403, a User's own token whose User's
// Role lacks the Permission with 403 permission_required, and an Agent connection's token that did
// not come through /mcp with 403 (auth.ErrIssuedForMCP); none counts against the address's
// failed-authentication budget.
func (h Security) HandleBearerAuth(ctx context.Context, op externalapi.OperationName, t externalapi.BearerAuth) (context.Context, error) {
	if scopes, ofOrganization := ExternalOrganizationScopes[op]; ofOrganization {
		return h.organizationAuth(ctx, scopes, t.Token)
	}
	authed, err := h.Tokens.AuthenticateAPI(ctx, t.Token)
	if err != nil {
		return ctx, err
	}
	// The answer is made at the version the credential pins, unless the request names one (ADR 0222);
	// a pin the API no longer serves is refused as a version the request names would be.
	if err := apiversion.Pin(authed, auth.GetTokenAuth(authed).APIVersion); err != nil {
		return ctx, validation.UnknownAPIVersion(err)
	}
	if err := permitted(authed, op); err != nil {
		return ctx, err
	}
	return authed, nil
}

// organizationAuth is HandleBearerAuth of an operation of an Organization (ADR 0412), which takes
// an Organization token carrying each of scopes.
func (h Security) organizationAuth(ctx context.Context, scopes []organizationtokens.Scope, token string) (context.Context, error) {
	authed, err := h.Tokens.AuthenticateOrganization(ctx, token)
	if err != nil {
		return ctx, err
	}
	if err := apiversion.Pin(authed, auth.GetOrganizationTokenAuth(authed).APIVersion); err != nil {
		return ctx, validation.UnknownAPIVersion(err)
	}
	if err := auth.RequireOrganizationScopes(authed, scopes); err != nil {
		return ctx, err
	}
	return authed, nil
}

// OrganizationAccess is the ogen middleware that keeps an Organization token to its Organization:
// an operation that names another in its path finds no Organization.
func OrganizationAccess(req middleware.Request, next middleware.Next) (middleware.Response, error) {
	if token := auth.GetOrganizationTokenAuth(req.Context); token != nil {
		id, _ := req.Params.Path("organizationId")
		named, _ := id.(externalapi.EntityID)
		if err := token.Caller.Reaches(resources.EntityKey(named)); err != nil {
			return middleware.Response{}, err
		}
	}
	return next(req)
}

// bootstrapTokenKey is where HandleBootstrapTokenAuth keeps the presented bootstrap token.
type bootstrapTokenKeyType struct{}

var bootstrapTokenKey = bootstrapTokenKeyType{}

// HandleBootstrapTokenAuth carries the bootstrap token an initial-token request presents to its
// handler. It judges nothing: whether the token is the configured one is the apitokens module's
// call (apitokens.Bootstrap.Mint), which refuses a wrong one and one that is not configured alike.
func (h Security) HandleBootstrapTokenAuth(ctx context.Context, _ externalapi.OperationName, t externalapi.BootstrapTokenAuth) (context.Context, error) {
	return context.WithValue(ctx, bootstrapTokenKey, t.APIKey), nil
}

// BootstrapToken is the bootstrap token HandleBootstrapTokenAuth carried, empty when none.
func BootstrapToken(ctx context.Context) string {
	v, _ := ctx.Value(bootstrapTokenKey).(string)
	return v
}

// ErrClosedToTokens refuses an operation the external contract does not open to tokens.
var ErrClosedToTokens = validation.Denied("external: the operation is not open to API tokens", i18n.ErrorsOperationClosedToTokens)

// permitted reports, as a refusal, whether the token of ctx may call op: the contract must declare op,
// and the token must have the access op declares (auth.RequireAccess), so a User's own token does no
// more than its User may on /ui: a demotion takes effect on the next request.
func permitted(ctx context.Context, op externalapi.OperationName) error {
	required, declared := ExternalOperationScopes[op]
	if !declared {
		return ErrClosedToTokens.With(i18n.Raw(op))
	}
	return auth.RequireAccess(ctx, required, ExternalOperationPermissions[op])
}
