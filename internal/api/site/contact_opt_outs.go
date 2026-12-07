package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteContactOptOutsCreate records an opt-out the Contact made by another route, of its
// Destination on a Channel, and answers the Contact's consent after it.
func (h *Handlers) SiteContactOptOutsCreate(ctx context.Context, req *siteapi.ContactOptOutInput, params siteapi.SiteContactOptOutsCreateParams) (*siteapi.ContactConsent, error) {
	ws := workspaceScope(ctx)
	in, err := inputs.ContactOptOut(req)
	if err != nil {
		return nil, err
	}
	in.ContactID = int64(params.ContactId)
	read, err := h.unsubscribe.OptOutContact(ctx, ws, in)
	if err != nil {
		return nil, err
	}
	res := mapper.ContactConsentToResource(read)
	return &res, nil
}
