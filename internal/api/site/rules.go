package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SiteRulesList(ctx context.Context, params siteapi.SiteRulesListParams) (*siteapi.SiteRulesListOK, error) {
	ws := workspaceScope(ctx)

	page, err := h.Rules.List(ctx, ws, pagination.ParamsOf(params.Page, params.PageSize), inputs.RulesListFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.RulesListPage(page)
}

// SiteRulesCreate always stores a draft.
func (h *Handlers) SiteRulesCreate(ctx context.Context, req *siteapi.SiteCreateRuleInput, _ siteapi.SiteRulesCreateParams) (*siteapi.SiteRuleResource, error) {
	ws := workspaceScope(ctx)

	in, err := inputs.RuleCreate(req)
	if err != nil {
		return nil, err
	}
	r, err := h.Rules.Create(ctx, ws, in)
	if err != nil {
		return nil, err
	}
	res, err := mapper.RuleToResource(r)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (h *Handlers) SiteRulesGet(ctx context.Context, params siteapi.SiteRulesGetParams) (*siteapi.SiteRuleResource, error) {
	ws := workspaceScope(ctx)

	r, err := h.Rules.Get(ctx, ws, resources.EntityKey(params.RuleID))
	if err != nil {
		return nil, err
	}
	res, err := mapper.RuleToResource(r)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (h *Handlers) SiteRulesUpdate(ctx context.Context, req *siteapi.SiteUpdateRuleInput, params siteapi.SiteRulesUpdateParams) (*siteapi.SiteRuleResource, error) {
	ws := workspaceScope(ctx)

	in, err := inputs.RuleUpdate(req)
	if err != nil {
		return nil, err
	}
	r, err := h.Rules.Update(ctx, ws, resources.EntityKey(params.RuleID), in)
	if err != nil {
		return nil, err
	}
	res, err := mapper.RuleToResource(r)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// SiteRulesDelete removes a Rule: one with Firings is discarded so they stay as history.
func (h *Handlers) SiteRulesDelete(ctx context.Context, params siteapi.SiteRulesDeleteParams) error {
	ws := workspaceScope(ctx)

	return h.Rules.Delete(ctx, ws, resources.EntityKey(params.RuleID))
}

// SiteRulesPublish makes the Rule active: it reacts to the Events recorded from now on.
func (h *Handlers) SiteRulesPublish(ctx context.Context, req *siteapi.RevisionInput, params siteapi.SiteRulesPublishParams) (*siteapi.SiteRuleResource, error) {
	ws := workspaceScope(ctx)

	r, err := h.Rules.Publish(ctx, ws, resources.EntityKey(params.RuleID), int64(req.Revision))
	if err != nil {
		return nil, err
	}
	res, err := mapper.RuleToResource(r)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// SiteRulesRevert drops the Rule's draft: its live version is again the latest.
func (h *Handlers) SiteRulesRevert(ctx context.Context, params siteapi.SiteRulesRevertParams) (*siteapi.SiteRuleResource, error) {
	ws := workspaceScope(ctx)

	r, err := h.Rules.Revert(ctx, ws, resources.EntityKey(params.RuleID), nil)
	if err != nil {
		return nil, err
	}
	res, err := mapper.RuleToResource(r)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// SiteRulesDeactivate makes the Rule inactive: it stops firing.
func (h *Handlers) SiteRulesDeactivate(ctx context.Context, params siteapi.SiteRulesDeactivateParams) (*siteapi.SiteRuleResource, error) {
	ws := workspaceScope(ctx)

	r, err := h.Rules.Deactivate(ctx, ws, resources.EntityKey(params.RuleID))
	if err != nil {
		return nil, err
	}
	res, err := mapper.RuleToResource(r)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// SiteRulesCreateFiringPreview reports what a stored Event would do to the Rule, writing and running nothing.
func (h *Handlers) SiteRulesCreateFiringPreview(ctx context.Context, req *siteapi.DryRunRuleInput, params siteapi.SiteRulesCreateFiringPreviewParams) (*siteapi.RuleDryRunResource, error) {
	ws := workspaceScope(ctx)

	dry, err := h.Rules.DryRun(ctx, ws, resources.EntityKey(params.RuleID), resources.EntityKey(req.EventID))
	if err != nil {
		return nil, err
	}
	return new(mapper.RuleDryRunToResource(dry)), nil
}

// SiteRuleFiringsList lists a Rule's Firings, newest first.
func (h *Handlers) SiteRuleFiringsList(ctx context.Context, params siteapi.SiteRuleFiringsListParams) (*siteapi.SiteRuleFiringsListOK, error) {
	ws := workspaceScope(ctx)

	page, err := h.Rules.Firings(ctx, ws, pagination.ParamsOf(params.Page, params.PageSize), inputs.FiringsFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.RuleFiringsListPage(page), nil
}

// SiteRulesReview reads what publishing the Rule would approve (ADR 0132): the authors of its draft
// since it was last published and the hosts of the HTTP Actions it adds.
// It is refused as Publish would refuse the draft, at the same field (ADR 0203).
func (h *Handlers) SiteRulesReview(ctx context.Context, params siteapi.SiteRulesReviewParams) (*siteapi.SiteRuleDraftReview, error) {
	r, err := h.Rules.Review(ctx, workspaceScope(ctx), resources.EntityKey(params.RuleID))
	if err != nil {
		return nil, err
	}
	return new(mapper.RuleDraftReviewToResource(r)), nil
}
