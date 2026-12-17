package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteSetupChecklistGet maps the caller's Setup checklist onto the DTO.
func (h *Handlers) SiteSetupChecklistGet(ctx context.Context, _ siteapi.SiteSetupChecklistGetParams) (*siteapi.SiteSetupProgress, error) {
	c, err := h.SetupChecklist.Read(ctx, workspaceScope(ctx), callerMembership(ctx))
	if err != nil {
		return nil, err
	}
	return new(mapper.SetupChecklistToResource(c)), nil
}

// SiteSetupChecklistDismiss dismisses the checklist for the caller.
func (h *Handlers) SiteSetupChecklistDismiss(ctx context.Context, _ siteapi.SiteSetupChecklistDismissParams) error {
	return h.Memberships.DismissSetup(ctx, workspaceScope(ctx), callerMembership(ctx))
}
