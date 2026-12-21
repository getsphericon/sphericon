package collect

import (
	"context"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/api/auth"
)

// Security adapts authentication to the Collect contract.
type Security struct {
	Keys *auth.CollectSecurityHandler
}

var _ collectapi.SecurityHandler = Security{}

func (h Security) HandleAPIKeyAuth(ctx context.Context, _ collectapi.OperationName, t collectapi.APIKeyAuth) (context.Context, error) {
	return h.Keys.Authenticate(ctx, t.APIKey)
}
