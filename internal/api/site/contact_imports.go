package site

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/attachment"
)

// SiteContactImportsUpload keeps an uploaded CSV file of Contacts as a new import (ADR 0138), the
// caller its Member. The body's own cap (SPHERICON_CSV_IMPORT_MAX_BYTES) is the server's.
func (h *Handlers) SiteContactImportsUpload(ctx context.Context, req siteapi.SiteContactImportsUploadReq, _ siteapi.SiteContactImportsUploadParams) (*siteapi.SiteContactImport, error) {
	in := inputs.ContactImportUpload(req)
	in.MembershipID = callerMembership(ctx).ID
	v, err := h.ContactImports.Upload(ctx, workspaceScope(ctx), in)
	if err != nil {
		return nil, err
	}
	res := mapper.ContactImportToResource(v)
	return &res, nil
}

// SiteContactImportsGet reads an import.
func (h *Handlers) SiteContactImportsGet(ctx context.Context, params siteapi.SiteContactImportsGetParams) (*siteapi.SiteContactImport, error) {
	v, err := h.ContactImports.Get(ctx, workspaceScope(ctx), resources.EntityKey(params.ImportId))
	if err != nil {
		return nil, err
	}
	res := mapper.ContactImportToResource(v)
	return &res, nil
}

// SiteContactImportsSaveMapping saves how an import reads its file, as the caller's role may.
func (h *Handlers) SiteContactImportsSaveMapping(ctx context.Context, req *siteapi.ContactImportMappingInput, params siteapi.SiteContactImportsSaveMappingParams) (*siteapi.SiteContactImport, error) {
	in := inputs.ContactImportMapping(req)
	in.Role = callerMembership(ctx).Role
	v, err := h.ContactImports.SaveMapping(ctx, workspaceScope(ctx), resources.EntityKey(params.ImportId), in)
	if err != nil {
		return nil, err
	}
	res := mapper.ContactImportToResource(v)
	return &res, nil
}

// SiteContactImportsPreview previews an import, writing nothing.
func (h *Handlers) SiteContactImportsPreview(ctx context.Context, params siteapi.SiteContactImportsPreviewParams) (*siteapi.SiteContactImportPreview, error) {
	p, err := h.ContactImports.Preview(ctx, workspaceScope(ctx), resources.EntityKey(params.ImportId))
	if err != nil {
		return nil, err
	}
	res := mapper.ContactImportPreviewToResource(p)
	return &res, nil
}

// SiteContactImportsRun runs an import as the caller, whose Role creating its new Custom fields
// and recording its Suppressions asks: its job writes the rows.
func (h *Handlers) SiteContactImportsRun(ctx context.Context, params siteapi.SiteContactImportsRunParams) (*siteapi.SiteContactImport, error) {
	v, err := h.ContactImports.Run(ctx, workspaceScope(ctx), resources.EntityKey(params.ImportId), callerMembership(ctx).Role)
	if err != nil {
		return nil, err
	}
	res := mapper.ContactImportToResource(v)
	return &res, nil
}

// SiteContactImportsReportLink issues the link to an import's refused rows' report, bound to the
// caller's session (downloadlinks): the path of SiteContactImportsReport with the link's token
// (resources.contactImportReportURL).
func (h *Handlers) SiteContactImportsReportLink(ctx context.Context, params siteapi.SiteContactImportsReportLinkParams) (*siteapi.DownloadLink, error) {
	link, err := h.ContactImports.ReportLink(ctx, workspaceScope(ctx), resources.EntityKey(params.ImportId), auth.GetSiteAuth(ctx).Token)
	if err != nil {
		return nil, err
	}
	res := mapper.ContactImportReportLink(link)
	return &res, nil
}

// SiteContactImportsReport streams an import's refused rows' report, once, to the session its
// link was issued in; the report is deleted once it was delivered whole.
func (h *Handlers) SiteContactImportsReport(ctx context.Context, params siteapi.SiteContactImportsReportParams) (*siteapi.SiteContactImportsReportOKHeaders, error) {
	in := inputs.ContactImportReport(params)
	in.Session = auth.GetSiteAuth(ctx).Token
	d, err := h.ContactImports.Report(ctx, workspaceScope(ctx), in)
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
	v, err := h.ContactImports.Cancel(ctx, workspaceScope(ctx), resources.EntityKey(params.ImportId))
	if err != nil {
		return nil, err
	}
	res := mapper.ContactImportToResource(v)
	return &res, nil
}
