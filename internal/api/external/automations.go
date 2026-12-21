package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/external/resources"

	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) AutomationsList(ctx context.Context, params externalapi.AutomationsListParams) (*externalapi.AutomationPage, error) {
	// The module's one list, the one /site's Automations list reads, in its default order (ADR 0342).
	listed, err := h.Automations.List(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize), inputs.AutomationsListFilter(params))
	if err != nil {
		return nil, err
	}
	res, err := mapper.AutomationPage(listed.Map(func(l automations.Listed) *ent.Automation { return l.Automation }))
	if err != nil {
		return nil, err
	}
	return res, nil
}

// AutomationsCreate always stores an inactive Automation: publishing is the send-class operation.
func (h *Handlers) AutomationsCreate(ctx context.Context, req *externalapi.CreateAutomationInput, _ externalapi.AutomationsCreateParams) (*externalapi.AutomationResourceHeaders, error) {
	in, err := inputs.AutomationCreate(req)
	if err != nil {
		return nil, err
	}
	if segment, selected := in.Trigger.(automations.SegmentTrigger); selected {
		segment.AuthorizeRead = func() error { return auth.RequireTokenScopes(ctx, apitokens.ScopeSegmentsRead) }
		in.Trigger = segment
	}
	a, err := h.Automations.Create(ctx, auth.TokenScoped(ctx), in)
	if err != nil {
		return nil, err
	}
	return answered(mapper.AutomationCreated(a))
}

func (h *Handlers) AutomationsGet(ctx context.Context, params externalapi.AutomationsGetParams) (*externalapi.AutomationsGetOKHeaders, error) {
	id := resources.EntityKey(params.AutomationID)
	a, err := h.Automations.Get(ctx, auth.TokenScoped(ctx), id)
	if err != nil {
		return nil, err
	}
	return answered(mapper.AutomationETagged(a))
}

func (h *Handlers) AutomationsUpdate(ctx context.Context, req *externalapi.UpdateAutomationInput, params externalapi.AutomationsUpdateParams) (*externalapi.AutomationsGetOKHeaders, error) {
	id := resources.EntityKey(params.AutomationID)
	in, err := inputs.AutomationUpdate(req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	if segment, selected := in.Trigger.(automations.SegmentTrigger); selected {
		segment.AuthorizeRead = func() error { return auth.RequireTokenScopes(ctx, apitokens.ScopeSegmentsRead) }
		in.Trigger = segment
	}
	a, err := h.Automations.Update(ctx, auth.TokenScoped(ctx), id, in)
	if err != nil {
		return nil, err
	}
	return answered(mapper.AutomationETagged(a))
}

// AutomationsArchive archives an automation (ADR 0100); Live use (active enrollments, an active
// rule) refuses it with 409.
func (h *Handlers) AutomationsArchive(ctx context.Context, params externalapi.AutomationsArchiveParams) (*externalapi.AutomationsGetOKHeaders, error) {
	ws := auth.TokenScoped(ctx)
	id := resources.EntityKey(params.AutomationID)
	a, err := h.Automations.Archive(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	return answered(mapper.AutomationETagged(a))
}

// AutomationsUnarchive brings an archived automation back, inactive.
func (h *Handlers) AutomationsUnarchive(ctx context.Context, params externalapi.AutomationsUnarchiveParams) (*externalapi.AutomationsGetOKHeaders, error) {
	ws := auth.TokenScoped(ctx)
	id := resources.EntityKey(params.AutomationID)
	a, err := h.Automations.Unarchive(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	return answered(mapper.AutomationETagged(a))
}

// AutomationsPublish needs automations:publish, which authoring scopes never imply (ADR 0016,
// ADR 0065). Over MCP, it additionally needs mcp:send (the send effect).
func (h *Handlers) AutomationsPublish(ctx context.Context, params externalapi.AutomationsPublishParams) (*externalapi.AutomationsGetOKHeaders, error) {
	revision, err := response.RevisionOf(params.IfMatch)
	if err != nil {
		return nil, err
	}
	id := resources.EntityKey(params.AutomationID)
	a, err := h.Automations.Publish(ctx, auth.TokenScoped(ctx), id, revision)
	if err != nil {
		return nil, err
	}
	return answered(mapper.AutomationETagged(a))
}

// AutomationsDeactivate ends the active Enrollments and stops new ones (ADR 0212); the answer
// carries how many it ended. It only narrows reach, so it is authoring: automations:write.
func (h *Handlers) AutomationsDeactivate(ctx context.Context, params externalapi.AutomationsDeactivateParams) (*externalapi.AutomationsGetOKHeaders, error) {
	id := resources.EntityKey(params.AutomationID)
	off, err := h.Automations.Deactivate(ctx, auth.TokenScoped(ctx), id)
	if err != nil {
		return nil, err
	}
	return answered(mapper.AutomationDeactivated(off))
}

// AutomationsReport reads the engagement of the Automation's emails and its results over the
// period the request names; the contract's default fills it in when the request names none.
func (h *Handlers) AutomationsReport(ctx context.Context, params externalapi.AutomationsReportParams) (*externalapi.AutomationReport, error) {
	report, err := h.AutomationReports.ReportOf(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.AutomationID), inputs.AutomationReportInput(params))
	if err != nil {
		return nil, err
	}
	result := mapper.AutomationReportToResource(report)
	return &result, nil
}

// AutomationsRevert drops the draft and changes nothing that sends, so it is authoring:
// automations:write.
func (h *Handlers) AutomationsRevert(ctx context.Context, params externalapi.AutomationsRevertParams) (*externalapi.AutomationsGetOKHeaders, error) {
	revision, err := response.RevisionOf(params.IfMatch)
	if err != nil {
		return nil, err
	}
	a, err := h.Automations.Revert(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.AutomationID), &revision)
	if err != nil {
		return nil, err
	}
	return answered(mapper.AutomationETagged(a))
}

// AutomationsReview reads what publishing the Automation would approve (ADR 0132): the authors of
// its draft since it was last published and the hosts the version would reach. An authoring read,
// never send-class.
// It is refused as Publish would refuse the draft (ADR 0203).
func (h *Handlers) AutomationsReview(ctx context.Context, params externalapi.AutomationsReviewParams) (*externalapi.AutomationDraftReview, error) {
	r, err := h.Automations.Review(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.AutomationID))
	if err != nil {
		return nil, err
	}
	res := mapper.AutomationDraftReviewToResource(r)
	return &res, nil
}
