package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteAutomationReportsGet reads the report over the period the request names (the contract's
// default fills it in when the request names none) and its Splits on the version it names, the
// live one by default.
func (h *Handlers) SiteAutomationReportsGet(ctx context.Context, params siteapi.SiteAutomationReportsGetParams) (*siteapi.AutomationReport, error) {
	period := inputs.AutomationReportPeriod(params.Period.Value)
	report, err := h.Automations.ReportOf(ctx, workspaceScope(ctx), resources.EntityKey(params.AutomationId), period, int(params.Version.Or(automations.LiveVersion)))
	if err != nil {
		return nil, err
	}
	return new(mapper.AutomationReportToResource(report)), nil
}
