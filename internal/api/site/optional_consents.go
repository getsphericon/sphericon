package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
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

// SiteOptionalConsentsAccept gives one of the authenticated User's optional consents.
func (h *Handlers) SiteOptionalConsentsAccept(ctx context.Context, req *siteapi.SiteOptionalConsentAcceptance, params siteapi.SiteOptionalConsentsAcceptParams) (*siteapi.SiteOptionalConsent, error) {
	return h.setOptionalConsent(ctx, consentrecords.SetOptionalConsentInput{Key: string(params.Key), Version: string(req.Version), Accepted: true})
}

// SiteOptionalConsentsWithdraw withdraws one of the authenticated User's optional consents.
func (h *Handlers) SiteOptionalConsentsWithdraw(ctx context.Context, req *siteapi.SiteOptionalConsentWithdrawal, params siteapi.SiteOptionalConsentsWithdrawParams) (*siteapi.SiteOptionalConsent, error) {
	return h.setOptionalConsent(ctx, consentrecords.SetOptionalConsentInput{Key: string(params.Key), Version: string(req.Version)})
}

func (h *Handlers) setOptionalConsent(ctx context.Context, in consentrecords.SetOptionalConsentInput) (*siteapi.SiteOptionalConsent, error) {
	consent, err := h.ConsentRecords.SetOptionalConsent(ctx, auth.GetSiteAuth(ctx).User.ID, in)
	if err != nil {
		return nil, err
	}
	return new(mapper.OptionalConsentToSite(consent)), nil
}
