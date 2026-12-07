package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteContactsLookup answers a Privacy request's first question (ADR 0021, ADR 0141): what the
// Workspace holds for an email address or a phone number, as counts, and the refusals that still
// stand for it. It sits beside Erasure, so owner or admin only; an address nothing holds answers
// with zeros and no rows.
func (h *Handlers) SiteContactsLookup(ctx context.Context, params siteapi.SiteContactsLookupParams) (*siteapi.SiteContactHoldings, error) {
	// Lookup refuses an address that is neither (contacterasure.ErrInvalidAddress).
	held, err := h.erasure.Lookup(ctx, workspaceScope(ctx), params.Address)
	if err != nil {
		return nil, err
	}
	return new(mapper.HoldingsToResource(held)), nil
}
