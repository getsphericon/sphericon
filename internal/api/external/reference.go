package external

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// CustomFieldsList returns one page of the Workspace's Custom fields, newest first (ADR 0222).
func (h *Handlers) CustomFieldsList(ctx context.Context, params externalapi.CustomFieldsListParams) (*externalapi.CustomFieldList, error) {
	page, err := h.Contacts.CustomFieldsPage(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit))
	if err != nil {
		return nil, err
	}
	return mapper.CustomFieldList(page), nil
}

// CustomFieldsGet reads a Custom field: its Revision is the ETag a later update names.
func (h *Handlers) CustomFieldsGet(ctx context.Context, params externalapi.CustomFieldsGetParams) (*externalapi.CustomFieldResourceHeaders, error) {
	field, err := h.Contacts.CustomField(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	etagged := mapper.CustomFieldETagged(field)
	return &etagged, nil
}

// CustomFieldsUpdate renames a Custom field or changes its type through the Custom field retyping
// use case.
func (h *Handlers) CustomFieldsUpdate(ctx context.Context, req *externalapi.UpdateCustomFieldInput, params externalapi.CustomFieldsUpdateParams) (*externalapi.CustomFieldResourceHeaders, error) {
	in, err := inputs.CustomFieldUpdate(req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	field, err := h.CustomFieldRetyping.Update(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID), in)
	if err != nil {
		return nil, err
	}
	etagged := mapper.CustomFieldETagged(field)
	return &etagged, nil
}

// CustomFieldsUnreadCount counts the Contacts whose stored value for a Custom field a candidate type
// does not read, to check a retype before it is made (ADR 0247).
func (h *Handlers) CustomFieldsUnreadCount(ctx context.Context, params externalapi.CustomFieldsUnreadCountParams) (*externalapi.CustomFieldUnreadCount, error) {
	count, err := h.Contacts.UnreadCount(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID), customfield.Type(params.Type))
	if err != nil {
		return nil, err
	}
	return new(mapper.CustomFieldUnreadCountToResource(count)), nil
}

// SendingDomainRatesList returns the (numerator, denominator, rate) triples of ADR 0011
// for every Sending domain, over the trailing window, all in one response (ADR 0222).
func (h *Handlers) SendingDomainRatesList(ctx context.Context, params externalapi.SendingDomainRatesListParams) (*externalapi.SendingDomainRatesList, error) {
	days := params.WindowDays.Value

	rates, err := h.Reputation.TrailingRates(ctx, auth.TokenScoped(ctx), int(days))
	if err != nil {
		return nil, err
	}
	return mapper.SendingDomainRatesList(pagination.NewestPage[reputation.DomainRates]{Items: rates}, days), nil
}
