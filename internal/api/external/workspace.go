package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// WorkspaceGet is the Workspace the token acts in, with the Send cap the send path enforces on it
// (ADR 0067) and its sends over the last 24 hours; the Send cap is null when none applies.
func (h *Handlers) WorkspaceGet(ctx context.Context) (externalapi.WorkspaceGetRes, error) {
	sum, err := h.WorkspaceView.Of(ctx, auth.TokenScoped(ctx))
	if err != nil {
		return nil, err
	}
	read := mapper.WorkspaceETagged(mapper.WorkspaceToResource(sum))
	return &read, nil
}

// WorkspaceSendingRules reads the sending rules of the Workspace the token acts in (ADR 0134, ADR 0137)
// through the module that owns them; no operation of the surface changes them.
func (h *Handlers) WorkspaceSendingRules(ctx context.Context) (externalapi.WorkspaceSendingRulesRes, error) {
	rules, err := h.SendingRules.Rules(ctx, auth.TokenScoped(ctx))
	if err != nil {
		return nil, err
	}
	result := mapper.SendingRulesToResource(rules)
	return &result, nil
}

// WorkspaceControlGroupReport reads the Control group report of the Workspace the token acts in
// (ADR 0163).
func (h *Handlers) WorkspaceControlGroupReport(ctx context.Context) (externalapi.WorkspaceControlGroupReportRes, error) {
	periods, err := h.Revenues.ControlGroupReport(ctx, auth.TokenScoped(ctx))
	if err != nil {
		return nil, err
	}
	return mapper.ControlGroupReportPage(pagination.Whole(periods)), nil
}
