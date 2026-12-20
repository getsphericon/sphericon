package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
)

// AutomationsPreviewHttpStep renders an HTTP step's body for a Contact and validates
// it; nothing is called. It reads a Contact, so it needs both scopes.
func (h *Handlers) AutomationsPreviewHttpStep(ctx context.Context, req *externalapi.DryRunHttpStepInput) (*externalapi.DryRunHttpStepResult, error) {
	res, err := h.Automations.DryRun(ctx, auth.TokenScoped(ctx), resources.EntityKey(req.ContactId), req.Body)
	if err != nil {
		return nil, err
	}
	return new(mapper.DryRunHttpStepToResult(res)), nil
}
