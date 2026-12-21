package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
)

// Security adapts transport-neutral token authentication to the external contract.
type Security struct {
	Tokens *auth.ExternalSecurityHandler
}

var _ externalapi.SecurityHandler = Security{}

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
func (h Security) HandleBearerAuth(ctx context.Context, op externalapi.OperationName, t externalapi.BearerAuth) (context.Context, error) {
	return h.Authorize(ctx, op, t.Token)
}

// Authorize authenticates a raw token and selects the requirements for op.
func (h Security) Authorize(ctx context.Context, op externalapi.OperationName, raw string) (context.Context, error) {
	authed, err := h.Tokens.Authenticate(ctx, raw)
	if err != nil {
		return ctx, err
	}
	// The answer is made at the version the credential pins, unless the request names one (ADR 0222);
	// a pin the API no longer serves is refused as a version the request names would be.
	if err := apiversion.Pin(authed, auth.GetTokenAuth(authed).APIVersion); err != nil {
		return ctx, validation.UnknownAPIVersion(err)
	}
	if err := permitted(authed, op, auth.GetTokenAuth(authed)); err != nil {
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

// permitted reports, as a refusal, whether the token may call op: the contract must declare op,
// the token must carry each of its scopes, and the User of an Agent connection or a Personal token must
// hold, in their current Role, the Permission granting each scope needs (memberships.MayGrant) and
// each Permission op declares, so the token does no more than its User may on /site: a demotion
// takes effect on the next request.
func permitted(ctx context.Context, op externalapi.OperationName, token *auth.TokenAuth) error {
	required, declared := ExternalOperationScopes[op]
	if !declared {
		return ErrClosedToTokens.With(op)
	}
	if err := auth.RequireTokenScopes(ctx, required...); err != nil {
		return err
	}
	if token.Membership == nil {
		return nil
	}
	for _, p := range ExternalOperationPermissions[op] {
		if err := memberships.Require(token.Membership.Role, p); err != nil {
			return err
		}
	}
	return nil
}
