package external

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/apilinks"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// Consent narrows through /api (ADR 0016): these operations add a Suppression or record an
// Unsubscribe. It widens only by the evidence of consent the customer collected, recorded as a
// Confirmation (ADR 0077), which never lifts an opt-out. Resubscribing and lifting a Suppression
// are deliberately absent: a human (or the contact via link or START) does them.

func (h *Handlers) SuppressionsCreate(ctx context.Context, req *externalapi.CreateSuppressionInput, _ externalapi.SuppressionsCreateParams) (*externalapi.SuppressionResourceHeaders, error) {
	s := auth.TokenScoped(ctx)

	created, err := h.suppressions.AddManual(ctx, s, inputs.SuppressionChannel(req.Channel.Or(externalapi.SuppressionChannelEmail)), req.Destination)
	if err != nil {
		return nil, err
	}
	res := mapper.SuppressionToResource(created)
	return &externalapi.SuppressionResourceHeaders{Location: apilinks.SuppressionsGet(idOf(res.ID)).String(), Response: res}, nil
}

// SuppressionsList lists the Suppressions that stand, a page at a time.
func (h *Handlers) SuppressionsList(ctx context.Context, params externalapi.SuppressionsListParams) (*externalapi.SuppressionListHeaders, error) {
	page, err := h.suppressions.Page(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit))
	if err != nil {
		return nil, err
	}
	return &externalapi.SuppressionListHeaders{Response: *mapper.SuppressionList(page)}, nil
}

// SuppressionsGet reads a Suppression that stands by its id.
func (h *Handlers) SuppressionsGet(ctx context.Context, params externalapi.SuppressionsGetParams) (*externalapi.SuppressionsGetOKHeaders, error) {
	row, err := h.suppressions.Get(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	res := mapper.SuppressionToResource(row)
	return &externalapi.SuppressionsGetOKHeaders{Response: res}, nil
}

func (h *Handlers) UnsubscribesCreate(ctx context.Context, req *externalapi.CreateUnsubscribeInput, _ externalapi.UnsubscribesCreateParams) (*externalapi.UnsubscribeResourceHeaders, error) {
	in, err := inputs.OptOut(req)
	if err != nil {
		return nil, err
	}
	in.Channel = inputs.ConsentChannel(req.Channel.Or(externalapi.ConsentChannelEmail))
	u, err := h.unsubscribe.OptOut(ctx, auth.TokenScoped(ctx), in)
	if err != nil {
		return nil, err
	}
	res := mapper.UnsubscribeToResource(u)
	return &externalapi.UnsubscribeResourceHeaders{Location: apilinks.UnsubscribesGet(idOf(res.ID)).String(), Response: res}, nil
}

// UnsubscribesList lists the Unsubscribes of the Workspace, a page at a time.
func (h *Handlers) UnsubscribesList(ctx context.Context, params externalapi.UnsubscribesListParams) (*externalapi.UnsubscribeListHeaders, error) {
	page, err := h.unsubscribes.Page(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit))
	if err != nil {
		return nil, err
	}
	return &externalapi.UnsubscribeListHeaders{Response: *mapper.UnsubscribeList(page)}, nil
}

// UnsubscribesGet reads an Unsubscribe by its id.
func (h *Handlers) UnsubscribesGet(ctx context.Context, params externalapi.UnsubscribesGetParams) (*externalapi.UnsubscribesGetOKHeaders, error) {
	row, err := h.unsubscribes.Read(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	res := mapper.UnsubscribeToResource(row)
	return &externalapi.UnsubscribesGetOKHeaders{Response: res}, nil
}

func (h *Handlers) ConfirmationsCreate(ctx context.Context, req *externalapi.CreateConfirmationInput, _ externalapi.ConfirmationsCreateParams) (*externalapi.ConfirmationResourceHeaders, error) {
	c, err := h.confirmations.Confirm(ctx, auth.TokenScoped(ctx), inputs.Confirmation(req))
	if err != nil {
		return nil, err
	}
	res := mapper.ConfirmationToResource(c)
	return &externalapi.ConfirmationResourceHeaders{Location: apilinks.ConfirmationsGet(idOf(res.ID)).String(), Response: res}, nil
}

// ConfirmationsList lists the Confirmations of the Workspace, a page at a time.
func (h *Handlers) ConfirmationsList(ctx context.Context, params externalapi.ConfirmationsListParams) (*externalapi.ConfirmationListHeaders, error) {
	page, err := h.confirmations.Page(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit))
	if err != nil {
		return nil, err
	}
	return &externalapi.ConfirmationListHeaders{Response: *mapper.ConfirmationList(page)}, nil
}

// ConfirmationsGet reads a Confirmation by its id.
func (h *Handlers) ConfirmationsGet(ctx context.Context, params externalapi.ConfirmationsGetParams) (*externalapi.ConfirmationsGetOKHeaders, error) {
	row, err := h.confirmations.Read(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	res := mapper.ConfirmationToResource(row)
	return &externalapi.ConfirmationsGetOKHeaders{Response: res}, nil
}

// DestinationsLookup answers the state of a Destination by its address, which travels in the body:
// the rows Send eligibility reads for it, whether or not a Contact holds it. It only reads.
func (h *Handlers) DestinationsLookup(ctx context.Context, req *externalapi.LookupDestinationInput) (*externalapi.DestinationStateHeaders, error) {
	read, err := h.destinations.ReadDestination(ctx, auth.TokenScoped(ctx), inputs.ConsentChannel(req.Channel.Or(externalapi.ConsentChannelEmail)), req.Destination)
	if err != nil {
		return nil, err
	}
	res := mapper.DestinationStateToResource(read)
	return &externalapi.DestinationStateHeaders{Response: res}, nil
}
