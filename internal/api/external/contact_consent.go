package external

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
)

// ContactConsentsGet reads the Contact's consent on every Channel it has a Destination on (ADR
// 0141, ADR 0213).
func (h *Handlers) ContactConsentsGet(ctx context.Context, params externalapi.ContactConsentsGetParams) (*externalapi.ContactConsentHeaders, error) {
	read, err := h.Consent.Read(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ContactId))
	if err != nil {
		return nil, err
	}
	res := mapper.ContactConsentToResource(read)
	return &externalapi.ContactConsentHeaders{Response: res}, nil
}
