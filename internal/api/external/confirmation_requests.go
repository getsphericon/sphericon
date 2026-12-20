package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
)

// ConfirmationRequestsCreate asks for a double opt-in confirmation email to a Contact (ADR 0013):
// the outcome is sent while it is on its way, alreadyConfirmed when the address is confirmed already.
func (h *Handlers) ConfirmationRequestsCreate(ctx context.Context, params externalapi.ConfirmationRequestsCreateParams) (*externalapi.ConfirmationRequestResult, error) {
	status, err := h.ConfirmationRequests.AskByWorkspace(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ContactId))
	if err != nil {
		return nil, err
	}
	if status == confirmationrequests.Confirmed {
		return &externalapi.ConfirmationRequestResult{Outcome: externalapi.ConfirmationRequestOutcomeAlreadyConfirmed}, nil
	}
	return &externalapi.ConfirmationRequestResult{Outcome: externalapi.ConfirmationRequestOutcomeSent}, nil
}
