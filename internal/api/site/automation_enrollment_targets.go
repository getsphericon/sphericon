package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SiteAutomationEnrollmentTargetsList(ctx context.Context, params siteapi.SiteAutomationEnrollmentTargetsListParams) (*siteapi.SiteAutomationEnrollmentTargetsListOK, error) {
	page, err := h.Automations.EnrollmentTargets(
		ctx,
		workspaceScope(ctx),
		pagination.ParamsOf(params.Page, params.PageSize),
		inputs.EnrollmentTargetFilter(params),
	)
	if err != nil {
		return nil, err
	}
	return mapper.EnrollmentTargetsListPage(page), nil
}

func (h *Handlers) SiteAutomationEnrollmentTargetsGet(ctx context.Context, params siteapi.SiteAutomationEnrollmentTargetsGetParams) (*siteapi.SavedEnrollmentTarget, error) {
	target, err := h.Automations.GetEnrollmentTarget(
		ctx,
		workspaceScope(ctx),
		convert.OptKey[siteapi.EntityId](params.SourceAutomationId),
		resources.EntityKey(params.TargetId),
	)
	if err != nil {
		return nil, err
	}
	return mapper.SavedEnrollmentTarget(target), nil
}
