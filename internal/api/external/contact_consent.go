package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
)

// ContactConsentsGet reads the Contact's consent on every Channel it has a Destination on (ADR
// 0141, ADR 0213).
func (h *Handlers) ContactConsentsGet(ctx context.Context, params externalapi.ContactConsentsGetParams) (*externalapi.ContactConsentHeaders, error) {
	read, err := h.consent.Read(ctx, auth.TokenScoped(ctx), int64(params.ContactId))
	if err != nil {
		return nil, err
	}
	res := mapper.ContactConsentToResource(read)
	return &externalapi.ContactConsentHeaders{Response: res}, nil
}
