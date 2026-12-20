package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// SiteOptionalConsentsList is the account settings' optional consents (ADR 0062): each one in
// effect with the authenticated User's current answer. They belong to the User, so no Workspace is
// read.
func (h *Handlers) SiteOptionalConsentsList(ctx context.Context) (*siteapi.SiteOptionalConsentList, error) {
	a := auth.GetSiteAuth(ctx)
	consents, err := h.ConsentRecords.OptionalConsents(ctx, a.User.ID)
	if err != nil {
		return nil, err
	}
	return mapper.OptionalConsentListPage(pagination.Whole(consents)), nil
}

// SiteOptionalConsentsSet gives or withdraws one of the authenticated User's optional consents.
func (h *Handlers) SiteOptionalConsentsSet(ctx context.Context, req *siteapi.SiteOptionalConsentChange, params siteapi.SiteOptionalConsentsSetParams) (*siteapi.SiteOptionalConsent, error) {
	a := auth.GetSiteAuth(ctx)
	in := inputs.OptionalConsentChange(req)
	in.Key = string(params.Key)
	consent, err := h.ConsentRecords.SetOptionalConsent(ctx, a.User.ID, in)
	if err != nil {
		return nil, err
	}
	return new(mapper.OptionalConsentToSite(consent)), nil
}
