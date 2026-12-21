package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteAutomationsCreateHTTPStepPreview renders an HTTP step's body for a Contact and
// validates it; nothing is called.
func (h *Handlers) SiteAutomationsCreateHTTPStepPreview(ctx context.Context, req *siteapi.DryRunHTTPStepInput, _ siteapi.SiteAutomationsCreateHTTPStepPreviewParams) (*siteapi.DryRunHTTPStepResult, error) {
	ws := workspaceScope(ctx)

	res, err := h.Automations.DryRun(ctx, ws, resources.EntityKey(req.ContactID), req.Body)
	if err != nil {
		return nil, err
	}
	return new(mapper.DryRunHttpStepToResult(res)), nil
}
