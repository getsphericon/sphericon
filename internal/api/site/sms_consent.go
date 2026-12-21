package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteSMSConsentsConfirm records the consent the Contact's phone gave outside sphericon.
func (h *Handlers) SiteSMSConsentsConfirm(ctx context.Context, req *siteapi.ConsentEvidence, params siteapi.SiteSMSConsentsConfirmParams) (*siteapi.SMSConsent, error) {
	read, err := h.Confirmations.ConfirmContactSMS(ctx, workspaceScope(ctx), resources.EntityKey(params.ContactID), inputs.ConsentEvidence(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.SmsConsentToResource(read)), nil
}
