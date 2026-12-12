package external

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
)

// AutomationsDryRunHttpStep renders an HTTP step's body for a Contact and validates
// it; nothing is called. It reads a Contact, so it needs both scopes.
func (h *Handlers) AutomationsDryRunHttpStep(ctx context.Context, req *externalapi.DryRunHttpStepInput) (*externalapi.DryRunHttpStepResultHeaders, error) {
	res, err := h.Automations.DryRun(ctx, auth.TokenScoped(ctx), resources.EntityKey(req.ContactId), req.Body)
	if err != nil {
		return nil, err
	}
	out := externalapi.DryRunHttpStepResult{}
	if res.ErrorKind != "" {
		out.ErrorKind = externalapi.NewOptAutomationHttpErrorKind(externalapi.AutomationHttpErrorKind(res.ErrorKind))
		out.Detail = externalapi.NewOptString(res.Detail)
	} else {
		out.Body = externalapi.NewOptString(res.Body)
	}
	return &externalapi.DryRunHttpStepResultHeaders{Response: out}, nil
}
