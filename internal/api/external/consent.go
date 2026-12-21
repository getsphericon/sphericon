package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// Consent narrows through /api (ADR 0016): these operations add a Suppression or record an
// Unsubscribe. It widens only by the evidence of consent the customer collected, recorded as a
// Confirmation (ADR 0077), which never lifts an opt-out. Resubscribing and lifting a Suppression
// are deliberately absent: a human (or the contact via link or START) does them. The one exception
// is UnsubscribeLiftsCreate: the customer's server lifts an email opt-out an API token recorded (ADR 0270).

func (h *Handlers) SuppressionsCreate(ctx context.Context, req *externalapi.CreateSuppressionInput, _ externalapi.SuppressionsCreateParams) (*externalapi.SuppressionResourceHeaders, error) {
	s := auth.TokenScoped(ctx)

	row, err := h.Suppressions.AddManual(ctx, s, inputs.SuppressionChannel(req.Channel.Value), req.Destination)
	if err != nil {
		return nil, err
	}
	created := mapper.SuppressionCreated(row)
	return &created, nil
}

// SuppressionsList lists the Suppressions that stand, a page at a time.
func (h *Handlers) SuppressionsList(ctx context.Context, params externalapi.SuppressionsListParams) (*externalapi.SuppressionPage, error) {
	// The module's one list of Suppressions, newest first, the one /site reads; the standing ones, no search.
	page, err := h.Suppressions.List(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize), suppressions.ListFilter{})
	if err != nil {
		return nil, err
	}
	return mapper.SuppressionPage(page), nil
}

// SuppressionsGet reads a Suppression that stands by its id.
func (h *Handlers) SuppressionsGet(ctx context.Context, params externalapi.SuppressionsGetParams) (*externalapi.SuppressionResource, error) {
	row, err := h.Suppressions.Get(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.SuppressionID))
	if err != nil {
		return nil, err
	}
	res := mapper.SuppressionToResource(row)
	return &res, nil
}

func (h *Handlers) UnsubscribesCreate(ctx context.Context, req *externalapi.CreateUnsubscribeInput, _ externalapi.UnsubscribesCreateParams) (*externalapi.UnsubscribeResourceHeaders, error) {
	in, err := inputs.OptOut(req)
	if err != nil {
		return nil, err
	}
	token := auth.GetTokenAuth(ctx)
	in.Via = optOutVia(token)
	u, err := h.Unsubscribe.OptOut(ctx, auth.TokenScoped(ctx), in)
	if err != nil {
		return nil, err
	}
	created := mapper.UnsubscribeCreated(u)
	return &created, nil
}

// optOutVia is how an opt-out recorded through /api reached the Workspace (ADR 0270): `api` when an
// API token (the Workspace's or a Personal one) recorded it, `manual` when an Agent connection did,
// since an agent's call is not the customer's server mirroring a box the person cleared.
func optOutVia(token *auth.TokenAuth) string {
	if token != nil && token.AgentConnection {
		return events.UnsubscribedByManual
	}
	return events.UnsubscribedByAPI
}

// UnsubscribesList lists the Unsubscribes of the Workspace, a page at a time.
func (h *Handlers) UnsubscribesList(ctx context.Context, params externalapi.UnsubscribesListParams) (*externalapi.UnsubscribePage, error) {
	page, err := h.Unsubscribes.List(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.UnsubscribePage(page), nil
}

// UnsubscribesGet reads an Unsubscribe by its id.
func (h *Handlers) UnsubscribesGet(ctx context.Context, params externalapi.UnsubscribesGetParams) (*externalapi.UnsubscribeResource, error) {
	row, err := h.Unsubscribes.Read(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.UnsubscribeID))
	if err != nil {
		return nil, err
	}
	res := mapper.UnsubscribeToResource(row)
	return &res, nil
}

func (h *Handlers) ConfirmationsCreate(ctx context.Context, req *externalapi.CreateConfirmationInput, _ externalapi.ConfirmationsCreateParams) (*externalapi.ConfirmationResourceHeaders, error) {
	c, err := h.Confirmations.Confirm(ctx, auth.TokenScoped(ctx), inputs.Confirmation(req))
	if err != nil {
		return nil, err
	}
	created := mapper.ConfirmationCreated(c)
	return &created, nil
}

// ConfirmationsList lists the Confirmations of the Workspace, a page at a time.
func (h *Handlers) ConfirmationsList(ctx context.Context, params externalapi.ConfirmationsListParams) (*externalapi.ConfirmationPage, error) {
	page, err := h.Confirmations.List(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.ConfirmationPage(page), nil
}

// ConfirmationsGet reads a Confirmation by its id.
func (h *Handlers) ConfirmationsGet(ctx context.Context, params externalapi.ConfirmationsGetParams) (*externalapi.ConfirmationResource, error) {
	row, err := h.Confirmations.Read(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ConfirmationID))
	if err != nil {
		return nil, err
	}
	res := mapper.ConfirmationToResource(row)
	return &res, nil
}

// DestinationLookupsCreate answers the state of a Destination by its address, which travels in the body:
// the rows Send eligibility reads for it, whether or not a Contact holds it. It only reads.
func (h *Handlers) DestinationLookupsCreate(ctx context.Context, req *externalapi.LookupDestinationInput) (*externalapi.DestinationState, error) {
	read, err := h.Destinations.ReadDestination(ctx, auth.TokenScoped(ctx), inputs.ConsentChannel(req.Channel.Value), req.Destination)
	if err != nil {
		return nil, err
	}
	res := mapper.DestinationStateToResource(read)
	return &res, nil
}

// UnsubscribeLiftsCreate lifts the email opt-out an API token recorded (ADR 0270). It is no MCP tool.
func (h *Handlers) UnsubscribeLiftsCreate(ctx context.Context, req *externalapi.CreateUnsubscribeInput, _ externalapi.UnsubscribeLiftsCreateParams) (*externalapi.LiftUnsubscribeResult, error) {
	in, err := inputs.OptOut(req)
	if err != nil {
		return nil, err
	}
	lifted, err := h.Unsubscribe.LiftOptOut(ctx, auth.TokenScoped(ctx), in)
	if err != nil {
		return nil, err
	}
	return &externalapi.LiftUnsubscribeResult{Lifted: lifted}, nil
}

// PreferenceLinksCreate makes the link to the Preference page of an email address, which only
// narrows (ADR 0278). It is no MCP tool and records nothing.
func (h *Handlers) PreferenceLinksCreate(ctx context.Context, req *externalapi.CreatePreferenceLinkInput, _ externalapi.PreferenceLinksCreateParams) (*externalapi.PreferenceLinkResource, error) {
	link, err := h.Unsubscribe.NarrowingPreferenceLink(ctx, auth.TokenScoped(ctx), req.Email)
	if err != nil {
		return nil, err
	}
	resource := mapper.PreferenceLinkToResource(link)
	return &resource, nil
}
