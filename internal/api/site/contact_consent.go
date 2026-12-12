package site

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteContactConsentsGet reads the Contact's consent on every Channel it has a Destination on, as
// the Contact's page shows it (ADR 0141, ADR 0213).
func (h *Handlers) SiteContactConsentsGet(ctx context.Context, params siteapi.SiteContactConsentsGetParams) (*siteapi.ContactConsent, error) {
	read, err := h.Consent.Read(ctx, workspaceScope(ctx), resources.EntityKey(params.ContactId))
	if err != nil {
		return nil, err
	}
	res := mapper.ContactConsentToResource(read)
	return &res, nil
}
