package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
)

// WorkspaceGet is the Workspace the token acts in, with the Send cap the send path enforces on it
// (ADR 0067) and its sends over the last 24 hours; the Send cap is null when none applies.
func (h *Handlers) WorkspaceGet(ctx context.Context) (*externalapi.WorkspaceResourceHeaders, error) {
	sum, err := h.WorkspaceView.Of(ctx, auth.TokenScoped(ctx))
	if err != nil {
		return nil, err
	}
	res := mapper.WorkspaceToResource(sum.Workspace)
	res.SendCap = mapper.SendCapStatusToResource(sum.SendCap)
	read := mapper.WorkspaceETagged(res)
	return &read, nil
}

// WorkspaceSendingRules reads the sending rules of the Workspace the token acts in (ADR 0134, ADR 0137)
// through the module that owns them; no operation of the surface changes them.
func (h *Handlers) WorkspaceSendingRules(ctx context.Context) (*externalapi.SendingRulesHeaders, error) {
	rules, err := h.Workspaces.SendingRules(ctx, auth.TokenScoped(ctx))
	if err != nil {
		return nil, err
	}
	return &externalapi.SendingRulesHeaders{Response: mapper.SendingRulesToResource(rules)}, nil
}

// WorkspaceControlGroupReport reads the Control group report of the Workspace the token acts in
// (ADR 0163).
func (h *Handlers) WorkspaceControlGroupReport(ctx context.Context) (*externalapi.ControlGroupReportHeaders, error) {
	periods, err := h.Revenues.ControlGroupReport(ctx, auth.TokenScoped(ctx))
	if err != nil {
		return nil, err
	}
	return &externalapi.ControlGroupReportHeaders{Response: externalapi.ControlGroupReport{Periods: mapper.ControlGroupPeriodsToResource(periods)}}, nil
}
