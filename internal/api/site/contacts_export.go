package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/attachment"
	"github.com/getsphericon/sphericon/internal/kernel/seqreader"
)

// SiteContactDataExportsCreate streams the subject-access Data export of one contact (ADR 0021). It
// needs the contacts:export Permission, and the export is audited as contact.export (ADR 0022).
func (h *Handlers) SiteContactDataExportsCreate(ctx context.Context, params siteapi.SiteContactDataExportsCreateParams) (siteapi.SiteContactDataExportsCreateRes, error) {
	d, err := h.Exports.Open(ctx, workspaceScope(ctx), inputs.ContactDataExport(params))
	if err != nil {
		return nil, err
	}

	return &siteapi.SiteContactDataExportsCreateOKHeaders{
		ContentDisposition: attachment.ContentDisposition(d.Filename),
		ContentType:        siteapi.MediaTypeApplicationJSON,
		Response: siteapi.SiteContactDataExportsCreateOK{
			Data: seqreader.New(d.Chunks),
		},
	}, nil
}

// SitePrivacyDataExportsCreate streams the Data export of the contact holding an email address, which
// is in the body, never in a URL. Its Permission and audit are those of the export by id.
func (h *Handlers) SitePrivacyDataExportsCreate(ctx context.Context, req *siteapi.SitePrivacyRequestInput, _ siteapi.SitePrivacyDataExportsCreateParams) (siteapi.SitePrivacyDataExportsCreateRes, error) {
	d, err := h.Exports.Open(ctx, workspaceScope(ctx), inputs.PrivacyDataExport(req))
	if err != nil {
		return nil, err
	}

	return &siteapi.SitePrivacyDataExportsCreateOKHeaders{
		ContentDisposition: attachment.ContentDisposition(d.Filename),
		ContentType:        siteapi.MediaTypeApplicationJSON,
		Response: siteapi.SitePrivacyDataExportsCreateOK{
			Data: seqreader.New(d.Chunks),
		},
	}, nil
}
