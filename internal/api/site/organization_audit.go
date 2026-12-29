package site

import (
	"context"
	"strconv"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/kernel/attachment"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/seqreader"
)

// SiteOrganizationAuditList shows the caller's Organization audit log, newest first. Organization
// Owners only; an instance without an Enterprise license answers 402 (ADR 0411).
func (h *Handlers) SiteOrganizationAuditList(ctx context.Context, params siteapi.SiteOrganizationAuditListParams) (*siteapi.SiteOrganizationAuditListOK, error) {
	page, err := h.Audit.OrganizationPage(ctx, organizationCaller(ctx).OrganizationID,
		auditlog.Query{Filter: inputs.OrganizationAuditFilter(params), Page: pagination.ParamsOf(params.Page, params.PageSize)})
	if err != nil {
		return nil, err
	}
	return mapper.OrganizationAuditEntriesListPage(page), nil
}

// SiteOrganizationAuditFacets lists the actors and actions that occur in that log, the choices of
// its filter. Same access as the list.
func (h *Handlers) SiteOrganizationAuditFacets(ctx context.Context, _ siteapi.SiteOrganizationAuditFacetsParams) (*siteapi.SiteOrganizationAuditFacets, error) {
	facets, err := h.Audit.OrganizationFacets(ctx, organizationCaller(ctx).OrganizationID)
	if err != nil {
		return nil, err
	}
	return new(mapper.OrganizationAuditFacetsToResource(facets)), nil
}

// SiteOrganizationAuditExport downloads that log as CSV under the filter of the list. The export
// is recorded in the log before any row leaves.
func (h *Handlers) SiteOrganizationAuditExport(ctx context.Context, params siteapi.SiteOrganizationAuditExportParams) (*siteapi.SiteOrganizationAuditExportOKHeaders, error) {
	caller := organizationCaller(ctx)
	rows, err := h.Audit.OrganizationExport(ctx, auditlog.OrganizationExportInput{
		OrganizationID: caller.OrganizationID, Actor: caller.Actor, Filter: inputs.OrganizationAuditExportFilter(params),
	})
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteOrganizationAuditExportOKHeaders{
		ContentDisposition: attachment.ContentDisposition("organization-audit-log-" + strconv.FormatInt(caller.OrganizationID, 10) + ".csv"),
		Response:           siteapi.SiteOrganizationAuditExportOK{Data: seqreader.New(rows)},
	}, nil
}
