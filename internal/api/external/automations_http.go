package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
)

// AutomationsPreviewHTTPStep renders an HTTP step's body for a Contact and validates
// it; nothing is called. It reads a Contact, so it needs both scopes.
func (h *Handlers) AutomationsPreviewHTTPStep(ctx context.Context, req *externalapi.DryRunHTTPStepInput) (*externalapi.DryRunHTTPStepResult, error) {
	res, err := h.Automations.DryRun(ctx, auth.TokenScoped(ctx), resources.EntityKey(req.ContactID), req.Body)
	if err != nil {
		return nil, err
	}
	return new(mapper.DryRunHttpStepToResult(res)), nil
}
