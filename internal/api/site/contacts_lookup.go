package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SitePrivacyLookupsCreate answers a Privacy request's first question (ADR 0021, ADR 0141): what the
// Workspace holds for an email address or a phone number, as counts, and the refusals that still
// stand for it. The address is in the body, never in a URL. It sits beside Erasure, so owner or
// admin only; an address nothing holds answers with zeros and no rows.
func (h *Handlers) SitePrivacyLookupsCreate(ctx context.Context, req *siteapi.SitePrivacyLookupInput, _ siteapi.SitePrivacyLookupsCreateParams) (*siteapi.SiteContactHoldings, error) {
	// Lookup refuses an address that is neither (contacterasure.ErrInvalidAddress).
	held, err := h.Erasure.Lookup(ctx, workspaceScope(ctx), req.Address)
	if err != nil {
		return nil, err
	}
	return new(mapper.HoldingsToResource(held)), nil
}
