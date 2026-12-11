package external

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"time"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/kernel/etag"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// CustomFieldsList returns one page of the Workspace's Custom fields, newest first (ADR 0222).
func (h *Handlers) CustomFieldsList(ctx context.Context, params externalapi.CustomFieldsListParams) (*externalapi.CustomFieldListHeaders, error) {
	page, err := h.contacts.CustomFieldsPage(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit))
	if err != nil {
		return nil, err
	}
	return &externalapi.CustomFieldListHeaders{Response: *mapper.CustomFieldList(page)}, nil
}

// CustomFieldsGet reads a Custom field: its Revision is the ETag a later update names.
func (h *Handlers) CustomFieldsGet(ctx context.Context, params externalapi.CustomFieldsGetParams) (*externalapi.CustomFieldResourceHeaders, error) {
	field, err := h.contacts.CustomField(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	res := mapper.CustomFieldToResource(field)
	return &externalapi.CustomFieldResourceHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

// CustomFieldsUpdate renames a Custom field or changes its type through the Custom field retyping
// use case.
func (h *Handlers) CustomFieldsUpdate(ctx context.Context, req *externalapi.UpdateCustomFieldInput, params externalapi.CustomFieldsUpdateParams) (*externalapi.CustomFieldResourceHeaders, error) {
	revision, err := problem.RevisionOf(params.IfMatch)
	if err != nil {
		return nil, err
	}
	in := inputs.CustomFieldUpdate(req)
	in.Revision = &revision
	field, err := h.customFieldRetyping.Update(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID), in)
	if err != nil {
		return nil, err
	}
	res := mapper.CustomFieldToResource(field)
	return &externalapi.CustomFieldResourceHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

// SendingDomainRatesList returns the (numerator, denominator, rate) triples of ADR 0011
// for every Sending domain, over the trailing window, all in one response (ADR 0222).
func (h *Handlers) SendingDomainRatesList(ctx context.Context, params externalapi.SendingDomainRatesListParams) (*externalapi.SendingDomainRatesListHeaders, error) {
	days := params.WindowDays.Value

	rates, err := h.reputation.Rates(ctx, auth.TokenScoped(ctx), reputation.Trailing(time.Duration(days)*24*time.Hour, h.now()))
	if err != nil {
		return nil, err
	}
	return &externalapi.SendingDomainRatesListHeaders{Response: *mapper.SendingDomainRatesList(pagination.NewestPage[reputation.DomainRates]{Items: rates}, days)}, nil
}
