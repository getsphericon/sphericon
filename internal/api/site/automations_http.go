package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteAutomationsDryRunHttpStep renders an HTTP step's body for a Contact and
// validates it; nothing is called.
func (h *Handlers) SiteAutomationsDryRunHttpStep(ctx context.Context, req *siteapi.DryRunHttpStepInput, _ siteapi.SiteAutomationsDryRunHttpStepParams) (*siteapi.DryRunHttpStepResult, error) {
	ws := workspaceScope(ctx)

	res, err := h.Automations.DryRun(ctx, ws, resources.EntityKey(req.ContactId), req.Body)
	if err != nil {
		return nil, err
	}
	return new(mapper.DryRunHttpStepToResult(res)), nil
}
