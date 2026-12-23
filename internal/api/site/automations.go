package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SiteAutomationsList(ctx context.Context, params siteapi.SiteAutomationsListParams) (*siteapi.SiteAutomationsListOK, error) {
	ws := workspaceScope(ctx)

	listed, err := h.Automations.List(ctx, ws, pagination.ParamsOf(params.Page, params.PageSize), inputs.AutomationsListFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.AutomationsListPage(listed)
}

func (h *Handlers) SiteAutomationsCreate(ctx context.Context, req *siteapi.CreateAutomationInput, _ siteapi.SiteAutomationsCreateParams) (*siteapi.SiteAutomationResource, error) {
	ws := workspaceScope(ctx)

	in, err := inputs.AutomationCreate(req)
	if err != nil {
		return nil, err
	}
	view, err := h.AutomationViews.Create(ctx, ws, in)
	if err != nil {
		return nil, err
	}
	return response.Answered(mapper.EditedAutomationToResource(view))
}

func (h *Handlers) SiteAutomationsGet(ctx context.Context, params siteapi.SiteAutomationsGetParams) (*siteapi.SiteAutomationResource, error) {
	ws := workspaceScope(ctx)

	view, err := h.AutomationViews.Get(ctx, ws, resources.EntityKey(params.AutomationID))
	if err != nil {
		return nil, err
	}
	return response.Answered(mapper.EditedAutomationToResource(view))
}

func (h *Handlers) SiteAutomationsUpdate(ctx context.Context, req *siteapi.SiteUpdateAutomationInput, params siteapi.SiteAutomationsUpdateParams) (*siteapi.SiteAutomationResource, error) {
	ws := workspaceScope(ctx)

	id := resources.EntityKey(params.AutomationID)
	in, err := inputs.AutomationUpdate(req)
	if err != nil {
		return nil, err
	}
	view, err := h.AutomationViews.Update(ctx, ws, id, in)
	if err != nil {
		return nil, err
	}
	return response.Answered(mapper.EditedAutomationToResource(view))
}

// SiteAutomationsArchive archives an automation (ADR 0100): it leaves the list and enrolls
// nobody, and keeps its enrollments. Live use (active enrollments, an active rule) refuses it with
// 409.
func (h *Handlers) SiteAutomationsArchive(ctx context.Context, params siteapi.SiteAutomationsArchiveParams) (*siteapi.SiteAutomationResource, error) {
	ws := workspaceScope(ctx)

	id := resources.EntityKey(params.AutomationID)
	a, err := h.Automations.Archive(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	return response.Answered(mapper.AutomationToResource(a))
}

// SiteAutomationsUnarchive brings an archived automation back to the list, inactive.
func (h *Handlers) SiteAutomationsUnarchive(ctx context.Context, params siteapi.SiteAutomationsUnarchiveParams) (*siteapi.SiteAutomationResource, error) {
	ws := workspaceScope(ctx)

	id := resources.EntityKey(params.AutomationID)
	a, err := h.Automations.Unarchive(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	return response.Answered(mapper.AutomationToResource(a))
}

// SiteAutomationsPublish makes the Automation active: it starts enrolling Contacts.
func (h *Handlers) SiteAutomationsPublish(ctx context.Context, req *siteapi.RevisionInput, params siteapi.SiteAutomationsPublishParams) (*siteapi.SiteAutomationResource, error) {
	ws := workspaceScope(ctx)
	a, err := h.Automations.Publish(ctx, ws, resources.EntityKey(params.AutomationID), int64(req.Revision))
	if err != nil {
		return nil, err
	}
	return response.Answered(mapper.AutomationToResource(a))
}

// SiteAutomationsDeactivate makes the Automation inactive and ends its active Enrollments (ADR
// 0212); the answer carries how many it ended.
func (h *Handlers) SiteAutomationsDeactivate(ctx context.Context, params siteapi.SiteAutomationsDeactivateParams) (*siteapi.SiteAutomationResource, error) {
	ws := workspaceScope(ctx)
	off, err := h.Automations.Deactivate(ctx, ws, resources.EntityKey(params.AutomationID))
	if err != nil {
		return nil, err
	}
	return response.Answered(mapper.AutomationDeactivatedToResource(off))
}

// SiteAutomationsRevert drops the Automation's draft: the live version is again the latest.
func (h *Handlers) SiteAutomationsRevert(ctx context.Context, params siteapi.SiteAutomationsRevertParams) (*siteapi.SiteAutomationResource, error) {
	ws := workspaceScope(ctx)
	a, err := h.Automations.Revert(ctx, ws, resources.EntityKey(params.AutomationID), nil)
	if err != nil {
		return nil, err
	}
	return response.Answered(mapper.AutomationToResource(a))
}

// SiteAutomationsReview reads what publishing the Automation would approve (ADR 0132): the authors
// of its draft since it was last published and the hosts the version would reach.
// It is refused as Publish would refuse the draft, at the same field (ADR 0203).
func (h *Handlers) SiteAutomationsReview(ctx context.Context, params siteapi.SiteAutomationsReviewParams) (*siteapi.SiteAutomationDraftReview, error) {
	r, err := h.Automations.Review(ctx, workspaceScope(ctx), resources.EntityKey(params.AutomationID))
	if err != nil {
		return nil, err
	}
	return new(mapper.AutomationDraftReviewToResource(r)), nil
}
