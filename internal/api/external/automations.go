package external

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/kernel/apilinks"
	"github.com/getsphericon/sphericon/internal/kernel/etag"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) AutomationsList(ctx context.Context, params externalapi.AutomationsListParams) (*externalapi.AutomationListHeaders, error) {
	page, err := h.automations.Page(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit), automations.ListFilter{Archived: params.Archived.Or(false)})
	if err != nil {
		return nil, err
	}
	res, err := mapper.AutomationList(page)
	if err != nil {
		return nil, err
	}
	return &externalapi.AutomationListHeaders{Response: *res}, nil
}

// AutomationsCreate always stores an inactive Automation: publishing is the send-class operation.
func (h *Handlers) AutomationsCreate(ctx context.Context, req *externalapi.CreateAutomationInput, _ externalapi.AutomationsCreateParams) (*externalapi.AutomationResourceHeaders, error) {
	in, err := inputs.AutomationCreate(req)
	if err != nil {
		return nil, err
	}
	a, err := h.automations.Create(ctx, auth.TokenScoped(ctx), in)
	if err != nil {
		return nil, err
	}
	res, err := mapper.AutomationToResource(a)
	if err != nil {
		return nil, err
	}
	return &externalapi.AutomationResourceHeaders{ETag: etag.Of(int64(res.Revision)), Location: apilinks.AutomationsGet(idOf(res.ID)).String(), Response: res}, nil
}

func (h *Handlers) AutomationsGet(ctx context.Context, params externalapi.AutomationsGetParams) (*externalapi.AutomationsGetOKHeaders, error) {
	id := resources.EntityKey(params.ID)
	a, err := h.automations.Get(ctx, auth.TokenScoped(ctx), id)
	if err != nil {
		return nil, err
	}
	res, err := mapper.AutomationToResource(a)
	if err != nil {
		return nil, err
	}
	return &externalapi.AutomationsGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

func (h *Handlers) AutomationsUpdate(ctx context.Context, req *externalapi.UpdateAutomationInput, params externalapi.AutomationsUpdateParams) (*externalapi.AutomationsGetOKHeaders, error) {
	revision, err := problem.RevisionOf(params.IfMatch)
	if err != nil {
		return nil, err
	}
	id := resources.EntityKey(params.ID)
	in, err := inputs.AutomationUpdate(req)
	if err != nil {
		return nil, err
	}
	in.Revision = &revision
	a, err := h.automations.Update(ctx, auth.TokenScoped(ctx), id, in)
	if err != nil {
		return nil, err
	}
	res, err := mapper.AutomationToResource(a)
	if err != nil {
		return nil, err
	}
	return &externalapi.AutomationsGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

// AutomationsArchive archives an automation (ADR 0100); Live use (active enrollments, an active
// rule) refuses it with 409.
func (h *Handlers) AutomationsArchive(ctx context.Context, params externalapi.AutomationsArchiveParams) (*externalapi.AutomationsGetOKHeaders, error) {
	ws := auth.TokenScoped(ctx)
	id := resources.EntityKey(params.ID)
	a, err := h.automations.Archive(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	res, err := mapper.AutomationToResource(a)
	if err != nil {
		return nil, err
	}
	return &externalapi.AutomationsGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

// AutomationsUnarchive brings an archived automation back, inactive.
func (h *Handlers) AutomationsUnarchive(ctx context.Context, params externalapi.AutomationsUnarchiveParams) (*externalapi.AutomationsGetOKHeaders, error) {
	ws := auth.TokenScoped(ctx)
	id := resources.EntityKey(params.ID)
	a, err := h.automations.Unarchive(ctx, ws, id)
	if err != nil {
		return nil, err
	}
	res, err := mapper.AutomationToResource(a)
	if err != nil {
		return nil, err
	}
	return &externalapi.AutomationsGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

// AutomationsPublish needs automations:publish, which authoring scopes never imply (ADR 0016,
// ADR 0065). Over MCP, it additionally needs mcp:send (the send effect).
func (h *Handlers) AutomationsPublish(ctx context.Context, params externalapi.AutomationsPublishParams) (*externalapi.AutomationsGetOKHeaders, error) {
	revision, err := problem.RevisionOf(params.IfMatch)
	if err != nil {
		return nil, err
	}
	id := resources.EntityKey(params.ID)
	a, err := h.automations.Publish(ctx, auth.TokenScoped(ctx), id, revision)
	if err != nil {
		return nil, err
	}
	res, err := mapper.AutomationToResource(a)
	if err != nil {
		return nil, err
	}
	return &externalapi.AutomationsGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

// AutomationsDeactivate only stops new Enrollments, so it is authoring: automations:write.
func (h *Handlers) AutomationsDeactivate(ctx context.Context, params externalapi.AutomationsDeactivateParams) (*externalapi.AutomationsGetOKHeaders, error) {
	id := resources.EntityKey(params.ID)
	a, err := h.automations.Deactivate(ctx, auth.TokenScoped(ctx), id)
	if err != nil {
		return nil, err
	}
	res, err := mapper.AutomationToResource(a)
	if err != nil {
		return nil, err
	}
	return &externalapi.AutomationsGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

// AutomationsReport reads the engagement of the Automation's emails and its results over the
// period the request names; the contract's default fills it in when the request names none.
func (h *Handlers) AutomationsReport(ctx context.Context, params externalapi.AutomationsReportParams) (*externalapi.AutomationReportHeaders, error) {
	period := inputs.AutomationReportPeriod(params.Period.Value)
	report, err := h.automations.ReportOf(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID), period)
	if err != nil {
		return nil, err
	}
	return &externalapi.AutomationReportHeaders{Response: mapper.AutomationReportToResource(report)}, nil
}

// AutomationsRevert drops the draft and changes nothing that sends, so it is authoring:
// automations:write.
func (h *Handlers) AutomationsRevert(ctx context.Context, params externalapi.AutomationsRevertParams) (*externalapi.AutomationsGetOKHeaders, error) {
	revision, err := problem.RevisionOf(params.IfMatch)
	if err != nil {
		return nil, err
	}
	a, err := h.automations.Revert(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID), &revision)
	if err != nil {
		return nil, err
	}
	res, err := mapper.AutomationToResource(a)
	if err != nil {
		return nil, err
	}
	return &externalapi.AutomationsGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

// AutomationsReview reads what publishing the Automation would approve (ADR 0132): the authors of
// its draft since it was last published and the hosts the version would reach. An authoring read,
// never send-class.
func (h *Handlers) AutomationsReview(ctx context.Context, params externalapi.AutomationsReviewParams) (*externalapi.AutomationDraftReviewHeaders, error) {
	r, err := h.automations.Review(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	res := mapper.AutomationDraftReviewToResource(r)
	return &externalapi.AutomationDraftReviewHeaders{Response: res}, nil
}
