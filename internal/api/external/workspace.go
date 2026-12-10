package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/etag"
)

// WorkspaceGet is the Workspace the token acts in, with the Send cap the send path enforces on it
// (ADR 0067) and its sends over the last 24 hours, and its sending rules (ADR 0134, ADR 0137), which
// no operation of the surface changes; the Send cap is null when none applies.
func (h *Handlers) WorkspaceGet(ctx context.Context) (*externalapi.WorkspaceResourceHeaders, error) {
	sum, err := h.workspaceView.Of(ctx, auth.TokenScoped(ctx))
	if err != nil {
		return nil, err
	}
	res := mapper.WorkspaceToResource(sum.Workspace)
	res.SendCap = mapper.SendCapStatusToResource(sum.SendCap)
	res.SendingRules = mapper.SendingRulesToResource(sum.SendingRules)
	return &externalapi.WorkspaceResourceHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

// WorkspaceControlGroupReport reads the Control group report of the Workspace the token acts in
// (ADR 0163).
func (h *Handlers) WorkspaceControlGroupReport(ctx context.Context) (*externalapi.ControlGroupReportHeaders, error) {
	periods, err := h.revenues.ControlGroupReport(ctx, auth.TokenScoped(ctx))
	if err != nil {
		return nil, err
	}
	return &externalapi.ControlGroupReportHeaders{Response: externalapi.ControlGroupReport{Periods: mapper.ControlGroupPeriodsToResource(periods)}}, nil
}
