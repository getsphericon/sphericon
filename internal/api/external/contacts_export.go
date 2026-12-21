package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/attachment"
	"github.com/getsphericon/sphericon/internal/kernel/seqreader"
)

// ContactDataExportsCreate streams the subject-access Data export of one contact (ADR 0021). It
// needs the contacts:export scope, whose User holds the Permission of the same name, and the export
// is audited as contact.export (ADR 0022). The CSV export of many Contacts is /site's only (ADR 0138).
func (h *Handlers) ContactDataExportsCreate(ctx context.Context, params externalapi.ContactDataExportsCreateParams) (externalapi.ContactDataExportsCreateRes, error) {
	d, err := h.Exports.Open(ctx, auth.TokenScoped(ctx), inputs.ContactDataExport(params))
	if err != nil {
		return nil, err
	}
	return &externalapi.ContactDataExportsCreateOKApplicationOctetStreamHeaders{
		ContentDisposition: attachment.ContentDisposition(d.Filename),
		Response: externalapi.ContactDataExportsCreateOKApplicationOctetStream{
			Data: seqreader.New(d.Chunks),
		},
	}, nil
}

// PrivacyDataExportsCreate streams the Data export of the contact holding an email address, named
// in the body so that no personal data is in a URL (ADR 0222). Its audit and scope are those of the
// export of a contact by id.
func (h *Handlers) PrivacyDataExportsCreate(ctx context.Context, req *externalapi.PrivacyRequestInput, _ externalapi.PrivacyDataExportsCreateParams) (externalapi.PrivacyDataExportsCreateRes, error) {
	d, err := h.Exports.Open(ctx, auth.TokenScoped(ctx), inputs.PrivacyDataExport(req))
	if err != nil {
		return nil, err
	}
	return &externalapi.PrivacyDataExportsCreateOKApplicationOctetStreamHeaders{
		ContentDisposition: attachment.ContentDisposition(d.Filename),
		Response: externalapi.PrivacyDataExportsCreateOKApplicationOctetStream{
			Data: seqreader.New(d.Chunks),
		},
	}, nil
}
