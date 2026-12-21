package site

import (
	"context"
	"errors"

	"github.com/ogen-go/ogen/ogenerrors"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
)

// Security adapts authentication to the Site contract.
type Security struct {
	Sessions *auth.SiteSecurityHandler
}

var _ siteapi.SecurityHandler = Security{}

func (h Security) HandleAPIKeyAuth(ctx context.Context, op siteapi.OperationName, t siteapi.APIKeyAuth) (context.Context, error) {
	ctx, err := h.Sessions.Authenticate(ctx, t.APIKey)
	if errors.Is(err, auth.ErrUnauthorized) && op == siteapi.SitePublicInvitationsAcceptOperation {
		// The session is optional here: a stale cookie is the same as none, so an
		// invitee with no Verified User is not blocked by it.
		return ctx, ogenerrors.ErrSkipServerSecurity
	}
	return ctx, err
}
