package external

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/kernel/apilinks"
	"github.com/getsphericon/sphericon/internal/kernel/etag"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// Rules reuse the Automation scopes: a Rule is the light form of an Automation, so reading
// and authoring (Deactivate included) take automations:read and automations:write, and
// publishing takes the send-class automations:publish (ADR 0016, ADR 0065).

func (h *Handlers) RulesList(ctx context.Context, params externalapi.RulesListParams) (*externalapi.RuleListHeaders, error) {
	page, err := h.rules.Page(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit), "")
	if err != nil {
		return nil, err
	}
	res, err := mapper.RuleList(page)
	if err != nil {
		return nil, err
	}
	return &externalapi.RuleListHeaders{Response: *res}, nil
}

// RulesCreate always stores an inactive Rule: publishing is the send-class operation.
func (h *Handlers) RulesCreate(ctx context.Context, req *externalapi.CreateRuleInput, _ externalapi.RulesCreateParams) (*externalapi.RuleResourceHeaders, error) {
	in, err := inputs.RuleCreate(req)
	if err != nil {
		return nil, err
	}
	r, err := h.rules.Create(ctx, auth.TokenScoped(ctx), in)
	if err != nil {
		return nil, err
	}
	res, err := mapper.RuleToResource(r)
	if err != nil {
		return nil, err
	}
	return &externalapi.RuleResourceHeaders{ETag: etag.Of(int64(res.Revision)), Location: apilinks.RulesGet(idOf(res.ID)).String(), Response: res}, nil
}

func (h *Handlers) RulesGet(ctx context.Context, params externalapi.RulesGetParams) (*externalapi.RulesGetOKHeaders, error) {
	r, err := h.rules.Get(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	res, err := mapper.RuleToResource(r)
	if err != nil {
		return nil, err
	}
	return &externalapi.RulesGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

func (h *Handlers) RulesUpdate(ctx context.Context, req *externalapi.UpdateRuleInput, params externalapi.RulesUpdateParams) (*externalapi.RulesGetOKHeaders, error) {
	revision, err := problem.RevisionOf(params.IfMatch)
	if err != nil {
		return nil, err
	}
	in, err := inputs.RuleUpdate(req)
	if err != nil {
		return nil, err
	}
	in.Revision = &revision
	r, err := h.rules.Update(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID), in)
	if err != nil {
		return nil, err
	}
	res, err := mapper.RuleToResource(r)
	if err != nil {
		return nil, err
	}
	return &externalapi.RulesGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

// RulesDelete removes a Rule: one with Firings is discarded so they stay as history.
func (h *Handlers) RulesDelete(ctx context.Context, params externalapi.RulesDeleteParams) (*externalapi.RulesDeleteNoContent, error) {
	err := h.rules.Delete(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	return &externalapi.RulesDeleteNoContent{}, nil
}

// RulesPublish needs automations:publish, which authoring scopes never imply (ADR 0016, ADR 0065).
// Over MCP, it additionally needs mcp:send (the send effect).
func (h *Handlers) RulesPublish(ctx context.Context, params externalapi.RulesPublishParams) (*externalapi.RulesGetOKHeaders, error) {
	revision, err := problem.RevisionOf(params.IfMatch)
	if err != nil {
		return nil, err
	}
	r, err := h.rules.Publish(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID), revision)
	if err != nil {
		return nil, err
	}
	res, err := mapper.RuleToResource(r)
	if err != nil {
		return nil, err
	}
	return &externalapi.RulesGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

// RulesRevert drops the Rule's draft, which changes nothing the Rule does: automations:write.
func (h *Handlers) RulesRevert(ctx context.Context, params externalapi.RulesRevertParams) (*externalapi.RulesGetOKHeaders, error) {
	revision, err := problem.RevisionOf(params.IfMatch)
	if err != nil {
		return nil, err
	}
	r, err := h.rules.Revert(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID), &revision)
	if err != nil {
		return nil, err
	}
	res, err := mapper.RuleToResource(r)
	if err != nil {
		return nil, err
	}
	return &externalapi.RulesGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

// RulesDeactivate only stops the Rule firing, so it is authoring: automations:write.
func (h *Handlers) RulesDeactivate(ctx context.Context, params externalapi.RulesDeactivateParams) (*externalapi.RulesGetOKHeaders, error) {
	r, err := h.rules.Deactivate(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	res, err := mapper.RuleToResource(r)
	if err != nil {
		return nil, err
	}
	return &externalapi.RulesGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

// RulesDryRun reports what a stored Event would do to the Rule. It writes and runs nothing, so
// reading scope is enough.
func (h *Handlers) RulesDryRun(ctx context.Context, req *externalapi.DryRunRuleInput, params externalapi.RulesDryRunParams) (*externalapi.RuleDryRunResourceHeaders, error) {
	dry, err := h.rules.DryRun(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID), resources.EntityKey(req.EventId))
	if err != nil {
		return nil, err
	}
	res := mapper.RuleDryRunToResource(dry)
	return &externalapi.RuleDryRunResourceHeaders{Response: res}, nil
}

// RuleFiringsList lists a Rule's Firings, newest first.
func (h *Handlers) RuleFiringsList(ctx context.Context, params externalapi.RuleFiringsListParams) (*externalapi.RuleFiringListHeaders, error) {
	page, err := h.rules.FiringsPage(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit), inputs.FiringsFilter(params))
	if err != nil {
		return nil, err
	}
	return &externalapi.RuleFiringListHeaders{Response: *mapper.RuleFiringList(page)}, nil
}

// RulesReview reads what publishing the Rule would approve (ADR 0132): the authors of its draft
// since it was last published and the hosts of the HTTP Actions it adds. An authoring read, never
// send-class.
func (h *Handlers) RulesReview(ctx context.Context, params externalapi.RulesReviewParams) (*externalapi.RuleDraftReviewHeaders, error) {
	r, err := h.rules.Review(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	res := mapper.RuleDraftReviewToResource(r)
	return &externalapi.RuleDraftReviewHeaders{Response: res}, nil
}
