package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/attachment"
)

// SiteContactImportsCreate keeps an uploaded CSV file of Contacts as a new import (ADR 0138), the
// caller its Member. The body's own cap (SPHERICON_CSV_IMPORT_MAX_BYTES) is the server's.
func (h *Handlers) SiteContactImportsCreate(ctx context.Context, req siteapi.SiteContactImportsCreateReq, _ siteapi.SiteContactImportsCreateParams) (*siteapi.SiteContactImport, error) {
	in := inputs.ContactImportUpload(req)
	in.MembershipID = callerMembership(ctx).ID
	v, err := h.ContactImports.Upload(ctx, workspaceScope(ctx), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.ContactImportToResource(v)), nil
}

// SiteContactImportsGet reads an import.
func (h *Handlers) SiteContactImportsGet(ctx context.Context, params siteapi.SiteContactImportsGetParams) (*siteapi.SiteContactImport, error) {
	v, err := h.ContactImports.Get(ctx, workspaceScope(ctx), resources.EntityKey(params.ImportID))
	if err != nil {
		return nil, err
	}
	return new(mapper.ContactImportToResource(v)), nil
}

// SiteContactImportsSaveMapping saves how an import reads its file, as the caller's role may.
func (h *Handlers) SiteContactImportsSaveMapping(ctx context.Context, req *siteapi.ContactImportMappingInput, params siteapi.SiteContactImportsSaveMappingParams) (*siteapi.SiteContactImport, error) {
	in := inputs.ContactImportMapping(req)
	in.Role = callerMembership(ctx).Role
	in.MembershipID, in.MemberName = callerMembership(ctx).ID, callerMembership(ctx).Edges.User.Name
	v, err := h.ContactImports.SaveMapping(ctx, workspaceScope(ctx), resources.EntityKey(params.ImportID), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.ContactImportToResource(v)), nil
}

// SiteContactImportsPreview previews an import, writing nothing.
func (h *Handlers) SiteContactImportsPreview(ctx context.Context, params siteapi.SiteContactImportsPreviewParams) (*siteapi.SiteContactImportPreview, error) {
	p, err := h.ContactImports.Preview(ctx, workspaceScope(ctx), resources.EntityKey(params.ImportID))
	if err != nil {
		return nil, err
	}
	return new(mapper.ContactImportPreviewToResource(p)), nil
}

// SiteContactImportsRun runs an import as the caller, whose Role creating its new Custom fields
// and recording its Suppressions asks: its job writes the rows.
func (h *Handlers) SiteContactImportsRun(ctx context.Context, params siteapi.SiteContactImportsRunParams) (*siteapi.SiteContactImport, error) {
	v, err := h.ContactImports.Run(ctx, workspaceScope(ctx), resources.EntityKey(params.ImportID), callerMembership(ctx))
	if err != nil {
		return nil, err
	}
	return new(mapper.ContactImportToResource(v)), nil
}

// SiteContactImportsCreateReportLink issues the link to an import's refused rows' report, bound to the
// caller's session (downloadlinks): the path of SiteContactImportsReport with the link's token
// (resources.contactImportReportURL).
func (h *Handlers) SiteContactImportsCreateReportLink(ctx context.Context, params siteapi.SiteContactImportsCreateReportLinkParams) (*siteapi.DownloadLink, error) {
	link, err := h.ContactImportReports.ReportLink(ctx, workspaceScope(ctx), resources.EntityKey(params.ImportID), auth.GetSiteAuth(ctx).Token)
	if err != nil {
		return nil, err
	}
	return new(mapper.ContactImportReportLink(link)), nil
}

// SiteContactImportsReport streams an import's refused rows' report, once, to the session its
// link was issued in; the report is deleted once it was delivered whole.
func (h *Handlers) SiteContactImportsReport(ctx context.Context, params siteapi.SiteContactImportsReportParams) (*siteapi.SiteContactImportsReportOKHeaders, error) {
	in := inputs.ContactImportReport(params)
	in.Session = auth.GetSiteAuth(ctx).Token
	d, err := h.ContactImportReports.Report(ctx, workspaceScope(ctx), in)
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteContactImportsReportOKHeaders{
		ContentDisposition: attachment.ContentDisposition(d.Filename),
		Response:           siteapi.SiteContactImportsReportOK{Data: delivered(ctx, d.Chunks, d.Delivered)},
	}, nil
}

// SiteContactImportsCancel asks a running import to stop after its batch.
func (h *Handlers) SiteContactImportsCancel(ctx context.Context, params siteapi.SiteContactImportsCancelParams) (*siteapi.SiteContactImport, error) {
	v, err := h.ContactImports.Cancel(ctx, workspaceScope(ctx), resources.EntityKey(params.ImportID))
	if err != nil {
		return nil, err
	}
	return new(mapper.ContactImportToResource(v)), nil
}
