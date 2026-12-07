package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteContactOptOutsCreate records an opt-out the Contact made by another route, of its
// Destination on a Channel.
func (h *Handlers) SiteContactOptOutsCreate(ctx context.Context, req *siteapi.ContactOptOutInput, params siteapi.SiteContactOptOutsCreateParams) error {
	in, err := inputs.ContactOptOut(req)
	if err != nil {
		return err
	}
	in.ContactID = int64(params.ContactId)
	return h.unsubscribe.OptOutContact(ctx, workspaceScope(ctx), in)
}
