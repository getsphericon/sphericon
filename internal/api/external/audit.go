package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// AuditEntriesList reads the Workspace's Audit log, newest first, for a token with
// the audit:read scope (a SIEM feed). An instance without an Enterprise license
// answers 402 (ADR 0014, ADR 0022).
func (h *Handlers) AuditEntriesList(ctx context.Context, params externalapi.AuditEntriesListParams) (externalapi.AuditEntriesListRes, error) {
	page, err := h.Audit.Page(ctx, auth.TokenScoped(ctx), auditlog.Query{Filter: inputs.AuditFilter(params), Page: pagination.ParamsOf(params.Page, params.PageSize)})
	if err != nil {
		return nil, err
	}
	return mapper.AuditEntryPage(page), nil
}
