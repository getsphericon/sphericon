package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteAutomationReportsGet reads the report over the period the request names (the contract's
// default fills it in when the request names none) and its Splits on the version it names, the
// live one by default.
func (h *Handlers) SiteAutomationReportsGet(ctx context.Context, params siteapi.SiteAutomationReportsGetParams) (*siteapi.AutomationReport, error) {
	report, err := h.AutomationReports.ReportOf(ctx, workspaceScope(ctx), resources.EntityKey(params.AutomationID), inputs.AutomationReportInput(params))
	if err != nil {
		return nil, err
	}
	return new(mapper.AutomationReportToResource(report)), nil
}
