package site

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteSmsConsentsConfirm records the consent the Contact's phone gave outside sphericon.
func (h *Handlers) SiteSmsConsentsConfirm(ctx context.Context, req *siteapi.ConsentEvidence, params siteapi.SiteSmsConsentsConfirmParams) (*siteapi.SmsConsent, error) {
	read, err := h.confirmations.ConfirmContactSMS(ctx, workspaceScope(ctx), resources.EntityKey(params.ContactId), inputs.ConsentEvidence(req))
	if err != nil {
		return nil, err
	}
	res := mapper.SmsConsentToResource(read)
	return &res, nil
}
