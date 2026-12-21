package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/external/resources"

	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// Rules reuse the Automation scopes: a Rule is the light form of an Automation, so reading
// and authoring (Deactivate included) take automations:read and automations:write, and
// publishing takes the send-class automations:publish (ADR 0016, ADR 0065).

func (h *Handlers) RulesList(ctx context.Context, params externalapi.RulesListParams) (externalapi.RulesListRes, error) {
	// The module's one list, the one /site's Rules list reads, in its default order (ADR 0342).
	listed, err := h.Rules.List(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize), rules.ListFilter{})
	if err != nil {
		return nil, err
	}
	res, err := mapper.RulePage(listed.Map(func(l rules.Listed) *ent.Rule { return l.Rule }))
	if err != nil {
		return nil, err
	}
	return res, nil
}

// RulesCreate always stores an inactive Rule: publishing is the send-class operation.
func (h *Handlers) RulesCreate(ctx context.Context, req *externalapi.CreateRuleInput, _ externalapi.RulesCreateParams) (externalapi.RulesCreateRes, error) {
	in, err := inputs.RuleCreate(req)
	if err != nil {
		return nil, err
	}
	r, err := h.Rules.Create(ctx, auth.TokenScoped(ctx), in)
	if err != nil {
		return nil, err
	}
	return answered(mapper.RuleCreated(r))
}

func (h *Handlers) RulesGet(ctx context.Context, params externalapi.RulesGetParams) (externalapi.RulesGetRes, error) {
	r, err := h.Rules.Get(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.RuleID))
	if err != nil {
		return nil, err
	}
	return answered(mapper.RuleETagged(r))
}

func (h *Handlers) RulesUpdate(ctx context.Context, req *externalapi.UpdateRuleInput, params externalapi.RulesUpdateParams) (externalapi.RulesUpdateRes, error) {
	in, err := inputs.RuleUpdate(req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	r, err := h.Rules.Update(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.RuleID), in)
	if err != nil {
		return nil, err
	}
	return answered(mapper.RuleETagged(r))
}

// RulesDelete removes a Rule: one with Firings is discarded so they stay as history.
func (h *Handlers) RulesDelete(ctx context.Context, params externalapi.RulesDeleteParams) (externalapi.RulesDeleteRes, error) {
	err := h.Rules.Delete(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.RuleID))
	if err != nil {
		return nil, err
	}
	return &externalapi.RulesDeleteNoContent{}, nil
}

// RulesPublish needs automations:publish, which authoring scopes never imply (ADR 0016, ADR 0065).
// Over MCP, it additionally needs mcp:send (the send effect).
func (h *Handlers) RulesPublish(ctx context.Context, params externalapi.RulesPublishParams) (externalapi.RulesPublishRes, error) {
	revision, err := response.RevisionOf(params.IfMatch)
	if err != nil {
		return nil, err
	}
	r, err := h.Rules.Publish(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.RuleID), revision)
	if err != nil {
		return nil, err
	}
	return answered(mapper.RuleETagged(r))
}

// RulesRevert drops the Rule's draft, which changes nothing the Rule does: automations:write.
func (h *Handlers) RulesRevert(ctx context.Context, params externalapi.RulesRevertParams) (externalapi.RulesRevertRes, error) {
	revision, err := response.RevisionOf(params.IfMatch)
	if err != nil {
		return nil, err
	}
	r, err := h.Rules.Revert(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.RuleID), &revision)
	if err != nil {
		return nil, err
	}
	return answered(mapper.RuleETagged(r))
}

// RulesDeactivate only stops the Rule firing, so it is authoring: automations:write.
func (h *Handlers) RulesDeactivate(ctx context.Context, params externalapi.RulesDeactivateParams) (externalapi.RulesDeactivateRes, error) {
	r, err := h.Rules.Deactivate(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.RuleID))
	if err != nil {
		return nil, err
	}
	return answered(mapper.RuleETagged(r))
}

// FiringPreviewsCreate reports what a stored Event would do to the Rule. It writes and runs nothing, so
// reading scope is enough.
func (h *Handlers) FiringPreviewsCreate(ctx context.Context, req *externalapi.DryRunRuleInput, params externalapi.FiringPreviewsCreateParams) (externalapi.FiringPreviewsCreateRes, error) {
	dry, err := h.Rules.DryRun(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.RuleID), resources.EntityKey(req.EventID))
	if err != nil {
		return nil, err
	}
	res := mapper.RuleDryRunToResource(dry)
	return &res, nil
}

// RuleFiringsList lists a Rule's Firings, newest first.
func (h *Handlers) RuleFiringsList(ctx context.Context, params externalapi.RuleFiringsListParams) (externalapi.RuleFiringsListRes, error) {
	page, err := h.Rules.Firings(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize), inputs.FiringsFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.RuleFiringPage(page), nil
}

// RulesReview reads what publishing the Rule would approve (ADR 0132): the authors of its draft
// since it was last published and the hosts of the HTTP Actions it adds. An authoring read, never
// send-class.
// It is refused as Publish would refuse the draft (ADR 0203).
func (h *Handlers) RulesReview(ctx context.Context, params externalapi.RulesReviewParams) (externalapi.RulesReviewRes, error) {
	r, err := h.Rules.Review(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.RuleID))
	if err != nil {
		return nil, err
	}
	res := mapper.RuleDraftReviewToResource(r)
	return &res, nil
}
