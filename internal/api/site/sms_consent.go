package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteSmsConsentsConfirm records the consent the Contact's phone gave outside sphericon.
func (h *Handlers) SiteSmsConsentsConfirm(ctx context.Context, req *siteapi.ConsentEvidence, params siteapi.SiteSmsConsentsConfirmParams) (*siteapi.SmsConsent, error) {
	read, err := h.confirmations.ConfirmContactSMS(ctx, workspaceScope(ctx), int64(params.ContactId), inputs.ConsentEvidence(req))
	if err != nil {
		return nil, err
	}
	res := mapper.SmsConsentToResource(read)
	return &res, nil
}
